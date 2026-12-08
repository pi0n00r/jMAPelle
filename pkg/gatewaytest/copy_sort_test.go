// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package gatewaytest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"git.sr.ht/~rockorager/go-jmap"

	"github.com/pi0n00r/jmapelle/model"
	"github.com/pi0n00r/jmapelle/pkg/imaptest"
	"github.com/pi0n00r/jmapelle/service/upstream"
)

func rawMailCall(t *testing.T, gw *Gateway, cred Credentials, name string, args any) []map[string]json.RawMessage {
	t.Helper()
	reqBody, _ := json.Marshal(map[string]any{
		"using":       []string{"urn:ietf:params:jmap:core", "urn:ietf:params:jmap:mail"},
		"methodCalls": []any{[]any{name, args, "0"}},
	})
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/jmap/api", bytes.NewReader(reqBody))
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth(cred.Email, cred.AppPassword)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var packet struct {
		MethodResponses []json.RawMessage `json:"methodResponses"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&packet); err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HTTP %d", resp.StatusCode)
	}
	out := make([]map[string]json.RawMessage, 0, len(packet.MethodResponses))
	for _, raw := range packet.MethodResponses {
		var parts []json.RawMessage
		if err := json.Unmarshal(raw, &parts); err != nil || len(parts) != 3 {
			t.Fatalf("response: %s %v", raw, err)
		}
		var method string
		if err := json.Unmarshal(parts[0], &method); err != nil {
			t.Fatal(err)
		}
		methodJSON, _ := json.Marshal(method)
		out = append(out, map[string]json.RawMessage{"method": methodJSON, "args": parts[1]})
	}
	return out
}

func indexedInbox(t *testing.T, gw *Gateway, account string) model.IndexMailbox {
	t.Helper()
	h, issue := gw.App.Manager.Lookup(account)
	if h == nil {
		t.Fatalf("lookup: %v", issue)
	}
	var box model.IndexMailbox
	if err := h.Upstream.Index().DB().Where("role = ?", "inbox").First(&box).Error; err != nil {
		t.Fatal(err)
	}
	return box
}

func TestEmailCopyCrossAccountWithSourceDestroy(t *testing.T) {
	gw := Start(t)
	cred := gw.NewUser(t)
	source := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	target := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	sourceInbox := indexedInbox(t, gw, string(source))
	targetInbox := indexedInbox(t, gw, string(target))
	raw := []byte("From: sender@example.test\r\nTo: recipient@example.test\r\nSubject: copy\r\n\r\ncopy body\r\n")
	uploaded, err := gw.Client(t, cred).Upload(source, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	imported := rawMailCall(t, gw, cred, "Email/import", map[string]any{
		"accountId": source, "emails": map[string]any{"src": map[string]any{
			"blobId": uploaded.ID, "mailboxIds": map[string]bool{sourceInbox.ID: true},
		}},
	})
	var imp struct {
		Created map[string]struct {
			ID string `json:"id"`
		} `json:"created"`
	}
	if err := json.Unmarshal(imported[0]["args"], &imp); err != nil || imp.Created["src"].ID == "" {
		t.Fatalf("import: %s %v", imported[0]["args"], err)
	}
	sourceID := imp.Created["src"].ID
	copied := rawMailCall(t, gw, cred, "Email/copy", map[string]any{
		"fromAccountId": source, "accountId": target,
		"create": map[string]any{"dst": map[string]any{
			"id": sourceID, "mailboxIds": map[string]bool{targetInbox.ID: true},
			"keywords": map[string]bool{"$seen": true},
		}},
		"onSuccessDestroyOriginal": true,
	})
	if len(copied) != 2 {
		t.Fatalf("expected copy and implicit destroy, got %d", len(copied))
	}
	var cr struct {
		Created map[string]struct {
			ID     string `json:"id"`
			BlobID string `json:"blobId"`
		} `json:"created"`
	}
	if err := json.Unmarshal(copied[0]["args"], &cr); err != nil || cr.Created["dst"].ID == "" {
		t.Fatalf("copy: %s %v", copied[0]["args"], err)
	}
	var destroyed struct {
		Destroyed []string `json:"destroyed"`
	}
	if err := json.Unmarshal(copied[1]["args"], &destroyed); err != nil || len(destroyed.Destroyed) != 1 || destroyed.Destroyed[0] != sourceID {
		t.Fatalf("implicit destroy: %s %v", copied[1]["args"], err)
	}
	src := rawMailCall(t, gw, cred, "Email/get", map[string]any{"accountId": source, "ids": []string{sourceID}})
	var sourceGet struct {
		NotFound []string `json:"notFound"`
	}
	_ = json.Unmarshal(src[0]["args"], &sourceGet)
	if len(sourceGet.NotFound) != 1 || sourceGet.NotFound[0] != sourceID {
		t.Fatalf("source not removed: %s", src[0]["args"])
	}
	dst := rawMailCall(t, gw, cred, "Email/get", map[string]any{"accountId": target, "ids": []string{cr.Created["dst"].ID}, "properties": []string{"id", "keywords"}})
	if !bytes.Contains(dst[0]["args"], []byte("\"$seen\":true")) {
		t.Fatalf("destination keyword: %s", dst[0]["args"])
	}
	rc, err := gw.Client(t, cred).Download(target, jmap.ID(cr.Created["dst"].BlobID))
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(rc)
	rc.Close()
	if err != nil || !bytes.Equal(raw, b) {
		t.Fatalf("destination bytes: %v %q", err, b)
	}
}

func TestMailboxSortOrderSurvivesFullSync(t *testing.T) {
	gw := Start(t)
	cred := gw.NewUser(t)
	acct := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	result := rawMailCall(t, gw, cred, "Mailbox/set", map[string]any{
		"accountId": acct, "create": map[string]any{"sorted": map[string]any{
			"name": "SortCheck", "parentId": nil, "sortOrder": 99,
		}},
	})
	var created struct {
		Created map[string]struct {
			ID        string `json:"id"`
			SortOrder int    `json:"sortOrder"`
		} `json:"created"`
	}
	if err := json.Unmarshal(result[0]["args"], &created); err != nil || created.Created["sorted"].ID == "" || created.Created["sorted"].SortOrder != 99 {
		t.Fatalf("create sortOrder: %s %v", result[0]["args"], err)
	}
	h, issue := gw.App.Manager.Lookup(string(acct))
	if h == nil {
		t.Fatalf("lookup: %v", issue)
	}
	if _, err := h.Upstream.Sync(context.Background(), upstream.SyncRequest{Full: true}); err != nil {
		t.Fatal(err)
	}
	id := created.Created["sorted"].ID
	readback := rawMailCall(t, gw, cred, "Mailbox/get", map[string]any{"accountId": acct, "ids": []string{id}, "properties": []string{"id", "sortOrder"}})
	var got struct {
		List []struct {
			SortOrder int `json:"sortOrder"`
		} `json:"list"`
	}
	if err := json.Unmarshal(readback[0]["args"], &got); err != nil || len(got.List) != 1 || got.List[0].SortOrder != 99 {
		t.Fatalf("sortOrder after sync: %s %v", readback[0]["args"], err)
	}
}

func TestBlobCopyMissingIsStandardNotFound(t *testing.T) {
	gw := Start(t)
	cred := gw.NewUser(t)
	source := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	target := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	response := rawMailCall(t, gw, cred, "Blob/copy", map[string]any{
		"fromAccountId": source, "accountId": target, "blobIds": []string{"mnonexistent"},
	})
	var got struct {
		NotCopied map[string]struct {
			Type string `json:"type"`
		} `json:"notCopied"`
	}
	if err := json.Unmarshal(response[0]["args"], &got); err != nil {
		t.Fatal(err)
	}
	if got.NotCopied["mnonexistent"].Type != "notFound" {
		t.Fatalf("nonstandard missing blob error: %s", response[0]["args"])
	}
}
