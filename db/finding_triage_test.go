package db

import (
	"strings"
	"testing"
)

// TestValidateTriageRequest pins the rules an agent must satisfy before it can
// classify a finding: a known verdict and a reason that actually cites evidence.
func TestValidateTriageRequest(t *testing.T) {
	long := strings.Repeat("evidencia verificada del trafico capturado. ", 2)
	for _, status := range []string{FindingConfirmed, FindingFalsePositive, FindingDuplicate, FindingIgnored} {
		if err := ValidateTriageRequest(status, long); err != nil {
			t.Fatalf("status %q rejected with a valid reason: %v", status, err)
		}
	}
	for _, status := range []string{"", "resolved", "fixed", "risk_accepted", "CONFIRMED"} {
		if err := ValidateTriageRequest(status, long); err == nil {
			t.Fatalf("status %q must be rejected: agents cannot decide remediation", status)
		}
	}
	if err := ValidateTriageRequest(FindingConfirmed, "ok"); err == nil {
		t.Fatal("a short reason must be rejected")
	}
	if err := ValidateTriageRequest(FindingConfirmed, "   "+strings.Repeat(" ", 60)); err == nil {
		t.Fatal("a whitespace-only reason must be rejected")
	}
}
