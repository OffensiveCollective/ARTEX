<!-- fork notice -->
<p align="center">
  <sub>OffensiveCollective fork &middot; based on <a href="https://github.com/RuoJi6/ARTEX">ARTEX</a> by <strong>RuoJi6</strong> (v0.3.39) &middot; own version line from <strong>1.0.0</strong> &middot; AGPL-3.0 &middot; see <a href="FORK.md">FORK.md</a></sub>
</p>

<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=200&section=header&text=ARTEX&fontSize=70&fontColor=ffffff&animation=twinkling" width="100%" alt="header banner"/>

<p align="center"><strong>AI Autonomous Penetration Testing System</strong><br/>Go backend · Next.js frontend · PostgreSQL</p>

<p align="center">
  <a href="README.md"><img src="https://img.shields.io/badge/English-0f0c29?style=for-the-badge" alt="English"/></a>
  <a href="docs/i18n/README.es.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-0f0c29?style=for-the-badge" alt="Espanol"/></a>
  <a href="docs/i18n/README.pt.md"><img src="https://img.shields.io/badge/Portugu%C3%AAs-0f0c29?style=for-the-badge" alt="Portugues"/></a>
  <a href="docs/i18n/README.zh.md"><img src="https://img.shields.io/badge/%E4%B8%AD%E6%96%87-0f0c29?style=for-the-badge" alt="Chinese"/></a>
</p>

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&logo=protonmail&logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub"/></a>
</p>

---

