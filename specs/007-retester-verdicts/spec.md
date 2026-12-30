# Feature 007 — Retester with explicit verdicts

## Problema
`finding_retests` tiene **1 registro** en todo el panel: los findings no se re-verifican nunca, así que no hay forma de saber si un hallazgo sigue vivo ni de cerrar el ciclo tras un fix.

## Referencia upstream
- `cskwork/scopeweaver` → `agent/retester.go`: veredicto obligatorio `reproduced|fixed|inconclusive` con umbrales explícitos ("un fallo de petición o ausencia de match no prueban un fix") y contrato de no fabricar cuerpos de evidencia.
- `RuoJi6/ARTEX` → retests como conversaciones independientes con `FailPendingRetestForConversation` y reconciliación al reiniciar.

## Requisitos
- FR-001: `POST /api/exploration/findings/{id}/retests` crea un retest con intención (`reproduce|verify_fix`).
- FR-002: veredictos `reproduced|fixed|inconclusive`; sin veredicto el retest queda `failed` al cerrar la conversación.
- FR-003: `fixed` mueve el finding a `resolved`; `reproduced` mantiene `confirmed` y actualiza `evidence_version`.
- FR-004: retests pendientes se reconcilian al arrancar (no quedan `running` huérfanos).

## Tests primero
- `TestRetestRequiresVerdict`, `TestRetestFixedResolvesFinding`, `TestRetestRecoveryOnStartup`.
