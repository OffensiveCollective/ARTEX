package db

import (
	"strings"
	"testing"
)

// TestConfirmRequiresTraffic pins the rule that closed the loop in production:
// a finding backed only by prose cannot be called confirmed.
func TestConfirmRequiresTraffic(t *testing.T) {
	if err := ConfirmRequiresTraffic(true); err != nil {
		t.Fatalf("proof traffic must allow confirmation: %v", err)
	}
	err := ConfirmRequiresTraffic(false)
	if err == nil {
		t.Fatal("confirmation without proof traffic must be rejected")
	}
	if !strings.Contains(err.Error(), "bind_finding_traffic") {
		t.Fatalf("the error must tell the agent how to fix it, got: %v", err)
	}
}

// TestProofTrafficRoles documents which roles count as proof, so a future role
// cannot be added without deciding this on purpose.
func TestProofTrafficRoles(t *testing.T) {
	for _, role := range []string{"proof", "verification"} {
		if !proofTrafficRoles[role] {
			t.Fatalf("role %q must count as proof", role)
		}
	}
	for _, role := range []string{"baseline", "supporting", ""} {
		if proofTrafficRoles[role] {
			t.Fatalf("role %q must not count as proof", role)
		}
	}
}
