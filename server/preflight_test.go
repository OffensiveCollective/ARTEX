package server

import (
	"reflect"
	"testing"
)

// TestMissingToolBinaries pins the start-up warning that a fresh image needs: a
// tool whose scanner is absent must be reported instead of failing on every call
// from inside an agent turn.
func TestMissingToolBinaries(t *testing.T) {
	present := map[string]bool{"ffuf": true, "python3": true}
	look := func(bin string) bool { return present[bin] }

	got := missingToolBinaries([]string{"content_discovery", "port_scan", "http_probe", "", "unknown_tool"}, look)
	want := map[string][]string{"port_scan": {"nmap"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("missingToolBinaries = %v, want %v", got, want)
	}

	// Everything present → nothing reported.
	present["nmap"] = true
	if got := missingToolBinaries([]string{"content_discovery", "port_scan"}, look); len(got) != 0 {
		t.Fatalf("expected no missing binaries, got %v", got)
	}
}
