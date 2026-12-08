// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package microsoft

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/pi0n00r/jmapelle/pkg/imapc"
	"github.com/pi0n00r/jmapelle/service/upstream"
)

func TestNotConnectedRetriesThenAuthRequired(t *testing.T) {
	nc := &notConnected{}
	cfg := upstream.Config{AccountID: "a1"}
	nope := &imapc.StatusError{Command: "AUTHENTICATE", Status: "NO", Text: "User is authenticated but not connected."}
	for i := 1; i <= NotConnectedRetries; i++ {
		err := nc.classify(nope, cfg)
		var ue *upstream.Error
		if !errors.As(err, &ue) || ue.Code != CodeProbeIMAPDisabled {
			t.Fatalf("attempt %d: %v", i, err)
		}
		state, code := ue.Status()
		want := upstream.KindUnreachable
		if i == NotConnectedRetries {
			want = upstream.KindAuth
		}
		if ue.Kind != want || code != CodeProbeIMAPDisabled {
			t.Errorf("attempt %d: kind %v state %s code %d", i, ue.Kind, state, code)
		}
	}

	// A good sign-in starts the count again; other errors leave it alone.
	if err := nc.classify(nil, cfg); err != nil {
		t.Fatal(err)
	}
	other := &imapc.StatusError{Command: "AUTHENTICATE", Status: "NO", Text: "AUTHENTICATE failed."}
	if err := nc.classify(other, cfg); err != other {
		t.Errorf("other error changed: %v", err)
	}
	var ue *upstream.Error
	if err := nc.classify(nope, cfg); !errors.As(err, &ue) || ue.Kind != upstream.KindUnreachable {
		t.Errorf("after a good sign-in: %v", err)
	}
}

func TestNotConnectedLogsTokenOwner(t *testing.T) {
	var logs bytes.Buffer
	cfg := upstream.Config{AccountID: "a2", IMAP: upstream.Endpoint{Username: "robert@outlook.test"},
		Log: slog.New(slog.NewJSONHandler(&logs, nil)), TokenOwner: func() string { return "oid=o-1 email=zurn@outlook.test" }}
	(&notConnected{}).classify(&imapc.StatusError{Command: "AUTHENTICATE", Status: "NO", Text: "User is authenticated but not connected."}, cfg)
	out := logs.String()
	for _, want := range []string{`"msg":"microsoft imap not connected"`, `"account":"a2"`, `"user":"robert@outlook.test"`, `"token_account":"oid=o-1 email=zurn@outlook.test"`} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %s: %s", want, out)
		}
	}
}
