package report

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Autumn-27/artex/db"
)

// T11 (ARTEX-AUD-003): a long multibyte title must still produce a filename that is
// valid UTF-8 and fits in one filesystem component.
func TestFindingFilenameLongMultibyteTitle(t *testing.T) {
	f := &db.DBFinding{ID: 4242, Severity: "high", Name: strings.Repeat("注入漏洞检测", 40)}
	name := FindingFilename(f)
	if len(name) > maxExportFilenameBytes+len(".md") {
		t.Fatalf("filename is %d bytes, over the budget: %q", len(name), name)
	}
	if !utf8.ValidString(name) {
		t.Fatalf("filename is not valid UTF-8: %q", name)
	}
	if !strings.HasSuffix(name, "#4242.md") {
		t.Fatalf("the identifier must survive truncation: %q", name)
	}
}

// T12: two findings with the same title and different ids must never collide, which the
// previous implementation allowed because the identifier lived inside the truncated part.
func TestFindingFilenameKeepsIdentifiersDistinct(t *testing.T) {
	title := strings.Repeat("xss en buscador ", 30)
	a := FindingFilename(&db.DBFinding{ID: 1, Severity: "high", Name: title})
	b := FindingFilename(&db.DBFinding{ID: 2, Severity: "high", Name: title})
	if a == b {
		t.Fatalf("different findings produced the same filename: %q", a)
	}
	if a != FindingFilename(&db.DBFinding{ID: 1, Severity: "high", Name: title}) {
		t.Fatal("filename generation must be deterministic")
	}
}

// The byte cutter must never leave a partial rune behind, whatever the budget.
func TestTruncateUTF8Bytes(t *testing.T) {
	for _, budget := range []int{1, 2, 3, 4, 5, 7, 11} {
		got := truncateUTF8Bytes("注入漏洞检测", budget)
		if !utf8.ValidString(got) {
			t.Fatalf("budget %d produced invalid UTF-8: %q", budget, got)
		}
		if len(got) > budget {
			t.Fatalf("budget %d exceeded: %d bytes", budget, len(got))
		}
	}
	if truncateUTF8Bytes("abc", 10) != "abc" {
		t.Fatal("short strings must pass through unchanged")
	}
}
