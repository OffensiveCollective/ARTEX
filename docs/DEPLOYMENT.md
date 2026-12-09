# Deployment

Two ways to put ARTEX on a server: the installer (recommended) or by hand. Both end in the same
place. This page is written for **amd64 and arm64** - the panels are the same, only the image
architecture differs.

## Requirements

| | Minimum | Notes |
|---|---|---|
| CPU | 1 vCPU | the panel idles around 0.1 % |
| RAM | 1 GB | panel + Postgres use about 75 MB idle; add ~2 GB per concurrent sandbox container |
| Disk | 5 GB | images ~670 MB; `data/` grows with traffic recordings |
| OS | any Linux with Docker | tested on Ubuntu 24.04 (arm64) |
| Docker | 20.10+ | 25+ if you want the container sandbox (Engine API 1.44) |
| Kernel | `tun` module + `/dev/net/tun` | container sandbox only; the gateway captures the sandbox traffic through a TUN device |
| IPv4 forwarding | `net.ipv4.ip_forward=1` | container sandbox only; the installer turns it on and persists it |
| Free subnets | two, not routed on the host | container sandbox only; defaults `172.16.16.0/20` (internal) and `172.16.100.0/24` (sandbox) |
| PostgreSQL | 16 | bundled as a container, or bring your own |
| Network | outbound HTTPS | LLM and toolchain |

No GPU, no architecture-specific step. The panel is a static Go binary.

The two fixed subnets exist because the gateway runs with `network_mode: host` and has to know
exactly which ranges belong to ARTEX: it blocks them for the sandbox and it routes the sandbox
subnet through the TUN device. They must not overlap anything the host already routes - the
installer checks `ip route` and moves to `172.20.x` / `172.24.x` when the defaults are taken.

---

## Installer

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
sudo ./deploy/install.sh              # wizard: asks and explains
```

Or non-interactive, for automation:

```bash
sudo ./deploy/install.sh \
  --domain=panel.example.com \
  --email=you@example.com \
  --proxy=caddy \
  --sandbox=docker \
  --yes
```

### What the wizard asks

1. **What the server has and what is missing** - Docker, compose plugin, openssl, curl, free ports,
   whether `ufw` is active, whether `/dev/net/tun` exists, and whether the published image exists
   for this machine's architecture.
2. **Domain** - empty means no TLS and the panel is published on `:8787`.
3. **TLS** - Caddy (automatic, recommended), nginx (nginx + certbot, if you know it), or none.
4. **Email** for Let's Encrypt (expiry notices).
5. **Database** - a new PostgreSQL container, or a DSN to one you already run.
6. **Sandbox** - `docker` (every tool call runs in a throwaway `artex-sbx-*` container) or `local`
   (tool calls run inside the panel container).
7. **Summary** - and only then does it touch anything.

It is idempotent: an existing `.env` is respected, an existing installation is reused, and
`docker compose up -d` only recreates what changed.

### Flags

| Flag | Meaning |
|---|---|
| `--domain=` | public domain; empty = no TLS |
| `--email=` | ACME account email |
| `--proxy=caddy\|nginx\|none` | TLS termination |
| `--db=container\|external` | PostgreSQL |
| `--db-dsn=` | DSN when `--db=external` |
| `--sandbox=docker\|local` | container sandbox (default) or tools inside the panel |
| `--dir=` | install directory (default `/opt/artex`) |
| `--version=` | image tag (default `1.0.0`) |
| `--ufw=auto\|yes\|no` | open the needed ports in `ufw` |
| `--yes` | no questions; takes defaults and the flags given |

Environment equivalents: `ARTEX_DOMAIN`, `ACME_EMAIL`, `ARTEX_VERSION`, `ARTEX_DIR`,
`ARTEX_SANDBOX`.

---

## Sandbox mode

With `--sandbox=docker` (the default) the tool chain is not in the panel image. Every agent command
runs in a container of the `artex-sandbox` image, created and destroyed by the panel through a
Docker API proxy.

```
                    internet
                       |
              +--------+--------+
              |  caddy / nginx  |   :80 :443
              +--------+--------+
                       |  artex-internal (172.16.16.0/20, fixed)
     +-----------------+-------------------+
     |                 |                   |
 postgres      docker-socket-proxy        artex (fixed IP 172.16.16.10)
     |                 |                   |        :8787 loopback only
     |                 +-- Docker API ----+        :8788 recording proxy
     |                                     |
     |                          artex-gateway (host network, /dev/net/tun)
     |                                     |
     +----------------- artex-sandbox (172.16.100.0/24) ------+
                       artex-sbx-* containers, ICC disabled
