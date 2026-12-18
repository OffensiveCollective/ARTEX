package report

import (
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
)

func TestFindingsMarkdownEvidenceFence(t *testing.T) {
	bad := "before ``` evidence"
	f := &db.DBFinding{ID: 1, Severity: "high", Name: "n", Evidence: bad, Summary: "s", CreatedAt: time.Now()}
	doc := FindingsMarkdown([]*db.DBFinding{f}, time.Now())
	if !strings.Contains(doc, "\n````\n"+bad+"\n````\n") {
		t.Fatalf("evidence not enclosed in a four-backtick fence: %q", doc)
	}
	if strings.Contains(doc, "\n```\n"+bad) {
		t.Fatalf("content escaped the fence: %q", doc)
	}
}

func TestSingleFindingMarkdownEvidenceFence(t *testing.T) {
	bad := "line1\n```\nline3"
	f := &db.DBFinding{ID: 2, Severity: "low", Name: "n", Evidence: bad, CreatedAt: time.Now()}
	doc := SingleFindingMarkdown(f, time.Now())
	if !strings.Contains(doc, "\n````\n"+bad+"\n````\n") {
		t.Fatalf("evidence not enclosed in a four-backtick fence: %q", doc)
	}
}

