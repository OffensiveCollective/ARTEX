# Feature 005 — Traffic binding roles

## Problema
`finding_traffic_bindings` tiene **9 filas** para 6 findings; el verificador responde siempre "falta evidencia (bindings: [])" y ningún finding puede confirmarse.

## Referencia upstream
- `RuoJi6/ARTEX`, `BaaRai/ARTEX`, `failsafe-security/artex`, `ARTEX-Pro`: `bind_finding_traffic` con roles `baseline|proof|verification|supporting`, `evidence_version` con bloqueo `FOR UPDATE` y la regla "dominio y tiempo solo filtran, no prueban pertenencia".
- `AntiFox-AI/antifox`: vínculo automático finding↔exchange del MITM, idempotente.

## Requisitos
- FR-001: `finding_traffic_bindings.role` con los cuatro roles; por defecto `supporting`.
- FR-002: al menos un binding `proof` o `verification` es requisito para `confirmed` (coordinado con 004).
- FR-003: el capturador asocia automáticamente el exchange de la petición que originó el finding (rol `proof`), con `ON CONFLICT DO NOTHING`.
- FR-004: el worker debe ejecutar sus probes a través del proxy de captura; si no hay binding, el tool devuelve `evidence_status=not_bound` y el worker **debe** explicarlo.

## Tests primero
- `TestBindRolesPersist`, `TestConfirmedRequiresProofBinding`, `TestAutoBindIdempotent`.

## Dependencias
Se apoya en 004 (nivel de evidencia) y en la configuración de `http_proxy` del worker.
