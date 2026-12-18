package report

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Autumn-27/artex/db"
)

func TestFindingsCSVPrefixesFormulaCells(t *testing.T) {
	fs := []*db.DBFinding{{
		ID: 7, Name: "=cmd|' /C calc'!A0", VulnClass: "+x", Status: "@status",
		TaskDescription: "-desc", Summary: "  =SUM(A1)", Remark: "	+1", CreatedAt: time.Now(),
	}}
	rows, err := csv.NewReader(bytes.NewReader(FindingsCSV(fs))).ReadAll()
	if err != nil { t.Fatal(err) }
	if len(rows) != 2 { t.Fatalf("rows=%d", len(rows)) }
	row := rows[1]
	for i, want := range []string{"7", "'=cmd|' /C calc'!A0", "'+x", "'@status", "'-desc", "'  =SUM(A1)", "'	+1"} {
		if row[i] != want { t.Errorf("col %d = %q, want %q", i, row[i], want) }
	}
}

func TestFindingFilenameTruncatesByRunes(t *testing.T) {
	f := &db.DBFinding{ID: 9, Severity: "high", Name: strings.Repeat(o", 200)}
	name := FindingFilename(f)
	if !utf8.ValidString(name) { t.Fatalf("invalid UTF-8: %q", name) }
	base := strings.TrimSuffix(name, ".md")
	if n := utf8.RuneCountInString(base); n > 120 { t.Fatalf("runes=%d", n) }
	if !strings.HasSuffix(name, ".md") { t.Fatalf("missing extension: %q", name) }
}
