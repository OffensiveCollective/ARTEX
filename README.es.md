<div align="center">

# ARTEX

Sistema Autónomo de Pentesting con IA (Backend en Go + Frontend en Next.js)

<p>
  <a href="https://www.chainreactors.ai" target="_blank" rel="noopener noreferrer">
    <img src="screenshots/chainreactors.png" alt="ChainReactors" height="45" />
  </a>
</p>

<p>
  <strong>Demo en vivo:</strong> <a href="https://artex-demo-ruoji6.vercel.app/" target="_blank" rel="noopener noreferrer">https://artex-demo-ruoji6.vercel.app/</a>
</p>

<p>
  <a href="README.md"><strong>English</strong></a> |
  <a href="README.es.md"><strong>Español</strong></a> |
  <a href="README.pt.md"><strong>Português</strong></a> |
  <a href="README.zh.md"><strong>中文</strong></a>
</p>

</div>

---

Este repositorio ([RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX)) es un fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preservando el historial de commits original y la licencia AGPL-3.0, ahora mantenido por [ChainReactors](https://www.chainreactors.ai). Los paquetes de release están disponibles en los Releases de este repositorio, y las imágenes Docker [ruoji6/artex](https://hub.docker.com/r/ruoji6/artex) se construyen y publican mediante GitHub Actions.

---

## Créditos

Mist Security Team · Mingxi · wowo

---

## Capturas de pantalla

> Demo interactiva completa en [Demo en vivo](https://artex-demo-ruoji6.vercel.app/).

<table>
<tr>
<td width="50%" align="center"><strong>Panel</strong><br/>(Resumen / Uso de Tokens / Actividad)</td>
<td width="50%" align="center"><strong>Lista de Tareas</strong></td>
</tr>
<tr>
<td><img src="screenshots/dashboard.png" alt="Panel" width="100%"/></td>
<td><img src="screenshots/tasks.png" alt="Tareas" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Tarea · Ejecución</strong><br/>(Sesiones / Llamadas a Herramientas)</td>
<td width="50%" align="center"><strong>Cadena de Exploración</strong></td>
</tr>
<tr>
<td><img src="screenshots/sessions.png" alt="Ejecución" width="100%"/></td>
<td><img src="screenshots/graph.png" alt="Grafo" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Hallazgos</strong></td>
<td width="50%" align="center"><strong>Activos</strong></td>
</tr>
<tr>
<td><img src="screenshots/findings.png" alt="Hallazgos" width="100%"/></td>
<td><img src="screenshots/assets.png" alt="Activos" width="100%"/></td>
</tr>
<tr>
<td colspan="2" align="center"><strong>Grafo de Cobertura de Activos</strong><br/>(Layout de fuerza dirigida)</td>
</tr>
<tr>
<td colspan="2"><img src="screenshots/assets_test.png" alt="Cobertura" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Grabación de Tráfico</strong></td>
<td width="50%" align="center"><strong>Diálogo Humano-en-el-bucle</strong></td>
</tr>
<tr>
<td><img src="screenshots/traffic.png" alt="Tráfico" width="100%"/></td>
<td><img src="screenshots/chat.png" alt="Chat" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Gestión de Agentes</strong></td>
<td width="50%" align="center"><strong>Configuración LLM</strong></td>
</tr>
<tr>
<td><img src="screenshots/agents.png" alt="Agentes" width="100%"/></td>
<td><img src="screenshots/llm.png" alt="LLM" width="100%"/></td>
</tr>
<tr>
<td width="50%" align="center"><strong>Aprobación de Interceptación</strong></td>
<td width="50%" align="center"><strong>Logs del Backend</strong></td>
</tr>
<tr>
<td><img src="screenshots/intercept.png" alt="Interceptación" width="100%"/></td>
<td><img src="screenshots/logs.png" alt="Logs" width="100%"/></td>
</tr>
</table>

---

## Instalación

> Requiere una base de datos <strong>PostgreSQL</strong>; la exploración requiere configurar un <strong>LLM</strong> (`ANTHROPIC_API_KEY` o `OPENAI_API_KEY`, también configurable desde la UI).

### Opción 1: Script de instalación con un clic (Recomendado)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
./install.sh
```

El script: detecta / instala Docker automáticamente, luego te deja elegir <strong>① Docker completo</strong> o <strong>② Compilación y ejecución local</strong>:

- <strong>① Docker completo</strong>: Establece una contraseña de Postgres (o Enter para aleatoria), genera `.env` automáticamente, ejecuta `docker compose up -d`.
- <strong>② Ejecución local</strong>: Elige base de datos (conectar existente o crear con Docker), genera `config.json`, compila binario único con `go`, lanza.

Después de la instalación, abre <strong>http://localhost:8787</strong> (la primera visita va a `/setup` para establecer la contraseña de administrador).

### Opción 2: Docker Compose (Manual)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
cp .env.example .env          # Rellena POSTGRES_PASSWORD, opcionalmente ANTHROPIC_API_KEY
docker compose up -d          # Descarga la imagen ruoji6/artex + postgres
# http://localhost:8787
```

La imagen incluye herramientas comunes (ripgrep/curl/vim/npm/nmap); `./skills` y `./data` se montan como volúmenes para persistencia.

### Opción 3: Descargar binario precompilado (Releases)

Descarga el zip para tu plataforma desde [Releases](https://github.com/RuoJi6/ARTEX/releases), descomprime para obtener `artex` + `start.sh` (Windows: `start.bat`) + `skills/` + `config.example.json`:

```bash
cp config.example.json config.json   # Rellena la conexión a la base de datos
./start.sh                           # http://localhost:8787
```

### Opción 4: Compilar desde el código fuente

```bash
# 1) Exportación estática del frontend
cd web && npm ci && npm run build:static && cd ..
# 2) Crear directorio de embebido
mkdir -p server/webui/dist
# 3) Copiar la salida estática
cp -r web/out/. server/webui/dist
# 4) Compilar (usar -tags embedui para embeber el frontend)
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### Opción 5: Build de release multiplataforma

```bash
./build.sh --release
# Salida: dist/artex-0.3.3-*.zip
```

---

## Configuración

<strong>Base de datos</strong> (`config.json`, o sobreescribir con la variable de entorno `ARTEX_PG_DSN`):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "tupass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

<strong>LLM</strong>: `export ANTHROPIC_API_KEY=sk-...` (o `OPENAI_API_KEY`), también configurable en la UI bajo Configuración LLM.
Opcional: `ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` / `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY`.

<strong>Concurrencia</strong>: El número de work agents por tarea se configura en Ajustes del Sistema (por defecto: 3).

<strong>Parámetros comunes</strong>: `./start.sh -addr :8787 -proxy :8788` (`-addr` para frontend+API, `-proxy` para proxy de grabación de tráfico).

---

## Actualización y Upgrade

> Las actualizaciones solo reemplazan el binario, no los datos: el volumen de Postgres `pgdata`, `./data` (jwt.key / SQLite etc.) y `./skills` se conservan. <strong>La migración de base de datos es automática</strong> — `artex` ejecuta `schema.sql` de forma idempotente en cada inicio.

### Opción 1: Actualización con un clic via UI (Recomendado)

En la página de <strong>Ajustes del Sistema</strong> (barra lateral → `/system/settings`), la tarjeta <strong>Versión y Actualización</strong> te permite comprobar e instalar nuevas versiones sin iniciar sesión en el servidor.

### Opción 2: Script de actualización

```bash
cd ARTEX
./update.sh
```

### Opción 3: Docker Compose (Manual)

```bash
cd ARTEX
git pull
docker compose pull artex
docker compose up -d artex
docker image prune -f
```

---

## Copia de seguridad y Migración

En <strong>Ajustes del Sistema → Sistema y Cuenta → Copia de seguridad y Migración</strong>:

- <strong>Descargar copia</strong>: Genera un único archivo `artex-backup-<timestamp>.tar.zst`. Incluye todas las tablas de negocio de PostgreSQL, el directorio de datos y el directorio de skills.
- <strong>Restaurar desde copia</strong>: Instala ARTEX en una máquina nueva, inicia sesión, sube el archivo de copia. El servidor lo desempaqueta, valida y reinicia.

---

## Desarrollo

```bash
./dev.sh    # Backend(:8787) + Proxy de tráfico(:8788) + Frontend next dev(:5173)
```

- Backend: `go run ./cmd/artex` (sin `-tags embedui`, el frontend no se embebe)
- Frontend: `cd web && npm run dev` (`/api` hace reverse-proxy al backend, con hot reload)
- Tests: `go test ./...`
- Mock preview (sin backend): `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## Arquitectura del Sistema

ARTEX es un <strong>sistema de pentesting autónomo impulsado por múltiples agentes LLM</strong>: backend monolítico en Go (frontend Next.js embebido) + PostgreSQL. Las capacidades del agent las proporciona el SDK [`norma`](https://github.com/Autumn-27/norma). El núcleo es una <strong>arquitectura de doble grafo</strong> con dos mecanismos de autonomía: <strong>intercambio de información a nivel de proceso entre workers</strong> y <strong>todolist compartido multi-ronda del planner para cadenas de ataque estables</strong>.

### Arquitectura de doble grafo: Grafo de Exploración + Grafo de Activos

- <strong>Grafo de Activos (global, compartido)</strong>: Fuente única de verdad para activos entre todas las tareas. Nodos: `root_domain / subdomain / ip / service / app / endpoint`, asociados a empresas.
- <strong>Grafo de Exploración (por tarea, independiente)</strong>: El proceso de pensamiento y progreso de una única tarea. Nodos: `goal / intent / fact / finding / hint`, conectados por aristas como `spawns / derived_from / yields / proves` para formar una cadena de linaje.
- <strong>Conectados via anchors</strong>: `exploration_anchors(node_id, asset_id)` vincula intents/facts/findings a activos específicos.

### Motor y Ciclo de vida de Intents

El motor es <strong>event-driven</strong>: cualquier cambio en el grafo despierta al planner, que despacha intents, los workers los toman y ejecutan, escribiendo resultados en ambos grafos hasta que el objetivo se demuestra (`prove_goal`).

### Intercambio de información a nivel de proceso entre workers

Los workers pueden buscar en las trazas de ejecución de otros workers dentro de la misma tarea usando `search_all_worker_traces(q)` y `get_worker_trace(intent_id, step_ids)`, permitiendo flujo de información entre workers sin romper límites.

### Todolist compartido multi-ronda del Planner

El planner mantiene un <strong>todolist compartido por tarea y entre despertares</strong> que registra una cadena de explotación en serie una vez, luego despacha intents paso a paso a través de múltiples despertares a medida que se satisfacen las dependencias.

---

## Comunidad

Sigue la cuenta oficial de WeChat <strong>SecSentry</strong> para unirte al grupo de discusión.

<div align="center">

<img src="screenshots/wx.png" alt="WeChat SecSentry" width="480" />

</div>

---
## Referencias

https://github.com/oritera/Cairn

---

## Licencia y Exención de responsabilidad

Este proyecto es un fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preservando el historial de commits original y los derechos de autor del upstream, ahora mantenido por [ChainReactors](https://www.chainreactors.ai). Licenciado bajo <strong>GNU Affero General Public License v3.0 (AGPL-3.0)</strong> para estudio personal e investigación educativa. Véase [LICENSE](LICENSE) para los términos completos.

<strong>Uso comercial</strong>: Para uso comercial o de código cerrado sin obligaciones AGPL-3.0, contacta con [business@chainreactors.ai](mailto:business@chainreactors.ai).

<strong>ARTEX (fork de [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)), mantenido por [ChainReactors](https://www.chainreactors.ai)</strong>

> ⚠️ ARTEX está destinado únicamente para aprendizaje personal, investigación de código y validación técnica local. No debe usarse para lanzar pruebas reales contra ningún sistema o sitio web en línea.
