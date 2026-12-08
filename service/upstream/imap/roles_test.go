// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package imap

import (
	"testing"

	"github.com/pi0n00r/jmapelle/pkg/imapc"
)

// Exchange Online (work and Outlook.com) folder lists, with and without the
// SPECIAL-USE attributes, in English and Chinese mailbox languages.
func TestRolesExchange(t *testing.T) {
	cases := []struct {
		name  string
		attrs []string
		want  string
	}{
		{"INBOX", nil, "inbox"},
		{"Sent Items", []string{`\HasNoChildren`, `\Sent`}, "sent"},
		{"Sent Items", []string{`\HasNoChildren`}, "sent"},
		{"Deleted Items", []string{`\HasChildren`}, "trash"},
		{"Junk Email", []string{`\HasNoChildren`}, "junk"},
		{"Drafts", nil, "drafts"},
		{"Archive", nil, "archive"},
		{"Deleted", nil, "trash"}, // Outlook.com
		{"Junk", nil, "junk"},     // Outlook.com
		{"Sent", nil, "sent"},     // Outlook.com
		{"\u5df2\u53d1\u9001\u90ae\u4ef6", nil, "sent"},
		{"\u5df2\u5220\u9664\u90ae\u4ef6", nil, "trash"},
		{"\u5783\u573e\u90ae\u4ef6", nil, "junk"},
		{"\u8349\u7a3f", nil, "drafts"},
		{"\u5b58\u6863", nil, "archive"},
		{"Outbox", nil, ""},
		{"Conversation History", nil, ""},
		{"Inbox/Receipts", nil, ""},
	}
	for _, c := range cases {
		e := &imapc.ListEntry{Name: c.name, Delimiter: "/", Attrs: c.attrs}
		if got, _ := roleOf(e); got != c.want {
			t.Errorf("%q %v: role %q, want %q", c.name, c.attrs, got, c.want)
		}
	}
}

// One folder per role: attributes beat names, top-level names beat nested ones.
func TestAssignRolesUnique(t *testing.T) {
	list := []*imapc.ListEntry{
		{Name: "INBOX", Delimiter: "/"},
		{Name: "Inbox/Archive", Delimiter: "/"},
		{Name: "Archive", Delimiter: "/"},
		{Name: "Sent", Delimiter: "/"},
		{Name: "Sent Items", Delimiter: "/", Attrs: []string{`\Sent`}},
		{Name: "Projects/Junk", Delimiter: "/"},
		{Name: "Junk Email", Delimiter: "/"},
		{Name: "Trash", Delimiter: "/"},
		{Name: "Deleted Items", Delimiter: "/"},
	}
	want := []string{"inbox", "", "archive", "", "sent", "", "junk", "trash", ""}
	got := assignRoles(list)
	for i := range list {
		if got[i] != want[i] {
			t.Errorf("%s: role %q, want %q", list[i].Name, got[i], want[i])
		}
	}
}
