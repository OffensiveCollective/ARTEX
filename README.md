<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=200&amp;section=header&amp;text=ARTEX&amp;fontSize=70&amp;fontColor=ffffff&amp;animation=twinkling" width="100%" alt="ARTEX"/>

<p align="center"><strong>AI Autonomous Penetration Testing System</strong><br/>Go backend · Next.js frontend · PostgreSQL</p>

<p align="center">
  <a href="README.md"><img src="https://img.shields.io/badge/English-0f0c29?style=for-the-badge" alt="English"/></a>
  <a href="docs/i18n/README.es.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-0f0c29?style=for-the-badge" alt="Español"/></a>
  <a href="docs/i18n/README.pt.md"><img src="https://img.shields.io/badge/Portugu%C3%AAs-0f0c29?style=for-the-badge" alt="Português"/></a>
  <a href="docs/i18n/README.zh.md"><img src="https://img.shields.io/badge/%E4%B8%AD%E6%96%87-0f0c29?style=for-the-badge" alt="中文"/></a>
</p>

> **Private requests.** Before using the community links below, check the instructions for [personal information corrections](CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [conduct concerns](CODE_OF_CONDUCT.md#reporting) or [security reports](SECURITY.md#reporting-a-vulnerability). Keep names and sensitive details out of public messages.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
</p>

---

> **Fork notice** — ARTEX Reloaded is a modified fork of [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). Modified and maintained by OffensiveCollective since 2026-12-01. See [FORK.md](FORK.md) for the source revision and [LICENSE](LICENSE) for the licence text.

---

## Version

![Source RuoJi6/ARTEX v0.3.39. OffensiveCollective published 1.0.0 on 9 December 2026 and v1.0.1 on 10 December 2026.](docs/i18n/community/history.en.svg)

OffensiveCollective started its own version line with [1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0) on 9 December 2026.
The [fork record](FORK.md) identifies RuoJi6/ARTEX v0.3.39 ([`74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13)) as the upstream base.

The next release, [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1), was published on 10 December 2026 at [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5).
See the [release history](https://github.com/OffensiveCollective/ARTEX/releases) for publication dates and exact tag names.

---

## Live Demo

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Try%20the%20Demo-Live-00c853?style=for-the-badge" alt="Live Demo"/></a>

---

## Screenshots

The 13 original screenshots below show the interface in Simplified Chinese.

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

> **Fresh server, ARM64?** [docs/ARM64.md](docs/ARM64.md) walks through a clean
> Ubuntu 24.04 aarch64 install end to end, with the exact requirements, ports and the
> problems you will hit (ufw closed by default, arm64-only image).

### Option 0 - Container images (fastest)

Three public images: the panel, the sandbox that runs the tools, and the gateway that gives the
sandbox its egress.

```bash
docker pull ghcr.io/offensivecollective/artex-panel:1.0.0
docker pull ghcr.io/offensivecollective/artex-sandbox:1.0.0
docker pull ghcr.io/offensivecollective/artex-gateway:1.0.0
```

The sandbox mode needs Docker with **Engine API 1.44 or newer** (Docker 25+). On older daemons the
client can still be pinned with `ARTEX_DOCKER_API_VERSION=1.43`, but the container sandbox will not
start; use `ARTEX_SANDBOX_MODE=local` instead.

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

The panel image is deliberately minimal - Go binary, curl, CA certificates, tzdata. The pentest toolchain lives in the separate sandbox image, not here: mount `./skills` and `./data` as usual and pick a sandbox mode (see <strong>Sandbox and tools</strong>).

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

### Environment reference

| Variable | Default | Purpose |
|---|---|---|
| `ARTEX_PG_DSN` | from `config.json` | PostgreSQL DSN |
| `ARTEX_SANDBOX_MODE` | `local` | `local` runs tools in the panel container, `docker` uses an ephemeral sandbox |
| `ARTEX_SANDBOX_IMAGE` | `artex-sandbox` | image used for the sandbox container |
| `ARTEX_SANDBOX_SUBNET` / `ARTEX_SANDBOX_GATEWAY` | auto | sandbox network; set explicitly when the host routes by policy |
| `ARTEX_SANDBOX_CPUS` / memory | `1` | limits per sandbox container |
| `ARTEX_SANDBOX_ALLOW_NET_RAW` | off | grants `NET_RAW` so `nmap -sS` works from a non-root sandbox |
| `ARTEX_DOCKER_API_VERSION` | `1.44` | Engine API version used against the daemon or the socket proxy |
| `ARTEX_GATEWAY_RULE_PRIO` | auto | policy-rule priority for the TUN route (auto = free slot below the host minimum) |
| `ARTEX_GATEWAY_MITM_ADDR` | - | where the gateway forwards sandbox traffic (the panel's recording proxy) |
| `ARTEX_HOST_DATA_DIR` | `./data` | host path mounted into sandbox containers |
| `ARTEX_LLM_PROVIDER` / `MODEL` / `BASE_URL` / `PROXY` | - | LLM defaults when no profile is selected in the UI |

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

### Layers at a glance

```mermaid
flowchart TB
  subgraph UI["Frontend - Next.js, embedded with go:embed"]
    W["Dashboard - Tasks - Assets - Coverage - Traffic - Sessions - Settings"]
  end
  subgraph SRV["server - Go net/http"]
    API["REST /api - JWT - SSE stream"]
    ENG["engine - dispatch loop"]
    MGR["Manager - task, engine, store lifecycle"]
  end
  subgraph AG["agents"]
    GOALS["goals - objective decomposer"]
    PLAN["planner"]
    WORK["worker"]
    REP["reporter"]
  end
  subgraph SBX["sandbox"]
    GW["artex-gateway - TUN + gVisor netstack"]
    SC["ephemeral sandbox container - toolchain"]
    TP["traffic proxy - MITM recorder"]
  end
  subgraph PG["PostgreSQL 16"]
    EG[("exploration graph")]
    AG2[("asset graph")]
  end
  UI --> API
  API --> ENG
  ENG --> GOALS
  ENG --> PLAN
  PLAN --> WORK
  WORK --> SC
  SC --> GW
  GW --> TP
  WORK --> EG
  REP --> EG
  WORK --> AG2
  MGR --> ENG
```

The panel is a single binary: the Next.js export is embedded at build time with `go:embed` (`-tags embedui`), so there is no separate web server to deploy and no CORS surface between frontend and API.

### Sandbox and tools

Agents run the pentest toolchain in one of two modes:

| Mode | Where the tools run | When to use it |
|---|---|---|
| `local` (default) | inside the panel container | simplest; the tools share the panel's namespace |
| `docker` | one ephemeral `artex-sbx-*` container per run | isolation: dropped capabilities except `NET_RAW`, own filesystem, egress through the gateway |

In `docker` mode the panel talks to the Docker daemon through a **socket proxy** that validates every
request (container configuration, capabilities, mounts, network) before forwarding it, so a
misbehaving agent cannot ask for a privileged container.

Egress is not plain NAT. Sandbox traffic is routed into a TUN device owned by `artex-gateway`, which
terminates the flow in a gVisor netstack and forwards it to the panel's recording proxy. That is what
makes every request visible in the Traffic view, and why `nmap` reports `filtered` instead of
`closed`: there is no RST on the other side, only a netstack that keeps the connection open.

The gateway installs its policy rule **below the lowest rule already present on the host**. On a
machine that routes by policy - a VPN with `ip rule`, fwmark routing - a fixed priority would be
silently shadowed and the tunnel would carry nothing while still reporting itself healthy. If the
rule cannot be installed, the gateway aborts instead of pretending.

Configurable: `ARTEX_SANDBOX_MODE`, `ARTEX_SANDBOX_IMAGE`, `ARTEX_SANDBOX_SUBNET`,
`ARTEX_SANDBOX_ALLOW_NET_RAW`, `ARTEX_GATEWAY_RULE_PRIO`, `ARTEX_DOCKER_API_VERSION`.

### Dual graph - exploration + assets

- <strong>Asset graph</strong> (global, shared): single source of truth across tasks. Nodes are `root_domain / subdomain / ip / service / app / endpoint`, grouped by company.
- <strong>Exploration graph</strong> (per task): the reasoning trail of one task. Nodes are `goal / intent / fact / finding / hint`, joined by edges such as `spawns / derived_from / yields / proves`.
- <strong>Anchors</strong> link the two: `exploration_anchors(node_id, asset_id)`.

```mermaid
flowchart LR
  G["goal - objective to prove"] -->|spawns| I1["intent A"]
  I1 -->|yields| F1["fact - what was observed"]
  F1 -->|spawns| I2["intent B"]
  I2 -->|yields| FD["finding - vulnerability"]
  FD -->|proves| G
  F1 -.->|anchor| ASSET[("asset graph")]
  FD -.->|anchor| ASSET
```

A goal is not a checkbox: it is met only when a finding with a written report proves it. `prove_goal` refuses a finding without a report, and in this fork it also refuses a report that only repeats the objective.

### Engine and intent lifecycle

Event-driven: any graph change wakes the planner, which dispatches intents; workers claim and execute them and write results back to both graphs until the goal is proven.

```mermaid
sequenceDiagram
  autonumber
  participant EV as graph change (debounced)
  participant P as planner
  participant FR as intent frontier
  participant W as worker
  participant PX as recording proxy
  participant DB as graphs + activity
  EV->>P: wake up with the overview
  P->>FR: add_intent (goal, target, expectations)
  FR->>W: claim intent
  W->>PX: tool calls (nmap, curl, ...)
  PX-->>W: response + recorded traffic
  W->>DB: record_fact / update_finding_report
  DB->>EV: graph changed
  P->>DB: prove_goal when evidence is written
```

The run budget is enforced by the SDK, not by hope: when the wall clock or the turn budget expires, the tool in flight is interrupted, a wrap-up turn runs, and the intent ends with a reason. In this fork the worker is told its budget up front, so it writes down what it confirmed instead of being cut mid-scan with nothing on record.

### Inter-worker information exchange

Workers query each other's traces within a task via `search_all_worker_traces(q)` and `get_worker_trace(intent_id, step_ids)`.

```mermaid
flowchart LR
  WA["worker A - intent 12"] -->|every step| ACT[("exploration graph - activity store")]
  WB["worker B - intent 34"] -->|every step| ACT
  WC["worker C - intent 56"] ==>|"1) search_all_worker_traces"| ACT
  ACT ==>|"2) matching steps of A and B, excluding itself"| WC
  WC ==>|"3) get_worker_trace"| ACT
  ACT ==>|"4) full step content"| WC
```

This is process-level sharing, not prompt-level: a worker does not need to be told what the others did, it can look it up.

### Planner multi-round todolist

The planner keeps a per-task, cross-wakeup todolist: a serial exploitation chain recorded once and dispatched step by step as dependencies clear.

### Traffic recording

Every request the agent makes is recorded, not just the ones it decides to save. The recording proxy terminates TLS with a CA mounted into the sandbox, so `curl`, `wget`, Python and Node all go through it; `wget` is configured through `WGETRC` because it reads none of the usual CA variables. What comes back lands in the traffic view and in the finding reports, which is what makes a finding reproducible instead of a claim.

### What this fork changes

| Upstream v0.3.39 | This fork |
|---|---|
| Engine API pinned to 1.43: container sandbox cannot start on Docker 25+ | configurable, defaults to 1.44 |
| Gateway rule pinned to priority 218: silent on hosts that route by policy | free slot below the host's lowest rule, aborts if it cannot install it |
| New duplicate policy rule on every restart | reuses the existing one, cleans up all of them |
| `set_goals` stacks the same objective several times | reuses the node, rewritten text matches |
| A finding without a report can prove a goal | report required, and it may not be the objective copied back |
| Goal-quality rules live in an editable prompt | code-owned tail, a prompt edit cannot drop them |
| Worker never knows its run budget | told up front, told to write facts before the cut |
| No closing report when a goal ends the task | closing report requested |
| Triggered conversations only in the global list | shown under their task, with agent and title |
| `no_result` options and deadline cached at start | re-read live |
| A task that never planned can be marked completed | needs an intent before it can be done |
| Seed intent is the objective restated | describes a concrete first step |
| Exhausted intents say nothing | record why |

## Community

See the [community guide](docs/i18n/community/README.md) for documentation corrections and credit preferences.

![Report ordinary documentation errors publicly. Use private channels for personal information, conduct or security concerns.](docs/i18n/community/route.en.svg)

For [personal information corrections](CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [conduct concerns](CODE_OF_CONDUCT.md#reporting) or [security reports](SECURITY.md#reporting-a-vulnerability), use the appropriate private channel. Keep names and sensitive details out of public messages.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
</p>

[Project records](docs/README.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

---

## License

The [LICENSE](LICENSE) file contains the GNU Affero General Public License v3.0. The [copyright line in its heading](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5) names the Free Software Foundation. For project attribution, see the [source repository's notice](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729) and [FORK.md](FORK.md).

> **Fork notice** — ARTEX Reloaded is a modified fork of [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). Modified and maintained by OffensiveCollective since 2026-12-01.

> ARTEX Reloaded is intended for authorised security testing, personal study and local technical validation only. Do not use it against systems you do not own or have written permission to test.
>
> **Additional restrictions (English).** The [full notice](README_EN.md#prohibited-conduct) expressly prohibits testing live systems even with authorization. See the [original wording in RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). This summary grants no exception.

<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=120&amp;section=footer" width="100%" alt="footer banner"/>