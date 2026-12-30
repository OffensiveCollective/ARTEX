<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=200&amp;section=header&amp;text=ARTEX&amp;fontSize=70&amp;fontColor=ffffff&amp;animation=twinkling" width="100%" alt="ARTEX"/>

<p align="center"><strong>AI 自主渗透测试系统</strong><br/>Go 后端 · Next.js 前端 · PostgreSQL</p>

<p align="center">
  <a href="../../README.md"><img src="https://img.shields.io/badge/English-0f0c29?style=for-the-badge" alt="English"/></a>
  <a href="README.es.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-0f0c29?style=for-the-badge" alt="Español"/></a>
  <a href="README.pt.md"><img src="https://img.shields.io/badge/Portugu%C3%AAs-0f0c29?style=for-the-badge" alt="Português"/></a>
  <a href="README.zh.md"><img src="https://img.shields.io/badge/%E4%B8%AD%E6%96%87-0f0c29?style=for-the-badge" alt="中文"/></a>
</p>

> **私下反馈。** 使用下方的社区链接前，请先了解如何[更正个人信息](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information)、[举报不当行为](../../CODE_OF_CONDUCT.md#reporting)或[报告安全问题](../../SECURITY.md#reporting-a-vulnerability)。请勿在公开消息中透露姓名或敏感信息。

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="电子邮件"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
</p>

---

> **分支声明** — ARTEX Reloaded 是 [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)（AGPL-3.0）的修改版，自 2026 年 12 月 1 日起由 OffensiveCollective 修改和维护。上游版本见 [FORK.md](../../FORK.md)，许可证全文见 [LICENSE](../../LICENSE)。

---

## 版本

OffensiveCollective 于 2026 年 12 月 9 日发布 [1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0)，由此开始独立的版本系列。
[分支记录](../../FORK.md)列出的上游基础版本为 RuoJi6/ARTEX v0.3.39（[`74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13)）。

下一版本 [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) 于 2026 年 12 月 10 日发布，对应提交 [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5)。
各版本的发布日期和准确的标签名称见[发布历史](https://github.com/OffensiveCollective/ARTEX/releases)。

---

## 在线演示

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/%E5%9C%A8%E7%BA%BF%E4%BD%93%E9%AA%8C-Demo-00c853?style=for-the-badge" alt="在线演示"/></a>

---

## 截图

以下 13 张原始截图展示的是简体中文界面。

<table>
<tr>
<td width="50%" align="center"><strong>仪表盘</strong><br/>(概览 / Token 用量 / 活动流)</td>
<td width="50%" align="center"><strong>任务列表</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/dashboard.png" alt="仪表盘" width="100%"/></td>
<td><img src="../../screenshots/tasks.png" alt="任务" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>任务执行</strong><br/>(会话 / 工具调用)</td>
<td width="50%" align="center"><strong>探索链路</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/sessions.png" alt="执行" width="100%"/></td>
<td><img src="../../screenshots/graph.png" alt="链路" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>发现</strong></td>
<td width="50%" align="center"><strong>资产</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/findings.png" alt="发现" width="100%"/></td>
<td><img src="../../screenshots/assets.png" alt="资产" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>资产覆盖图</strong><br/>(力导向布局)</td>
</tr>
<tr>
<td colspan="2"><img src="../../screenshots/assets_test.png" alt="资产覆盖情况" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>流量录制</strong></td>
<td width="50%" align="center"><strong>人机协作对话</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/traffic.png" alt="流量" width="100%"/></td>
<td><img src="../../screenshots/chat.png" alt="对话" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Agent 管理</strong></td>
<td width="50%" align="center"><strong>LLM 配置</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/agents.png" alt="Agent" width="100%"/></td>
<td><img src="../../screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>拦截审批</strong></td>
<td width="50%" align="center"><strong>后端日志</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/intercept.png" alt="拦截" width="100%"/></td>
<td><img src="../../screenshots/logs.png" alt="日志" width="100%"/></td>
</tr>
</table>

---

## 安装

> 需要 <strong>PostgreSQL</strong>。探索功能需要配置 <strong>LLM</strong>（`ANTHROPIC_API_KEY` 或 `OPENAI_API_KEY`，也可在界面中配置）。

> **全新的 ARM64 服务器？** [docs/ARM64.md](../ARM64.md) 介绍了在 Ubuntu 24.04 aarch64 上全新安装时的环境要求、端口、UFW 的默认限制和仅适用于 ARM64 的镜像。

### 方式零 — 容器镜像（最快）

共有三个公开镜像，分别用于面板、运行工具的沙箱和负责沙箱出站流量的网关。

容器沙箱需要 **Docker Engine API 1.44 或更高版本**（Docker 25 或更高版本）。客户端兼容 1.43 版 API，但容器沙箱无法在该版本下启动。

### 方式一 — 一键安装（推荐）

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
./install.sh
```

脚本会检测或安装 Docker，并提供 <strong>完整 Docker</strong> 或 <strong>本地编译</strong> 两种方式：

- <strong>完整 Docker</strong>：设置 Postgres 密码（回车为随机），自动生成 `.env` 并执行 `docker compose up -d`。
- <strong>本地编译</strong>：选择数据库，生成 `config.json`，用 `go` 编译内嵌单文件并启动。

完成后打开 <strong>http://localhost:8787</strong>，首次访问会跳到 `/setup` 创建管理员密码。

### 方式二 — Docker Compose

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
cp .env.example .env          # POSTGRES_PASSWORD，可选 ANTHROPIC_API_KEY
docker compose up -d
# http://localhost:8787
```

面板镜像仅包含 Go 二进制文件、curl、CA 证书和 tzdata。渗透测试工具位于独立的沙箱镜像中。`./skills` 和 `./data` 作为数据卷挂载。可用的模式见<strong>沙箱与工具</strong>。

### 方式三 — 预编译二进制

从 [Releases](https://github.com/OffensiveCollective/ARTEX/releases) 下载对应平台的 zip，解压后执行：

```bash
cp config.example.json config.json   # 数据库连接
./start.sh                           # http://localhost:8787
```

### 方式四 — 从源码编译

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist
cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

---

## 配置

<strong>数据库</strong> — `config.json` 或 `ARTEX_PG_DSN`：

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong> — `export ANTHROPIC_API_KEY=sk-...`（或 `OPENAI_API_KEY`），也可在界面中设置。
可选：`ARTEX_LLM_PROVIDER`、`ARTEX_LLM_MODEL`、`ARTEX_LLM_BASE_URL`、`ARTEX_LLM_PROXY`。

<strong>并发</strong> — 系统设置中每个任务的执行器数量（默认为 3）。

<strong>端口</strong> — `./start.sh -addr :8787 -proxy :8788`。

### 环境变量参考

| 变量 | 默认值 | 用途 |
|---|---|---|
| `ARTEX_PG_DSN` | 来自 `config.json` | PostgreSQL 连接字符串 |
| `ARTEX_SANDBOX_MODE` | `local` | 工具运行模式，位于面板内或临时沙箱容器中 |
| `ARTEX_SANDBOX_IMAGE` | `artex-sandbox` | 沙箱容器镜像 |
| `ARTEX_SANDBOX_SUBNET` / `ARTEX_SANDBOX_GATEWAY` | 自动 | 沙箱网络与网关 |
| `ARTEX_SANDBOX_CPUS` / 内存 | `1` | 每个沙箱容器的资源上限 |
| `ARTEX_SANDBOX_ALLOW_NET_RAW` | 关闭 | 沙箱的原始套接字访问权限 |
| `ARTEX_DOCKER_API_VERSION` | `1.44` | 与 Docker 守护进程或套接字代理通信时使用的引擎 API 版本 |
| `ARTEX_GATEWAY_RULE_PRIO` | 自动 | TUN 设备的策略路由规则优先级 |
| `ARTEX_GATEWAY_MITM_ADDR` | - | 接收网关流量的面板记录代理地址 |
| `ARTEX_HOST_DATA_DIR` | `./data` | 挂载到沙箱容器中的主机路径 |
| `ARTEX_LLM_PROVIDER` / `MODEL` / `BASE_URL` / `PROXY` | - | 界面中未选择配置方案时使用的大语言模型默认值 |

---

## 更新

> 更新只替换二进制，保留 Postgres 的 `pgdata`、`./data` 与 `./skills`。每次启动都会自动迁移表结构。

```bash
cd ARTEX && ./update.sh
```

或在界面中的 <strong>系统设置 → 版本与更新</strong> 操作。

---

## 备份与迁移

<strong>系统设置 → 系统与账号 → 备份与迁移</strong>：

- <strong>下载</strong> — 生成单个 `artex-backup-<timestamp>.tar.zst`，包含全部业务表、`data/` 与 `skills/`。
- <strong>恢复</strong> — 在新主机安装、登录并上传归档；服务端解包、校验后重启。

---

## 开发

```bash
./dev.sh    # 后端 :8787 + 流量代理 :8788 + 前端 :5173
```

- 后端：`go run ./cmd/artex`（不带 `-tags embedui` 则不内嵌前端）
- 前端：`cd web && npm run dev`
- 测试：`go test ./...`
- 模拟数据预览：`cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## 架构

ARTEX Reloaded 是一个<strong>基于大语言模型（LLM）的多智能体自主渗透测试系统</strong>。Go 单体后端内嵌 Next.js 前端，数据存储在 PostgreSQL 中。智能体的能力由 `norma` SDK 提供。系统采用<strong>双图设计</strong>，通过<strong>执行器之间的进程级信息交换</strong>和<strong>规划器跨多轮共享的待办清单</strong>两种自主机制保持攻击链的连贯性。

### 架构分层概览

```mermaid
flowchart TB
  subgraph UI["前端 - 通过 go:embed 嵌入 Next.js"]
    W["仪表盘 - 任务 - 资产 - 覆盖率 - 流量 - 会话 - 设置"]
  end
  subgraph SRV["服务器 - Go net/http"]
    API["REST /api - JWT - SSE 事件流"]
    ENG["引擎 - 调度循环"]
    MGR["管理器 - 任务、引擎与存储的生命周期"]
  end
  subgraph AG["智能体"]
    GOALS["目标 - 目标分解"]
    PLAN["规划器"]
    WORK["执行器"]
    REP["报告生成器"]
  end
  subgraph SBX["沙箱"]
    GW["artex-gateway - TUN 与 gVisor 网络栈"]
    SC["临时沙箱容器 - 工具集"]
    TP["流量代理 - MITM 记录器"]
  end
  subgraph PG["PostgreSQL 16"]
    EG[("探索图")]
    AG2[("资产图")]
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

面板是单个二进制文件。构建时通过 `go:embed` 嵌入 Next.js 的导出文件（`-tags embedui`）。因此无需单独部署 Web 服务器，前端和 API 同源，也无需处理跨域资源共享（CORS）。

### 沙箱与工具

智能体的工具有两种运行模式。

| 模式 | 工具运行位置 | 适用场景 |
|---|---|---|
| `local`（默认） | 面板容器内 | 配置简单，工具与面板共享命名空间。 |
| `docker` | 每次运行使用一个临时的 `artex-sbx-*` 容器 | 需要隔离时使用。容器权限受限，拥有独立文件系统，出站流量经网关转发。 |

在 `docker` 模式下，面板通过**套接字代理**与 Docker 守护进程通信。代理会在转发每个请求前检查容器配置、权限、挂载和网络，防止智能体申请特权容器。

沙箱的出站流量通过 `artex-gateway` 管理的 TUN 设备。gVisor 网络栈处理连接，并将其转发给面板的记录代理。流量视图中可以查看每个请求。

网关使用低于主机现有最小优先级的空闲值。在采用策略路由的主机上，固定优先级的规则可能会被其他规则遮蔽。若规则无法安装，网关将终止启动，以免错误地显示为正常运行。

### 双图 — 探索图与资产图

- <strong>资产图</strong>（全局共享）：跨任务的唯一事实来源。节点为 `root_domain / subdomain / ip / service / app / endpoint`，按公司归组。
- <strong>探索图</strong>（按任务独立）：单个任务的推理轨迹。节点为 `goal / intent / fact / finding / hint`，通过 `spawns / derived_from / yields / proves` 等边连接。
- <strong>锚点</strong>通过 `exploration_anchors(node_id, asset_id)` 连接两张图。

```mermaid
flowchart LR
  G["目标 - 待证明的事项"] -->|生成| I1["意图 A"]
  I1 -->|产生| F1["事实 - 观察结果"]
  F1 -->|生成| I2["意图 B"]
  I2 -->|产生| FD["发现 - 漏洞"]
  FD -->|证明| G
  F1 -.->|锚点| ASSET[("资产图")]
  FD -.->|锚点| ASSET
```

只有附带书面报告的发现能够证明目标时，目标才算完成。`prove_goal` 会拒绝没有报告的发现。本分支还会拒绝仅复述目标的报告。

### 引擎与意图生命周期

引擎由事件驱动。图发生变化时，规划器会被唤醒并分发意图。执行器领取并执行意图，将结果写入两张图，直至目标得到证明。

```mermaid
sequenceDiagram
  autonumber
  participant EV as 图变更（防抖）
  participant P as 规划器
  participant FR as 待处理意图
  participant W as 执行器
  participant PX as 记录代理
  participant DB as 图与活动记录
  EV->>P: 根据概览唤醒
  P->>FR: add_intent（目标、对象、预期）
  FR->>W: 领取意图
  W->>PX: 工具调用
  PX-->>W: 响应与流量记录
  W->>DB: record_fact / update_finding_report
  DB->>EV: 图已变更
  P->>DB: 记录证据后调用 prove_goal
```

SDK 负责执行时间和轮次限制。达到任一上限时，SDK 会中断正在运行的工具，执行一轮收尾工作，并记录意图结束的原因。在本分支中，执行器从一开始就知道这些限制，因此可以在任务中断前记录已确认的结果。

### 执行器之间的信息交换

在同一任务中，执行器通过 `search_all_worker_traces(q)` 和 `get_worker_trace(intent_id, step_ids)` 查阅其他执行器的轨迹。

```mermaid
flowchart LR
  WA["执行器 A - 意图 12"] -->|每一步| ACT[("探索图 - 活动记录库")]
  WB["执行器 B - 意图 34"] -->|每一步| ACT
  WC["执行器 C - 意图 56"] ==>|"1) search_all_worker_traces"| ACT
  ACT ==>|"2) A 和 B 的匹配步骤，不含 C 自身的步骤"| WC
  WC ==>|"3) get_worker_trace"| ACT
  ACT ==>|"4) 步骤的完整内容"| WC
```

信息在进程层面共享。执行器可以直接查询其他执行器的活动，无需在提示词中重复说明。

### 规划器的多轮待办清单

规划器为每个任务维护一份跨多次唤醒的待办清单。串行利用链只记录一次，各步骤在相应依赖条件满足后依次分发。

### 流量记录

系统会记录智能体发出的每个请求，包括智能体未主动保存的请求。记录代理使用沙箱中的证书颁发机构（CA）终止 TLS 连接。响应会出现在流量视图和发现报告中，为复现每项发现提供证据。

### 本分支的改动

| 上游 v0.3.39 | 本分支 |
|---|---|
| 引擎 API 固定为 1.43，容器沙箱无法在 Docker 25 及更高版本启动。 | 版本可配置，默认为 1.44。 |
| 网关规则的优先级固定为 218，在使用策略路由的主机上可能静默失效。 | 选择低于主机最小优先级的空闲值，无法安装规则时终止启动。 |
| 每次重启都会产生重复的策略规则。 | 复用现有规则并清理重复项。 |
| `set_goals` 会重复添加同一目标。 | 即使目标换了说法，也会匹配并复用原节点。 |
| 没有报告的发现也可以证明目标。 | 必须提交报告，且内容不能只是目标的副本。 |
| 目标质量规则位于可编辑的提示词中。 | 代码在末尾附加规则，编辑提示词不会移除规则。 |
| 执行器不知道运行限额。 | 预先告知限额，并提示在达到上限前记录事实。 |
| 因目标达成而结束任务时没有总结报告。 | 会请求生成总结报告。 |
| 触发的对话只出现在全局列表中。 | 也在对应任务下显示智能体和标题。 |
| `no_result` 选项和截止时间在启动时缓存。 | 运行期间重新读取。 |
| 未经过规划的任务也可能被标记为完成。 | 至少要有一个意图才能完成任务。 |
| 初始意图只是复述目标。 | 初始意图描述具体的第一步。 |
| 意图耗尽限额时没有说明。 | 记录结束原因。 |

---

## 社区

如需更正文档或说明署名偏好，请参阅[社区指南](community/README.zh.md)。

如需[更正个人信息](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information)、[举报不当行为](../../CODE_OF_CONDUCT.md#reporting)或[报告安全问题](../../SECURITY.md#reporting-a-vulnerability)，请使用相应的私密渠道。请勿在公开消息中透露姓名或敏感信息。

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="电子邮件"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
</p>

[项目文档](../README.md) · [贡献指南](../../CONTRIBUTING.md) · [变更日志](../../CHANGELOG.md)

---

## 许可证

[LICENSE](../../LICENSE) 文件包含 GNU Affero General Public License v3.0 全文。[文件开头的版权声明](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5)列出了自由软件基金会（Free Software Foundation）。项目署名信息见[上游仓库的声明](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729)和 [FORK.md](../../FORK.md)。

> **分支声明** — ARTEX Reloaded 是 [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)（AGPL-3.0）的修改版，自 2026 年 12 月 1 日起由 OffensiveCollective 修改和维护。

> ARTEX Reloaded 仅用于经授权的安全测试、个人学习与本地技术验证。请勿对不属于你或未获书面许可的系统使用。
>
> **附加限制（英文）。** [完整声明](../../README_EN.md#prohibited-conduct)明确禁止对实际运行中的系统进行测试，即使已获得授权也不例外。请参阅 [RuoJi6/ARTEX v0.3.39 的原文](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753)。本摘要不授予任何例外许可。

<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=120&amp;section=footer" width="100%" alt="footer banner"/>