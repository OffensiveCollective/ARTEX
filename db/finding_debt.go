package db

// CountUndocumentedFindings returns how many findings of this exploration are still missing
// their written report.
//
// P-07: a task could close as finished the moment its last goal was cancelled or its frontier
// drained, even with findings nobody had documented. The task looked done, the findings were
// never written up and the work was lost. Closing is now blocked while this number is not zero.
func (s *ExplorationStore) CountUndocumentedFindings() (int, error) {
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM findings f
		   JOIN exploration_nodes n ON n.id = f.node_id
		  WHERE n.exploration_id = $1
		    AND btrim(COALESCE(f.report, '')) = ''`,
		s.expID,
	).Scan(&n)
	return n, err
}
