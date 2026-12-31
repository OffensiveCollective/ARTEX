package server

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
	actool "github.com/Autumn-27/norma/tool"
)

// toolSetFindingTriage lets the verification agent close the loop on a finding.
//
// Before this, findings stayed in 'pending' forever: the only tool the review
// agent had (complete_finding_case_review) decides whether two findings share a
// root cause, not whether a finding is real. An operator had to reclassify every
// record by hand, including the ones the agent had already judged.
//
// Two deliberate limits:
//   - the agent may only choose confirmed / false_positive / duplicate / ignored.
//     resolved / fixed / risk_accepted describe remediation decided by a human, so
//     an agent cannot claim a bug is fixed.
//   - a reason of at least 40 characters is mandatory and is stored both as the
//     finding remark and as an audit event, so every classification is traceable.
func (s *Server) toolSetFindingTriage() actool.CoreTool {
	return wrTool("set_finding_triage",
		"Emitir el veredicto de revisión de un hallazgo ya registrado: confirmed (es un problema real y está demostrado), false_positive (el comportamiento observado no es explotable o la evidencia no lo sostiene), duplicate (mismo defecto que otro hallazgo), ignored (fuera de alcance o sin valor). Exige un motivo de al menos 40 caracteres que cite la evidencia concreta. Repetir el mismo veredicto no hace nada. No sirve para marcar un hallazgo como arreglado: eso lo decide una persona.",
		objSchema(map[string]any{
			"finding_id": idParam("ID de la ficha independiente del hallazgo (no el ID del nodo de exploración)"),
			"status":     map[string]any{"type": "string", "enum": []string{db.FindingConfirmed, db.FindingFalsePositive, db.FindingDuplicate, db.FindingIgnored}},
			"reason":     strParam("Motivo del veredicto citando la evidencia concreta (mínimo 40 caracteres)"),
		}, "finding_id", "status", "reason"),
		func(ctx context.Context, raw json.RawMessage) (actool.Result, error) {
			var a struct {
				FindingID json.RawMessage `json:"finding_id"`
				Status    string          `json:"status"`
				Reason    string          `json:"reason"`
			}
			_ = json.Unmarshal(raw, &a)
			id := parseProfileID(a.FindingID)
			if id <= 0 {
				return actool.Errorf("finding_id inválido"), nil
			}
			if err := db.ValidateTriageRequest(a.Status, a.Reason); err != nil {
				return actool.Errorf(err.Error()), nil
			}
			res, err := s.m.pg.SetFindingTriage(ctx, id, a.Status, s.triageActor(ctx), a.Reason)
			if err != nil {
				return actool.Errorf(err.Error()), nil
			}
			if !res.Changed {
				return actool.Text("sin cambios: el hallazgo #" + i64s(res.FindingID) + " ya estaba en estado " + res.ToStatus), nil
			}
			out, _ := json.Marshal(res)
			return actool.Text(string(out)), nil
		})
}

// triageActor names who classified the finding: the agent key of the conversation
// that issued the tool call. Without a conversation (tests, direct calls) the audit
// records "agent" rather than inventing an identity.
func (s *Server) triageActor(ctx context.Context) string {
	conv := intercept.ConvIDFromContext(ctx)
	if conv == 0 {
		return "agent"
	}
	var key string
	if err := s.m.pg.QueryRow(`SELECT COALESCE(agent_key,'') FROM conversations WHERE id=$1`, conv).Scan(&key); err != nil {
		return "agent"
	}
	if strings.TrimSpace(key) == "" {
		return "agent"
	}
	return key
}
