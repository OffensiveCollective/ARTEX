<div align="center">

# ARTEX

AI 自主渗透测试系统（Go 后端 + Next.js 前端）

<p>
  <a href="https://www.chainreactors.ai" target="_blank" rel="noopener noreferrer">
    <img src="screenshots/chainreactors.png" alt="ChainReactors" height="45" />
  </a>
</p>

<p>
  <strong>在线 Demo：</strong> <a href="https://artex-demo-ruoji6.vercel.app/" target="_blank" rel="noopener noreferrer">https://artex-demo-ruoji6.vercel.app/</a>
</p>

<p>
  <a href="README.md"><strong>English</strong></a> |
  <a href="README.es.md"><strong>Español</strong></a> |
  <a href="README.pt.md"><strong>Português</strong></a> |
  <a href="README.zh.md"><strong>中文</strong></a>
</p>

</div>

---

本仓库（[RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)）Fork 自 [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)，保留上游原始提交历史与 AGPL-3.0 许可证，现由 [ChainReactors](https://www.chainreactors.ai) 持续维护。程序发布包从本仓库 Releases 下载，Docker 镜像 [ruoji6/artex](https://hub.docker.com/r/ruoji6/artex) 由本仓库 GitHub Actions 构建并发布。

---

## 致谢

米斯特安全团队 · 洺熙 · wowo

---

## 截图预览

> 完整交互见 [在线 Demo](https://artex-demo-ruoji6.vercel.app/)。

<table>
<tr>
<td width="50%" align="center"><strong>仪表盘</strong><br/>(总览 / Token 消耗 / 活动流)</td>
<td width="50%" align="center"><strong>任务列表</strong></td>
</tr>
<tr>
<td><img src="screenshots/dashboard.png" alt="仪表盘" width="100%"/></td>
<td><img src="screenshots/tasks.png" alt="任务" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>任务 · 执行过程</strong><br/>(会话 / 工具调用)</td>
<td width="50%" align="center"><strong>探索链路</strong></td>
</tr>
<tr>
<td><img src="screenshots/sessions.png" alt="执行过程" width="100%"/></td>
<td><img src="screenshots/graph.png" alt="探索链路" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>发现</strong></td>
<td width="50%" align="center"><strong>资产</strong></td>
</tr>
<tr>
<td><img src="screenshots/findings.png" alt="发现" width="100%"/></td>
<td><img src="screenshots/assets.png" alt="资产" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>资产覆盖图</strong><br/>(力导向布局 · 已测高亮 · 节点折叠展开)</td>
</tr>
<tr>
<td colspan="2"><img src="screenshots/assets_test.png" alt="资产覆盖图" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>流量录制</strong></td>
<td width="50%" align="center"><strong>人在环路对话</strong></td>
</tr>
<tr>
<td><img src="screenshots/traffic.png" alt="流量" width="100%"/></td>
<td><img src="screenshots/chat.png" alt="对话" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Agent 管理</strong></td>
<td width="50%" align="center"><strong>LLM 配置</strong></td>
</tr>
<tr>
<td><img src="screenshots/agents.png" alt="Agent" width="100%"/></td>
<td><img src="screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>拦截审批</strong></td>
<td width="50%" align="center"><strong>后端日志</strong></td>
</tr>
<tr>
<td><img src="screenshots/intercept.png" alt="拦截" width="100%"/></td>
<td><img src="screenshots/logs.png" alt="日志" width="100%"/></td>
</tr>
</table>

---

## 安装

> 需要 <strong>PostgreSQL</strong> 数据库；探索功能需要配置 <strong>LLM</strong>（ANTHROPIC_API_KEY 或 OPENAI_API_KEY，也可在 UI 中配置）。

### 方式一：一键安装脚本（推荐）

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
./install.sh
```

脚本会：检测 / 自动安装 Docker → 让你选择 <strong>① 完整 Docker</strong> 或 <strong>② 本地编译运行</strong>：

- <strong>① 完整 Docker</strong>：设置 Postgres 密码（或回车随机）→ 自动生成 .env → 执行 docker compose up -d。
- <strong>② 本地运行</strong>：选择数据库（连接现有 / 用 Docker 启动）→ 生成 config.json → 用 go 编译内嵌单文件 → 启动。

安装完成后访问 <strong>http://localhost:8787</strong>（首次访问会跳转 /setup 设置管理员密码）。

### 方式二：Docker Compose（手动）

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
cp .env.example .env          # 填写 POSTGRES_PASSWORD，可选 ANTHROPIC_API_KEY
docker compose up -d          # 拉取 ruoji6/artex 镜像 + postgres
# → http://localhost:8787
```

镜像内置常用工具（ripgrep/curl/vim/npm/nmap 等）；./skills 和 ./data 通过 bind mount 持久化。

### 方式三：下载预编译二进制（Releases）

到 [Releases](https://github.com/RuoJi6/ARTEX/releases) 下载对应平台 zip，解压得到 artex + start.sh（Windows: start.bat）+ skills/ + config.example.json：

```bash
cp config.example.json config.json   # 填写数据库连接
./start.sh                           # → http://localhost:8787
```

### 方式四：从源码编译

```bash
# 1) 前端静态导出
cd web && npm ci && npm run build:static && cd ..
# 2) 创建内嵌目录
mkdir -p server/webui/dist
# 3) 复制静态产物
cp -r web/out/. server/webui/dist
# 4) 编译（-tags embedui 内嵌前端）
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### 方式五：跨平台发布构建

```bash
./build.sh --release
# 产物：dist/artex-0.3.3-*.zip
```

---

## 配置

<strong>数据库</strong>（config.json，或用环境变量 ARTEX_PG_DSN 覆盖）：

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong>：export ANTHROPIC_API_KEY=sk-...（或 OPENAI_API_KEY），也可在 UI 的「LLM 配置」页填写。
可选：ARTEX_LLM_PROVIDER / ARTEX_LLM_MODEL / ARTEX_LLM_BASE_URL / ARTEX_LLM_PROXY。

<strong>并发</strong>：每个任务的 work agent 数在「系统设置」里配置（默认 3）。

<strong>常用参数</strong>：./start.sh -addr :8787 -proxy :8788（-addr 前端+API，-proxy 流量录制代理）。

---

## 更新升级

> 升级只替换程序，不动数据：Postgres 数据卷 pgdata、./data（jwt.key / SQLite 等）、./skills 均保留。<strong>数据库迁移自动完成</strong> — artex 每次启动幂等执行 schema.sql。

### 方式一：页面一键更新（推荐）

在 <strong>系统设置</strong> 页（侧边栏 → /system/settings），<strong>版本与更新</strong> 卡片可直接检查并安装新版本，无需登录服务器。

### 方式二：更新脚本

```bash
cd ARTEX
./update.sh
```

### 方式三：Docker Compose（手动）

```bash
cd ARTEX
git pull
docker compose pull artex
docker compose up -d artex
docker image prune -f
```

---

## 备份与迁移

在 <strong>系统设置 → 系统与账号 → 备份与迁移</strong>：

- <strong>下载备份</strong>：生成单个 artex-backup-时间戳.tar.zst 文件，包含全部 PostgreSQL 业务表、data 目录和 skills 目录。
- <strong>从备份恢复</strong>：在新机器安装 ARTEX，登录后上传备份文件，服务端解包、校验并重启。

---

## 开发

```bash
./dev.sh    # 后端(:8787) + 流量代理(:8788) + 前端 next dev(:5173) → http://localhost:5173
```

- 后端：go run ./cmd/artex（不带 -tags embedui 时不内嵌前端）
- 前端：cd web && npm run dev（/api 反向代理到后端，支持热更新）
- 测试：go test ./...
- Mock 预览（无需后端）：cd web && NEXT_PUBLIC_MOCK=1 npm run dev

---

## 系统架构

ARTEX 是 <strong>LLM 多智能体驱动的自主渗透测试系统</strong>：Go 单体后端（内嵌 Next.js 前端）+ PostgreSQL。Agent 能力由 [norma](https://github.com/Autumn-27/norma) SDK 提供。核心是<strong>双图架构</strong>，配合两种自主机制：<strong>worker 间进程级信息互通</strong> 与 <strong>planner 多轮共享 todolist 保证攻击链稳定</strong>。

### 双图架构：探索图 + 资产图

- <strong>资产图（全局共享）</strong>：所有任务的资产唯一事实来源。节点为 root_domain / subdomain / ip / service / app / endpoint，关联公司。
- <strong>探索图（按任务独立）</strong>：单个任务的思考与推进过程。节点为 goal / intent / fact / finding / hint，通过 spawns / derived_from / yields / proves 等边形成谱系链。
- <strong>通过锚点关联</strong>：exploration_anchors(node_id, asset_id) 将 intent/fact/finding 挂到具体资产。

### 引擎与 Intent 生命周期

引擎是 <strong>事件驱动</strong> 的：任何图变化都会唤醒 planner，planner 派发 intent，worker 领取执行并回写两张图，直到目标被证明（prove_goal）。

### Worker 间进程级信息互通

Worker 可用 search_all_worker_traces(q) 和 get_worker_trace(intent_id, step_ids) 检索同任务其他 worker 的执行轨迹，在不越界的前提下实现信息流动。

### Planner 多轮共享 Todolist

Planner 维护 <strong>按任务、跨唤醒共享的 todolist</strong>，一次性记录串行利用链，随后在多次唤醒中按依赖满足情况逐步派发 intent。

---

## 社区

关注微信公众号 <strong>SecSentry</strong> 加入讨论群。

<div align="center">

<img src="screenshots/wx.png" alt="WeChat SecSentry" width="480" />

</div>

---
## 参考

https://github.com/oritera/Cairn

---

## 许可证与免责声明

本项目 Fork 自 [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)，保留原始提交历史与上游版权归属，现由 [ChainReactors](https://www.chainreactors.ai) 维护。在个人学习与教育研究场景下采用 <strong>GNU Affero General Public License v3.0（AGPL-3.0）</strong> 授权，完整条款见 [LICENSE](LICENSE)。

<strong>商业使用与合作</strong>：如希望在商业或闭源环境中使用本项目且不受 AGPL-3.0 开源义务限制，请联系 [business@chainreactors.ai](mailto:business@chainreactors.ai)。

<strong>ARTEX（fork 自 [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)），由 [ChainReactors](https://www.chainreactors.ai) 维护</strong>

> ⚠️ ARTEX 仅用于个人学习、代码研究与本地技术验证，严禁对任何线上系统或网站发起实际测试。
