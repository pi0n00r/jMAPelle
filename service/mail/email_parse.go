// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package mail

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	stdmail "net/mail"
	"strings"
	"time"

	"github.com/pi0n00r/jmapelle/model"
	"github.com/pi0n00r/jmapelle/pkg/jmapserver"
	"github.com/pi0n00r/jmapelle/service/mailindex"
)

const blobPrefixParsedPart = 'r'

var parseDefaults = []string{"messageId", "inReplyTo", "references", "sender", "from",
	"to", "cc", "bcc", "replyTo", "subject", "sentAt", "hasAttachment", "preview",
	"bodyValues", "textBody", "htmlBody", "attachments"}

func parsedPartBlobID(source, part string) string {
	return string(blobPrefixParsedPart) + base64.RawURLEncoding.EncodeToString([]byte(source)) + "." + part
}

type parsedPartSource struct{ s *Service }

func (b parsedPartSource) OpenBlob(ctx context.Context, userID, accountID, blobID string) (*jmapserver.Blob, error) {
	if len(blobID) < 3 || blobID[0] != blobPrefixParsedPart {
		return nil, jmapserver.ErrBlobNotFound
	}
	encoded, partID, ok := strings.Cut(blobID[1:], ".")
	if !ok || partID == "" || len(encoded) > 1024 {
		return nil, jmapserver.ErrBlobNotFound
	}
	sourceBytes, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(sourceBytes) == 0 {
		return nil, jmapserver.ErrBlobNotFound
	}
	source := string(sourceBytes)
	if source[0] != jmapserver.UploadPrefix && source[0] != blobPrefixMessage && source[0] != blobPrefixPart {
		return nil, jmapserver.ErrBlobNotFound
	}
	for _, ch := range partID {
		if ch != '.' && (ch < '0' || ch > '9') {
			return nil, jmapserver.ErrBlobNotFound
		}
	}
	raw, _, err := b.s.readBlob(ctx, &jmapserver.Call{UserID: userID}, &account{id: accountID}, source, jmapserver.MaxSizeUpload)
	if err != nil {
		return nil, err
	}
	if len(raw) > jmapserver.MaxSizeUpload {
		return nil, jmapserver.ErrBlobNotFound
	}
	rm := parseRawMessage(raw)
	pt := buildBody(rm.root).byID[partID]
	if pt == nil || pt.multipart() {
		return nil, jmapserver.ErrBlobNotFound
	}
	data, _ := decodeTransfer(rm.sections[partID], pt.node.Encoding)
	return &jmapserver.Blob{Body: io.NopCloser(bytes.NewReader(data)), Size: int64(len(data))}, nil
}

