// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package imap

import (
	"slices"
	"strings"

	"github.com/pi0n00r/jmapelle/pkg/imapc"
)

// specialUse maps RFC 6154 attributes to JMAP roles.
var specialUse = map[string]string{
	`\all`:       "all",
	`\archive`:   "archive",
	`\drafts`:    "drafts",
	`\flagged`:   "flagged",
	`\junk`:      "junk",
	`\sent`:      "sent",
	`\trash`:     "trash",
	`\important`: "important",
}

// roleNames are common folder names when the server has no SPECIAL-USE, matched on
// the last path segment, lower-cased.
var roleNames = map[string]string{
	"sent": "sent", "sent items": "sent", "sent messages": "sent", "sent mail": "sent", "\u5df2\u53d1\u9001": "sent", "\u5df2\u53d1\u9001\u90ae\u4ef6": "sent", "gesendet": "sent", "envoyés": "sent",
	"drafts": "drafts", "draft": "drafts", "\u8349\u7a3f": "drafts", "\u8349\u7a3f\u7bb1": "drafts", "entwürfe": "drafts", "brouillons": "drafts",
	"trash": "trash", "deleted": "trash", "deleted items": "trash", "deleted messages": "trash", "bin": "trash", "\u5df2\u5220\u9664": "trash", "\u5df2\u5220\u9664\u90ae\u4ef6": "trash", "papierkorb": "trash", "corbeille": "trash",
	"junk": "junk", "spam": "junk", "junk e-mail": "junk", "junk email": "junk", "\u5783\u573e\u90ae\u4ef6": "junk", "\u5783\u573e\u7bb1": "junk",
	"archive": "archive", "archives": "archive", "\u5f52\u6863": "archive", "\u5b58\u6863": "archive", "archiv": "archive",
}

// Strength of a role guess, strongest first.
const (
	roleByAttr = iota
	roleByTopName
	roleByNestedName
)

// assignRoles gives each folder of a LIST its JMAP role, at most one folder per
// role (RFC 8621 2): SPECIAL-USE attributes claim first, then top-level folder
// names, then nested ones (a user's "Inbox/Archive" next to Exchange's "Archive"),
// each in LIST order.
func assignRoles(list []*imapc.ListEntry) []string {
	type guess struct{ i, strength int }
	var guesses []guess
	cand := make([]string, len(list))
	for i, e := range list {
		r, strength := roleOf(e)
		if r != "" {
			cand[i] = r
			guesses = append(guesses, guess{i, strength})
		}
	}
	slices.SortStableFunc(guesses, func(a, b guess) int { return a.strength - b.strength })
	out := make([]string, len(list))
	taken := map[string]bool{}
	for _, g := range guesses {
		if r := cand[g.i]; !taken[r] {
			taken[r], out[g.i] = true, r
		}
	}
	return out
}

// roleOf guesses the JMAP role of one folder: SPECIAL-USE first, then the name.
func roleOf(e *imapc.ListEntry) (string, int) {
	if strings.EqualFold(e.Name, "INBOX") {
		return "inbox", roleByAttr
	}
	for _, a := range e.Attrs {
		if r, ok := specialUse[strings.ToLower(a)]; ok {
			return r, roleByAttr
		}
	}
	name, strength := e.Name, roleByTopName
	if e.Delimiter != "" {
		if i := strings.LastIndex(name, e.Delimiter); i >= 0 {
			name, strength = name[i+len(e.Delimiter):], roleByNestedName
		}
	}
	if r := roleNames[strings.ToLower(name)]; r != "" {
		return r, strength
	}
	return "", 0
}

// sortOrder puts the usual folders first, as clients expect.
func sortOrder(role string) int {
	switch role {
	case "inbox":
		return 1
	case "drafts":
		return 2
	case "sent":
		return 3
	case "archive":
		return 4
	case "junk":
		return 5
	case "trash":
		return 6
	}
	return 10
}

// parentName is the name of the folder containing name, or "".
func parentName(name, delim string) string {
	if delim == "" {
		return ""
	}
	i := strings.LastIndex(name, delim)
	if i <= 0 {
		return ""
	}
	return name[:i]
}

func noSelect(e *imapc.ListEntry) bool {
	return e.HasAttr(`\Noselect`) || e.HasAttr(`\NonExistent`)
}
