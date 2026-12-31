package db

import (
	"strings"
	"testing"
)

// TestDeriveEvidenceLevel pins the only mechanical mapping we allow: the level is
// a function of the traffic roles the reporter bound, never of the model's tone.
func TestDeriveEvidenceLevel(t *testing.T) {
	cases := []struct {
		name  string
		roles []string
		want  int
	}{
		{"sin trafico", nil, EvidenceLevelNone},
		{"solo baseline", []string{"baseline"}, EvidenceLevelDifferential},
		{"solo supporting", []string{"supporting"}, EvidenceLevelDifferential},
		{"prueba presente", []string{"supporting", "proof"}, EvidenceLevelProtectedRead},
		{"verificacion presente", []string{"verification"}, EvidenceLevelProtectedRead},
		{"rol desconocido", []string{"weird"}, EvidenceLevelNone},
	}
	for _, c := range cases {
		if got := DeriveEvidenceLevel(c.roles); got != c.want {
			t.Fatalf("%s: DeriveEvidenceLevel(%v) = %d, want %d", c.name, c.roles, got, c.want)
		}
	}
}

// TestConfirmRequiresEvidenceLevel pins the threshold and that level 4 is never
// derived automatically (a person decides when impact is fully demonstrated).
func TestConfirmRequiresEvidenceLevel(t *testing.T) {
	for level := EvidenceLevelProtectedRead; level <= EvidenceLevelDemonstrated; level++ {
		if err := ConfirmRequiresEvidenceLevel(level); err != nil {
			t.Fatalf("level %d must allow confirmation: %v", level, err)
		}
	}
	for level := EvidenceLevelNone; level < EvidenceLevelProtectedRead; level++ {
		err := ConfirmRequiresEvidenceLevel(level)
		if err == nil {
			t.Fatalf("level %d must not allow confirmation", level)
		}
		if !strings.Contains(err.Error(), "confirmed") {
			t.Fatalf("error must name the state it blocks: %v", err)
		}
	}
	if DeriveEvidenceLevel([]string{"proof", "verification"}) == EvidenceLevelDemonstrated {
		t.Fatal("level 4 must never be derived from traffic alone")
	}
}

// TestValidEvidenceLevel covers the boundary of the enum.
func TestValidEvidenceLevel(t *testing.T) {
	for level := 0; level <= 4; level++ {
		if !ValidEvidenceLevel(level) {
			t.Fatalf("level %d must be valid", level)
		}
	}
	for _, level := range []int{-1, 5, 99} {
		if ValidEvidenceLevel(level) {
			t.Fatalf("level %d must be invalid", level)
		}
	}
}
