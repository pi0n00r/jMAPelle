// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

// Package graphapi is the Microsoft Graph mail transport for jMAPelle.
// The design takes the Mailwoman Graph bridge as a parent reference, while
// keeping the JMAP-facing index and identity rules in this Go gateway.
package graphapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

const (
	immutableID = `IdType="ImmutableId"`
	maxJSON     = 4 << 20
)

// ErrUncertain means a write may have reached Graph. Reconcile with delta
// before deciding whether another write is safe.
var ErrUncertain = errors.New("graph write outcome uncertain")

// ErrNotDispatched means a request failed before the HTTP transport was invoked.
// The caller may report a definite non-effect without reconciling Graph.
var ErrNotDispatched = errors.New("graph request not dispatched")

// TokenSource returns a delegated user access token. This client uses /me;
// application tokens require an explicit user route and are not supported here.
type TokenSource func(context.Context) (string, error)

// Client talks only to one Graph API origin. It never follows redirects or
// sends a bearer token to a continuation URL on another origin.
type Client struct {
	base  *url.URL
	http  http.Client
	token TokenSource
}

// NewClient accepts an API root such as https://graph.microsoft.com/v1.0.
// Plain HTTP is permitted only for a loopback test server.
func NewClient(rawBase string, client *http.Client, token TokenSource) (*Client, error) {
	u, err := url.Parse(rawBase)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("graph: invalid API root")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	if u.Scheme != "https" && !(u.Scheme == "http" && ip != nil && ip.IsLoopback()) {
		return nil, errors.New("graph: API root must use HTTPS")
	}
	if strings.TrimRight(u.EscapedPath(), "/") != "/v1.0" || token == nil {
		return nil, errors.New("graph: require v1.0 API root and token source")
	}
	var h http.Client
	if client != nil {
		h = *client
	}
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{base: u, http: h, token: token}, nil
}

func (c *Client) endpoint(path string) string {
	return strings.TrimRight(c.base.String(), "/") + path
}

// validateLink keeps Graph delta cursors on the exact configured API origin.
func (c *Client) validateLink(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.Fragment != "" || u.Scheme != c.base.Scheme || u.Host != c.base.Host ||
		!strings.HasPrefix(u.EscapedPath(), "/v1.0/") {
		return errors.New("graph: continuation escaped API root")
	}
	return nil
}

func (c *Client) request(ctx context.Context, method, target string, body []byte) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", ErrNotDispatched, err)
	}
	token, err := c.token(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", ErrNotDispatched, err)
	}
	if token == "" {
		return 0, nil, fmt.Errorf("%w: empty access token", ErrNotDispatched)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Prefer", immutableID)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxJSON+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(data) > maxJSON {
		return resp.StatusCode, nil, errors.New("graph: JSON response too large")
	}
	return resp.StatusCode, data, nil
}

// Message is the identity and folder placement exposed by Graph. @removed
// appears on delta tombstones.
type Message struct {
	ID             string `json:"id"`
	ParentFolderID string `json:"parentFolderId"`
	ChangeKey      string `json:"changeKey"`
	Removed        *struct {
		Reason string `json:"reason"`
	} `json:"@removed,omitempty"`
}

// DeltaPage is one folder-delta page. The returned next or delta URL must be
// stored unchanged; Graph embeds query options in its cursor.
type DeltaPage struct {
	Value     []Message `json:"value"`
	NextLink  string    `json:"@odata.nextLink"`
	DeltaLink string    `json:"@odata.deltaLink"`
}

// DeltaFolder reads one page. The caller commits its index changes and cursor
// atomically; this client does not mutate local sync state.
func (c *Client) DeltaFolder(ctx context.Context, folderID, continuation string) (*DeltaPage, error) {
	if folderID == "" {
		return nil, errors.New("graph: missing folder ID")
	}
	query := url.Values{}
	query.Set("$select", "id,parentFolderId,changeKey")
	query.Set("$top", "50")
	target := c.endpoint("/me/mailFolders/" + url.PathEscape(folderID) + "/messages/delta?" + query.Encode())
	if continuation != "" {
		if err := c.validateLink(continuation); err != nil {
			return nil, err
		}
		target = continuation
	}
	status, data, err := c.request(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("graph delta: HTTP %d", status)
	}
	var page DeltaPage
	if err := json.Unmarshal(data, &page); err != nil {
		return nil, fmt.Errorf("graph delta: decode: %w", err)
	}
	if (page.NextLink == "") == (page.DeltaLink == "") {
		return nil, errors.New("graph delta: require exactly one cursor")
	}
	link := page.NextLink
	if link == "" {
		link = page.DeltaLink
	}
	if err := c.validateLink(link); err != nil {
		return nil, err
	}
	for _, m := range page.Value {
		if m.ID == "" {
			return nil, errors.New("graph delta: message without immutable ID")
		}
	}
	return &page, nil
}

// MoveMessage makes one Graph move. A 201 response includes the destination
// message resource. No Message-ID or subject correlation is attempted.
// Timeout, 5xx, or an unreadable 201 response is uncertain and is never
// retried automatically.
func (c *Client) MoveMessage(ctx context.Context, messageID, destinationID string) (*Message, error) {
	if messageID == "" || destinationID == "" {
		return nil, errors.New("graph move: missing message or destination ID")
	}
	body, _ := json.Marshal(struct {
		DestinationID string `json:"destinationId"`
	}{destinationID})
	target := c.endpoint("/me/messages/" + url.PathEscape(messageID) + "/move")
	status, data, err := c.request(ctx, http.MethodPost, target, body)
	if err != nil {
		if errors.Is(err, ErrNotDispatched) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %v", ErrUncertain, err)
	}
	if status >= 500 || status == http.StatusTooManyRequests {
		return nil, fmt.Errorf("%w: HTTP %d", ErrUncertain, status)
	}
	if status != http.StatusCreated {
		return nil, fmt.Errorf("graph move: HTTP %d", status)
	}
	var moved Message
	if err := json.Unmarshal(data, &moved); err != nil || moved.ID == "" {
		return nil, fmt.Errorf("%w: unreadable 201 response", ErrUncertain)
	}
	return &moved, nil
}
