// AI-NOTICE:Schema-Version=0.1
// AI-NOTICE:License=AGPL-3.0-only
// AI-NOTICE:Project=jMAPelle
// AI-NOTICE:Repository=https://github.com/pi0n00r/jMAPelle
// AI-NOTICE:Derivative=woodchen-ink/czlmail-gateway
// AI-NOTICE:Network-Service=AGPL Section 13 applies

package mail

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestBodyStructurePreservesAlternativeMIME(t *testing.T) {
	const input = `{"bodyStructure":{"type":"multipart/alternative","subParts":[{"type":"text/plain","partId":"plain"},{"type":"text/html","partId":"html"}]},"bodyValues":{"plain":{"value":"Plain text"},"html":{"value":"<p>HTML</p>"}}}`
	var email createEmail
	if err := json.Unmarshal([]byte(input), &email); err != nil {
		t.Fatal(err)
	}
	if se := email.validateBodyStructure(); se != nil {
		t.Fatal(se)
	}
	raw, se, err := (&Service{}).buildMessage(context.Background(), nil, nil, &email)
	if err != nil || se != nil {
		t.Fatalf("build: setError=%v err=%v", se, err)
	}
	tree := parseRawMessage(raw).root
	if tree.Type != "multipart" || tree.Subtype != "alternative" || len(tree.Parts) != 2 {
		t.Fatalf("MIME structure changed: %+v", tree)
	}
	if tree.Parts[0].Type != "text" || tree.Parts[0].Subtype != "plain" ||
		tree.Parts[1].Type != "text" || tree.Parts[1].Subtype != "html" {
		t.Fatalf("MIME children changed: %+v", tree.Parts)
	}
	if !strings.Contains(string(raw), "Plain text") || !strings.Contains(string(raw), "<p>HTML</p>") {
		t.Fatalf("body values missing from message: %s", raw)
	}
}

func TestBodyStructureRejectsUnsupportedOrAmbiguousParts(t *testing.T) {
	for _, input := range []string{
		`{"bodyStructure":{"type":"text/plain","partId":"one","headers":["X: value"]},"bodyValues":{"one":{"value":"text"}}}`,
		`{"bodyStructure":{"type":"multipart/mixed","subParts":[{"type":"text/plain","partId":"one"},{"type":"text/html","partId":"one"}]},"bodyValues":{"one":{"value":"text"}}}`,
		`{"bodyStructure":{"type":"text/plain","partId":"one"},"textBody":[{"type":"text/plain","partId":"one"}],"bodyValues":{"one":{"value":"text"}}}`,
	} {
		var email createEmail
		err := json.Unmarshal([]byte(input), &email)
		if err == nil && email.validateBodyStructure() == nil {
			t.Errorf("ambiguous or unsupported structure accepted: %s", input)
		}
	}
}
