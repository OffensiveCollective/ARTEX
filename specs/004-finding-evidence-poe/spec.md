# Feature 004 — Evidence levels (POE) and anti-false-positive gate

## Problema
El finding `641` (`admin/admin` en Plesk) era falso positivo: la evidencia era `POST /login_up.php` → 200 + cookie, y el worker concluyó "full administrator access" sin comprobar sesión autenticada.

## Referencia upstream
- `BaaRai/ARTEX` → `server/finding_verification.go`: `assessFindingVerification` con **nivel POE 0-4** y **cita textual verificada contra el cuerpo del tráfico vinculado**.
- `sresarehumantoo/ARTEX-CC` → `store/reopen.go`: un goal **no puede** darse por cumplido si el finding es un lead sin binding `proof`/`verification`.

## Requisitos
- FR-001: columna `findings.evidence_level` (0-4), calculada al registrar y recalculada por el verificador.
- FR-002: niveles: 0 sin prueba, 1 respuesta anómala, 2 diferencia de comportamiento reproducible, 3 recurso protegido leído, 4 impacto demostrado.
- FR-003: `report_finding` **exige** `evidence_level >= 3` para credenciales por defecto y para cualquier `vulnclass` de acceso; si no, se registra como `lead` y no como finding.
- FR-004: `prove_goal` rechaza objetivos sustentados solo por findings `evidence_level < 3`.
- FR-005: un finding marcado `false_positive` no puede volver a `confirmed` sin evidencia nueva (versionado por `evidence_version`).

## Tests primero
- `TestEvidenceLevelPleskCase` (fixture: 200 + cookie sin sesión) → nivel 1, no finding.
- `TestProveGoalRejectsLowEvidence`.
- `TestFalsePositiveRequiresNewEvidenceVersion`.

## Riesgo
Frenar hallazgos legítimos → el nivel `lead` mantiene el dato y el planner puede profundizar en vez de perderlo.
