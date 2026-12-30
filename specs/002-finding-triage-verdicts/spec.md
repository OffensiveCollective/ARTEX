# Feature 002 — Finding triage verdicts

## Problema
Ningún agente mueve un finding fuera de `pending`. En las tareas 39 y 40 los **6 findings** (incluido un falso positivo declarado por el operador) quedaron en `pending`; el verificador solo emite veredictos de deduplicación (`independent`/`merged`). El operador tiene que reclasificar a mano por `PATCH /api/exploration/findings/{id}`.

## Evidencia
- `server/finding_case_reviews.go`: schema del tool con `enum: [independent, merged]`.
- `db/findings.go`: existen `confirmed/false_positive/duplicate/...` y `SetFindingStatus`, pero no los escribe ningún agente.
- Producción: 6/6 findings en `pending` tras ~14 h de trabajo.

## Referencia upstream
- `wpsec/ARTEX-Pro` → `agent/finding_candidates.go`: `review_finding_candidate` con `action=accept|merge|reject` y `reason=false_positive|insufficient_evidence|out_of_scope|needs_rework` (solo planner).
- `cskwork/scopeweaver` → 9 estados + `SetFindingStatusWithNotify` + avance automático a `fixed` al concluir retest.

## Requisitos
- FR-001: tool nuevo `set_finding_triage(finding_id, status, reason)` disponible **solo** para `verificador` y `reporter`.
- FR-002: `status` limitado a `confirmed|false_positive|duplicate|ignored`; `reason` obligatorio (≥40 caracteres) y persistido en `findings.remark`.
- FR-003: rechazar el cambio si el finding está en una tarea terminal o si el estado ya es el pedido (idempotente, sin error).
- FR-004: cada cambio se registra en `finding_case_events` (actor, de, a, motivo, timestamp).
- FR-005: el informe existente NO se borra al marcar `false_positive`.

## Tests primero
- `TestFindingTriageSetsStatusAndRemark`: pending→confirmed escribe estado y remark.
- `TestFindingTriageRejectsShortReason`: reason < 40 → error, estado intacto.
- `TestFindingTriageIsIdempotent`: mismo estado dos veces → no falla, no duplica evento.
- `TestFindingTriageWritesAuditEvent`: existe fila en `finding_case_events`.

## No objetivos
Cambiar el flujo de carpetas/casos (`complete_finding_case_review`) ni el enum de deduplicación.

## Riesgos
Que el verificador marque `confirmed` sin evidencia → mitigado por FR-002/FR-004 y por la feature 004 (POE).

## Tareas
- [ ] T1 migración `finding_case_events` si falta
- [ ] T2 tool + registro y control de acceso
- [ ] T3 persistencia + auditoría
- [ ] T4 tests
- [ ] T5 prompt del verificador: usar el tool en cada revisión
