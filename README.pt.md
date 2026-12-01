<div align="center">

# ARTEX

Sistema Autónomo de Pentest com IA (Backend em Go + Frontend em Next.js)

<p>
  <a href="https://www.chainreactors.ai" target="_blank" rel="noopener noreferrer">
    <img src="screenshots/chainreactors.png" alt="ChainReactors" height="45" />
  </a>
</p>

<p>
  <strong>Demo ao vivo:</strong> <a href="https://artex-demo-ruoji6.vercel.app/" target="_blank" rel="noopener noreferrer">https://artex-demo-ruoji6.vercel.app/</a>
</p>

<p>
  <a href="README.md"><strong>English</strong></a> |
  <a href="README.es.md"><strong>Español</strong></a> |
  <a href="README.pt.md"><strong>Português</strong></a> |
  <a href="README.zh.md"><strong>中文</strong></a>
</p>

</div>

---

Este repositório ([RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)) é um fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preservando o histórico de commits original e a licença AGPL-3.0, agora mantido por [ChainReactors](https://www.chainreactors.ai). Os pacotes de release estão disponíveis nos Releases deste repositório, e as imagens Docker [ruoji6/artex](https://hub.docker.com/r/ruoji6/artex) são construídas e publicadas via GitHub Actions.

---

## Créditos

Mist Security Team · Mingxi · wowo

---

## Capturas de tela

> Demo interativa completa em [Demo ao vivo](https://artex-demo-ruoji6.vercel.app/).

<table>
<tr>
<td width="50%" align="center"><strong>Painel</strong><br/>(Visão Geral / Uso de Tokens / Atividade)</td>
<td width="50%" align="center"><strong>Lista de Tarefas</strong></td>
</tr>
<tr>
<td><img src="screenshots/dashboard.png" alt="Painel" width="100%"/></td>
<td><img src="screenshots/tasks.png" alt="Tarefas" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Tarefa · Execução</strong><br/>(Sessões / Chamadas de Ferramentas)</td>
<td width="50%" align="center"><strong>Cadeia de Exploração</strong></td>
</tr>
<tr>
<td><img src="screenshots/sessions.png" alt="Execução" width="100%"/></td>
<td><img src="screenshots/graph.png" alt="Grafo" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Descobertas</strong></td>
<td width="50%" align="center"><strong>Ativos</strong></td>
</tr>
<tr>
<td><img src="screenshots/findings.png" alt="Descobertas" width="100%"/></td>
<td><img src="screenshots/assets.png" alt="Ativos" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>Grafo de Cobertura de Ativos</strong><br/>(Layout de força dirigida)</td>
</tr>
<tr>
<td colspan="2"><img src="screenshots/assets_test.png" alt="Cobertura" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gravação de Tráfego</strong></td>
<td width="50%" align="center"><strong>Diálogo Humano-no-loop</strong></td>
</tr>
<tr>
<td><img src="screenshots/traffic.png" alt="Tráfego" width="100%"/></td>
<td><img src="screenshots/chat.png" alt="Chat" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gerenciamento de Agentes</strong></td>
<td width="50%" align="center"><strong>Configuração LLM</strong></td>
</tr>
<tr>
<td><img src="screenshots/agents.png" alt="Agentes" width="100%"/></td>
<td><img src="screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Aprovação de Interceptação</strong></td>
<td width="50%" align="center"><strong>Logs do Backend</strong></td>
</tr>
<tr>
<td><img src="screenshots/intercept.png" alt="Interceptação" width="100%"/></td>
<td><img src="screenshots/logs.png" alt="Logs" width="100%"/></td>
</tr>
</table>

---

## Instalação

> Requer um banco de dados <strong>PostgreSQL</strong>; a exploração requer configurar um <strong>LLM</strong> (ANTHROPIC_API_KEY ou OPENAI_API_KEY, também configurável pela UI).

### Opção 1: Script de instalação com um clique (Recomendado)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
./install.sh
```

O script: detecta / instala Docker automaticamente, depois permite escolher <strong>① Docker completo</strong> ou <strong>② Compilação e execução local</strong>:

- <strong>① Docker completo</strong>: Define uma senha de Postgres (ou Enter para aleatória), gera .env automaticamente, executa docker compose up -d.
- <strong>② Execução local</strong>: Escolhe banco de dados (conectar existente ou criar com Docker), gera config.json, compila binário único com go, inicia.

Após a instalação, abra <strong>http://localhost:8787</strong> (primeira visita vai para /setup para definir a senha de administrador).

### Opção 2: Docker Compose (Manual)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
cp .env.example .env          # Preencha POSTGRES_PASSWORD, opcionalmente ANTHROPIC_API_KEY
docker compose up -d          # Baixa a imagem ruoji6/artex + postgres
# http://localhost:8787
```

A imagem inclui ferramentas comuns (ripgrep/curl/vim/npm/nmap); ./skills e ./data são montados como volumes para persistência.

### Opção 3: Baixar binário pré-compilado (Releases)

Baixe o zip para sua plataforma em [Releases](https://github.com/RuoJi6/ARTEX/releases), extraia para obter artex + start.sh (Windows: start.bat) + skills/ + config.example.json:

```bash
cp config.example.json config.json   # Preencha a conexão com o banco de dados
./start.sh                           # http://localhost:8787
```

### Opção 4: Compilar a partir do código fonte

```bash
# 1) Exportação estática do frontend
cd web && npm ci && npm run build:static && cd ..
# 2) Criar diretório de embed
mkdir -p server/webui/dist
# 3) Copiar saída estática
cp -r web/out/. server/webui/dist
# 4) Compilar (usar -tags embedui para embedar o frontend)
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### Opção 5: Build de release multiplataforma

```bash
./build.sh --release
# Saída: dist/artex-0.3.3-*.zip
```

---

## Configuração

<strong>Banco de dados</strong> (config.json, ou sobrescrever com a variável de ambiente ARTEX_PG_DSN):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "suasenha",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong>: export ANTHROPIC_API_KEY=sk-... (ou OPENAI_API_KEY), também configurável na UI em Configuração LLM.
Opcional: ARTEX_LLM_PROVIDER / ARTEX_LLM_MODEL / ARTEX_LLM_BASE_URL / ARTEX_LLM_PROXY.

<strong>Concorrência</strong>: O número de work agents por tarefa é configurável nas Configurações do Sistema (padrão: 3).

<strong>Parâmetros comuns</strong>: ./start.sh -addr :8787 -proxy :8788 (-addr para frontend+API, -proxy para proxy de gravação de tráfego).

---

## Atualização e Upgrade

> Atualizações apenas substituem o binário, não os dados: o volume do Postgres pgdata, ./data (jwt.key / SQLite etc.) e ./skills são preservados. <strong>A migração do banco de dados é automática</strong> — artex executa schema.sql de forma idempotente em cada inicialização.

### Opção 1: Atualização com um clique via UI (Recomendado)

Na página de <strong>Configurações do Sistema</strong> (barra lateral → /system/settings), o cartão <strong>Versão e Atualização</strong> permite verificar e instalar novas versões sem fazer login no servidor.

### Opção 2: Script de atualização

```bash
cd ARTEX
./update.sh
```

### Opção 3: Docker Compose (Manual)

```bash
cd ARTEX
git pull
docker compose pull artex
docker compose up -d artex
docker image prune -f
```

---

## Backup e Migração

Em <strong>Configurações do Sistema → Sistema e Conta → Backup e Migração</strong>:

- <strong>Baixar backup</strong>: Gera um único arquivo artex-backup-timestamp.tar.zst. Inclui todas as tabelas de negócio do PostgreSQL, diretório de dados e diretório de skills.
- <strong>Restaurar de backup</strong>: Instale ARTEX em uma máquina nova, faça login, carregue o arquivo de backup. O servidor descompacta, valida e reinicia.

---

## Desenvolvimento

```bash
./dev.sh    # Backend(:8787) + Proxy de tráfego(:8788) + Frontend next dev(:5173)
```

- Backend: go run ./cmd/artex (sem -tags embedui, o frontend não é embedado)
- Frontend: cd web && npm run dev (/api faz reverse-proxy para o backend, com hot reload)
- Testes: go test ./...
- Mock preview (sem backend): cd web && NEXT_PUBLIC_MOCK=1 npm run dev

---

## Arquitetura do Sistema

ARTEX é um <strong>sistema de pentest autônomo impulsionado por múltiplos agentes LLM</strong>: backend monolítico em Go (frontend Next.js embedado) + PostgreSQL. As capacidades do agent são fornecidas pelo SDK [norma](https://github.com/Autumn-27/norma). O núcleo é uma <strong>arquitetura de grafo duplo</strong> com dois mecanismos de autonomia: <strong>troca de informação em nível de processo entre workers</strong> e <strong>todolist compartilhado multi-round do planner para cadeias de ataque estáveis</strong>.

### Arquitetura de grafo duplo: Grafo de Exploração + Grafo de Ativos

- <strong>Grafo de Ativos (global, compartilhado)</strong>: Fonte única de verdade para ativos entre todas as tarefas. Nós: root_domain / subdomain / ip / service / app / endpoint, associados a empresas.
- <strong>Grafo de Exploração (por tarefa, independente)</strong>: O processo de pensamento e progresso de uma única tarefa. Nós: goal / intent / fact / finding / hint, conectados por arestas como spawns / derived_from / yields / proves para formar uma cadeia de linhagem.
- <strong>Conectados via anchors</strong>: exploration_anchors(node_id, asset_id) vincula intents/facts/findings a ativos específicos.

### Motor e Ciclo de vida de Intents

O motor é <strong>event-driven</strong>: qualquer mudança no grafo acorda o planner, que despacha intents, os workers os pegam e executam, escrevendo resultados em ambos os grafos até que o objetivo seja provado (prove_goal).

### Troca de informação em nível de processo entre workers

Os workers podem buscar nas traces de execução de outros workers dentro da mesma tarefa usando search_all_worker_traces(q) e get_worker_trace(intent_id, step_ids), permitindo fluxo de informação entre workers sem quebrar limites.

### Todolist compartilhado multi-round do Planner

O planner mantém um <strong>todolist compartilhado por tarefa e entre acordares</strong> que registra uma cadeia de exploração em série uma vez, depois despacha intents passo a passo através de múltiplos acordares conforme as dependências são satisfeitas.

---

## Comunidade

Siga a conta oficial do WeChat <strong>SecSentry</strong> para participar do grupo de discussão.

<div align="center">

<img src="screenshots/wx.png" alt="WeChat SecSentry" width="480" />

</div>

---
## Referências

https://github.com/oritera/Cairn

---

## Licença e Isenção de responsabilidade

Este projeto é um fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preservando o histórico de commits original e os direitos autorais do upstream, agora mantido por [ChainReactors](https://www.chainreactors.ai). Licenciado sob <strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> para estudo pessoal e pesquisa educacional. Veja [LICENSE](LICENSE) para os termos completos.

<strong>Uso comercial</strong>: Para uso comercial ou de código fechado sem obrigações AGPL-3.0, entre em contato com [business@chainreactors.ai](mailto:business@chainreactors.ai).

<strong>ARTEX (fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)), mantido por [ChainReactors](https://www.chainreactors.ai)</strong>

> ⚠️ ARTEX é destinado apenas para aprendizado pessoal, pesquisa de código e validação técnica local. Não deve ser usado para lançar testes reais contra qualquer sistema ou site online.
