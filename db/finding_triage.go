package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Finding triage states an agent may set (spec 002). The full triage vocabulary is
// wider — resolved, fixed, risk_accepted — but those describe remediation decided by
// a human, not a verdict an agent can reach from evidence.
var agentTriageStatuses = map[string]bool{
	FindingConfirmed:     true,
	FindingFalsePositive: true,
	FindingDuplicate:     true,
	FindingIgnored:       true,
}

// ValidateTriageRequest is the single place that decides whether a triage request is
// acceptable. It is pure so the rules can be tested without a database.
func ValidateTriageRequest(status, reason string) error {
	status = strings.TrimSpace(status)
	if !agentTriageStatuses[status] {
		return fmt.Errorf("estado %q no permitido: usa confirmed, false_positive, duplicate o ignored", status)
	}
	if len(strings.TrimSpace(reason)) < 40 {
		return errors.New("el motivo del triaje debe explicar la evidencia (mínimo 40 caracteres)")
	}
	return nil
}

// FindingTriageResult describes what a triage call did, so the caller can answer
// "nothing to do" instead of pretending it classified something again.
type FindingTriageResult struct {
	FindingID  int64  `json:"finding_id"`
	FromStatus string `json:"from_status"`
	ToStatus   string `json:"to_status"`
	Changed    bool   `json:"changed"`
	TaskID     *int64 `json:"task_id,omitempty"`
}

// SetFindingTriage applies a validated triage decision and records who made it and
// why. Repeating the same decision is a no-op (idempotent) and writes no event.
func (d *DB) SetFindingTriage(ctx context.Context, findingID int64, status, actor, reason string) (FindingTriageResult, error) {
	var out FindingTriageResult
	status = strings.TrimSpace(status)
	if err := ValidateTriageRequest(status, reason); err != nil {
		return out, err
	}
	var current string
	var taskID *int64
	if err := d.QueryRowContext(ctx, `SELECT COALESCE(status,''), task_id FROM findings WHERE id=$1`, findingID).Scan(&current, &taskID); err != nil {
		return out, err
	}
	out = FindingTriageResult{FindingID: findingID, FromStatus: current, ToStatus: status, TaskID: taskID}
	// Spec 004: confirmation also requires that a protected resource was actually
	// read, which is what evidence_level >= 3 encodes. The traffic gate above and
	// this one disagree only if a binding was added with the wrong role.
	if status == FindingConfirmed {
		level, err := d.EvidenceLevelOf(ctx, findingID)
		if err != nil {
			return out, err
		}
		if err := ConfirmRequiresEvidenceLevel(level); err != nil {
			return out, err
		}
	}
	// Spec 005: "confirmed" means the defect is demonstrated, and demonstration is
	// captured traffic — not the confidence of the model that wrote the report.
	if status == FindingConfirmed {
		hasProof, err := d.HasProofTraffic(ctx, findingID)
		if err != nil {
			return out, err
		}
		if err := ConfirmRequiresTraffic(hasProof); err != nil {
			return out, err
		}
	}
	if current == status {
		return out, nil
	}
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return out, err
	}
	defer tx.Rollback() //nolint:errcheck
	if _, err := tx.ExecContext(ctx, `UPDATE findings SET status=$1, remark=$2 WHERE id=$3`, status, strings.TrimSpace(reason), findingID); err != nil {
		return out, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO finding_triage_events (finding_id, task_id, actor, from_status, to_status, reason)
		VALUES ($1,$2,$3,$4,$5,$6)`, findingID, taskID, actor, current, status, strings.TrimSpace(reason)); err != nil {
		return out, err
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}
	out.Changed = true
	return out, nil
}
