// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package mailindex

import (
	"testing"

	"github.com/pi0n00r/jmapelle/model"
)

func TestOnCommitReportsChangedStates(t *testing.T) {
	s, err := Open(t.TempDir(), "acct")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var got []map[string]string
	s.OnCommit(func(st map[string]string) { got = append(got, st) })
	// Before the first import finished there is no state to report.
	if _, err := s.Write(func(tx *Tx) error { return tx.CreateMailbox(&model.IndexMailbox{Name: "INBOX", Attrs: "[]"}) }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("reported before ready: %v", got)
	}
	if _, err := s.Write(func(tx *Tx) error { tx.SetReady(); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || len(got[0]) != 3 {
		t.Fatalf("ready: %v", got)
	}
	// A commit that changes nothing reports nothing; one that does reports its types.
	if _, err := s.Write(func(*Tx) error { return nil }); err != nil {
		t.Fatal(err)
	}
	states, err := s.Write(func(tx *Tx) error { return tx.CreateMailbox(&model.IndexMailbox{Name: "Work", Attrs: "[]"}) })
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1][TypeMailbox] != states[TypeMailbox] || got[1][TypeEmail] != "" {
		t.Fatalf("after create: %v, returned %v", got, states)
	}
}