> **Fork notice** — ARTEX Reloaded is a modified fork of [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Original copyright and license notices are preserved in [LICENSE](LICENSE) as required by the license. Modified and maintained by OffensiveCollective since 2026-12-01.

---

## Live Demo

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Try%20the%20Demo-Live-00c853?style=for-the-badge" alt="Live Demo"/></a>

---

## Screenshots

<table>
<tr>
<td width="50%" align="center"><strong>Dashboard</strong><br/>(Overview / Token Usage / Activity Stream)</td>
<td width="50%" align="center"><strong>Task List</strong></td>
</tr>
<tr>
<td><img src="screenshots/dashboard.png" alt="Dashboard" width="100%"/></td>
<td><img src="screenshots/tasks.png" alt="Tasks" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Task Execution</strong><br/>(Sessions / Tool Calls)</td>
<td width="50%" align="center"><strong>Exploration Chain</strong></td>
</tr>
<tr>
<td><img src="screenshots/sessions.png" alt="Execution" width="100%"/></td>
<td><img src="screenshots/graph.png" alt="Graph" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Findings</strong></td>
<td width="50%" align="center"><strong>Assets</strong></td>
</tr>
<tr>
<td><img src="screenshots/findings.png" alt="Findings" width="100%"/></td>
<td><img src="screenshots/assets.png" alt="Assets" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>Asset Coverage Graph</strong><br/>(Force-directed Layout)</td>
</tr>
<tr>
<td colspan="2"><img src="screenshots/assets_test.png" alt="Asset Coverage" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Traffic Recording</strong></td>
<td width="50%" align="center"><strong>Human-in-the-loop Dialog</strong></td>
</tr>
<tr>
<td><img src="screenshots/traffic.png" alt="Traffic" width="100%"/></td>
<td><img src="screenshots/chat.png" alt="Chat" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Agent Management</strong></td>
<td width="50%" align="center"><strong>LLM Configuration</strong></td>
</tr>
<tr>
<td><img src="screenshots/agents.png" alt="Agents" width="100%"/></td>
<td><img src="screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Intercept Approval</strong></td>
<td width="50%" align="center"><strong>Backend Logs</strong></td>
</tr>
<tr>
<td><img src="screenshots/intercept.png" alt="Intercept" width="100%"/></td>
<td><img src="screenshots/logs.png" alt="Logs" width="100%"/></td>
</tr>
</table>

---

## Installation

> Requires <strong>PostgreSQL</strong>. Exploration needs an <strong>LLM</strong> (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, also settable in the UI).

### Option 1 — One-click install (recommended)

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
./install.sh
```

The script detects / installs Docker, then offers <strong>Full Docker</strong> or <strong>Local Build</strong>:

- <strong>Full Docker</strong>: set a Postgres password (Enter = random), auto-generate `.env`, run `docker compose up -d`.
- <strong>Local Build</strong>: pick a database, generate `config.json`, compile the embedded binary with `go`, launch.

Then open <strong>http://localhost:8787</strong> — first visit goes to `/setup` to create the admin password.

### Option 2 — Docker Compose

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
cp .env.example .env          # POSTGRES_PASSWORD, optionally ANTHROPIC_API_KEY
docker compose up -d
# http://localhost:8787
```

The image ships common tooling (ripgrep, curl, vim, npm, nmap); `./skills` and `./data` are bind-mounted.

### Option 3 — Prebuilt binary

Grab the zip for your platform from [Releases](https://github.com/OffensiveCollective/ARTEX/releases), extract, then:

```bash
cp config.example.json config.json   # database connection
./start.sh                           # http://localhost:8787
```

### Option 4 — Build from source

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist
cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

---

## Configuration

<strong>Database</strong> — `config.json` or `ARTEX_PG_DSN`:

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong> — `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), or set it in the UI.
Optional: `ARTEX_LLM_PROVIDER`, `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`.

<strong>Concurrency</strong> — work agents per task, in System Settings (default 3).

<strong>Ports</strong> — `./start.sh -addr :8787 -proxy :8788`.

---

## Update

> Upgrades replace the binary only. Postgres `pgdata`, `./data` and `./skills` are preserved. Schema migration is automatic on every start.

```bash
cd ARTEX && ./update.sh
```

Or via <strong>System Settings → Version &amp; Update</strong> in the UI.

---

## Backup &amp; Migration

<strong>System Settings → System &amp; Account → Backup &amp; Migration</strong>:

- <strong>Download</strong> — single `artex-backup-<timestamp>.tar.zst` with all business tables, `data/` and `skills/`.
- <strong>Restore</strong> — install on a new host, log in, upload the archive; the server unpacks, validates and restarts.

---

## Development

```bash
./dev.sh    # backend :8787 + traffic proxy :8788 + frontend :5173
```

- Backend: `go run ./cmd/artex` (without `-tags embedui` the frontend is not embedded)
- Frontend: `cd web && npm run dev`
- Tests: `go test ./...`
- Mock preview: `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Architecture

ARTEX Reloaded is an <strong>LLM multi-agent autonomous penetration testing system</strong>: monolithic Go backend with an embedded Next.js frontend, backed by PostgreSQL. Agent capabilities come from the `norma` SDK. The core is a <strong>dual-graph design</strong> with two autonomy mechanisms: <strong>inter-worker process-level information exchange</strong> and a <strong>planner multi-round shared todolist</strong> for stable attack chains.

### Dual graph — exploration + assets

- <strong>Asset graph</strong> (global, shared): single source of truth across tasks. Nodes are `root_domain / subdomain / ip / service / app / endpoint`, grouped by company.
- <strong>Exploration graph</strong> (per task): the reasoning trail of one task. Nodes are `goal / intent / fact / finding / hint`, joined by edges such as `spawns / derived_from / yields / proves`.
- <strong>Anchors</strong> link the two: `exploration_anchors(node_id, asset_id)`.

### Engine and intent lifecycle

Event-driven: any graph change wakes the planner, which dispatches intents; workers claim and execute them and write results back to both graphs until the goal is proven (`prove_goal`).

### Inter-worker information exchange

Workers query each other's traces within a task via `search_all_worker_traces(q)` and `get_worker_trace(intent_id, step_ids)`.

### Planner multi-round todolist

The planner keeps a per-task, cross-wakeup todolist: a serial exploitation chain recorded once and dispatched step by step as dependencies clear.

---

## Community

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&logo=protonmail&logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub"/></a>
</p>

---

## License

<strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> — see [LICENSE](LICENSE) for the full text, including the original upstream copyright notice, which this fork preserves as the license requires.

> **Fork notice** — ARTEX Reloaded is a modified fork of [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Original copyright and license notices are preserved in [LICENSE](LICENSE) as required by the license. Modified and maintained by OffensiveCollective since 2026-12-01.

> ARTEX Reloaded is intended for authorised security testing, personal study and local technical validation only. Do not use it against systems you do not own or have written permission to test.

<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=120&section=footer" width="100%" alt="footer banner"/>