package agent

import (
	"strings"
	"testing"
)

// The prompt templates ship in Chinese, so without a code-owned rule the agents answered in
// Chinese on a task written in English: goals, intents, facts and reports all came back in
// Chinese and the operator could not read their own task.
func TestEveryAgentPromptCarriesTheLanguagePolicy(t *testing.T) {
	for _, key := range []string{"goals", "planner", "worker", "mainagent", "reporter", "chat"} {
		got := renderSystem(key, "base prompt", nil)
		if !strings.Contains(got, "LANGUAGE (code-owned") {
			t.Fatalf("%s: prompt has no language policy", key)
		}
		if !strings.Contains(got, "write in English") {
			t.Fatalf("%s: language policy does not say what the default is", key)
		}
		if !strings.Contains(got, "Never translate command output") {
			t.Fatalf("%s: language policy would let the agent rewrite tool output", key)
		}
	}
}

// A deployment that overrides the prompt from the UI must not be able to drop the rule.
func TestLanguagePolicySurvivesAPromptOverride(t *testing.T) {
	PromptOverride = func(string) (string, bool) { return "overridden prompt with no rules", true }
	defer func() { PromptOverride = nil }()

	got := renderSystem("worker", "base prompt", nil)
	if !strings.Contains(got, "LANGUAGE (code-owned") {
		t.Fatal("override removed the language policy")
	}
}
