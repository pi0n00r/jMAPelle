// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package gatewaytest

import (
	"strings"
	"testing"
)

func TestGetRejectsInvalidIDArguments(t *testing.T) {
	e := newMailEnv(t, nil)
	invalid := []struct {
		name string
		ids  any
	}{
		{"null element", []any{nil}},
		{"empty", []string{""}},
		{"space", []string{"bad id!"}},
		{"reference without id", []string{"#"}},
		{"too long", []string{strings.Repeat("a", 256)}},
	}
	for _, method := range []string{"Email/get", "Mailbox/get", "Thread/get"} {
		for _, tc := range invalid {
			t.Run(method+"/"+tc.name, func(t *testing.T) {
				name, args := e.rawCall(method, map[string]any{"accountId": e.acct, "ids": tc.ids})
				if name != "error" || args["type"] != "invalidArguments" {
					t.Fatalf("%s: response %s %#v, want invalidArguments", method, name, args)
				}
			})
		}
	}
	name, args := e.rawCall("Email/get", map[string]any{"accountId": e.acct, "ids": []string{"eunknown"}})
	if name != "Email/get" {
		t.Fatalf("valid unknown ID: response %s %#v", name, args)
	}
	missing, ok := args["notFound"].([]any)
	if !ok || len(missing) != 1 || missing[0] != "eunknown" {
		t.Fatalf("valid unknown ID: notFound %#v", args["notFound"])
	}
}
