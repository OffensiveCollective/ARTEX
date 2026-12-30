package agent

import (
	"strings"
	"testing"
)

// TestLanguagePolicyBlockFor pins the code-owned language tail: a configured language
// must win over inference and must be repeated as the last line, because that position
// is what the models actually follow. The empty tag must fall back to the historical
// inference block so existing deployments see no change.
func TestLanguagePolicyBlockFor(t *testing.T) {
	es := languagePolicyBlockFor("es")
	if !strings.Contains(es, "español") {
		t.Fatalf("spanish policy missing the native name: %q", es)
	}
	if !strings.HasSuffix(strings.TrimSpace(es), "español (Spanish).") {
		t.Fatalf("spanish policy must end with the directive: %q", es)
	}
	if strings.Contains(es, "the language the operator used") {
		t.Fatalf("configured language must not fall back to inference: %q", es)
	}

	// Case and surrounding spaces must not matter.
	if got := languagePolicyBlockFor("  ES "); !strings.Contains(got, "español") {
		t.Fatalf("tag normalisation failed: %q", got)
	}

	// Unknown tag -> historical inference block, unchanged behaviour.
	if got := languagePolicyBlockFor("klingon"); got != languagePolicyBlock {
		t.Fatalf("unknown tag must fall back to the inference block")
	}
	if got := languagePolicyBlockFor(""); got != languagePolicyBlock {
		t.Fatalf("empty tag must fall back to the inference block")
	}

	// The variable is what the server sets; renderSystem must pick it up.
	old := OutputLanguage
	defer func() { OutputLanguage = old }()
	OutputLanguage = func() string { return "en" }
	if got := withSystemTails("body"); !strings.Contains(got, "English") {
		t.Fatalf("withSystemTails ignored OutputLanguage: %q", got)
	}
}
