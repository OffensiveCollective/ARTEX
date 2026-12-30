# Feature 010 — deterministic test isolation

## Problema

Toda la suite comparte **una sola** base de datos PostgreSQL (`ARTEX_PG_DSN`) y los paquetes corren en paralelo. Varias pruebas asumen una base virgen y no son idempotentes, así que el resultado depende de **quién escribió antes**, no del código:

- `db: TestCompanyScopeAttribution` → **pasa** con la base vacía y **falla** en la segunda ejecución sobre la misma base ("pre-scope asset should be unattributed, got 93").
- `agent: TestGraphOverviewExpandsAssociatedCompanyScope` → falla cuando otro paquete ya creó `companies`/`assets`.
- `db: TestUpsertHTTPService`, `server: TestProxyPoolClearedRuntimeForwarderFallsBackToDirect` → mismo patrón.
- `agent` registró además `[tools] boom panic: nil map write` durante la ejecución, coherente con estado compartido entre pruebas.

Evidencia reproducida en el laboratorio local (`artex-lab`, mismas imágenes que CI: Go 1.26.10 + PostgreSQL 16.16). Con base limpia y `-p 1`, la suite queda verde salvo `TestCaptureApprovalLifecycle`, que ya está en el baseline de fallos conocidos.

## Recurso aplicado mientras tanto

`ci/test: serialize package execution` — `go test ./... -race -count=1 -p 1`. No elimina la causa, pero evita que el resultado dependa del orden y devuelve una señal fiable.

## Requisitos

- FR-001: cada paquete de pruebas obtiene **su propia base de datos** (`artex_test_<pkg>`) derivada de una plantilla con el esquema ya migrado.
- FR-002: la creación es idempotente y barata (crear desde `template0`/`template1` precargada, no re-migrar por paquete).
- FR-003: `ARTEX_PG_DSN` sigue siendo la entrada; si no hay permisos de `CREATEDB`, el helper cae a un **esquema** por paquete (`search_path`) en lugar de fallar.
- FR-004: al terminar, la base del paquete se elimina (o se marca para reciclado) para no acumular cientos de bases.
- FR-005: ninguna prueba puede depender de filas creadas por otra: si un test necesita estado, lo crea.

## Tests primero

- `TestIsolationHelperCreatesPerPackageDatabase`: dos paquetes reciben bases distintas.
- `TestIsolationHelperFallsBackToSchemaWhenCreateDatabaseIsDenied`.
- `TestCompanyScopeAttributionIsIdempotent`: ejecutarla dos veces seguidas debe pasar (hoy no lo hace).
- `TestSuiteRunsInParallelAgain`: con aislamiento, `-p` por defecto (paralelo) vuelve a ser seguro.

## No objetivos

Cambiar la lógica de negocio bajo prueba ni relajar el baseline de fallos conocidos.

## Riesgos

- Coste de creación de bases: mitigado con plantilla + reciclado (FR-002/FR-004).
- Entornos sin permisos de `CREATEDB`: cubierto por FR-003.

## Tareas

- [ ] T1 helper de aislamiento en un paquete compartido de pruebas
- [ ] T2 plantilla de esquema precargada
- [ ] T3 adopción en `db`, `server`, `agent`
- [ ] T4 retirar `-p 1` del CI cuando el aislamiento esté probado
- [ ] T5 limpiar del baseline los tests que dejen de fallar por esta causa
