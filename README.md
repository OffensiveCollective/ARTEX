<div align="center">

# ARTEX

AI Autonomous Penetration Testing System (Go Backend + Next.js Frontend)

<p>
  <a href="https://www.chainreactors.ai" target="_blank" rel="noopener noreferrer">
    <img src="screenshots/chainreactors.png" alt="ChainReactors" height="45" />
  </a>
</p>

<p>
  <strong>Live Demo:</strong> <a href="https://artex-demo-ruoji6.vercel.app/" target="_blank" rel="noopener noreferrer">https://artex-demo-ruoji6.vercel.app/</a>
</p>

<p>
  <a href="README.md"><strong>English</strong></a> |
  <a href="README.es.md"><strong>Español</strong></a> |
  <a href="README.pt.md"><strong>Português</strong></a> |
  <a href="README.zh.md"><strong>中文</strong></a>
</p>

</div>

---

This repository ([RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)) is forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preserving the original commit history and AGPL-3.0 license, now maintained by [ChainReactors](https://www.chainreactors.ai). Release packages are available from this repository's Releases, and Docker images [ruoji6/artex](https://hub.docker.com/r/ruoji6/artex) are built and published by GitHub Actions.

---

## Credits

Mist Security Team · Mingxi · wowo

---

## Screenshots

> Full interactive demo at [Live Demo](https://artex-demo-ruoji6.vercel.app/).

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

> Requires a <strong>PostgreSQL</strong> database; exploration requires an <strong>LLM</strong> configuration (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, also configurable via UI).

### Option 1: One-click Install Script (Recommended)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
./install.sh
```

The script will: detect / auto-install Docker, then let you choose <strong>Full Docker</strong> or <strong>Local Build and Run</strong>:

- <strong>Full Docker</strong>: Set a Postgres password (or press Enter for random), auto-generate `.env`, run `docker compose up -d`.
- <strong>Local Run</strong>: Choose database (connect existing or spin up with Docker), generate `config.json`, compile embedded single binary with `go`, launch.

After installation, open <strong>http://localhost:8787</strong> (first visit goes to `/setup` to set the admin password).

### Option 2: Docker Compose (Manual)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
cp .env.example .env          # Fill in POSTGRES_PASSWORD, optionally ANTHROPIC_API_KEY
docker compose up -d          # Pulls ruoji6/artex image + postgres
# http://localhost:8787
```

The image includes common tools (ripgrep/curl/vim/npm/nmap); `./skills` and `./data` are bind-mounted for persistence.

### Option 3: Download Pre-compiled Binary (Releases)

Download the zip for your platform from [Releases](https://github.com/RuoJi6/ARTEX/releases), extract to get `artex` + `start.sh` (Windows: `start.bat`) + `skills/` + `config.example.json`:

```bash
cp config.example.json config.json   # Fill in database connection
./start.sh                           # http://localhost:8787
```

### Option 4: Build from Source

```bash
# 1) Frontend static export
cd web && npm ci && npm run build:static && cd ..
# 2) Create embed directory
mkdir -p server/webui/dist
# 3) Copy static output
cp -r web/out/. server/webui/dist
# 4) Build (use -tags embedui to embed frontend)
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### Option 5: Cross-platform Release Build

```bash
./build.sh --release
# Output: dist/artex-0.3.3-*.zip
```

---

## Configuration

<strong>Database</strong> (`config.json`, or override with `ARTEX_PG_DSN` env var):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong>: `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), also configurable in the UI under "LLM Configuration".
Optional: `ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` / `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY`.

<strong>Concurrency</strong>: The number of work agents per task is configurable in System Settings (default: 3).

<strong>Common parameters</strong>: `./start.sh -addr :8787 -proxy :8788` (`-addr` for frontend+API, `-proxy` for traffic recording proxy).

---

## Update & Upgrade

> Upgrades only replace the binary, not data: Postgres volume `pgdata`, `./data` (jwt.key / SQLite etc.), and `./skills` are all preserved. <strong>Database migration is automatic</strong> — `artex` runs `schema.sql` idempotently on every startup.

### Option 1: One-click Update via UI (Recommended)

In <strong>System Settings</strong> page (sidebar → `/system/settings`), the <strong>Version & Update</strong> card lets you check and install new versions without logging into the server.

### Option 2: Update Script

```bash
cd ARTEX
./update.sh
```

### Option 3: Docker Compose (Manual)

```bash
cd ARTEX
git pull
docker compose pull artex
docker compose up -d artex
docker image prune -f
```

---

## Backup & Migration

In <strong>System Settings → System & Account → Backup & Migration</strong>:

- <strong>Download Backup</strong>: Generates a single `artex-backup-<timestamp>.tar.zst` file. Includes all PostgreSQL business tables, data directory, and skills directory.
- <strong>Restore from Backup</strong>: Install ARTEX on a new machine, log in, upload the backup file. The server unpacks, validates, and restarts.

---

## Development

```bash
./dev.sh    # Backend(:8787) + Traffic proxy(:8788) + Frontend next dev(:5173)
```

- Backend: `go run ./cmd/artex` (without `-tags embedui`, frontend is not embedded)
- Frontend: `cd web && npm run dev` (`/api` reverse-proxies to backend, with hot reload)
- Tests: `go test ./...`
- Mock preview (no backend): `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## System Architecture

ARTEX is an <strong>LLM multi-agent driven autonomous penetration testing system</strong>: Go monolithic backend (embedded Next.js frontend) + PostgreSQL. Agent capabilities are provided by the [`norma`](https://github.com/Autumn-27/norma) SDK. The core is a <strong>dual-graph architecture</strong> with two autonomy mechanisms: <strong>inter-worker process-level information exchange</strong> and <strong>planner multi-round shared todolist for stable attack chains</strong>.

### Dual-Graph Architecture: Exploration Graph + Asset Graph

- <strong>Asset Graph (global, shared)</strong>: A single source of truth for assets across all tasks. Nodes are `root_domain / subdomain / ip / service / app / endpoint`, associated with companies.
- <strong>Exploration Graph (per-task, independent)</strong>: The thinking and progress process of a single task. Nodes are `goal / intent / fact / finding / hint`, connected by edges like `spawns / derived_from / yields / proves` to form a lineage chain.
- <strong>Connected via anchors</strong>: `exploration_anchors(node_id, asset_id)` links intents/facts/findings to specific assets.

### Engine & Intent Lifecycle

The engine is <strong>event-driven</strong>: any graph change wakes the planner, which dispatches intents, workers claim and execute them, writing results back to both graphs — until the goal is proven (`prove_goal`).

### Inter-worker Process-Level Information Exchange

Workers can search across other workers' execution traces within the same task using `search_all_worker_traces(q)` and `get_worker_trace(intent_id, step_ids)`, enabling information flow between workers without breaking boundaries.

### Planner Multi-Round Shared Todolist

The planner maintains a <strong>per-task, cross-wakeup shared todolist</strong> that records a serial exploitation chain once, then dispatches intents step-by-step across multiple wakeups as dependencies are satisfied.

---

## Community

Follow the WeChat official account <strong>SecSentry</strong> to join the discussion group.

<div align="center">

<img src="screenshots/wx.png" alt="WeChat SecSentry" width="480" />

</div>

---
## References

https://github.com/oritera/Cairn

---

## License & Disclaimer

This project is forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preserving the original commit history and upstream copyright, now maintained by [ChainReactors](https://www.chainreactors.ai). Licensed under <strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> for personal study and educational research. See [LICENSE](LICENSE) for full terms.

<strong>Commercial use</strong>: For commercial or closed-source use without AGPL-3.0 obligations, contact [business@chainreactors.ai](mailto:business@chainreactors.ai).

<strong>ARTEX (forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)), maintained by [ChainReactors](https://www.chainreactors.ai)</strong>

> ARTEX is intended solely for personal learning, code research, and local technical validation. It must not be used to launch actual tests against any online system or website.
