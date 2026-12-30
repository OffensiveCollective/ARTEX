package server

import "testing"

// TestNormalizeIntentBudget pins the boundary behaviour of intent_budget_seconds:
// 0 disables the watchdog (previous behaviour), tiny values are raised to the
// floor so a typo cannot kill healthy intents, and huge values are capped.
func TestNormalizeIntentBudget(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, 0},
		{-5, 0},
		{1, intentBudgetMinSeconds},
		{60, 60},
		{900, 900},
		{intentBudgetMaxSeconds, intentBudgetMaxSeconds},
		{intentBudgetMaxSeconds + 1, intentBudgetMaxSeconds},
	}
	for _, c := range cases {
		if got := normalizeIntentBudget(c.in); got != c.want {
			t.Fatalf("normalizeIntentBudget(%d) = %d, want %d", c.in, got, c.want)
		}
	}
}
