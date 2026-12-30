# Feature 006 — Asset coverage and untested backlog

## Problema
La tarea 40 registró **7 assets con 188 hechos** frente a 155 assets / 274 hechos de la 39. La pestaña *Asset coverage* no refleja el trabajo y el planner no sabe qué queda sin probar.

## Referencia upstream
- `cskwork/scopeweaver` → `db/task_scope.go`: `task_scope` (company/root_domain/subdomain/ip/cidr/keyword, `source=auto|agent|manual`), `Coverage{denominator, by_type, pct}`, `ListUntestedAssets` y `BuildCoverageGraph`.
- `AntiFox-AI/antifox` → `server/egress_scope.go`: scope aplicado como política de egress.

## Requisitos
- FR-001: `task_scope` por tarea con tipos y origen; el planner lo recibe como variable de prompt.
- FR-002: `GET /api/tasks/{id}/coverage` devuelve denominador, desglose por tipo y porcentaje.
- FR-003: `GET /api/tasks/{id}/coverage/backlog` lista activos sin ninguna prueba.
- FR-004: al cerrar una tarea, `prove_goal` avisa si quedan activos en backlog por encima de un umbral configurable.

## Tests primero
- `TestCoverageCountsByType`, `TestBacklogExcludesTested`, `TestCoverageIgnoresOutOfScope`.

## Riesgo
Modelo nuevo → mantener el cálculo en SQL y no tocar la escritura de assets existente.
