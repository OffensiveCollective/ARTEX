package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// TestCoreInertTaskReportsNoExecution checks only storage defaults and
// the read-only stats representation of a never-started, providerless task.
// It is not a replacement for task admission or goal-generation coverage.
func TestCoreInertTaskReportsNoExecution(t *testing.T) {
	if os.Getenv("ARTEX_PG_DSN") == "" {
		t.Fatal("an explicit disposable PostgreSQL DSN is required")
	}
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Fatalf("open disposable database: %v", err)
	}
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Errorf("close fixture manager: %v", err)
		}
	})

	var tasks, profiles int
	if err := m.pg.QueryRow("SELECT (SELECT count(*) FROM tasks), (SELECT count(*) FROM llm_profiles)").Scan(&tasks, &profiles); err != nil {
		t.Fatal(err)
	}
	if tasks != 0 || profiles != 0 {
		t.Fatal("fixture requires an empty disposable task and model-profile database")
	}

	// Manager creation writes a synthetic data record only. Do not construct
	// the full Server or invoke the task-start, resume or admission endpoints.
	task, err := m.CreateTask("inert stats fixture", "bookkeeping only", nil, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	id := mustTaskID(t, task.ID)
	t.Cleanup(func() {
		if err := m.pg.DeleteTask(id); err != nil {
			t.Errorf("remove synthetic task: %v", err)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &Server{m: m, engine: NewEngine(m), ctx: ctx}

	checkStorage := func() {
		t.Helper()
		stored, err := m.pg.GetTask(id)
		if err != nil || stored == nil {
			t.Fatalf("read fixture task: %v", err)
		}
		state := task.lifecycleSnapshot()
		if stored.Status != "created" || stored.Paused || stored.Queued ||
			state.Status != stored.Status || state.Paused != stored.Paused || state.Queued != stored.Queued {
			t.Fatal("inert creation defaults or memory/database consistency changed")
		}
		if stored.FirstRunAt != nil || stored.RunSegmentStartedAt != nil || stored.ActiveRunSeconds != 0 ||
			state.FirstRunAt != 0 || state.RunSegmentStartedAt != 0 || state.ActiveRunSeconds != 0 ||
			s.engine.Started(task.ID) || s.engine.ActiveLLMCalls(task.ID) != 0 {
			t.Fatal("inert task recorded execution")
		}
	}
	checkStorage()

	req := httptest.NewRequest(http.MethodGet, "/api/stats?task="+task.ID, nil)
	rec := httptest.NewRecorder()
	s.stats(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stats status=%d", rec.Code)
	}
	var out struct {
		LLMConfigured *bool `json:"llm_configured"`
		ActiveTask    *struct {
			ID          string `json:"id"`
			Running     *bool  `json:"running"`
			InFlight    *int64 `json:"in_flight"`
			LLMInFlight *int64 `json:"llm_in_flight"`
		} `json:"active_task"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.LLMConfigured == nil || *out.LLMConfigured || out.ActiveTask == nil ||
		out.ActiveTask.ID != task.ID || out.ActiveTask.Running == nil || *out.ActiveTask.Running ||
		out.ActiveTask.InFlight == nil || *out.ActiveTask.InFlight != 0 ||
		out.ActiveTask.LLMInFlight == nil || *out.ActiveTask.LLMInFlight != 0 {
		t.Fatalf("stats must report no configured model and no execution: %s", rec.Body.String())
	}
	checkStorage()
}
