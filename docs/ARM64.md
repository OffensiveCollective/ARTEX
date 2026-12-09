# ARM64 deployment guide

Tested end to end on a clean **Oracle Cloud ARM (Ampere A1) instance**: Ubuntu 24.04.5 LTS, `aarch64`,
2 vCPU, 11.9 GB RAM, 193 GB disk. Every command below was run on that machine, in that order, and
the result is what the document reports.

The goal of this page is simple: someone with an ARM64 server should be able to go from a bare
install to a working panel without guessing, and should know in advance what will bite them.

---

## 1. Minimum requirements

| | Minimum | Tested on | Notes |
|---|---|---|---|
| CPU | 1 vCPU | 2 vCPU (Ampere A1) | the panel idles at ~0.1% |
| RAM | 1 GB | 11.9 GB | stack uses ~75 MB idle (panel + Postgres) |
| Disk | 5 GB | 193 GB | images ~670 MB, data grows with traffic recordings |
| OS | any distro with Docker | Ubuntu 24.04.5 LTS `aarch64` | nothing distro-specific is used |
| Docker | 25 or newer (Engine API 1.44) | 29.10.1 | needed only for `ARTEX_SANDBOX_MODE=docker` |
| PostgreSQL | 16 | 16-alpine in the bundled compose | or point `ARTEX_PG_DSN` at your own |
| Network | outbound HTTPS | - | for the LLM and for the toolchain |

No GPU, no special kernel module, no ARM-specific build step: the published image already contains an
`aarch64` binary.

### Ports

| Port | Why |
|---|---|
| 22/tcp | SSH |
| 8787/tcp | the panel (HTTP). This is what you open to reach the UI |
| 80, 443/tcp | optional - only if you put a reverse proxy in front for TLS |
| 8788/tcp | optional - the traffic recording proxy, if you want it reachable |

On **Oracle Cloud** the firewall has two layers and both must allow the port:

1. the instance firewall (`ufw`), and
2. the **VCN security list / network security group** in the cloud console.

A port open in one and closed in the other looks exactly like "the service is down". On a fresh
Ubuntu image `ufw` allows **only 22**; that is the first thing to check when the panel does not answer.

---

## 2. Install

### 2.1 Docker

```bash
curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
sudo sh /tmp/get-docker.sh
sudo usermod -aG docker "$USER"      # log out and back in, or use sudo for the next command
docker --version                     # tested with 29.10.1
docker compose version               # tested with v5.8.1
```

### 2.2 Open the panel port

```bash
sudo ufw allow 8787/tcp
sudo ufw allow 80/tcp 443/tcp        # optional, only for a TLS reverse proxy
sudo ufw status
```

And in the Oracle console: **VCN -> Security Lists -> Ingress Rules** add `0.0.0.0/0` to TCP 8787 if
you want it reachable from the internet. Restricting it to your own IP is better.

### 2.3 Deploy

```bash
sudo mkdir -p /opt/artex/data
sudo chown -R "$USER":"$USER" /opt/artex
cd /opt/artex
```

`/opt/artex/compose.yaml`:

```yaml
name: artex-test

services:
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: artex
      POSTGRES_PASSWORD: ${ARTEX_PG_PASSWORD}
      POSTGRES_DB: artex
    volumes:
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U artex -d artex"]
      interval: 10s
      timeout: 5s
      retries: 10

  artex:
    image: ghcr.io/offensivecollective/artex-panel:1.0.0
    restart: unless-stopped
    depends_on:
      postgres:
        condition: service_healthy
    environment:
      ARTEX_PG_DSN: postgres://artex:${ARTEX_PG_PASSWORD}@postgres:5432/artex?sslmode=disable
      ARTEX_HOST_DATA_DIR: /opt/artex/data
    ports:
      - "8787:8787"
    volumes:
      - ./data:/app/data

volumes:
  pgdata:
```

`/opt/artex/.env` (mode `600`, never commit it):

```bash
ARTEX_PG_PASSWORD=<32 hex characters from openssl rand -hex 16>
```

```bash
docker compose up -d
docker compose ps          # postgres must reach (healthy) before artex starts
```

### 2.4 First run

