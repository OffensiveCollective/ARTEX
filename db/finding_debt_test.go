package db

import (
	"testing"
)

// P-07: a task used to close as finished with findings nobody had written up. The count of
// undocumented findings is what now decides that, so it has to be right: a finding without a
// report counts, and stops counting the moment the report is written.
func TestCountUndocumentedFindingsTracksTheReport(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		t.Skipf("postgres unavailable (%v) — skipping", err)
	}
	defer d.Close()

	expID, err := d.CreateExploration("p07", "objective")
	if err != nil {
		t.Fatal(err)
	}
	st := d.Exploration(expID)
	defer d.Exec(`DELETE FROM explorations WHERE id=$1`, expID)

	if n, err := st.CountUndocumentedFindings(); err != nil || n != 0 {
		t.Fatalf("empty exploration: got %d, %v; want 0", n, err)
	}

	nodeID, err := st.AddNode(KindFinding, map[string]any{"name": "SQL injection", "severity": "high"}, 0, "confirmed", "worker", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddStandaloneFinding(0, nodeID, "sqli", "SQL injection", "high", "summary", "evidence", "worker", nil); err != nil {
		t.Fatal(err)
	}

	n, err := st.CountUndocumentedFindings()
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("finding without a report must count: got %d, want 1", n)
	}

	if _, err := d.SetFindingReportByNodeID(nodeID, "# Report\n\nReproduced."); err != nil {
		t.Fatal(err)
	}
	n, err = st.CountUndocumentedFindings()
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("a written report must clear the debt: got %d, want 0", n)
	}
}
