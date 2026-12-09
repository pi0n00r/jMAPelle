// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package graphapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func graphTestClient(t *testing.T, server *httptest.Server) *Client {
	t.Helper()
	c, err := NewClient(server.URL+"/v1.0", server.Client(), func(context.Context) (string, error) {
		return "test-token", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func checkHeaders(t *testing.T, r *http.Request) {
	t.Helper()
	if r.Header.Get("Authorization") != "Bearer test-token" || r.Header.Get("Prefer") != immutableID {
		t.Errorf("missing immutable-ID request headers: Authorization present=%t Prefer=%q",
			r.Header.Get("Authorization") != "", r.Header.Get("Prefer"))
	}
}

func TestDeltaFolderKeepsImmutableIDOnEveryPage(t *testing.T) {
	var calls int
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		checkHeaders(t, r)
		if r.Method != http.MethodGet {
			t.Errorf("method %s", r.Method)
		}
		switch calls {
		case 1:
			if r.URL.Path != "/v1.0/me/mailFolders/inbox/messages/delta" {
				t.Errorf("first path %s", r.URL.Path)
			}
			if r.URL.Query().Get("$select") != "id,parentFolderId,changeKey" || r.URL.Query().Get("$top") != "50" {
				t.Errorf("delta projection/page limit %s", r.URL.RawQuery)
			}
			fmt.Fprintf(w, `{"value":[{"id":"immutable-1","parentFolderId":"inbox"}],"@odata.nextLink":%q}`, server.URL+"/v1.0/me/mailFolders/inbox/messages/delta?$skiptoken=next")
		case 2:
			if r.URL.Query().Get("$skiptoken") != "next" {
				t.Errorf("cursor %s", r.URL.RawQuery)
			}
			fmt.Fprintf(w, `{"value":[{"id":"immutable-2","@removed":{"reason":"deleted"}}],"@odata.deltaLink":%q}`, server.URL+"/v1.0/me/mailFolders/inbox/messages/delta?$deltatoken=done")
		default:
			t.Errorf("unexpected page request %d", calls)
		}
	}))
	defer server.Close()
	c := graphTestClient(t, server)
	first, err := c.DeltaFolder(context.Background(), "inbox", "")
	if err != nil || len(first.Value) != 1 || first.Value[0].ID != "immutable-1" {
		t.Fatalf("first page %+v %v", first, err)
	}
	second, err := c.DeltaFolder(context.Background(), "inbox", first.NextLink)
	if err != nil || len(second.Value) != 1 || second.Value[0].Removed == nil || second.DeltaLink == "" || calls != 2 {
		t.Fatalf("second page %+v %v calls=%d", second, err, calls)
	}
	if _, err := c.DeltaFolder(context.Background(), "inbox", "https://other.example/v1.0/me/messages/delta"); err == nil {
		t.Fatal("cross-origin continuation accepted")
	}
	if calls != 2 {
		t.Fatal("cross-origin continuation reached the server")
	}
}

func TestMoveConsumesReturnedResourceAndNeverCorrelatesMessageID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkHeaders(t, r)
		if r.Method != http.MethodPost || r.URL.Path != "/v1.0/me/messages/old-id/move" {
			t.Errorf("move request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content type %q", r.Header.Get("Content-Type"))
		}
		var body strings.Builder
		_, _ = io.Copy(&body, r.Body)
		if !strings.Contains(body.String(), `"destinationId":"archive"`) {
			t.Errorf("body %s", body.String())
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"returned-immutable-id","parentFolderId":"archive","internetMessageId":"<same@invalid>"}`))
	}))
	defer server.Close()
	c := graphTestClient(t, server)
	moved, err := c.MoveMessage(context.Background(), "old-id", "archive")
	if err != nil || moved.ID != "returned-immutable-id" || moved.ParentFolderID != "archive" {
		t.Fatalf("move %+v %v", moved, err)
	}
}

func TestMoveUnknownEffectIsNeverReportedAsSuccess(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		body      string
		uncertain bool
	}{
		{"server error", 503, `{"error":"busy"}`, true},
		{"rate limit", 429, `{"error":"busy"}`, true},
		{"unreadable created response", 201, `{"id":""}`, true},
		{"definite not found", 404, `{"error":"not found"}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			c := graphTestClient(t, server)
			moved, err := c.MoveMessage(context.Background(), "old", "archive")
			if moved != nil || err == nil || errors.Is(err, ErrUncertain) != tc.uncertain {
				t.Fatalf("move=%+v err=%v want uncertain=%t", moved, err, tc.uncertain)
			}
		})
	}
}

func TestMoveTokenFailureIsDefinitelyNotDispatched(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	client, err := NewClient(server.URL+"/v1.0", server.Client(), func(context.Context) (string, error) {
		return "", errors.New("refresh refused")
	})
	if err != nil {
		t.Fatal(err)
	}
	moved, err := client.MoveMessage(context.Background(), "old", "archive")
	if moved != nil || !errors.Is(err, ErrNotDispatched) || errors.Is(err, ErrUncertain) || calls.Load() != 0 {
		t.Fatalf("move=%+v err=%v HTTP calls=%d", moved, err, calls.Load())
	}
}

func TestGraphClientRejectsRedirectAndNonLoopbackHTTP(t *testing.T) {
	var leaked atomic.Bool
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked.Store(r.Header.Get("Authorization") != "")
	}))
	defer destination.Close()
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destination.URL+"/v1.0/other", http.StatusFound)
	}))
	defer source.Close()
	c := graphTestClient(t, source)
	if _, err := c.DeltaFolder(context.Background(), "inbox", ""); err == nil {
		t.Fatal("redirect treated as successful delta")
	}
	if leaked.Load() {
		t.Fatal("authorization reached redirected origin")
	}
	if _, err := NewClient("http://graph.microsoft.com/v1.0", nil, func(context.Context) (string, error) { return "x", nil }); err == nil {
		t.Fatal("non-loopback HTTP accepted")
	}
}
