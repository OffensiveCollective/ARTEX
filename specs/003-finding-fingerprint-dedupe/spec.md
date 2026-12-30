# Feature 003 — Finding fingerprint and insert-time dedupe

## Problema
Finding `636` y `637` son el mismo defecto (`mail.lowi.es` → `ghs.googlehosted.com`, mismo `vulnclass`, mismo asset 16692) creados con 41 min de diferencia. La deduplicación existe pero ocurre **después** (reporter), no en el alta.

## Referencia upstream
- `failsafe-security/artex` → `agent/finding_fingerprint.go`: SHA-256 determinista de clase+activo+endpoint/param, con `force` para duplicados legítimos.
- `sresarehumantoo/ARTEX-CC` → `store/findings.go`: índice único `(task_id, fingerprint)` con `merged_into`/`dismissed` y error que devuelve el duplicado con excerpt.

## Requisitos
- FR-001: `fingerprint = sha256(task_id|vulnclass|asset_ordenados|endpoint|param)`, hex truncado a 32.
- FR-002: índice único parcial `(task_id, fingerprint)` donde `merged_into IS NULL`.
- FR-003: al chocar, `add_finding` NO falla en silencio: devuelve el finding existente y un aviso al modelo ("ya registrado como #N").
- FR-004: `force=true` permite crear el duplicado (dos instancias reales del mismo bug en hosts distintos con mismo nombre).
- FR-005: backfill de los findings existentes calculando fingerprint en la migración; conflictos → `merged_into` al más antiguo.

## Tests primero
- `TestFingerprintStable`: mismos inputs → mismo hash, orden de assets indiferente.
- `TestFingerprintDiffersByAsset`: distinto asset → hash distinto.
- `TestAddFindingReturnsExistingOnFingerprintCollision`.
- `TestAddFindingForceBypassesFingerprint`.
- `TestBackfillMergesOldest`.

## Riesgos
Colisiones falsas si el endpoint no se normaliza (query strings, mayúsculas). Normalizar host a minúsculas y descartar query salvo parámetros declarados.
