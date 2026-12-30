package server

import (
	"context"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Autumn-27/artex/db"
)

// Intent-level budget.
//
// ARTEX already bounds a *task* (Task.TimeoutSeconds + the deadline coordinator)
// and an *agent run* (agents.run_seconds, honoured by worker.SetRunTimeout). What
// it did not bound was a single intent: a worker could sit inside one intent for
// as long as its run budget allowed (the worker default is 1800 s), holding a
// pool slot and making no progress. In practice that is what produced intents
// "running" for 10-20 minutes that an operator had to pause by hand, and pausing
// by hand is exactly what this watchdog removes.
//
// The watchdog is deliberately conservative:
//   - it only kills intents still in state 'running' whose claim timestamp is
//     older than the budget, so normally-finished work is never touched;
//   - killing goes through Engine.KillWork, the same path the planner's kill_work
//     uses, so the intent settles as 'stopped' with whatever facts it already
//     wrote instead of being lost;
//   - setting intent_budget_seconds to 0 disables it entirely (previous
//     behaviour), and a value larger than the run budget simply never fires.
const (
	settingIntentBudget = "intent_budget_seconds"
	// defaultIntentBudgetSeconds is 15 minutes: comfortably longer than any
	// healthy recon/exploit intent we have observed, and far below the 30 minute
	// per-run ceiling that let stalled work sit unnoticed.
	defaultIntentBudgetSeconds = 900
	intentBudgetMinSeconds     = 60
	intentBudgetMaxSeconds     = 7200
	intentBudgetTick           = 30 * time.Second
)

// normalizeIntentBudget clamps a configured budget into a sane range. 0 stays 0
// (feature off) so a deployment can opt out without deleting the row.
func normalizeIntentBudget(seconds int) int {
	if seconds <= 0 {
		return 0
	}
	if seconds < intentBudgetMinSeconds {
		return intentBudgetMinSeconds
	}
	if seconds > intentBudgetMaxSeconds {
		return intentBudgetMaxSeconds
	}
	return seconds
}

// intentBudgetSeconds resolves the configured budget, falling back to the default
// when the setting is absent or malformed. A malformed value is logged once by
// the caller path, not on every tick.
func (e *Engine) intentBudgetSeconds() int {
	if e == nil || e.m == nil || e.m.pg == nil {
		return defaultIntentBudgetSeconds
	}
	raw, ok, err := e.m.pg.GetSetting(settingIntentBudget)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return defaultIntentBudgetSeconds
	}
	n, convErr := strconv.Atoi(strings.TrimSpace(raw))
	if convErr != nil {
		return defaultIntentBudgetSeconds
	}
	return normalizeIntentBudget(n)
}

// startIntentBudgetWatcher guarantees one watcher per live task. It mirrors
// startDeadlineCoordinator (same delete barrier, same routine registration, same
// restart-on-revival behaviour) so shutdown and deletion stay orderly.
func (e *Engine) startIntentBudgetWatcher(ctx context.Context, t *Task) {
	if t == nil || e.intentBudgetSeconds() <= 0 {
		return
	}
	e.deleteMu.RLock()
	if e.IsDeleting(t.ID) {
		e.deleteMu.RUnlock()
		return
	}
	token := new(int)
	if _, loaded := e.budgetStarted.LoadOrStore(t.ID, token); loaded {
		e.deleteMu.RUnlock()
		return
	}
	rt := e.registerTaskRoutines(ctx, t.ID, 1)
	e.deleteMu.RUnlock()
	runTaskRoutine(rt, func(loopCtx context.Context) {
		defer func() {
			// A terminal task may be revived while this routine returns; only drop
			// our own marker and let revival install a fresh watcher.
			if e.budgetStarted.CompareAndDelete(t.ID, token) && loopCtx.Err() == nil && !e.isSettling(t.ID) && !isTerminalStatus(e.m.TaskStatus(t.ID)) {
				e.startIntentBudgetWatcher(ctx, t)
			}
		}()
		e.intentBudgetLoop(loopCtx, t)
	})
}

// intentBudgetLoop kills intents that outlived the budget. It never blocks the
// task: KillWork is cancel-only, and a kill that cannot find a live work (already
// settled) is ignored.
func (e *Engine) intentBudgetLoop(ctx context.Context, t *Task) {
	ticker := time.NewTicker(intentBudgetTick)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		budget := e.intentBudgetSeconds()
		if budget <= 0 {
			return
		}
		if isTerminalStatus(e.m.TaskStatus(t.ID)) || e.IsPaused(t.ID) || e.isSettling(t.ID) || e.IsDeleting(t.ID) {
			continue
		}
		stale, err := t.Store.StaleRunningIntents(time.Now().Add(-time.Duration(budget) * time.Second))
		if err != nil {
			log.Printf("[budget] task %s 读取超预算意图失败: %v", t.ID, err)
			continue
		}
		for _, id := range stale {
			if killErr := e.KillWork(id); killErr != nil {
				continue // already settled: nothing to stop
			}
			log.Printf("[budget] task %s 意图 #%d 超过 %ds 预算，已停止（已写入的事实保留）", t.ID, id, budget)
			e.emitActivity(t, db.Activity{
				Worker:  "system",
				NodeID:  &id,
				Kind:    "text",
				Summary: "预算耗尽：该意图超过 " + strconv.Itoa(budget) + " 秒仍在运行，已自动停止并保留已写入的事实。",
			})
		}
	}
}

// budgetStarted is declared next to its user; the Engine keeps the map so the
// watcher survives reconciles without duplicates.
var _ = sync.Map{}
