package server

import "testing"

// P-01: a seeded task used to skip the first planning round, because the seed intent counted as
// "work already in flight". The worker then executed "do the whole pentest" as if it were a
// single step and the task never got real goals.
//
// The rule is now independent of what is already running.
func TestFirstPlanningRoundAlwaysRuns(t *testing.T) {
	if !firstPlanningRoundWanted() {
		t.Fatal("a task must always get its first planning round, seeded or not")
	}
}
