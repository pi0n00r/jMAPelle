// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package imap

import (
	"testing"

	"github.com/pi0n00r/jmapelle/service/mailindex"
)

func TestOrphanMatcherRequiresUnambiguousIdentity(t *testing.T) {
	cases := []struct {
		name, key, mailbox, want string
		orphans                  []mailindex.Orphan
	}{
		{
			name: "same mailbox EMAILID is still content only", key: "oid:content", mailbox: "inbox",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "oid:content", From: "inbox"}},
		},
		{
			name: "no stable key despite matching Message-ID and date", key: "", mailbox: "archive",
			orphans: []mailindex.Orphan{{ID: "first", MessageID: "same@example.test", From: "inbox"}},
		},
		{
			name: "EMAILID is content identity not cross mailbox copy identity", key: "oid:content", mailbox: "archive",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "oid:content", From: "inbox"}},
		},
		{
			name: "XGUID is not cross format move proof", key: "guid:content", mailbox: "archive",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "guid:content", From: "inbox"}},
		},
		{
			name: "XGUID is not same mailbox occurrence proof", key: "guid:content", mailbox: "inbox",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "guid:content", From: "inbox"}},
		},
		{
			name: "provider object ID can follow Gmail label", key: "gm:12345", mailbox: "archive", want: "first",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "gm:12345", From: "inbox"}},
		},
		{
			name: "duplicate provider key is ambiguous", key: "gm:12345", mailbox: "archive",
			orphans: []mailindex.Orphan{{ID: "first", UpstreamID: "gm:12345", From: "inbox"}, {ID: "second", UpstreamID: "gm:12345", From: "archive"}},
		},
		{
			name: "two identical content identities are ambiguous", key: "oid:content", mailbox: "inbox",
			orphans: []mailindex.Orphan{
				{ID: "first", UpstreamID: "oid:content", From: "inbox"},
				{ID: "second", UpstreamID: "oid:content", From: "inbox"},
			},
		},
		{
			name: "same mailbox candidate with duplicate elsewhere", key: "oid:content", mailbox: "inbox",
			orphans: []mailindex.Orphan{
				{ID: "first", UpstreamID: "oid:content", From: "inbox"},
				{ID: "second", UpstreamID: "oid:content", From: "archive"},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := &orphanMatcher{byKey: map[string][]mailindex.Orphan{}, known: map[string]bool{}, used: map[string]bool{}}
			for _, o := range tc.orphans {
				m.add(o)
			}
			got, ok := m.take(tc.key)
			if ok != (tc.want != "") || (ok && got.ID != tc.want) {
				t.Fatalf("take(%q, %q) = (%q, %t), want %q", tc.key, tc.mailbox, got.ID, ok, tc.want)
			}
			if ok {
				if again, matched := m.take(tc.key); matched {
					t.Fatalf("orphan reused: %+v", again)
				}
			}
		})
	}
}
