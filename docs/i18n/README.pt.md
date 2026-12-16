<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=200&section=header&text=ARTEX&fontSize=70&fontColor=ffffff&animation=twinkling" width="100%" alt="header banner"/>

<p align="center"><strong>Sistema autônomo de pentest com IA</strong><br/>Backend em Go · Frontend Next.js · PostgreSQL</p>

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

> **Aviso de fork** — ARTEX Reloaded é um fork modificado de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Os avisos de copyright e licença originais são preservados em [LICENSE](LICENSE) conforme exigido pela licença. Modificado e mantido por OffensiveCollective desde 2026-12-01.

---

## Demo ao vivo

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Testar%20a%20demo-Ao%20vivo-00c853?style=for-the-badge" alt="Demo"/></a>

---

## Capturas de tela

<table>
<tr>
<td width="50%" align="center"><strong>Painel</strong><br/>(Visão geral / Tokens / Atividade)</td>
<td width="50%" align="center"><strong>Lista de tarefas</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/dashboard.png" alt="Painel" width="100%"/></td>
<td><img src="../../screenshots/tasks.png" alt="Tarefas" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Execução de tarefa</strong><br/>(Sessões / Chamadas de ferramentas)</td>
<td width="50%" align="center"><strong>Cadeia de exploração</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/sessions.png" alt="Execução" width="100%"/></td>
<td><img src="../../screenshots/graph.png" alt="Grafo" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Descobertas</strong></td>
<td width="50%" align="center"><strong>Ativos</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/findings.png" alt="Descobertas" width="100%"/></td>
<td><img src="../../screenshots/assets.png" alt="Ativos" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>Grafo de cobertura de ativos</strong><br/>(Layout de forças)</td>
</tr>
<tr>
<td colspan="2"><img src="../../screenshots/assets_test.png" alt="Cobertura" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gravação de tráfego</strong></td>
<td width="50%" align="center"><strong>Diálogo humano no loop</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/traffic.png" alt="Tráfego" width="100%"/></td>
<td><img src="../../screenshots/chat.png" alt="Chat" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gestão de agentes</strong></td>
<td width="50%" align="center"><strong>Configuração de LLM</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/agents.png" alt="Agentes" width="100%"/></td>
<td><img src="../../screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Aprovação de interceptação</strong></td>
<td width="50%" align="center"><strong>Logs do backend</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/intercept.png" alt="Interceptação" width="100%"/></td>
<td><img src="../../screenshots/logs.png" alt="Logs" width="100%"/></td>
</tr>
</table>

---

## Instalação

> Requer <strong>PostgreSQL</strong>. A exploração precisa de um <strong>LLM</strong> (`ANTHROPIC_API_KEY` ou `OPENAI_API_KEY`, também configurável pela interface).

### Opção 1 — Instalação com um clique (recomendada)

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
./install.sh
```

O script detecta ou instala o Docker e oferece <strong>Docker completo</strong> ou <strong>Compilação local</strong>:

- <strong>Docker completo</strong>: senha do Postgres (Enter = aleatória), gera `.env` e executa `docker compose up -d`.
- <strong>Compilação local</strong>: escolhe a base de dados, gera `config.json`, compila o binário embutido com `go` e arranca.

Depois abra <strong>http://localhost:8787</strong>; a primeira visita vai para `/setup` para criar a senha de administrador.

### Opção 2 — Docker Compose

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
cp .env.example .env          # POSTGRES_PASSWORD, opcionalmente ANTHROPIC_API_KEY
docker compose up -d
# http://localhost:8787
```

A imagem inclui ferramentas comuns (ripgrep, curl, vim, npm, nmap); `./skills` e `./data` são montados como volumes.

### Opção 3 — Binário pré-compilado