func (s *Service) emailParse(ctx context.Context, call *jmapserver.Call) (any, error) {
	var args struct {
		AccountID           string    `json:"accountId"`
		BlobIDs             []string  `json:"blobIds"`
		Properties          *[]string `json:"properties"`
		BodyProperties      *[]string `json:"bodyProperties"`
		FetchTextBodyValues bool      `json:"fetchTextBodyValues"`
		FetchHTMLBodyValues bool      `json:"fetchHTMLBodyValues"`
		FetchAllBodyValues  bool      `json:"fetchAllBodyValues"`
		MaxBodyValueBytes   int       `json:"maxBodyValueBytes"`
	}
	if err := call.Decode(&args); err != nil {
		return nil, err
	}
	if args.BlobIDs == nil || args.MaxBodyValueBytes < 0 {
		return nil, jmapserver.InvalidArguments("blobIds and nonnegative maxBodyValueBytes are required")
	}
	if len(args.BlobIDs) > jmapserver.MaxObjectsInGet {
		return nil, jmapserver.ErrRequestTooLarge
	}
	props, err := parseProps(args.Properties, emailProperties, parseDefaults, "")
	if err != nil {
		return nil, err
	}
	bprops, err := parseProps(args.BodyProperties, bodyPartProperties, bodyPartDefaults, "")
	if err != nil {
		return nil, err
	}
	a, err := s.open(call, args.AccountID)
	if err != nil {
		return nil, err
	}
	getArgs := &emailGetArgs{
		FetchTextBodyValues: args.FetchTextBodyValues,
		FetchHTMLBodyValues: args.FetchHTMLBodyValues,
		FetchAllBodyValues:  args.FetchAllBodyValues,
		MaxBodyValueBytes:   args.MaxBodyValueBytes,
	}
	parsed := map[string]any{}
	var notFound, notParsable []string
	for _, blobID := range args.BlobIDs {
		if _, done := parsed[blobID]; done {
			continue
		}
		raw, _, err := s.readBlob(ctx, call, a, blobID, jmapserver.MaxSizeUpload)
		if errors.Is(err, jmapserver.ErrBlobNotFound) {
			notFound = append(notFound, blobID)
			continue
		}
		if err != nil {
			if me, ok := unavailable(err); ok {
				return nil, me
			}
			return nil, err
		}
		if len(raw) > jmapserver.MaxSizeUpload {
			notParsable = append(notParsable, blobID)
			continue
		}
		if _, err := stdmail.ReadMessage(bytes.NewReader(raw)); err != nil {
			notParsable = append(notParsable, blobID)
			continue
		}
		rm := parseRawMessage(raw)
		m := &message{row: parsedRow(raw, rm), raw: rm, body: buildBody(rm.root)}
		g := &getter{s: s, a: a, props: props, bprops: bprops, args: getArgs, parsedSource: blobID}
		obj, err := g.build(ctx, m)
		if err != nil {
			return nil, err
		}
		for _, name := range []string{"id", "threadId", "mailboxIds", "keywords", "receivedAt"} {
			if props.has(name) {
				obj[name] = nil
			}
		}
		if props.has("blobId") {
			obj["blobId"] = blobID
		}
		parsed[blobID] = obj
	}
	var parsedOrNull any
	if len(parsed) > 0 {
		parsedOrNull = parsed
	}
	return map[string]any{"accountId": a.id, "parsed": parsedOrNull,
		"notParsable": notParsable, "notFound": notFound}, nil
}

func parsedRow(raw []byte, rm *rawMessage) model.IndexEmail {
	h := parseHeaderFields(rm.sections["HEADER"])
	encodeAddrs := func(name string) string {
		return mailindex.EncodeJSON(parseAddresses(h.Get(name)))
	}
	r := model.IndexEmail{
		Size: int64(len(raw)), MessageID: "",
		InReplyTo:  mailindex.EncodeJSON(msgIDs(h.Get("In-Reply-To"))),
		References: mailindex.EncodeJSON(msgIDs(h.Get("References"))),
		Subject:    strings.TrimSpace(decodeWords(h.Get("Subject"))),
		From:       encodeAddrs("From"), Sender: encodeAddrs("Sender"),
		ReplyTo: encodeAddrs("Reply-To"), To: encodeAddrs("To"),
		Cc: encodeAddrs("Cc"), Bcc: encodeAddrs("Bcc"),
		Keywords: "{}", HasAttachment: len(buildBody(rm.root).attachments) > 0,
	}
	if ids := msgIDs(h.Get("Message-ID")); len(ids) > 0 {
		r.MessageID = ids[0]
	}
	if date, err := stdmail.ParseDate(h.Get("Date")); err == nil {
		date = date.UTC()
		r.SentAt = &date
	}
	for _, pt := range buildBody(rm.root).textBody {
		if !pt.isText() {
			continue
		}
		data, _ := decodeTransfer(rm.sections[pt.partID], pt.node.Encoding)
		cs, _ := pt.charset().(string)
		v, _ := decodeCharset(data, cs)
		r.Preview = truncateUTF8(strings.TrimSpace(v), 256)
		break
	}
	r.ReceivedAt = time.Time{}
	return r
}
