// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package gatewaytest

import (
	"os"
	"testing"
	"time"

	"git.sr.ht/~rockorager/go-jmap/mail/email"
	"git.sr.ht/~rockorager/go-jmap/mail/mailbox"
	"github.com/pi0n00r/jmapelle/pkg/imaptest"
)

// A copied occurrence must not inherit the JMAP ID of an independently
// expunged occurrence merely because Dovecot gives them the same content key.
func TestSameMailboxIdenticalCopyDoesNotInheritExpungedID(t *testing.T) {
	addr := os.Getenv("GATEWAY_TEST_IMAP_MIXED_ADDR")
	if addr == "" {
		t.Skip("GATEWAY_TEST_IMAP_MIXED_ADDR not set")
	}
	user := (&imaptest.Server{Addr: addr}).NewUser(t)
	box := user.Dial(t)
	firstUID := box.AppendSample("INBOX", "identical-copy")
	gw := Start(t)
	cred := gw.NewUser(t)
	acct := gw.AddIMAPUpstream(t, cred, user)
	e := &mailEnv{t: t, gw: gw, cred: cred, mbox: user, box: box, acct: acct, c: gw.Client(t, cred)}
	e.loadMailboxes()
	inbox, trash := e.ids[mailbox.RoleInbox], e.ids[mailbox.RoleTrash]
	original := e.query(&email.FilterCondition{InMailbox: inbox})
	if len(original) != 1 {
		t.Fatalf("initial INBOX IDs: %v", original)
	}

	// Establish a separately mutable copy before the source disappears.
	secondUID := box.Copy("INBOX", firstUID, "Trash")
	deadline := time.Now().Add(10 * time.Second)
	var second []string
	for time.Now().Before(deadline) {
		ids := e.query(&email.FilterCondition{InMailbox: trash})
		if len(ids) == 1 {
			second = []string{string(ids[0])}
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if len(second) != 1 || second[0] == string(original[0]) {
		t.Fatalf("independent copy IDs: source=%v copy=%v", original, second)
	}

	// Pause the observer so it sees only the final mailbox state, not COPYUID.
	admin := gw.UserAdmin(t, cred)
	admin.Do(t, "POST", "/api/admin/upstreams/"+string(acct)+"/pause", nil, nil)
	gw.WaitUpstream(t, cred, string(acct), "paused", 10*time.Second)
	box.Expunge("INBOX", firstUID)
	box.Copy("Trash", secondUID, "INBOX")
	admin.Do(t, "POST", "/api/admin/upstreams/"+string(acct)+"/resume", nil, nil)
	gw.WaitUpstream(t, cred, string(acct), "ok", 30*time.Second)

	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ids := e.query(&email.FilterCondition{InMailbox: inbox})
		if len(ids) == 1 {
			if ids[0] == original[0] {
				t.Fatalf("new independent copy inherited expunged JMAP ID %s", ids[0])
			}
			if string(ids[0]) == second[0] {
				t.Fatalf("COPY reused source JMAP ID %s", ids[0])
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("new INBOX copy did not appear")
}
