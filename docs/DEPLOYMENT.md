# Deployment

Two ways to put ARTEX on a server: the installer (recommended) or by hand. Both end in the same
place. This page is written for **amd64 and arm64** - the panels are the same, only the image
architecture differs.

## Requirements

| | Minimum | Notes |
|---|---|---|
| CPU | 1 vCPU | the panel idles around 0.1 % |
| RAM | 1 GB | panel + Postgres use about 75 MB idle |
| Disk | 5 GB | images ~670 MB; `data/` grows with traffic recordings |
| OS | any Linux with Docker | tested on Ubuntu 24.04 (arm64) |
| Docker | 20.10+ | 25+ if you want the container sandbox (Engine API 1.44) |
| PostgreSQL | 16 | bundled as a container, or bring your own |
| Network | outbound HTTPS | LLM and toolchain |

No GPU, no kernel module, no architecture-specific step. The panel is a static Go binary.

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
  --yes
```

### What the wizard asks

1. **What the server has and what is missing** - Docker, compose plugin, openssl, curl, free ports,
   whether `ufw` is active, and whether the published image exists for this machine's architecture.
2. **Domain** - empty means no TLS and the panel is published on `:8787`.
3. **TLS** - Caddy (automatic, recommended), nginx (nginx + certbot, if you know it), or none.
4. **Email** for Let's Encrypt (expiry notices).
5. **Database** - a new PostgreSQL container, or a DSN to one you already run.
6. **Summary** - and only then does it touch anything.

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
| `--dir=` | install directory (default `/opt/artex`) |
| `--version=` | image tag (default `1.0.0`) |
| `--ufw=auto\|yes\|no` | open the needed ports in `ufw` |
| `--yes` | no questions; takes defaults and the flags given |

Environment equivalents: `ARTEX_DOMAIN`, `ACME_EMAIL`, `ARTEX_VERSION`, `ARTEX_DIR`.

---

## What gets installed

```
/opt/artex/
  compose.yaml          generated for the proxy you chose
  .env                  secrets, mode 600
  Caddyfile             when proxy=caddy
  nginx/                when proxy=nginx (config + certbot entrypoint + certs)
  caddy/                when proxy=caddy (certificates, state)
  data/                 the panel's data directory
```

| Proxy | Reverse proxy container | Certificate |
|---|---|---|
| `caddy` | `caddy:2-alpine` | requested and renewed by Caddy itself |
| `nginx` | `nginx:alpine` + `certbot/certbot` | requested by certbot on first start, renewed every 12 h; nginx reloads when the file changes |
| `none` | - | none; the panel is published on `:8787` |

In both TLS modes the panel is **not published**: 8787 is only reachable inside the compose
network. HTTP is redirected to HTTPS (308). HSTS, `nosniff`, frame options and no `Server` header
are set; the SSE stream is proxied unbuffered so the activity stream works.

While certbot is getting the real certificate, nginx serves a provisional self-signed one, so the
stack is up from the first second instead of crash-looping. The installer marks that certificate,
and certbot replaces it as soon as Let's Encrypt answers.

---

## Manual installation

If you prefer to see every step.

```bash
# 1. Docker (skip if you already have it)
curl -fsSL https://get.docker.com | sudo sh

# 2. directories
sudo mkdir -p /opt/artex/{data,caddy/data,caddy/config}
sudo chown -R "$USER":"$USER" /opt/artex

# 3. secrets
cd /opt/artex
printf 'ARTEX_PG_PASSWORD=%s\n' "$(openssl rand -hex 16)" > .env
printf 'ARTEX_DOMAIN=panel.example.com\n' >> .env
printf 'ACME_EMAIL=you@example.com\n' >> .env
chmod 600 .env

# 4. compose and Caddyfile
curl -fsS https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel/deploy/compose.caddy.yaml -o compose.yaml
curl -fsS https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel/deploy/Caddyfile -o Caddyfile

# 5. up
docker compose --env-file .env up -d

# 6. check
curl -s http://127.0.0.1:8787/api/health   # from inside the network: docker compose exec artex curl -s http://127.0.0.1:8787/api/health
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

**Ports.** 80 and 443 for the proxy. 8787 only if you pick `--proxy=none`. Do not publish 8788: it is
the recording proxy that every agent request passes through.

---

## Troubleshooting

| Symptom | Cause | Check |
|---|---|---|
| `https://` fails with a certificate error right after install | certbot has not got the real one yet (DNS or port 80 closed) | `docker compose logs -f caddy` or `... logs -f certbot` |
| Panel works locally, not from outside | `ufw` / cloud security list | `sudo ufw status` |
| nginx restarts with 127 | missing certificate (it cannot generate one: `nginx:alpine` has no openssl) | the installer generates it; if you went manual, create it with `openssl req -x509` |
| `port is already allocated` | another stack is using 8787 | `docker ps`, then `docker compose down` on the old one |
| `mode=local` in the logs | container sandbox not enabled | `ARTEX_SANDBOX_MODE=docker`, Docker 25+ |

---

## SANDBOX

The container sandbox (`ARTEX_SANDBOX_MODE=docker`) adds a gateway with a TUN device and requires
policy-routing cooperation from the host. That is a separate page: [ARM64.md](ARM64.md) documents it
from a real installation, including the two traps we hit (subnet outside the routed range, and a rule
priority shadowed by a VPN).
