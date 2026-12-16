package db

import "testing"

// The phase-02 data fixtures intentionally do not construct a Server, Engine,
// scheduler or model provider. Use only a disposable PostgreSQL database.
func newPhase02InertDataFixture(t *testing.T) (*DB, *Task) {
	t.Helper()
	dsn, _, err := DSN()
	if err != nil {
		t.Fatal("disposable PostgreSQL configuration is required")
	}
	d, err := Open(dsn)
	if err != nil {
		t.Fatalf("open fixture database: %v", err)
	}
	t.Cleanup(func() {
		if err := d.Close(); err != nil {
			t.Errorf("close fixture database: %v", err)
		}
	})
	task, err := d.CreateTask("phase02 inert data fixture", "bookkeeping only", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.DeleteTask(task.ID); err != nil {
			t.Errorf("remove fixture task: %v", err)
		}
	})
	return d, task
}

func TestPhase02BlockedRunSegmentIsNotOpened(t *testing.T) {
	for _, tc := range []struct {
		name, status string
		paused, queued bool
	}{
		{name: "paused", status: "created", paused: true},
		{name: "queued", status: "created", queued: true},
		{name: "terminal", status: "done"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, task := newPhase02InertDataFixture(t)
			// Establish only a blocked state on this newly created row.
			res, err := d.Exec("UPDATE tasks SET status=$2, paused=$3, queued=$4, queued_at=CASE WHEN $4 THEN now() END, queue_mode=CASE WHEN $4 THEN 'bootstrap' ELSE '' END, completed_at=CASE WHEN $2='done' THEN now() END WHERE id=$1", task.ID, tc.status, tc.paused, tc.queued)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := res.RowsAffected(); err != nil || n != 1 {
				t.Fatalf("blocked fixture update affected %d rows: %v", n, err)
			}
			before, err := d.GetTask(task.ID)
			if err != nil || before == nil {
				t.Fatalf("read fixture: %v", err)
			}
			if before.Status != tc.status || before.Paused != tc.paused || before.Queued != tc.queued || before.RunSegmentStartedAt != nil || before.ActiveRunSeconds != 0 {
				t.Fatal("blocked fixture was not established")
			}
			// This is the storage clock guard, not an engine start or resume.
			active, started, err := d.StartTaskRunSegment(task.ID)
			if err != nil || started != nil || active != 0 {
				t.Fatalf("blocked row opened a runtime segment: active=%d started=%v err=%v", active, started, err)
			}
			after, err := d.GetTask(task.ID)
			if err != nil || after == nil {
				t.Fatalf("read blocked task: %v", err)
			}
			if after.Status != before.Status || after.Paused != before.Paused || after.Queued != before.Queued || after.RunSegmentStartedAt != nil || after.ActiveRunSeconds != 0 {
				t.Fatal("blocked task's persisted lifecycle changed")
			}
		})
	}
}

func TestPhase02AuditIdentityWithUnrelatedNotification(t *testing.T) {
	d, task := newPhase02InertDataFixture(t)
	store := d.Exploration(task.ExplorationID)
	nodeID, err := store.AddNode("fact", map[string]any{"summary": "inert audit subject"}, 0, "confirmed", "human", nil)
	if err != nil {
		t.Fatal(err)
	}
	auditID, err := store.AppendActivity(Activity{NodeID: &nodeID, Worker: "system", Kind: "text", Summary: "inert audit marker"})
	if err != nil {
		t.Fatal(err)
	}
	notificationID, err := store.AppendActivity(Activity{Worker: "system", Kind: "text", Summary: "unrelated inert notification"})
	if err != nil {
		t.Fatal(err)
	}
	if auditID <= 0 || notificationID <= 0 || auditID == notificationID {
		t.Fatal("distinct events must have distinct persisted identities")
	}
	scoped, _, err := store.ActivityList(&nodeID, 0, 50)
	if err != nil || len(scoped) != 1 {
		t.Fatalf("node-scoped audit count=%d err=%v", len(scoped), err)
	}
	audit := scoped[0]
	if audit.ID != auditID || audit.NodeID == nil || *audit.NodeID != nodeID || audit.CreatedAt.IsZero() || audit.Summary != "inert audit marker" {
		t.Fatalf("unexpected persisted audit identity: %+v", audit)
	}
	all, _, err := store.ActivityList(nil, 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	audits, notifications := 0, 0
	for _, event := range all {
		switch event.ID {
		case auditID:
			if event.NodeID == nil || *event.NodeID != nodeID || !event.CreatedAt.Equal(audit.CreatedAt) || event.Summary != audit.Summary {
				t.Fatal("audit identity changed between scoped and unscoped reads")
			}
			audits++
		case notificationID:
			if event.NodeID != nil || event.Summary != "unrelated inert notification" {
				t.Fatal("notification was incorrectly associated with the audit subject")
			}
			notifications++
		}
	}
	if audits != 1 || notifications != 1 {
		t.Fatalf("audit count=%d notification count=%d", audits, notifications)
	}
}

func TestPhase02InertStorageCascade(t *testing.T) {
	d, task := newPhase02InertDataFixture(t)
	store := d.Exploration(task.ExplorationID)
	neighbor, err := d.CreateTask("phase02 independent record", "bookkeeping only", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := d.DeleteTask(neighbor.ID); err != nil {
			t.Errorf("remove independent fixture: %v", err)
		}
	})

	// Storage-only creation does not exercise asynchronous goal generation.
	// An explicitly abandoned synthetic goal is used only to test deletion.
	goals, err := store.ListByKind("goal", 10)
	if err != nil || len(goals) != 0 {
		t.Fatalf("unexpected goal material in inert storage fixture: count=%d err=%v", len(goals), err)
	}
	nodeID, err := store.AddNode("goal", map[string]any{"text": "inert cascade fixture"}, 0, "abandoned", "human", nil)
	if err != nil {
		t.Fatal(err)
	}
	node, err := store.GetNode(nodeID)
	if err != nil || node == nil || node.State != "abandoned" {
		t.Fatalf("missing terminal synthetic node: node=%+v err=%v", node, err)
	}
	activityID, err := store.AppendActivity(Activity{NodeID: &nodeID, Worker: "system", Kind: "text", Summary: "inert cascade audit"})
	if err != nil || activityID <= 0 {
		t.Fatalf("create audit row: %v", err)
	}

	list, err := d.ListTasks()
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range list {
		if item.ID == task.ID && item.ExplorationID == task.ExplorationID {
			found = true
		}
	}
	if !found {
		t.Fatal("created task missing from persisted list")
	}
	if err := d.DeleteTask(task.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := d.GetTask(task.ID); err != nil || got != nil {
		t.Fatalf("task was not deleted: task=%+v err=%v", got, err)
	}
	for _, query := range []string{
		"SELECT count(*) FROM explorations WHERE id=$1",
		"SELECT count(*) FROM exploration_nodes WHERE exploration_id=$1",
		"SELECT count(*) FROM activity WHERE exploration_id=$1",
	} {
		var n int
		if err := d.QueryRow(query, task.ExplorationID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("cascade check %q: count=%d err=%v", query, n, err)
		}
	}
	if got, err := d.GetTask(neighbor.ID); err != nil || got == nil || got.ExplorationID != neighbor.ExplorationID {
		t.Fatalf("cascade affected an independent task: task=%+v err=%v", got, err)
	}
	t.Log("synthetic storage cascade verified; autonomous goal generation not exercised")
}
