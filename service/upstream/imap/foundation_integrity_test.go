// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package imap_test

import (
	"bufio"
	"bytes"
	"context"
	"net"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pi0n00r/jmapelle/model"
	"github.com/pi0n00r/jmapelle/pkg/imaptest"
	"github.com/pi0n00r/jmapelle/service/mailindex"
	"github.com/pi0n00r/jmapelle/service/upstream"
	"github.com/pi0n00r/jmapelle/service/upstream/imap"
)

type faultKind int

const (
	dropAppendOK faultKind = iota
	dropFetchPrefix
)

var appendTag = regexp.MustCompile("(?m)(A[0-9]+) APPEND ")

type faultProxy struct {
	addr   string
	target string
	kind   faultKind
	armed  atomic.Bool
	fired  atomic.Bool
	ln     net.Listener
}

func startFaultProxy(t *testing.T, target string, kind faultKind) *faultProxy {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &faultProxy{addr: ln.Addr().String(), target: target, kind: kind, ln: ln}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			go p.relay(client)
		}
	}()
	return p
}

func (p *faultProxy) relay(client net.Conn) {
	server, err := net.Dial("tcp", p.target)
	if err != nil {
		_ = client.Close()
		return
	}
	var once sync.Once
	closeBoth := func() {
		once.Do(func() {
			_ = client.Close()
			_ = server.Close()
		})
	}
	var tagMu sync.Mutex
	tag := ""
	var targetFetch atomic.Bool
	go func() {
		defer closeBoth()
		tail := []byte{}
		buf := make([]byte, 64*1024)
		for {
			n, err := client.Read(buf)
			if n > 0 {
				joined := append(append([]byte{}, tail...), buf[:n]...)
				if p.armed.Load() {
					if p.kind == dropAppendOK {
						if m := appendTag.FindSubmatch(joined); len(m) == 2 {
							tagMu.Lock()
							tag = string(m[1])
							tagMu.Unlock()
						}
					} else if bytes.Contains(joined, []byte(" UID FETCH ")) {
						targetFetch.Store(true)
					}
				}
				if len(joined) > 128 {
					tail = append([]byte{}, joined[len(joined)-128:]...)
				} else {
					tail = joined
				}
				if _, writeErr := server.Write(buf[:n]); writeErr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	defer closeBoth()
	reader := bufio.NewReader(server)
	bodyLineNext := false
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			if p.armed.Load() && !p.fired.Load() {
				if p.kind == dropAppendOK {
					tagMu.Lock()
					posted := tag
					tagMu.Unlock()
					if posted != "" && bytes.HasPrefix(line, []byte(posted+" OK")) && p.fired.CompareAndSwap(false, true) {
						return
					}
				} else if bodyLineNext && p.fired.CompareAndSwap(false, true) {
					_, _ = client.Write(line)
					return
				} else if targetFetch.Load() && bytes.Contains(line, []byte("BODY[] {")) {
					bodyLineNext = true
				}
			}
			if _, writeErr := client.Write(line); writeErr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func integrityHarness(t *testing.T, addr, name, password string) (*imap.Upstream, *mailindex.Store) {
	t.Helper()
	cfg := config(t, addr, name, password, nil)
	idx, err := mailindex.Open(t.TempDir(), cfg.AccountID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = idx.Close() })
	up := imap.NewWithOptions(cfg, idx, imap.Options{})
	t.Cleanup(func() { _ = up.Close() })
	if _, err := up.Sync(context.Background(), upstream.SyncRequest{Full: true}); err != nil {
		t.Fatal(err)
	}
	return up, idx
}

func indexedEmail(t *testing.T, idx *mailindex.Store, mailbox string, uid uint32) (string, string) {
	t.Helper()
	var m model.IndexMailbox
	if err := idx.DB().First(&m, "name = ?", mailbox).Error; err != nil {
		t.Fatal(err)
	}
	var id string
	if err := idx.DB().Table("memberships").Where("mailbox_id = ? AND uid = ?", m.ID, uid).Limit(1).Pluck("email_id", &id).Error; err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatalf("missing indexed message %s/%d", mailbox, uid)
	}
	return id, m.ID
}

func TestFoundationAppendLostSuccessDoesNotReplay(t *testing.T) {
	srv := imaptest.Dovecot(t)
	user := srv.NewUser(t)
	box := user.Dial(t)
	seed := box.AppendSample("INBOX", "seed")
	proxy := startFaultProxy(t, srv.Addr, dropAppendOK)
	up, idx := integrityHarness(t, proxy.addr, user.Name, user.Password)
	seedID, inboxID := indexedEmail(t, idx, "INBOX", uint32(seed))
	var warm bytes.Buffer
	if err := up.FetchRaw(context.Background(), seedID, &warm); err != nil {
		t.Fatal(err)
	}
	proxy.armed.Store(true)
	_, _, err := up.Append(context.Background(), inboxID, imaptest.Sample("unknown-append"), nil, time.Time{})
	if err == nil {
		t.Fatal("lost APPEND success was reported as definite success")
	}
	if !proxy.fired.Load() {
		t.Fatal("fault proxy did not drop the committed APPEND response")
	}
	if got := len(box.UIDs("INBOX")); got != 2 {
		t.Fatalf("one APPEND request produced %d messages; want seed plus one", got)
	}
}

func TestFoundationFetchRetryPublishesCompleteBytes(t *testing.T) {
	srv := imaptest.Dovecot(t)
	user := srv.NewUser(t)
	box := user.Dial(t)
	raw := imaptest.Sample("stream-body")
	uid := box.Append("INBOX", raw)
	proxy := startFaultProxy(t, srv.Addr, dropFetchPrefix)
	up, idx := integrityHarness(t, proxy.addr, user.Name, user.Password)
	id, _ := indexedEmail(t, idx, "INBOX", uint32(uid))
	var warm bytes.Buffer
	if err := up.FetchRaw(context.Background(), id, &warm); err != nil || !bytes.Equal(warm.Bytes(), raw) {
		t.Fatalf("warm fetch: %v", err)
	}
	proxy.armed.Store(true)
	var got bytes.Buffer
	err := up.FetchRaw(context.Background(), id, &got)
	if !proxy.fired.Load() {
		t.Fatal("fault proxy did not cut the body prefix")
	}
	if err != nil || !bytes.Equal(got.Bytes(), raw) {
		t.Fatalf("retried body: err=%v got=%d want=%d", err, got.Len(), len(raw))
	}
}

func TestFoundationUIDValidityResetRejectsOldEmailID(t *testing.T) {
	srv := imaptest.Dovecot(t)
	user := srv.NewUser(t)
	box := user.Dial(t)
	box.Create("Projects")
	oldUID := box.AppendSample("Projects", "old-body")
	up, idx := integrityHarness(t, srv.Addr, user.Name, user.Password)
	oldID, _ := indexedEmail(t, idx, "Projects", uint32(oldUID))
	_ = up.Close()
	before, after := box.Recreate("Projects")
	newUID := box.AppendSample("Projects", "new-body")
	if oldUID != newUID || before == after {
		t.Skip("server did not recreate the mailbox with a reused UID")
	}
	cfg := config(t, srv.Addr, user.Name, user.Password, nil)
	fresh := imap.NewWithOptions(cfg, idx, imap.Options{})
	defer fresh.Close()
	var got bytes.Buffer
	err := fresh.FetchRaw(context.Background(), oldID, &got)
	if err == nil || got.Len() != 0 {
		t.Fatalf("old email ID served after UIDVALIDITY reset: err=%v bytes=%d", err, got.Len())
	}
}

func TestFoundationExternalRenameDoesNotGuessIdentity(t *testing.T) {
	srv := imaptest.Dovecot(t)
	user := srv.NewUser(t)
	box := user.Dial(t)
	box.Create("Source")
	_, idx := integrityHarness(t, srv.Addr, user.Name, user.Password)
	var old model.IndexMailbox
	if err := idx.DB().First(&old, "name = ?", "Source").Error; err != nil {
		t.Fatal(err)
	}
	if old.UpstreamID != "" {
		t.Skip("server supplies a stable MAILBOXID")
	}
	if err := box.C.Rename("Source", "Target", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	cfg := config(t, srv.Addr, user.Name, user.Password, nil)
	again := imap.NewWithOptions(cfg, idx, imap.Options{})
	defer again.Close()
	if _, err := again.Sync(context.Background(), upstream.SyncRequest{Full: true}); err != nil {
		t.Fatal(err)
	}
	var moved model.IndexMailbox
	if err := idx.DB().First(&moved, "name = ?", "Target").Error; err != nil {
		t.Fatal(err)
	}
	if old.ID == moved.ID {
		t.Fatalf("external rename reused JMAP mailbox ID %s without provider proof", old.ID)
	}
	if strings.EqualFold(old.Name, moved.Name) {
		t.Fatal("test did not change mailbox name")
	}
}
