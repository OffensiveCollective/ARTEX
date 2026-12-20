# ARTEX

<p align="center"><strong>AI 自主渗透测试系统</strong><br/>Go 后端 · Next.js 前端 · PostgreSQL</p>

<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.pt.md">Português</a> ·
  <a href="README.zh.md">中文</a>
</p>

> **私下反馈。** 使用下方的社区链接前，请先了解如何[更正个人信息](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information)、[举报不当行为](../../CODE_OF_CONDUCT.md#reporting)或[报告安全问题](../../SECURITY.md#reporting-a-vulnerability)。请勿在公开消息中透露姓名或敏感信息。

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">电子邮件</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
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

<a href="https://t.me/Artex_Reloaded">在线演示</a>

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

镜像内置常用工具（ripgrep、curl、vim、npm、nmap）；`./skills` 与 `./data` 以卷方式挂载。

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

<strong>并发</strong> — 每个任务的 work agent 数，在系统设置中配置（默认 3）。

<strong>端口</strong> — `./start.sh -addr :8787 -proxy :8788`。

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

ARTEX Reloaded 是一个 <strong>LLM 多智能体自主渗透测试系统</strong>：Go 单体后端内嵌 Next.js 前端，底层为 PostgreSQL。Agent 能力来自 `norma` SDK。核心是 <strong>双图设计</strong>，配合两种自主机制：<strong>worker 间进程级信息交换</strong> 与 <strong>planner 多轮共享 todolist</strong>，保证攻击链稳定。

### 双图 — 探索图与资产图

- <strong>资产图</strong>（全局共享）：跨任务的唯一事实来源。节点为 `root_domain / subdomain / ip / service / app / endpoint`，按公司归组。
- <strong>探索图</strong>（按任务独立）：单个任务的推理轨迹。节点为 `goal / intent / fact / finding / hint`，通过 `spawns / derived_from / yields / proves` 等边连接。
- <strong>锚点</strong> 连接两图：`exploration_anchors(node_id, asset_id)`。

### 引擎与 intent 生命周期

事件驱动：任何图变化都会唤醒 planner，planner 派发 intent；worker 领取并执行，把结果写回两张图，直到目标被证明（`prove_goal`）。

### worker 间信息交换

worker 可通过 `search_all_worker_traces(q)` 与 `get_worker_trace(intent_id, step_ids)` 检索同一任务中其他 worker 的轨迹。

### planner 多轮 todolist

planner 维护按任务、跨唤醒的 todolist：串行利用链只记录一次，随后按依赖解除情况逐步派发。

---

## 社区

如需更正文档或说明署名偏好，请参阅[社区指南](community/README.zh.md)。

如需[更正个人信息](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information)、[举报不当行为](../../CODE_OF_CONDUCT.md#reporting)或[报告安全问题](../../SECURITY.md#reporting-a-vulnerability)，请使用相应的私密渠道。请勿在公开消息中透露姓名或敏感信息。

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">电子邮件</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
</p>

[项目文档](../README.md) · [贡献指南](../../CONTRIBUTING.md) · [变更日志](../../CHANGELOG.md)

---

## 许可证

[LICENSE](../../LICENSE) 文件包含 GNU Affero General Public License v3.0 全文。[文件开头的版权声明](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5)列出了自由软件基金会（Free Software Foundation）。项目署名信息见[上游仓库的声明](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729)和 [FORK.md](../../FORK.md)。

> **分支声明** — ARTEX Reloaded 是 [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)（AGPL-3.0）的修改版，自 2026 年 12 月 1 日起由 OffensiveCollective 修改和维护。

> ARTEX Reloaded 仅用于经授权的安全测试、个人学习与本地技术验证。请勿对不属于你或未获书面许可的系统使用。
>
> **附加限制（英文）。** [完整声明](../../README_EN.md#prohibited-conduct)明确禁止对实际运行中的系统进行测试，即使已获得授权也不例外。请参阅 [RuoJi6/ARTEX v0.3.39 的原文](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753)。本摘要不授予任何例外许可。