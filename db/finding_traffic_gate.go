package db

import (
	"context"
	"fmt"
)

// Proof-bearing traffic roles. A finding may only be marked 'confirmed' when at
// least one of its bindings shows the defect itself: 'proof' is the request that
// triggered it, 'verification' is the reproduction run. 'baseline' (what normal
// looks like) and 'supporting' (context) document it but do not demonstrate it.
var proofTrafficRoles = map[string]bool{
	"proof":        true,
	"verification": true,
}

// HasProofTraffic reports whether a finding carries at least one binding that
// demonstrates the defect. It answers the question the verification agent kept
// answering by hand: "is this backed by captured traffic, or only by prose?"
func (d *DB) HasProofTraffic(ctx context.Context, findingID int64) (bool, error) {
	var n int
	err := d.QueryRowContext(ctx, `SELECT count(*) FROM finding_traffic_bindings
WHERE finding_id=$1 AND role IN ('proof','verification')`, findingID).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ConfirmRequiresTraffic is the rule applied wherever a finding becomes
// 'confirmed'. It is exported and pure so every entry point shares one wording and
// one decision instead of re-implementing the check.
func ConfirmRequiresTraffic(hasProof bool) error {
	if hasProof {
		return nil
	}
	return fmt.Errorf("no se puede marcar el hallazgo como confirmed: no tiene tráfico de prueba "+
		"(binding con rol proof o verification). Vincula la petición que lo demuestra con "+
		"bind_finding_traffic y vuelve a intentarlo; si el hallazgo no es HTTP, usa false_positive "+
		"o explica en el motivo por qué no aplica")
}
