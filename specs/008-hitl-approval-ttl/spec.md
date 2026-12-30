# Feature 008 — HITL approval TTL and pending summary

## Problema
`intercept_pending` acumula **338 filas `denied`** (17-nov → 29-dic). Las aprobaciones no caducan y la pestaña es ruido inmanejable.

## Referencia upstream
- `AntiFox-AI/antifox` → `intercept_rules.timeout_enabled/timeout_seconds/timeout_action` + `DecideInterceptPending(id,'timeout')`.
- `BaaRai/ARTEX` → `db/intercept_pending_summary.go`: resumen ligero para badges sin cuerpos.

## Requisitos
- FR-001: reglas de intercept con `timeout_seconds` y `timeout_action=deny|allow`.
- FR-002: job periódico que resuelve pendientes vencidos como `timeout`, no `denied`.
- FR-003: `GET /api/intercept/pending/summary` devuelve conteo por estado y edad máxima.
- FR-004: retención configurable para pendientes ya decididos (p. ej. 30 días) con purga.

## Tests primero
- `TestInterceptApprovalTimesOut`, `TestSummaryCountsByState`, `TestPurgeKeepsRecent`.