Open `http://<your-host>:8787`. The first visit redirects to `/setup`, where you create the admin
password. The user is always `ARTEX`; the password is whatever you set there.

Equivalent from a shell:

```bash
curl -s -X POST http://127.0.0.1:8787/api/auth/init \
  -H 'Content-Type: application/json' \
  -d '{"password":"<your admin password>"}'
```

Then log in and add an LLM profile (**System Settings -> LLM**). Nothing runs until an LLM is
configured: the planner cannot plan without one.

---

## 3. Verify

```bash
curl -s http://127.0.0.1:8787/api/health          # {"ok":true}
docker compose -f /opt/artex/compose.yaml ps      # both services up
docker stats --no-stream                          # panel ~22 MiB, postgres ~53 MiB idle
```

From outside, using the DNS name instead of the IP:

```bash
curl -s http://artex-test-panel.duckdns.org:8787/api/health
```

Measured footprint on the test instance, idle:

| | RAM | CPU |
|---|---|---|
| `artex` (panel) | 22.3 MiB | 0.11 % |
| `postgres` | 52.9 MiB | 0.51 % |
| images on disk | `artex-panel:1.0.0` 246 MB + `postgres:16-alpine` 426 MB | |
| `data/` after first boot | 648 KB | |

---

## 4. What we learned on ARM64

**The published image is `linux/arm64` only.** It was built on an ARM64 host, so the manifest has a
single platform entry. That is fine on an ARM64 machine - the case here - and it means an `amd64`
host will not find a matching image. A multi-arch build
(`docker buildx --platform linux/amd64,linux/arm64`) is the fix and is not done yet. **If you are on
x86-64, build from source for now.**

**The image reports version `dev`.** `/api/version` answers `{"version":"dev"}` because the binary
inside the image was built without `-X main.version=...`. Cosmetic, but confusing when you are trying
to find out what you are running. The release zips do carry the version; the image will in the next
build.

**Nothing in the stack is architecture specific.** The panel is a static Go binary
(`CGO_ENABLED=0`), Postgres ships a multi-arch image, and the toolchain lives in the sandbox image.
There is no emulation, no QEMU, no 32-bit compatibility layer involved.

**`ufw` starts closed.** A fresh Ubuntu image allows only 22/tcp. This is the single most common
reason a correctly started panel looks dead from outside. Check `ufw` and the cloud security list
before debugging the container.

**Do not publish 8788 by accident.** It is the recording proxy: everything the agents send passes
through it. It is meant to be reached by the sandbox through the internal network, not from the
internet.

---

## 5. Troubleshooting

| Symptom | Likely cause | Check |
|---|---|---|
| `curl` to `:8787` times out from outside, works from the host | `ufw` or the cloud security list | `sudo ufw status`, VCN ingress rules |
| Container restarts in a loop | Postgres not ready, or bad DSN | `docker compose logs artex` |
| `{"ok":true}` but nothing works in the UI | no LLM profile configured | System Settings -> LLM |
| `permission denied` running `docker` | user not in the `docker` group yet | log out and back in, or `newgrp docker` |
| no `amd64` entry in `docker manifest inspect` | the image is ARM64-only | build from source |
| `mode=local` in the logs | container sandbox not enabled | `ARTEX_SANDBOX_MODE=docker`, Docker 25+ |

---

## 6. What is not covered here

The container sandbox (`ARTEX_SANDBOX_MODE=docker`) needs the gateway, a TUN device and policy
routing, and it has its own requirements, including a subnet that does not collide with the host's
routing rules. That is a separate document; this page covers the panel itself, which is what you need
to get a working installation.

---

## 7. Reproduce this test

```bash
# from a clean Ubuntu 24.04 ARM64 machine
curl -fsSL https://get.docker.com | sudo sh
sudo ufw allow 8787/tcp
sudo mkdir -p /opt/artex/data && sudo chown -R "$USER":"$USER" /opt/artex
# write /opt/artex/compose.yaml and /opt/artex/.env as above
cd /opt/artex && docker compose up -d
curl -s http://127.0.0.1:8787/api/health
```

If that prints `{"ok":true}`, you have the same installation this document describes.
