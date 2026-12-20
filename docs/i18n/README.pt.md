# ARTEX

<p align="center"><strong>Sistema autônomo de testes de invasão com IA</strong><br/>Backend em Go · Frontend em Next.js · PostgreSQL</p>

<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.pt.md">Português</a> ·
  <a href="README.zh.md">中文</a>
</p>

> **Solicitações privadas.** Antes de usar os links da comunidade, consulte as orientações para [corrigir dados pessoais](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [relatar uma conduta inadequada](../../CODE_OF_CONDUCT.md#reporting) ou [informar um problema de segurança](../../SECURITY.md#reporting-a-vulnerability). Não publique nomes nem informações sensíveis.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">E-mail</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
</p>

---

> **Aviso sobre o fork** — O ARTEX Reloaded é uma versão modificada de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). A OffensiveCollective modifica e mantém esta versão desde 1º de dezembro de 2026. Consulte [FORK.md](../../FORK.md) para identificar a revisão de origem e [LICENSE](../../LICENSE) para ler a licença.

---

## Versão

A OffensiveCollective iniciou sua própria série de versões em 9 de dezembro de 2026 com a publicação da [1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0).
O [registro do fork](../../FORK.md) identifica RuoJi6/ARTEX v0.3.39 ([`74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13)) como base.

A versão seguinte, [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1), foi publicada em 10 de dezembro de 2026 a partir do commit [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5).
Consulte o [histórico de versões](https://github.com/OffensiveCollective/ARTEX/releases) para conferir as datas de publicação e os nomes exatos das tags.

---

## Demonstração ao vivo

<a href="https://t.me/Artex_Reloaded">Demonstração ao vivo</a>

---

## Capturas de tela

As 13 capturas de tela originais a seguir mostram a interface em chinês simplificado.

<table>
<tr>
<td width="50%" align="center"><strong>Painel</strong><br/>(Visão geral / Consumo de tokens / Fluxo de atividades)</td>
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
<td colspan="2" align="center"><strong>Grafo de cobertura de ativos</strong><br/>(Disposição por forças)</td>
</tr>
<tr>
<td colspan="2"><img src="../../screenshots/assets_test.png" alt="Cobertura de ativos" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gravação de tráfego</strong></td>
<td width="50%" align="center"><strong>Diálogo com intervenção humana</strong></td>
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
<td width="50%" align="center"><strong>Registros do backend</strong></td>
</tr>
<tr>
<td><img src="../../screenshots/intercept.png" alt="Interceptação" width="100%"/></td>
<td><img src="../../screenshots/logs.png" alt="Registros" width="100%"/></td>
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

Consulte o [guia da comunidade](community/README.pt.md) para solicitar correções na documentação ou indicar como prefere receber os créditos pela sua contribuição.

Para [corrigir dados pessoais](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [relatar uma conduta inadequada](../../CODE_OF_CONDUCT.md#reporting) ou [informar um problema de segurança](../../SECURITY.md#reporting-a-vulnerability), use o canal privado adequado. Não publique nomes nem informações sensíveis.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com">E-mail</a> ·
  <a href="https://t.me/Artex_Reloaded">Telegram</a> ·
  <a href="https://github.com/OffensiveCollective">GitHub</a>
</p>

[Documentação do projeto](../README.md) · [Como contribuir](../../CONTRIBUTING.md) · [Registro de alterações](../../CHANGELOG.md)

---

## Licença

O arquivo [LICENSE](../../LICENSE) contém a GNU Affero General Public License v3.0. A [linha de direitos autorais no cabeçalho](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5) menciona a Free Software Foundation. Para consultar os créditos do projeto, veja o [aviso do repositório de origem](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729) e [FORK.md](../../FORK.md).

> **Aviso sobre o fork** — O ARTEX Reloaded é uma versão modificada de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). A OffensiveCollective modifica e mantém esta versão desde 1º de dezembro de 2026.

> ARTEX Reloaded destina-se apenas a testes de segurança autorizados, estudo pessoal e validação técnica local. Não o utilize contra sistemas que não sejam seus ou para os quais não tenha autorização escrita.
>
> **Restrições adicionais (em inglês).** O [aviso completo](../../README_EN.md#prohibited-conduct) proíbe expressamente testes em sistemas em operação, mesmo com autorização. Consulte o [texto original de RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). Este resumo não concede exceções.