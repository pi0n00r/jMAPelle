// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package gatewaytest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/pi0n00r/jmapelle/pkg/imaptest"
)

// A parsed part is derived from an account-bound source blob and must retain
// that account boundary at download time.
func TestParsedPartDownloadAccountBoundary(t *testing.T) {
	gw := Start(t)
	cred := gw.NewUser(t)
	first := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	second := gw.AddIMAPUpstream(t, cred, imaptest.Dovecot(t).NewUser(t))
	raw := []byte("From: sender@example.test\r\nTo: reader@example.test\r\nSubject: sample\r\nContent-Type: multipart/mixed; boundary=x\r\n\r\n--x\r\nContent-Type: text/plain\r\n\r\nbody\r\n--x\r\nContent-Type: application/octet-stream\r\nContent-Transfer-Encoding: base64\r\n\r\naGVsbG8=\r\n--x--\r\n")
	up, err := gw.Client(t, cred).Upload(first, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	payload, _ := json.Marshal(map[string]any{
		"using": []string{"urn:ietf:params:jmap:core", "urn:ietf:params:jmap:mail"},
		"methodCalls": []any{[]any{"Email/parse", map[string]any{
			"accountId": first, "blobIds": []string{string(up.ID)},
			"properties": []string{"attachments"},
		}, "0"}},
	})
	req, err := http.NewRequest(http.MethodPost, gw.URL+"/jmap/api", bytes.NewReader(payload))
	if err != nil {
		t.Fatal(err)
	}
	req.SetBasicAuth(cred.Email, cred.AppPassword)
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var out struct {
		MethodResponses []json.RawMessage `json:"methodResponses"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 || len(out.MethodResponses) != 1 {
		t.Fatalf("parse HTTP %d: %s", res.StatusCode, payload)
	}
	var inv []json.RawMessage
	if err := json.Unmarshal(out.MethodResponses[0], &inv); err != nil {
		t.Fatal(err)
	}
	var body struct {
		Parsed map[string]struct {
			Attachments []struct {
				BlobID string `json:"blobId"`
			} `json:"attachments"`
		} `json:"parsed"`
	}
	if err := json.Unmarshal(inv[1], &body); err != nil {
		t.Fatal(err)
	}
	parts := body.Parsed[string(up.ID)].Attachments
	if len(parts) != 1 || parts[0].BlobID == "" {
		t.Fatalf("parse part: %s", inv[1])
	}
	get := func(account string) (int, string) {
		t.Helper()
		url := fmt.Sprintf("%s/jmap/download/%s/%s/part.bin", gw.URL, account, parts[0].BlobID)
		r, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		r.SetBasicAuth(cred.Email, cred.AppPassword)
		v, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Body.Close()
		b, _ := io.ReadAll(v.Body)
		return v.StatusCode, string(b)
	}
	if status, data := get(string(first)); status != 200 || data != "hello" {
		t.Fatalf("same account part: %d %q", status, data)
	}
	if status, _ := get(string(second)); status != 404 {
		t.Fatalf("other account part HTTP %d, want 404", status)
	}
}
