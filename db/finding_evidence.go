package db

import (
	"context"
	"fmt"
)

// Proof-of-exploit levels (spec 004). They answer "how strong is the evidence?",
// which the old model could not express: a finding was either registered or not,
// and a 200 response with a cookie looked exactly like a working exploit.
const (
	// EvidenceLevelNone: nothing but the model's claim.
	EvidenceLevelNone = 0
	// EvidenceLevelAnomaly: an anomalous response (error, different length, timing).
	EvidenceLevelAnomaly = 1
	// EvidenceLevelDifferential: the behaviour reproduces and differs from baseline.
	EvidenceLevelDifferential = 2
	// EvidenceLevelProtectedRead: a protected resource was actually read with the
	// captured request. This is the minimum for "confirmed".
	EvidenceLevelProtectedRead = 3
	// EvidenceLevelDemonstrated: full impact demonstrated (data extracted, session
	// taken over, code executed). Only a person should raise it to this level.
	EvidenceLevelDemonstrated = 4
)

// ValidEvidenceLevel reports whether n is one of the defined levels.
func ValidEvidenceLevel(n int) bool {
	return n >= EvidenceLevelNone && n <= EvidenceLevelDemonstrated
}

// DeriveEvidenceLevel maps bound traffic to a proof level. It is pure so the rule
// can be reviewed and tested without a database:
//
//   - no traffic at all              -> 0 (claim only)
//   - baseline/supporting traffic    -> 2 (reproducible and comparable)
//   - proof/verification traffic     -> 3 (the defect itself was exercised)
//
// Level 4 is never derived: demonstrating full impact is a human judgement.
func DeriveEvidenceLevel(roles []string) int {
	level := EvidenceLevelNone
	for _, role := range roles {
		switch role {
		case "proof", "verification":
			return EvidenceLevelProtectedRead
		case "baseline", "supporting":
			level = EvidenceLevelDifferential
		}
	}
	return level
}

// SetFindingEvidenceLevel records the level computed for a finding.
func (d *DB) SetFindingEvidenceLevel(ctx context.Context, findingID int64, level int) error {
	if !ValidEvidenceLevel(level) {
		return fmt.Errorf("nivel de evidencia inválido: %d", level)
	}
	_, err := d.ExecContext(ctx, `UPDATE findings SET evidence_level=$1 WHERE id=$2`, level, findingID)
	return err
}

// EvidenceLevelOf returns the stored level of a finding.
func (d *DB) EvidenceLevelOf(ctx context.Context, findingID int64) (int, error) {
	var level int
	err := d.QueryRowContext(ctx, `SELECT evidence_level FROM findings WHERE id=$1`, findingID).Scan(&level)
	return level, err
}

// ConfirmRequiresEvidenceLevel is the level half of the confirmation rule: a
// finding may only be confirmed when a protected resource was actually read.
func ConfirmRequiresEvidenceLevel(level int) error {
	if level >= EvidenceLevelProtectedRead {
		return nil
	}
	return fmt.Errorf("no se puede marcar el hallazgo como confirmed: nivel de evidencia %d de 4 "+
		"(se exige al menos 3: recurso protegido leído con la petición capturada). "+
		"Vincula el tráfico que lo demuestra y vuelve a intentarlo", level)
}