```

What the installer does for this mode, in this order:

1. Generates the two internal secrets: `ARTEX_DOCKER_PROXY_TOKEN` (panel ↔ Docker API proxy) and
   `ARTEX_GATEWAY_TOKEN` (panel ↔ gateway).
2. Picks the two subnets, writes them to `.env` together with the fixed panel IP
   (`ARTEX_PANEL_IP`, `172.16.16.10` by default) and the gateway address of the sandbox bridge.
3. Creates the `artex-sandbox` network itself, with the fixed subnet, ICC disabled and the
   `artex.managed=true` label. Compose does not create networks that no service joins, and the
   panel creates it *without* a subnet when it is missing - which would leave the gateway routing a
   range that nobody uses. The compose file therefore declares it `external`.
4. `docker pull` the sandbox image **on the host**. The panel cannot do it: the Docker API proxy
   only allows the endpoints the sandbox needs, and the image-pull endpoint is not one of them, so
   a missing image shows up as a 404 when the first task starts.
5. Enables `net.ipv4.ip_forward` (and persists it in `/etc/sysctl.d/99-artex-gateway.conf`).
6. Starts the stack with `--profile caddy` or `--profile nginx` (the proxy containers are compose
   profiles in `deploy/compose.sandbox.yaml`).
7. Checks the result: docker-socket-proxy healthy, gateway container running, the panel logging
   `[sandbox] mode=docker`, and no `policy sync HTTP` errors in the gateway.

### Verifying a sandbox install

```bash
cd /opt/artex

# 1. the panel says docker, and it already created its discovery container
sudo docker compose logs artex | grep '\[sandbox\]'
#   [sandbox] mode=docker image=ghcr.io/offensivecollective/artex-sandbox:1.0.0 network=artex-sandbox ...
#   [sandbox] created & started artex-sbx-...-ephemeral-mcp-discover (...)

# 2. the gateway is in TUN mode and applied its rules
sudo docker compose logs gateway | grep '\[gateway\] mode='
#   [gateway] mode=tun (gVisor netstack deferred-handshake) tun=artex-tun0 dns=:15053 mitm=172.16.16.10:8788

# 3. the gateway authenticates against the panel (this is the one the 1.0.0 install got wrong)
sudo docker compose logs gateway | grep -c 'policy sync HTTP'    # must be 0

