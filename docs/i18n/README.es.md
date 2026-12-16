<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=200&section=header&text=ARTEX&fontSize=70&fontColor=ffffff&animation=twinkling" width="100%" alt="header banner"/>

<p align="center"><strong>Sistema autónomo de pentesting con IA</strong><br/>Backend en Go · Frontend Next.js · PostgreSQL</p>

<p align="center">
  <a href="../../README.md"><img src="https://img.shields.io/badge/English-0f0c29?style=for-the-badge" alt="English"/></a>
  <a href="README.es.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-0f0c29?style=for-the-badge" alt="Espanol"/></a>
  <a href="README.pt.md"><img src="https://img.shields.io/badge/Portugu%C3%AAs-0f0c29?style=for-the-badge" alt="Portugues"/></a>
  <a href="README.zh.md"><img src="https://img.shields.io/badge/%E4%B8%AD%E6%96%87-0f0c29?style=for-the-badge" alt="Chinese"/></a>
</p>

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&logo=protonmail&logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub"/></a>
</p>

---

> **Aviso de fork** — ARTEX Reloaded es un fork modificado de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Los avisos de copyright y licencia originales se conservan en [LICENSE](LICENSE) según exige la licencia. Modificado y mantenido por OffensiveCollective desde el 2026-12-01.

---

## Demo en vivo

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Probar%20la%20demo-En%20vivo-00c853?style=for-the-badge" alt="Demo"/></a>

---

## Capturas

<table>
<tr>
<td width="50%" align="center"><strong>Panel</strong><br/>(Resumen / Tokens / Actividad)</td>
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
<td colspan="2" align="center"><strong>Grafo de cobertura de activos</strong><br/>(Layout de fuerzas)</td>
</tr>
<tr>
<td colspan="2"><img src="../../screenshots/assets_test.png" alt="Cobertura" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Grabación de tráfico</strong></td>
<td width="50%" align="center"><strong>Diálogo humano en el bucle</strong></td>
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
<td width="50%" align="center"><strong>Logs del backend</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/intercept.png" alt="Interceptación" width="100%"/></td>
<td><img src="../../screenshots/logs.png" alt="Logs" width="100%"/></td>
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

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&logo=protonmail&logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub"/></a>
</p>

---

## Licencia

<strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> — consulta [LICENSE](LICENSE) para el texto completo, incluido el aviso de copyright original del upstream, que este fork conserva según exige la licencia.

> **Aviso de fork** — ARTEX Reloaded es un fork modificado de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Los avisos de copyright y licencia originales se conservan en [LICENSE](LICENSE) según exige la licencia. Modificado y mantenido por OffensiveCollective desde el 2026-12-01.

> ARTEX Reloaded está destinado únicamente a pruebas de seguridad autorizadas, estudio personal y validación técnica local. No lo uses contra sistemas que no sean tuyos o para los que no tengas permiso escrito.
>
> **Additional restrictions (English).** The [full notice](../../README_EN.md#prohibited-conduct) expressly prohibits testing live systems even with authorization. See the [original wording in RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). This summary grants no exception.

<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=120&section=footer" width="100%" alt="footer banner"/>