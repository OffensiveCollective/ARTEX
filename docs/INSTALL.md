# Installing ARTEX

One command, no manual steps. This is the dialogue the installer actually runs, taken from a clean
installation of 1.0.1 on Ubuntu 24.04 ARM64 with nothing else on the machine.

## First: ask the machine if it can take it

    git clone --depth 1 -b release/panel https://github.com/OffensiveCollective/ARTEX.git
    cd ARTEX
    sudo ./deploy/install.sh --check

 changes nothing. It prints, for every problem, what happened and the command that fixes it,
and exits 0 when the machine is ready or 2 when something is missing:

    ==> check only: nothing on this machine has been changed
        [ok] image 1.0.1 is published and reachable
        ready: this machine can run the installer

It looks at docker, the compose plugin, openssl/curl/git, , whether 80 and 443 are
taken, whether the image for this architecture is reachable, and whether an  network
or  already exist.

## The questions, in order

| # | Question | Default | Notes |
|---|---|---|---|
| 1 | domain | empty | empty = no TLS, panel on :8787 only |
| 2 | option for the certificate | 1 | 1 Caddy (automatic) - 2 nginx+certbot - 3 no TLS |
| 3 | email for Let's Encrypt | empty | ACME sends expiry notices here |
| 4 | option for the database | 1 | 1 PostgreSQL container - 2 external, then it asks for the DSN |
| 5 | option for the sandbox | 1 | 1 docker containers (recommended) - 2 local |
| 6 | Continue? | s | prints the plan first; n cancels |
| 7 | Open ports 80 443 in ufw? | s | only if ufw is active |

Question 2 only appears when you gave a domain, and question 3 only with Caddy or nginx.

## The same thing without questions

    sudo ./deploy/install.sh --yes --domain=panel.example.com \
      --proxy=caddy --email=you@example.com --sandbox=docker

| Flag | Meaning |
|---|---|
| `--domain=FQDN` | public name and certificate name |
| `--proxy=caddy` / `nginx` / `none` | TLS terminator |
| `--email=ADDR` | ACME contact |
| `--db=container` / `external` + `--db-dsn=...` | where PostgreSQL lives |
| `--sandbox=docker` / `local` | tools in containers, or in the panel |
| `--dir=/opt/artex` | installation directory |
| `--version=1.0.1` | image tag to deploy |
| `--ufw=auto` / `open` / `skip` | whether it touches the firewall |
| `--check` | inspect only |
| `--yes` / `-y` | never ask |

Without a terminal every question takes its default **and the installer says so**: a piped run used
to install with no domain and no proxy without a word.

## What it does, phase by phase

| Phase | What happens |
|---|---|
| 1/8 inspecting the server | docker, compose, ports, TUN, image for this architecture |
| 2/8 configuration | the questions above |
| 3/8 this is what I am going to do | the plan, printed before touching anything |
| 4/8 installing what is missing | only what is actually absent |
| 5/8 preparing /opt/artex | .env (mode 600, generated DB password), compose, curl wrapper |
| 6/8 sandbox prerequisites | ip_forward, artex-sandbox network, sandbox image on the host |
| 7/8 bringing the stack up | postgres, socket-proxy, panel, gateway, TLS proxy |
| 8/8 health check | waits until the panel really answers |

## What you have to do yourself

Two things, and it says both at the end:

1. **Open 80 and 443** if ufw is active and you answered no, or pass `--ufw=open`.
2. **Create the admin password** at `https://<domain>/setup`, then configure an LLM provider in
   System Settings -> LLM. Without a provider the agents do not plan and tasks do not move.

## Running it again

It is safe to re-run: `.env` is left alone, an existing `artex-internal` network is adopted with its
own subnet instead of being replaced, and containers are recreated only when their config changed.
`--check` afterwards should end in `ready`.

## Verified on

Ubuntu 24.04, ARM64 (Oracle), Docker 29.10.1, nothing installed beforehand: `rc=0`, six containers
up, `https://.../api/health` returns 200, a real certificate from the ACME CA, `html lang=en`.