# 4. and the panel agrees: gateway.connected=true with a last_seen a couple of seconds old
TOKEN=$(curl -s -X POST http://127.0.0.1:8787/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"ARTEX","password":"<admin password>"}' | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8787/api/proxy/routes \
  | grep -o '"gateway":{[^}]*}'

# 5. the network has the subnet the gateway routes
sudo docker network inspect artex-sandbox -f '{{json .IPAM.Config}}'
```

The gateway polls `/api/internal/gateway/policy` every couple of seconds and authenticates with
`ARTEX_GATEWAY_TOKEN` in the `X-Artex-Gateway-Token` header. If the variable is set on one side and
not the other, the panel answers **401**, the gateway keeps capturing traffic without policy, and
the only visible symptom is that line in its log. Both sides read the same variable, so a `.env`
with the token on both services is all it takes.

### Sandbox resources

| Variable | Default | Meaning |
|---|---|---|
| `ARTEX_SANDBOX_IMAGE` | `ghcr.io/offensivecollective/artex-sandbox:<version>` | image of the throwaway containers |
| `ARTEX_SANDBOX_NETWORK` | `artex-sandbox` | network the sandbox containers join |
| `ARTEX_SANDBOX_SUBNET` / `ARTEX_SANDBOX_GATEWAY` | `172.16.100.0/24` / `172.16.100.1` | what the gateway routes |
| `ARTEX_SANDBOX_MEMORY_MB` / `_CPUS` / `_PIDS_LIMIT` | 2048 / 2 / 256 | limits per container |
| `ARTEX_SANDBOX_ALLOW_NET_RAW` | `true` | lets `nmap`/`ping` use raw sockets inside the sandbox through a file capability |
| `ARTEX_SANDBOX_PROXY_URL` | `auto` | the panel resolves the recording proxy address for the container |
| `ARTEX_TOOL_TIMEOUT_S` | 120 | default timeout of a tool call |

---

## What gets installed

```
/opt/artex/
  compose.yaml          generated for the proxy and sandbox you chose
  .env                  secrets, mode 600
  Caddyfile             when proxy=caddy
  nginx/                when proxy=nginx (config + certbot entrypoint + certs)
  caddy/                when proxy=caddy (certificates, state)
  data/                 the panel's data directory
  tools/curl            wrapper that sends agent egress through the proxy pool
```

| Proxy | Reverse proxy container | Certificate |
|---|---|---|
| `caddy` | `caddy:2-alpine` | requested and renewed by Caddy itself |
| `nginx` | `nginx:alpine` + `certbot/certbot` | requested by certbot on first start, renewed every 12 h; nginx reloads when the file changes |
| `none` | - | none; the panel is published on `:8787` |

In both TLS modes the panel is **not published**: `ARTEX_BIND_ADDR` stays `127.0.0.1`, so 8787 is
only reachable inside the compose network (plus loopback for the gateway and the health check).
HTTP is redirected to HTTPS (308). HSTS, `nosniff`, frame options and no `Server` header are set;
the SSE stream is proxied unbuffered so the activity stream works.

While certbot is getting the real certificate, nginx serves a provisional self-signed one, so the
stack is up from the first second instead of crash-looping. The installer marks that certificate,
and certbot replaces it as soon as Let's Encrypt answers.

---

## Manual installation

If you prefer to see every step. This is the sandbox variant; leave out the sandbox block for the
`local` mode and use `deploy/compose.caddy.yaml`.

```bash
# 1. Docker (skip if you already have it)
curl -fsSL https://get.docker.com | sudo sh

# 2. directories
sudo mkdir -p /opt/artex/{data,caddy/data,caddy/config}
sudo chown -R "$USER":"$USER" /opt/artex

# 3. secrets and fixed ranges
cd /opt/artex
PGPASS="$(openssl rand -hex 16)"
printf 'ARTEX_PG_PASSWORD=%s\n' "$PGPASS" > .env
printf 'ARTEX_VERSION=1.0.0\n' >> .env
printf 'ARTEX_DIR=/opt/artex\n' >> .env
printf 'ARTEX_DOMAIN=panel.example.com\n' >> .env
printf 'ACME_EMAIL=you@example.com\n' >> .env
printf 'ARTEX_SANDBOX_IMAGE=ghcr.io/offensivecollective/artex-sandbox:1.0.0\n' >> .env
printf 'ARTEX_DOCKER_PROXY_TOKEN=%s\n' "$(openssl rand -hex 32)" >> .env
printf 'ARTEX_GATEWAY_TOKEN=%s\n' "$(openssl rand -hex 32)" >> .env
printf 'ARTEX_PG_DSN=postgres://artex:%s@postgres:5432/artex?sslmode=disable\n' "$PGPASS" >> .env
chmod 600 .env

# 4. compose, Caddyfile, curl wrapper
BASE=https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel/deploy
curl -fsS $BASE/compose.sandbox.yaml -o compose.yaml
curl -fsS $BASE/Caddyfile           -o Caddyfile
curl -fsS $BASE/tools/curl          -o tools/curl && chmod +x tools/curl

# 5. sandbox network, fixed subnet (the installer does this for you)
sudo sysctl -w net.ipv4.ip_forward=1
sudo docker network create --driver bridge \
  --subnet 172.16.100.0/24 --gateway 172.16.100.1 \
  --opt com.docker.network.bridge.enable_icc=false \
  --label artex.managed=true artex-sandbox

# 6. the image has to be on the host before the first task
sudo docker pull ghcr.io/offensivecollective/artex-sandbox:1.0.0

# 7. up
docker compose --env-file .env --profile caddy up -d

# 8. check
curl -s http://127.0.0.1:8787/api/health   # from inside the network:
# docker compose exec artex curl -s http://127.0.0.1:8787/api/health
```

Then open `https://panel.example.com/setup`, create the admin password, and add an LLM profile in
**System Settings -> LLM**. Without an LLM the agents do not plan.

---

## Architecture notes

**The published 1.0.0 image is `linux/arm64` only.** It was built on an ARM host; an `amd64`
machine will not find a matching image. Until the 1.0.1 multi-arch build is published, x86-64 users
should build from source:

```bash
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist && cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o dist/amd64/artex ./cmd/artex
docker build --build-arg TARGETARCH=amd64 -t artex-panel:local .
```

To publish both architectures yourself:

```bash
VERSION=1.0.1 PLATFORMS=linux/amd64,linux/arm64 PUSH=1 ./scripts/build-images.sh
```

Building the `amd64` image on an `arm64` host needs QEMU for the `apt` layer only:

```bash
docker run --privileged --rm tonistiigi/binfmt --install amd64
```

**Firewall.** On Oracle Cloud there are two layers: `ufw` on the instance and the VCN security list
in the console. Both must allow the port. A fresh Ubuntu image allows only 22/tcp.

**Ports.** 80 and 443 for the proxy. 8787 only if you pick `--proxy=none`, and even then it is the
only published port. 8788 is never published: it is the recording proxy every agent request passes
through, and the gateway reaches it at `ARTEX_PANEL_IP:8788` over `artex-internal`.

**Two networks, on purpose.** `artex-internal` holds Postgres, the Docker API proxy and the panel,
and nothing else. `artex-sandbox` holds only the throwaway task containers, with ICC disabled so a
compromised task cannot reach the next one. The panel is not a member of the sandbox network: it
talks to the containers through the Docker API, and the gateway, not the bridge, is what the
sandbox uses to leave.

---

## Troubleshooting

| Symptom | Cause | Check |
|---|---|---|
| `https://` fails with a certificate error right after install | certbot/Caddy has not got the real one yet (DNS or port 80 closed) | `docker compose logs -f caddy` or `... logs -f certbot` |
| Panel works locally, not from outside | `ufw` / cloud security list | `sudo ufw status` |
| nginx restarts with 127 | missing certificate (it cannot generate one: `nginx:alpine` has no openssl) | the installer generates it; if you went manual, create it with `openssl req -x509` |
| `port is already allocated` | another stack is using 8787 | `docker ps`, then `docker compose down` on the old one |
| `mode=local` in the logs | container sandbox not enabled | `ARTEX_SANDBOX_MODE=docker` in the compose file, Docker 25+ |
| `[gateway] policy sync HTTP 401` every 2 s | the panel and the gateway do not share `ARTEX_GATEWAY_TOKEN` | `docker compose exec artex printenv ARTEX_GATEWAY_TOKEN` and the same for `gateway`; recreate both |
| First task fails with `404` from the Docker API | sandbox image not on the host (the API proxy does not allow pulls) | `docker pull ghcr.io/offensivecollective/artex-sandbox:<version>` |
| `docker compose up` fails with `network artex-sandbox not found` | the network is declared `external` and nobody created it | `docker network create --subnet 172.16.100.0/24 --gateway 172.16.100.1 --opt com.docker.network.bridge.enable_icc=false --label artex.managed=true artex-sandbox` |
| The gateway starts but the sandbox has no egress | `/dev/net/tun` missing, `ip_forward=0`, or a subnet that overlaps a route/VPN on the host | `docker compose logs gateway`, `sysctl net.ipv4.ip_forward`, `ip route` |
| `[gateway] warn: ... check ARTEX_SANDBOX_SUBNET` | the sandbox network exists with a different subnet than `.env` says | `docker network inspect artex-sandbox -f '{{json .IPAM.Config}}'`; remove and recreate it empty |

On the routing traps we hit in a real installation (subnet outside the routed range, and a rule
priority shadowed by a VPN), see [ARM64.md](ARM64.md).
