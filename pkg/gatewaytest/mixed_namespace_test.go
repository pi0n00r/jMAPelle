// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package gatewaytest

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"git.sr.ht/~rockorager/go-jmap"
	"git.sr.ht/~rockorager/go-jmap/mail/email"
	"git.sr.ht/~rockorager/go-jmap/mail/mailbox"
	imapv2 "github.com/emersion/go-imap/v2"

	"github.com/pi0n00r/jmapelle/pkg/imaptest"
)

func TestMixedNamespaceMoveIdentity(t *testing.T) {
	addr := os.Getenv("GATEWAY_TEST_IMAP_MIXED_ADDR")
	if addr == "" {
		t.Skip("GATEWAY_TEST_IMAP_MIXED_ADDR not set")
	}
	mbox := (&imaptest.Server{Addr: addr}).NewUser(t)
	box := mbox.Dial(t)
	box.Create("Archive/2025")
	box.AppendSample("INBOX", "mixed-inbox")
	historicalUID := box.AppendSample("Archive/2025", "mixed-historical", imapv2.FlagSeen)

	gw := Start(t)
	cred := gw.NewUser(t)
	acct := gw.AddIMAPUpstream(t, cred, mbox)
	e := &mailEnv{t: t, gw: gw, cred: cred, mbox: mbox, box: box, acct: acct, c: gw.Client(t, cred)}
	e.loadMailboxes()
	inbox, current := e.ids[mailbox.RoleInbox], e.ids[mailbox.RoleArchive]
	legacyParent, historical := e.byName["Archive"], e.byName["2025"]
	if inbox == "" || current == "" || legacyParent == "" || historical == "" || current == historical {
		t.Fatalf("namespace map: roles=%v names=%v", e.ids, e.byName)
	}
	if ids := e.query(&email.FilterCondition{InMailbox: historical}); len(ids) != 1 {
		t.Fatalf("historical mbox import: %v", ids)
	}
	if ids := e.query(&email.FilterCondition{InMailbox: inbox}); len(ids) != 1 {
		t.Fatalf("Maildir inbox import: %v", ids)
	}

	// Delivery must wake an already-open JMAP EventSource connection.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	events := gw.eventSource(t, ctx, cred)
	time.Sleep(300 * time.Millisecond)
	box.AppendSample("INBOX", "mixed-push")
	waitEvent(t, events, string(acct), "Email", 10*time.Second)
	inboxIDs := e.query(&email.FilterCondition{InMailbox: inbox})
	if len(inboxIDs) != 2 {
		t.Fatalf("inbox after push: %v", inboxIDs)
	}
	var movedID jmap.ID
	for id, msg := range e.get(inboxIDs, []string{"id", "subject"}) {
		if msg.Subject == "mixed-inbox" {
			movedID = id
		}
	}
	if movedID == "" {
		t.Fatal("initial inbox message not found")
	}

	// JMAP moves a message from Maildir into the mbox namespace.
	moveState := e.state()
	res := e.set(&email.Set{Update: map[jmap.ID]jmap.Patch{
		movedID: {"mailboxIds": map[string]bool{string(historical): true}},
	}})
	if len(res.Updated) != 1 || len(res.NotUpdated) != 0 {
		t.Fatalf("Maildir to mbox update: updated=%v rejected=%v", res.Updated, res.NotUpdated)
	}
	moveChanges := e.changes(moveState)
	if len(moveChanges.Updated) != 1 || moveChanges.Updated[0] != movedID || len(moveChanges.Created) != 0 || len(moveChanges.Destroyed) != 0 {
		t.Fatalf("JMAP move must update the existing Email id: %+v", moveChanges)
	}
	check := mbox.Dial(t)
	historicalUIDs := check.UIDs("Archive/2025")
	if len(historicalUIDs) != 2 || len(check.UIDs("INBOX")) != 1 {
		t.Fatalf("direct IMAP after move: historical=%v inbox=%v", historicalUIDs, check.UIDs("INBOX"))
	}
	moved := e.get([]jmap.ID{movedID}, []string{"id", "mailboxIds"})[movedID]
	if moved == nil || !moved.MailboxIDs[historical] {
		t.Fatalf("JMAP identity/placement after move: %+v", moved)
	}

	// JMAP flags must reach the mbox file and a second IMAP session.
	res = e.set(&email.Set{Update: map[jmap.ID]jmap.Patch{
		movedID: {"keywords/$seen": true, "keywords/$flagged": true},
	}})
	if len(res.Updated) != 1 || len(res.NotUpdated) != 0 {
		t.Fatalf("JMAP flag update: updated=%v rejected=%v", res.Updated, res.NotUpdated)
	}
	var movedUID imapv2.UID
	for _, uid := range mbox.Dial(t).UIDs("Archive/2025") {
		flags := mbox.Dial(t).Flags("Archive/2025", uid)
		if slices.Contains(flags, imapv2.FlagSeen) && slices.Contains(flags, imapv2.FlagFlagged) && uid != historicalUID {
			movedUID = uid
		}
	}
	if movedUID == 0 {
		t.Fatal("mbox flag readback missing")
	}

	// A separate IMAP client changes the old mbox message; JMAP must see it.
	s0 := e.state()
	box.RemoveFlags("Archive/2025", historicalUID, imapv2.FlagSeen)
	box.AddFlags("Archive/2025", historicalUID, imapv2.FlagFlagged)
	e.waitChanges(s0, func(ch *email.ChangesResponse) bool { return len(ch.Updated) >= 1 })
	historicalIDs := e.query(&email.FilterCondition{InMailbox: historical})
	var oldID jmap.ID
	for id, msg := range e.get(historicalIDs, []string{"id", "subject", "keywords"}) {
		if msg.Subject == "mixed-historical" {
			oldID = id
			if msg.Keywords["$seen"] || !msg.Keywords["$flagged"] {
				t.Fatalf("external mbox flags not synced: %+v", msg.Keywords)
			}
		}
	}
	if oldID == "" {
		t.Fatal("old mbox message not indexed")
	}

	// A move made by another IMAP client must become visible through JMAP.
	s1 := e.state()
	box.Move("Archive/2025", movedUID, "Current Archive")
	ch := e.waitChanges(s1, func(ch *email.ChangesResponse) bool {
		return len(ch.Created) >= 1 && len(ch.Destroyed) >= 1
	})
	var arrivedID jmap.ID
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		for id, msg := range e.get(e.query(&email.FilterCondition{InMailbox: current}), []string{"id", "subject", "keywords"}) {
			if msg.Subject == "mixed-inbox" {
				if !msg.Keywords["$seen"] || !msg.Keywords["$flagged"] {
					t.Fatalf("flags lost across reverse move: %+v", msg.Keywords)
				}
				arrivedID = id
			}
		}
		if arrivedID != "" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if arrivedID == "" || len(mbox.Dial(t).UIDs("Current Archive")) != 1 {
		t.Fatalf("mbox to Maildir move absent: id=%q", arrivedID)
	}
	if arrivedID == movedID || !slices.Contains(ch.Created, arrivedID) || !slices.Contains(ch.Destroyed, movedID) {
		t.Fatalf("external reverse move: arrived=%s original=%s changes=%+v; want explicit destroy/create", arrivedID, movedID, ch)
	}

	// A JMAP-initiated reverse move also must cross from mbox to Maildir.
	res = e.set(&email.Set{Update: map[jmap.ID]jmap.Patch{
		oldID: {"mailboxIds": map[string]bool{string(current): true}},
	}})
	if len(res.Updated) != 1 || len(res.NotUpdated) != 0 {
		t.Fatalf("JMAP mbox to Maildir update: updated=%v rejected=%v", res.Updated, res.NotUpdated)
	}
	if len(mbox.Dial(t).UIDs("Current Archive")) != 2 {
		t.Fatal("JMAP reverse move missing in direct IMAP")
	}

	// Force a clean upstream disconnect/reconnect without losing the fixture.
	admin := gw.UserAdmin(t, cred)
	admin.Do(t, "POST", "/api/admin/upstreams/"+string(acct)+"/pause", nil, nil)
	gw.WaitUpstream(t, cred, string(acct), "paused", 10*time.Second)
	admin.Do(t, "POST", "/api/admin/upstreams/"+string(acct)+"/resume", nil, nil)
	gw.WaitUpstream(t, cred, string(acct), "ok", 30*time.Second)
	if len(e.query(&email.FilterCondition{InMailbox: current})) != 2 {
		t.Fatal("archive content lost on reconnect")
	}
	freshEvents := gw.eventSource(t, ctx, cred)
	time.Sleep(300 * time.Millisecond)
	box.AppendSample("INBOX", "after-reconnect")
	waitEvent(t, freshEvents, string(acct), "Email", 10*time.Second)
	deadline = time.Now().Add(10 * time.Second)
	for {
		ids := e.query(&email.FilterCondition{InMailbox: inbox})
		if len(ids) == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("new delivery not indexed after reconnect: %v", ids)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