Baixe o zip da sua plataforma em [Releases](https://github.com/OffensiveCollective/ARTEX/releases), extraia e execute:

```bash
cp config.example.json config.json   # conexão com a base de dados
./start.sh                           # http://localhost:8787
```

### Opção 4 — Compilar a partir do código-fonte

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist
cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

---

## Configuração

<strong>Base de dados</strong> — `config.json` ou `ARTEX_PG_DSN`:

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "suasenha",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong> — `export ANTHROPIC_API_KEY=sk-...` (ou `OPENAI_API_KEY`), ou configure na interface.
Opcional: `ARTEX_LLM_PROVIDER`, `ARTEX_LLM_MODEL`, `ARTEX_LLM_BASE_URL`, `ARTEX_LLM_PROXY`.

<strong>Concorrência</strong> — agentes de trabalho por tarefa, nas Configurações do sistema (padrão 3).

<strong>Portas</strong> — `./start.sh -addr :8787 -proxy :8788`.

---

## Atualização

> As atualizações substituem apenas o binário. São preservados `pgdata` do Postgres, `./data` e `./skills`. A migração do esquema é automática em cada arranque.

```bash
cd ARTEX && ./update.sh
```

Ou em <strong>Configurações do sistema → Versão e atualização</strong> na interface.

---

## Backup e migração

<strong>Configurações do sistema → Sistema e conta → Backup e migração</strong>:

- <strong>Baixar</strong> — um único `artex-backup-<timestamp>.tar.zst` com todas as tabelas de negócio, `data/` e `skills/`.
- <strong>Restaurar</strong> — instale num host novo, faça login e envie o arquivo; o servidor descompacta, valida e reinicia.

---

## Desenvolvimento

```bash
./dev.sh    # backend :8787 + proxy de tráfego :8788 + frontend :5173
```

- Backend: `go run ./cmd/artex` (sem `-tags embedui` o frontend não é embutido)
- Frontend: `cd web && npm run dev`
- Testes: `go test ./...`
- Prévia com dados falsos: `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Arquitetura

ARTEX Reloaded é um <strong>sistema autônomo de pentest multiagente com LLM</strong>: backend monolítico em Go com frontend Next.js embutido, sobre PostgreSQL. As capacidades do agente vêm do SDK `norma`. O núcleo é um <strong>desenho de grafo duplo</strong> com dois mecanismos de autonomia: <strong>troca de informação a nível de processo entre workers</strong> e uma <strong>todolist compartilhada multirodada do planner</strong> para cadeias de ataque estáveis.

### Grafo duplo — exploração e ativos

- <strong>Grafo de ativos</strong> (global, compartilhado): fonte única de verdade entre tarefas. Nós `root_domain / subdomain / ip / service / app / endpoint`, agrupados por empresa.
- <strong>Grafo de exploração</strong> (por tarefa): o rasto de raciocínio de uma tarefa. Nós `goal / intent / fact / finding / hint`, ligados por arestas como `spawns / derived_from / yields / proves`.
- <strong>Âncoras</strong> que ligam ambos: `exploration_anchors(node_id, asset_id)`.

### Motor e ciclo de vida dos intents

Orientado a eventos: qualquer alteração no grafo acorda o planner, que despacha intents; os workers reclamam-nos e executam-nos, escrevendo resultados em ambos os grafos até o objetivo ficar provado (`prove_goal`).

### Troca de informação entre workers

Os workers consultam os traços dos outros dentro de uma tarefa através de `search_all_worker_traces(q)` e `get_worker_trace(intent_id, step_ids)`.

### Todolist multirodada do planner

O planner mantém uma todolist por tarefa e entre despertares: uma cadeia de exploração serial registada uma vez e despachada passo a passo à medida que as dependências se resolvem.

---

## Comunidade

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&logo=protonmail&logoColor=white" alt="Email"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&logo=telegram&logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&logo=github&logoColor=white" alt="GitHub"/></a>
</p>

---

## Licença

<strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> — consulte [LICENSE](LICENSE) para o texto completo, incluindo o aviso de copyright original do upstream, que este fork preserva conforme exigido pela licença.

> **Aviso de fork** — ARTEX Reloaded é um fork modificado de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) (AGPL-3.0). Os avisos de copyright e licença originais são preservados em [LICENSE](LICENSE) conforme exigido pela licença. Modificado e mantido por OffensiveCollective desde 2026-12-01.

> ARTEX Reloaded destina-se apenas a testes de segurança autorizados, estudo pessoal e validação técnica local. Não o utilize contra sistemas que não sejam seus ou para os quais não tenha autorização escrita.
>
> **Additional restrictions (English).** The [full notice](../../README_EN.md#prohibited-conduct) expressly prohibits testing live systems even with authorization. See the [original wording in RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). This summary grants no exception.

<img src="https://capsule-render.vercel.app/api?type=waving&color=gradient&customColorList=0,2,2,5,30&height=120&section=footer" width="100%" alt="footer banner"/>