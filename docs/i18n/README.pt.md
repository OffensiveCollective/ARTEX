<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=200&amp;section=header&amp;text=ARTEX&amp;fontSize=70&amp;fontColor=ffffff&amp;animation=twinkling" width="100%" alt="ARTEX"/>

<p align="center"><strong>Sistema autônomo de testes de invasão com IA</strong><br/>Backend em Go · Frontend em Next.js · PostgreSQL</p>

<p align="center">
  <a href="../../README.md"><img src="https://img.shields.io/badge/English-0f0c29?style=for-the-badge" alt="English"/></a>
  <a href="README.es.md"><img src="https://img.shields.io/badge/Espa%C3%B1ol-0f0c29?style=for-the-badge" alt="Español"/></a>
  <a href="README.pt.md"><img src="https://img.shields.io/badge/Portugu%C3%AAs-0f0c29?style=for-the-badge" alt="Português"/></a>
  <a href="README.zh.md"><img src="https://img.shields.io/badge/%E4%B8%AD%E6%96%87-0f0c29?style=for-the-badge" alt="中文"/></a>
</p>

> **Solicitações privadas.** Antes de usar os links da comunidade, consulte as orientações para [corrigir dados pessoais](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [relatar uma conduta inadequada](../../CODE_OF_CONDUCT.md#reporting) ou [informar um problema de segurança](../../SECURITY.md#reporting-a-vulnerability). Não publique nomes nem informações sensíveis.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="E-mail"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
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

<a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Testar%20a%20demo-Ao%20vivo-00c853?style=for-the-badge" alt="Demonstração ao vivo"/></a>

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

> **Servidor ARM64 novo?** [docs/ARM64.md](../ARM64.md) aborda a instalação do zero no Ubuntu 24.04 aarch64, os requisitos, as portas, as restrições iniciais do UFW e a imagem exclusiva para ARM64.

### Opção 0 — Imagens de contêiner (a mais rápida)

Há três imagens públicas. Uma contém o painel, outra o ambiente isolado em que as ferramentas são executadas e a terceira o gateway que gerencia o tráfego de saída desse ambiente.

O ambiente isolado em contêiner exige a **API do Docker Engine 1.44 ou posterior** (Docker 25 ou posterior). A versão 1.43 da API é compatível com o cliente, mas o contêiner isolado não inicia com essa versão.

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

A imagem do painel contém apenas o binário em Go, curl, os certificados das autoridades certificadoras e tzdata. As ferramentas de testes de invasão ficam na imagem separada do ambiente isolado. `./skills` e `./data` são montados como volumes. Veja os modos disponíveis em <strong>Ambiente isolado e ferramentas</strong>.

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

<strong>Concorrência</strong> — número de executores por tarefa nas Configurações do sistema (padrão de 3).

<strong>Portas</strong> — `./start.sh -addr :8787 -proxy :8788`.

### Referência das variáveis de ambiente

| Variável | Valor padrão | Finalidade |
|---|---|---|
| `ARTEX_PG_DSN` | de `config.json` | DSN de conexão com o PostgreSQL |
| `ARTEX_SANDBOX_MODE` | `local` | Modo de execução das ferramentas no painel ou em um contêiner temporário |
| `ARTEX_SANDBOX_IMAGE` | `artex-sandbox` | Imagem do contêiner isolado |
| `ARTEX_SANDBOX_SUBNET` / `ARTEX_SANDBOX_GATEWAY` | automático | Rede e gateway do ambiente isolado |
| `ARTEX_SANDBOX_CPUS` / memória | `1` | Limites de recursos por contêiner isolado |
| `ARTEX_SANDBOX_ALLOW_NET_RAW` | desativado | Permissão de acesso a sockets brutos no ambiente isolado |
| `ARTEX_DOCKER_API_VERSION` | `1.44` | Versão da API do mecanismo para o serviço do Docker ou o proxy de socket |
| `ARTEX_GATEWAY_RULE_PRIO` | automático | Prioridade da regra de roteamento do dispositivo TUN |
| `ARTEX_GATEWAY_MITM_ADDR` | - | Endereço do proxy de registro do painel que recebe o tráfego do gateway |
| `ARTEX_HOST_DATA_DIR` | `./data` | Caminho do host montado nos contêineres isolados |
| `ARTEX_LLM_PROVIDER` / `MODEL` / `BASE_URL` / `PROXY` | - | Valores padrão do LLM quando nenhum perfil é selecionado na interface |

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
- Prévia com dados simulados: `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Arquitetura

O ARTEX Reloaded é um <strong>sistema autônomo de testes de invasão com vários agentes baseados em modelos de linguagem (LLM)</strong>. O backend monolítico em Go incorpora o frontend em Next.js e usa PostgreSQL. O SDK `norma` fornece os recursos dos agentes. O núcleo combina um <strong>modelo de grafo duplo</strong> com dois mecanismos de autonomia que dão continuidade às cadeias de ataque, a <strong>troca de informações entre executores no nível dos processos</strong> e uma <strong>lista de tarefas compartilhada que o planejador mantém entre as rodadas</strong>.

### Visão geral das camadas

```mermaid
flowchart TB
  subgraph UI["Frontend - Next.js incorporado com go:embed"]
    W["Painel - Tarefas - Ativos - Cobertura - Tráfego - Sessões - Configurações"]
  end
  subgraph SRV["Servidor - Go net/http"]
    API["REST /api - JWT - Fluxo SSE"]
    ENG["Motor - Ciclo de distribuição"]
    MGR["Gerenciador - Ciclo de vida das tarefas, do motor e do armazenamento"]
  end
  subgraph AG["Agentes"]
    GOALS["Objetivos - Decomposição do objetivo"]
    PLAN["Planejador"]
    WORK["Executor"]
    REP["Gerador de relatórios"]
  end
  subgraph SBX["Ambiente isolado"]
    GW["artex-gateway - TUN e pilha de rede do gVisor"]
    SC["Contêiner temporário - Ferramentas"]
    TP["Proxy de tráfego - Registro MITM"]
  end
  subgraph PG["PostgreSQL 16"]
    EG[("Grafo de exploração")]
    AG2[("Grafo de ativos")]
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

O painel é distribuído em um único binário. Durante a compilação, `go:embed` incorpora a exportação do Next.js (`-tags embedui`). Isso dispensa um servidor web separado. O frontend e a API compartilham a mesma origem e dispensam o uso de CORS.

### Ambiente isolado e ferramentas

As ferramentas dos agentes são executadas em um de dois modos.

| Modo | Onde as ferramentas são executadas | Quando usar |
|---|---|---|
| `local` (padrão) | Dentro do contêiner do painel | É a opção mais simples. As ferramentas compartilham o espaço de nomes do painel. |
| `docker` | Um contêiner temporário `artex-sbx-*` por execução | Permite o isolamento com permissões reduzidas, sistema de arquivos próprio e saída pelo gateway. |

No modo `docker`, o painel se comunica com o serviço do Docker por meio de um **proxy de socket**. Antes de encaminhar cada solicitação, o proxy valida a configuração do contêiner, as capacidades, os volumes montados e a rede. Isso impede que um agente solicite um contêiner privilegiado.

O tráfego de saída do ambiente isolado passa por um dispositivo TUN do `artex-gateway`. A pilha de rede do gVisor processa as conexões e as encaminha ao proxy de registro do painel. A visualização de tráfego mostra cada solicitação.

O gateway usa uma prioridade livre abaixo da menor prioridade existente no host. Em hosts com roteamento por políticas, as regras de prioridade fixa podem ficar sem efeito. Se o gateway não conseguir instalar a regra, a inicialização será interrompida para evitar uma indicação incorreta de funcionamento.

### Grafo duplo — exploração e ativos

- <strong>Grafo de ativos</strong> (global, compartilhado): fonte única de verdade entre tarefas. Nós `root_domain / subdomain / ip / service / app / endpoint`, agrupados por empresa.
- <strong>Grafo de exploração</strong> (por tarefa): o rasto de raciocínio de uma tarefa. Nós `goal / intent / fact / finding / hint`, ligados por arestas como `spawns / derived_from / yields / proves`.
- As <strong>âncoras</strong> ligam os dois grafos por meio de `exploration_anchors(node_id, asset_id)`.

```mermaid
flowchart LR
  G["Objetivo - O que precisa ser demonstrado"] -->|gera| I1["Intenção A"]
  I1 -->|produz| F1["Fato - O que foi observado"]
  F1 -->|gera| I2["Intenção B"]
  I2 -->|produz| FD["Achado - Vulnerabilidade"]
  FD -->|comprova| G
  F1 -.->|âncora| ASSET[("Grafo de ativos")]
  FD -.->|âncora| ASSET
```

Um objetivo só é cumprido quando um achado documentado em um relatório escrito o comprova. `prove_goal` rejeita achados sem relatório. Neste fork, também rejeita relatórios que apenas repetem o objetivo.

### Motor e ciclo de vida das intenções

O motor é orientado a eventos. Cada alteração no grafo ativa o planejador, que distribui as intenções. Os executores assumem as intenções, executam o trabalho e registram os resultados nos dois grafos até comprovar o objetivo.

```mermaid
sequenceDiagram
  autonumber
  participant EV as Alterações agrupadas do grafo
  participant P as Planejador
  participant FR as Intenções pendentes
  participant W as Executor
  participant PX as Proxy de registro
  participant DB as Grafos e atividade
  EV->>P: Ativação com a visão geral
  P->>FR: add_intent (objetivo, destino, expectativas)
  FR->>W: Assumir uma intenção
  W->>PX: Chamadas de ferramentas
  PX-->>W: Resposta e tráfego registrado
  W->>DB: record_fact / update_finding_report
  DB->>EV: O grafo mudou
  P->>DB: prove_goal após o registro das evidências
```

O SDK aplica os limites de tempo e de turnos. Quando um deles é atingido, interrompe a ferramenta em uso, executa um turno de encerramento e registra o motivo do término da intenção. Neste fork, o executor conhece os limites desde o início e pode registrar o que confirmou antes de uma interrupção.

### Troca de informações entre executores

Na mesma tarefa, os executores consultam os registros uns dos outros por meio de `search_all_worker_traces(q)` e `get_worker_trace(intent_id, step_ids)`.

```mermaid
flowchart LR
  WA["Executor A - Intenção 12"] -->|cada etapa| ACT[("Grafo de exploração - Registro de atividades")]
  WB["Executor B - Intenção 34"] -->|cada etapa| ACT
  WC["Executor C - Intenção 56"] ==>|"1) search_all_worker_traces"| ACT
  ACT ==>|"2) Etapas correspondentes de A e B, sem as de C"| WC
  WC ==>|"3) get_worker_trace"| ACT
  ACT ==>|"4) Conteúdo completo da etapa"| WC
```

A troca ocorre entre processos. Cada executor pode consultar diretamente o que os outros fizeram sem que essas informações precisem constar nas instruções que recebe.

### Lista de tarefas do planejador entre rodadas

O planejador mantém uma lista por tarefa entre ativações. A cadeia de exploração é registrada uma única vez e cada etapa é distribuída à medida que suas dependências são atendidas.

### Registro de tráfego

O sistema registra todas as solicitações do agente, inclusive as que ele não seleciona para salvar. O proxy de registro encerra as conexões TLS por meio de uma autoridade certificadora do ambiente isolado. A visualização de tráfego e os relatórios de achados incluem as respostas, preservando as evidências necessárias para reproduzir cada achado.

### O que muda neste fork

| Versão de origem v0.3.39 | Este fork |
|---|---|
| A versão da API do mecanismo é fixa em 1.43 e o ambiente isolado em contêiner não inicia com Docker 25 ou posterior. | A versão é configurável e o padrão é 1.44. |
| A regra do gateway tem prioridade fixa 218 e pode perder efeito sem aviso em hosts com roteamento por políticas. | O sistema escolhe uma prioridade livre abaixo da menor do host e interrompe a inicialização se a regra não puder ser instalada. |
| Cada reinicialização duplica a regra de roteamento. | A regra existente é reutilizada e as duplicatas são removidas. |
| O mesmo objetivo aparece várias vezes em `set_goals`. | O nó é reutilizado mesmo quando o objetivo é reformulado. |
| Um achado sem relatório pode comprovar um objetivo. | É obrigatório apresentar um relatório que vá além de repetir o objetivo. |
| As regras de qualidade dos objetivos ficam em instruções editáveis. | O código acrescenta as regras ao final e as preserva quando as instruções são editadas. |
| O executor desconhece seus limites de execução. | Ele conhece os limites desde o início e recebe a orientação de registrar os fatos antes de atingi-los. |
| Não há relatório de encerramento quando um objetivo conclui a tarefa. | É solicitado um relatório de encerramento. |
| As conversas iniciadas aparecem apenas na lista global. | Também aparecem na tarefa correspondente, com o agente e o título. |
| As opções de `no_result` e o prazo ficam em cache na inicialização. | Os valores são lidos novamente durante a execução. |
| Uma tarefa sem planejamento pode ser marcada como concluída. | A conclusão exige pelo menos uma intenção. |
| A intenção inicial repete o objetivo. | Ela descreve uma primeira etapa concreta. |
| As intenções que esgotam seus limites ficam sem explicação. | O motivo é registrado. |

---

## Comunidade

Consulte o [guia da comunidade](community/README.pt.md) para solicitar correções na documentação ou indicar como prefere receber os créditos pela sua contribuição.

Para [corrigir dados pessoais](../../CODE_OF_CONDUCT.md#correcting-or-removing-personal-information), [relatar uma conduta inadequada](../../CODE_OF_CONDUCT.md#reporting) ou [informar um problema de segurança](../../SECURITY.md#reporting-a-vulnerability), use o canal privado adequado. Não publique nomes nem informações sensíveis.

<p align="center">
  <a href="mailto:offensivecollective@protonmail.com"><img src="https://img.shields.io/badge/Email-offensivecollective%40protonmail.com-8B89CC?style=for-the-badge&amp;logo=protonmail&amp;logoColor=white" alt="E-mail"/></a>
  <a href="https://t.me/Artex_Reloaded"><img src="https://img.shields.io/badge/Telegram-Artex__Reloaded-26A5E4?style=for-the-badge&amp;logo=telegram&amp;logoColor=white" alt="Telegram"/></a>
  <a href="https://github.com/OffensiveCollective"><img src="https://img.shields.io/badge/GitHub-OffensiveCollective-181717?style=for-the-badge&amp;logo=github&amp;logoColor=white" alt="GitHub"/></a>
</p>

[Documentação do projeto](../README.md) · [Como contribuir](../../CONTRIBUTING.md) · [Registro de alterações](../../CHANGELOG.md)

---

## Licença

O arquivo [LICENSE](../../LICENSE) contém a GNU Affero General Public License v3.0. A [linha de direitos autorais no cabeçalho](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/LICENSE#L1-L5) menciona a Free Software Foundation. Para consultar os créditos do projeto, veja o [aviso do repositório de origem](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729) e [FORK.md](../../FORK.md).

> **Aviso sobre o fork** — O ARTEX Reloaded é uma versão modificada de [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX) (AGPL-3.0). A OffensiveCollective modifica e mantém esta versão desde 1º de dezembro de 2026.

> ARTEX Reloaded destina-se apenas a testes de segurança autorizados, estudo pessoal e validação técnica local. Não o utilize contra sistemas que não sejam seus ou para os quais não tenha autorização escrita.
>
> **Restrições adicionais (em inglês).** O [aviso completo](../../README_EN.md#prohibited-conduct) proíbe expressamente testes em sistemas em operação, mesmo com autorização. Consulte o [texto original de RuoJi6/ARTEX v0.3.39](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L731-L753). Este resumo não concede exceções.

<img src="https://capsule-render.vercel.app/api?type=waving&amp;color=gradient&amp;customColorList=0,2,2,5,30&amp;height=120&amp;section=footer" width="100%" alt="footer banner"/>