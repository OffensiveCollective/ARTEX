# ARTEX

<p align="center"><strong>Sistema autónomo de pruebas de penetración con IA</strong><br/>Backend en Go · Frontend en Next.js · PostgreSQL</p>

<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.pt.md">Português</a> ·
  <a href="README.zh.md">中文</a>
</p>

> **Solicitudes privadas.** Antes de usar los enlaces de la comunidad, consulta cómo [corregir datos personales](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [informar de una conducta inapropiada](../../CODE_OF_CONDUCT.md#reporting) o [comunicar un problema de seguridad](../../SECURITY.md#reporting-a-vulnerability). Evita publicar nombres o información sensible.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">Correo electrónico</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
</p>

---

> **Aviso sobre la bifurcación** — ARTEX Reloaded es una versión modificada de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). OffensiveCollective la modifica y mantiene desde el 1 de diciembre de 2026. Consulta [FORK.md](../../FORK.md) para identificar la revisión de origen y [LICENSE](../../LICENSE) para leer la licencia.

---

## Versión

OffensiveCollective inició su propia serie de versiones el 9 de diciembre de 2026 con [1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0).
El [registro de la bifurcación](../../FORK.md) identifica como base RuoJi6/ARTEX v0.3.39 ([`74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13)).

La siguiente versión, [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1), se publicó el 10 de diciembre de 2026 a partir del commit [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5).
Consulta el [historial de versiones](https://github.com/OffensiveCollective/ARTEX/releases) para ver las fechas de publicación y los nombres exactos de las etiquetas.

---

## Demostración en vivo

<a href="https://t.me/Artex_Reloaded">Demostración en vivo</a>

---

## Capturas de pantalla

Las 13 capturas originales que aparecen a continuación muestran la interfaz en chino simplificado.

<table>
<tr>
<td width="50%" align="center"><strong>Panel</strong><br/>(Resumen / Consumo de tokens / Flujo de actividad)</td>
<td width="50%" align="center"><strong>Lista de tareas</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/dashboard.png" alt="Panel" width="100%"/></td>
<td><img src="../../screenshots/tasks.png" alt="Tareas" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Ejecución de tarea</strong><br/>(Sesiones / Llamadas a herramientas)</td>
<td width="50%" align="center"><strong>Cadena de exploración</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/sessions.png" alt="Ejecución" width="100%"/></td>
<td><img src="../../screenshots/graph.png" alt="Grafo" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Hallazgos</strong></td>
<td width="50%" align="center"><strong>Activos</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/findings.png" alt="Hallazgos" width="100%"/></td>
<td><img src="../../screenshots/assets.png" alt="Activos" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>Grafo de cobertura de activos</strong><br/>(Distribución por fuerzas)</td>
</tr>
<tr>
<td colspan="2"><img src="../../screenshots/assets_test.png" alt="Cobertura de activos" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Grabación de tráfico</strong></td>
<td width="50%" align="center"><strong>Diálogo con intervención humana</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/traffic.png" alt="Tráfico" width="100%"/></td>
<td><img src="../../screenshots/chat.png" alt="Chat" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gestión de agentes</strong></td>
<td width="50%" align="center"><strong>Configuración de LLM</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/agents.png" alt="Agentes" width="100%"/></td>
<td><img src="../../screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Aprobación de interceptación</strong></td>
<td width="50%" align="center"><strong>Registros del backend</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/intercept.png" alt="Interceptación" width="100%"/></td>
<td><img src="../../screenshots/logs.png" alt="Registros" width="100%"/></td>
</tr>
</table>

---

## Instalación

> Requiere <strong>PostgreSQL</strong>. La exploración necesita un <strong>LLM</strong> (`ANTHROPIC_API_KEY` o `OPENAI_API_KEY`, también configurable desde la interfaz).

### Opción 1 — Instalación con un clic (recomendada)

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
./install.sh
```

El script detecta o instala Docker y ofrece <strong>Docker completo</strong> o <strong>Compilación local</strong>:

- <strong>Docker completo</strong>: contraseña de Postgres (Enter = aleatoria), genera `.env` y ejecuta `docker compose up -d`.
- <strong>Compilación local</strong>: elige base de datos, genera `config.json`, compila el binario embebido con `go` y arranca.

Después abre <strong>http://localhost:8787</strong>; la primera visita va a `/setup` para crear la contraseña de administrador.

### Opción 2 — Docker Compose

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
cp .env.example .env          # POSTGRES_PASSWORD, opcionalmente ANTHROPIC_API_KEY
docker compose up -d
# http://localhost:8787
```

La imagen incluye herramientas habituales (ripgrep, curl, vim, npm, nmap); `./skills` y `./data` se montan como volúmenes.

### Opción 3 — Binario precompilado

Descarga el zip de tu plataforma desde [Releases](https://github.com/OffensiveCollective/ARTEX/releases), descomprime y ejecuta:

```bash
cp config.example.json config.json   # conexión a la base de datos
./start.sh                           # http://localhost:8787
```

### Opción 4 — Compilar desde el código fuente

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist
cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

---

## Configuración

<strong>Base de datos</strong> — `config.json` o `ARTEX_PG_DSN`:

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "tupass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong> — `export ANTHROPIC_API_KEY=sk-...` (o `OPENAI_API_KEY`), o configúralo en la interfaz.
Opcional: `ARTEX_LLM_PROVIDER`, `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`.

<strong>Concurrencia</strong> — agentes de trabajo por tarea, en Ajustes del sistema (por defecto 3).

<strong>Puertos</strong> — `./start.sh -addr :8787 -proxy :8788`.

---

## Actualización

> Las actualizaciones sustituyen solo el binario. Se conservan `pgdata` de Postgres, `./data` y `./skills`. La migración del esquema es automática en cada arranque.

```bash
cd ARTEX && ./update.sh
```

O desde <strong>Ajustes del sistema → Versión y actualización</strong> en la interfaz.

---

## Copia de seguridad y migración

<strong>Ajustes del sistema → Sistema y cuenta → Copia de seguridad y migración</strong>:

- <strong>Descargar</strong> — un único `artex-backup-<timestamp>.tar.zst` con todas las tablas de negocio, `data/` y `skills/`.
- <strong>Restaurar</strong> — instala en un host nuevo, inicia sesión y sube el archivo; el servidor lo descomprime, valida y reinicia.

---

## Desarrollo

```bash
./dev.sh    # backend :8787 + proxy de tráfico :8788 + frontend :5173
```

- Backend: `go run ./cmd/artex` (sin `-tags embedui` el frontend no se embebe)
- Frontend: `cd web && npm run dev`
- Tests: `go test ./...`
- Vista previa con datos falsos: `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Arquitectura

ARTEX Reloaded es un <strong>sistema autónomo de pentesting multiagente con LLM</strong>: backend monolítico en Go con frontend Next.js embebido, sobre PostgreSQL. Las capacidades del agente vienen del SDK `norma`. El núcleo es un <strong>diseño de doble grafo</strong> con dos mecanismos de autonomía: <strong>intercambio de información a nivel de proceso entre workers</strong> y un <strong>todolist compartido multironda del planner</strong> para cadenas de ataque estables.

### Doble grafo — exploración y activos

- <strong>Grafo de activos</strong> (global, compartido): fuente única de verdad entre tareas. Nodos `root_domain / subdomain / ip / service / app / endpoint`, agrupados por empresa.
- <strong>Grafo de exploración</strong> (por tarea): el rastro de razonamiento de una tarea. Nodos `goal / intent / fact / finding / hint`, unidos por aristas como `spawns / derived_from / yields / proves`.
- <strong>Anclas</strong> que unen ambos: `exploration_anchors(node_id, asset_id)`.

### Motor y ciclo de vida de los intents

Orientado a eventos: cualquier cambio en el grafo despierta al planner, que despacha intents; los workers los reclaman y ejecutan, escribiendo resultados en ambos grafos hasta que el objetivo queda probado (`prove_goal`).

### Intercambio de información entre workers

Los workers consultan las trazas de los demás dentro de una tarea mediante `search_all_worker_traces(q)` y `get_worker_trace(intent_id, step_ids)`.

### Todolist multironda del planner

El planner mantiene un todolist por tarea y entre despertares: una cadena de explotación serial registrada una vez y despachada paso a paso conforme se resuelven las dependencias.

---

## Comunidad

Consulta la [guía de la comunidad](community/README.es.md) para corregir la documentación o indicar cómo quieres que se reconozca tu contribución.

Para [corregir datos personales](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [informar de una conducta inapropiada](../../CODE_OF_CONDUCT.md#reporting) o [comunicar un problema de seguridad](../../SECURITY.md#reporting-a-vulnerability), usa el canal privado correspondiente. Evita publicar nombres o información sensible.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">Correo electrónico</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
</p>

[Documentación del proyecto](../README.md) · [Cómo contribuir](../../CONTRIBUTING.md) · [Registro de cambios](../../CHANGELOG.md)

---

## Licencia

El archivo [LICENSE](../../LICENSE) contiene la GNU Affero General Public License v3.0. La [línea de derechos de autor del encabezado](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5) menciona a la Free Software Foundation. Para consultar la atribución del proyecto, lee el [aviso del repositorio de origen](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729) y [FORK.md](../../FORK.md).

> **Aviso sobre la bifurcación** — ARTEX Reloaded es una versión modificada de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). OffensiveCollective la modifica y mantiene desde el 1 de diciembre de 2026.

> ARTEX Reloaded está destinado únicamente a pruebas de seguridad autorizadas, estudio personal y validación técnica local. No lo uses contra sistemas que no sean tuyos o para los que no tengas permiso escrito.
>
> **Restricciones adicionales (en inglés).** El [aviso completo](../../README_EN.md#prohibited-conduct) prohíbe expresamente realizar pruebas en sistemas en funcionamiento, incluso con autorización. Consulta el [texto original de RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). Este resumen no concede excepciones.