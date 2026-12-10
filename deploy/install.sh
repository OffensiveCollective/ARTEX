#!/usr/bin/env bash
#
# ARTEX - installer for a clean server (amd64 and arm64)
#
# Two ways to use it:
#
#   sudo ./deploy/install.sh                    # wizard: asks and explains
#   sudo ./deploy/install.sh --yes --domain=panel.example.com --email=you@example.com
#
# Flags: --domain= --email= --proxy=caddy|nginx|none --db=container|external --db-dsn=
#        --sandbox=docker|local  --dir= --version= --ufw=auto|yes|no  --yes
#
# It is idempotent: something already done is not repeated. Before changing anything it prints
# what it is going to do, and in wizard mode it asks for confirmation.
#
set -euo pipefail

# ---------------------------------------------------------------- defaults
DOMAIN="${ARTEX_DOMAIN:-}"
EMAIL="${ACME_EMAIL:-}"
PROXY=""            # caddy | nginx | none
DB_MODE=""          # container | external
DB_DSN=""
SANDBOX=""          # docker | local
INSTALL_DIR="${ARTEX_DIR:-/opt/artex}"
VERSION="${ARTEX_VERSION:-1.0.1}"
UFW_MODE="auto"     # auto | yes | no
ASSUME_YES=0
INTERACTIVE=1
REPO_RAW="${REPO_RAW:-https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel}"

# ---------------------------------------------------------------- output
c_reset=$'\033[0m'; c_bold=$'\033[1m'; c_dim=$'\033[2m'; c_ok=$'\033[32m'; c_warn=$'\033[33m'; c_err=$'\033[31m'
say()  { printf '\n%s==>%s %s\n' "$c_bold" "$c_reset" "$*"; }
ok()   { printf '    %s[ok]%s %s\n' "$c_ok" "$c_reset" "$*"; }
warn() { printf '    %s[!]%s %s\n' "$c_warn" "$c_reset" "$*"; }
die()  { printf '\n%s[error]%s %s\n' "$c_err" "$c_reset" "$*" >&2; exit 1; }
ask()  { # ask <question> <default>
  local q="$1" d="${2:-}" r
  if [ "$INTERACTIVE" = "0" ]; then printf '%s' "$d"; return; fi
  if [ -n "$d" ]; then printf '%s [%s]: ' "$q" "$d"; else printf '%s: ' "$q"; fi >&2
  read -r r < "$tty" || true
  [ -z "$r" ] && r="$d"
  printf '%s' "$r"
}
ask_yn() { # ask_yn <question> <s|n>
  local q="$1" d="$2" r
  if [ "$INTERACTIVE" = "0" ]; then [ "$d" = "s" ]; return; fi
  printf '%s (%s/%s) [%s]: ' "$q" "s" "n" "$d" >&2
  read -r r < "$tty" || true
  [ -z "$r" ] && r="$d"
  case "$r" in s|S|y|Y|si|sí) return 0 ;; *) return 1 ;; esac
}

# ---------------------------------------------------------------- arguments
for arg in "$@"; do
  case "$arg" in
    --domain=*)   DOMAIN="${arg#*=}" ;;
    --email=*)    EMAIL="${arg#*=}" ;;
    --proxy=*)    PROXY="${arg#*=}" ;;
    --db=*)       DB_MODE="${arg#*=}" ;;
    --db-dsn=*)   DB_DSN="${arg#*=}" ;;
    --sandbox=*)  SANDBOX="${arg#*=}" ;;
    --dir=*)      INSTALL_DIR="${arg#*=}" ;;
    --version=*)  VERSION="${arg#*=}" ;;
    --ufw=*)      UFW_MODE="${arg#*=}" ;;
    --check)      CHECK_ONLY=1 ;;
    --yes|-y)     ASSUME_YES=1; INTERACTIVE=0 ;;
    --help|-h)    sed -n '2,15p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *)            die "unknown argument: $arg (try --help)" ;;
  esac
done
[ "$ASSUME_YES" = "1" ] && INTERACTIVE=0
tty=""
if [ -r /dev/tty ]; then tty=/dev/tty; elif [ -t 0 ]; then tty=/dev/stdin; fi
[ -z "$tty" ] && INTERACTIVE=0
if [ "$INTERACTIVE" = "0" ]; then
  warn "no terminal: every question takes its default (use --domain= and --proxy= to be explicit)"
fi

[ "$(id -u)" -eq 0 ] || die "this has to run as root:  sudo $0"

# ---------------------------------------------------------------- 1. inventory
say "1/8 inspecting the server"
printf '    system:    %s %s\n' "$(uname -s)" "$(uname -r)"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)  IMG_ARCH="amd64" ;;
  aarch64|arm64) IMG_ARCH="arm64" ;;
  *) warn "untested architecture: $ARCH (the published images are amd64 and arm64)" ; IMG_ARCH="$ARCH" ;;
esac
printf '    machine:   %s (%s)\n' "$ARCH" "$IMG_ARCH"
printf '    memory:    %s MB\n' "$(awk '/MemTotal/{print int($2/1024)}' /proc/meminfo)"
printf '    disk /:    %s free\n' "$(df -h / | awk 'NR==2{print $4}')"

MISSING=""
command -v docker >/dev/null 2>&1 || MISSING="$MISSING docker"
HAVE_COMPOSE=0
if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then HAVE_COMPOSE=1; fi
[ "$HAVE_COMPOSE" = "0" ] && MISSING="$MISSING compose-plugin"
command -v openssl >/dev/null 2>&1 || MISSING="$MISSING openssl"
command -v curl    >/dev/null 2>&1 || MISSING="$MISSING curl"

if [ -z "$MISSING" ]; then
  ok "docker $(docker --version | awk '{print $3}' | tr -d ,), compose $(docker compose version | awk '{print $4}')"
else
  warn "missing:$MISSING"
fi

# published image for this architecture
if command -v docker >/dev/null 2>&1; then
  if docker manifest inspect "ghcr.io/offensivecollective/artex-panel:$VERSION" >/tmp/_manifest.json 2>/dev/null; then
    if grep -q "\"architecture\": \"$IMG_ARCH\"" /tmp/_manifest.json; then
      ok "image $VERSION exists for $IMG_ARCH"
    else
      warn "image $VERSION has no $IMG_ARCH variant; it would have to be built from source"
    fi
  else
    warn "could not check the image manifest for $VERSION (no network, or the image does not exist)"
  fi
fi

# ports
port_busy() { ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "[:.]$1\$"; }
for p in 80 443 8787; do port_busy "$p" && warn "port $p is already in use on this machine"; done

# the container sandbox needs a TUN device on the host
if [ -e /dev/net/tun ]; then
  ok "/dev/net/tun present (needed by the sandbox gateway)"
else
  warn "/dev/net/tun is missing: --sandbox=docker will not work on this host"
fi

UFW_ACTIVE=0
command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active" && UFW_ACTIVE=1
[ "$UFW_ACTIVE" = "1" ] && printf '    firewall:  ufw active\n' || printf '    firewall:  ufw inactive or absent\n'

if [ "${CHECK_ONLY:-0}" = "1" ]; then
  say "check only: nothing on this machine has been changed"
  problems=0
  if ! command -v docker >/dev/null 2>&1; then
    warn "docker is not installed  ->  curl -fsSL https://get.docker.com | sh"
    problems=$((problems+1))
  elif ! docker compose version >/dev/null 2>&1; then
    warn "the docker compose plugin is missing  ->  apt-get install -y docker-compose-plugin"
    problems=$((problems+1))
  fi
  for tool in openssl curl git; do
    command -v "$tool" >/dev/null 2>&1 || { warn "$tool is not installed  ->  apt-get install -y $tool"; problems=$((problems+1)); }
  done
  if [ ! -e /dev/net/tun ]; then
    warn "no /dev/net/tun: the container sandbox needs it  ->  use --sandbox=local, or enable TUN on the host"
    problems=$((problems+1))
  fi
  for p in 80 443; do
    if ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "[:.]$p\$"; then
      warn "port $p is already in use  ->  find the owner with: ss -lntp | grep :$p, then stop it or install with --proxy=none"
      problems=$((problems+1))
    fi
  done
  if docker manifest inspect "ghcr.io/offensivecollective/artex-panel:$VERSION" >/dev/null 2>&1; then
    ok "image $VERSION is published and reachable"
  else
    warn "cannot reach ghcr.io/offensivecollective/artex-panel:$VERSION  ->  check the network, or docker login ghcr.io"
    problems=$((problems+1))
  fi
  if docker network inspect "${ARTEX_NETWORK_INTERNAL:-artex-internal}" >/dev/null 2>&1; then
    warn "network ${ARTEX_NETWORK_INTERNAL:-artex-internal} already exists: the installer will reuse its subnet, not replace it"
  fi
  echo
  if [ "$problems" -eq 0 ]; then
    echo "    ready: this machine can run the installer"
    exit 0
  fi
  echo "    $problems thing(s) to fix first; each one is marked [!] above with the command that fixes it"
  exit 2
fi
# ---------------------------------------------------------------- 2. decisions
say "2/8 configuration"
if [ -z "$DOMAIN" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Do you have a domain pointing at this machine? (leave empty to publish :8787 only)\n'
  DOMAIN="$(ask '    domain' '')"
fi
if [ -n "$DOMAIN" ] && [ -z "$PROXY" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Where should the TLS certificate come from?\n'
  printf '      1) Caddy  - automatic, recommended\n'
  printf '      2) nginx  - nginx + certbot, if you know it\n'
  printf '      3) no TLS - plain HTTP on :8787\n'
  sel="$(ask '    option' '1')"
  case "$sel" in 1) PROXY=caddy ;; 2) PROXY=nginx ;; 3) PROXY=none ;; *) PROXY=caddy ;; esac
fi
[ -n "$DOMAIN" ] && [ -z "$PROXY" ] && PROXY="caddy"
[ -z "$DOMAIN" ] && PROXY="none"

if [ "$PROXY" != "none" ] && [ -z "$EMAIL" ] && [ "$INTERACTIVE" = "1" ]; then
  EMAIL="$(ask '    email for Let'"'"'s Encrypt (expiry notices)' '')"
fi

if [ -z "$DB_MODE" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    PostgreSQL?\n'
  printf '      1) start one for me in Docker (recommended)\n'
  printf '      2) I already have one, here is the connection string\n'
  sel="$(ask '    option' '1')"
  case "$sel" in 2) DB_MODE=external ;; *) DB_MODE=container ;; esac
fi
[ -z "$DB_MODE" ] && DB_MODE="container"
if [ "$DB_MODE" = "external" ] && [ -z "$DB_DSN" ]; then
  DB_DSN="$(ask '    DSN (postgres://user:pass@host:5432/db?sslmode=disable)' '')"
  [ -n "$DB_DSN" ] || die "no DSN, cannot continue"
fi

if [ -z "$SANDBOX" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Sandbox for the agent tooling?\n'
  printf '      1) docker - every tool call runs in a throwaway artex-sbx-* container (recommended)\n'
  printf '      2) local  - tool calls run inside the panel container\n'
  sel="$(ask '    option' '1')"
  case "$sel" in 2) SANDBOX=local ;; *) SANDBOX=docker ;; esac
fi
[ -z "$SANDBOX" ] && SANDBOX="docker"
case "$SANDBOX" in
  docker|local) ;;
  *) die "unsupported --sandbox=$SANDBOX (docker or local)" ;;
esac

# ---------------------------------------------------------------- 3. summary
say "3/8 this is what I am going to do"
printf '    directory:    %s\n' "$INSTALL_DIR"
printf '    version:      %s\n' "$VERSION"
printf '    domain:       %s\n' "${DOMAIN:-(none, the panel is published on 8787)}"
case "$PROXY" in
  caddy) printf '    proxy:        Caddy, automatic certificate for %s\n' "$DOMAIN" ;;
  nginx) printf '    proxy:        nginx + certbot for %s\n' "$DOMAIN" ;;
  none)  printf '    proxy:        no proxy, HTTP on 8787\n' ;;
esac
case "$DB_MODE" in
  container) printf '    database:     PostgreSQL 16 container\n' ;;
  external)  printf '    database:     external (the DSN you supplied)\n' ;;
esac
case "$SANDBOX" in
  docker) printf '    sandbox:      docker containers, gateway in TUN mode\n' ;;
  local)  printf '    sandbox:      local, no container isolation\n' ;;
esac
[ -n "$MISSING" ] && printf '    installing:   %s\n' "$MISSING"
[ "$UFW_ACTIVE" = "1" ] && printf '    ufw:          %s\n' "$UFW_MODE"

if [ "$INTERACTIVE" = "1" ]; then
  ask_yn "    Continue?" "s" || die "cancelled by the user"
fi

# ---------------------------------------------------------------- 4. requirements
say "4/8 installing what is missing"
if ! command -v docker >/dev/null 2>&1; then
  warn "installing Docker from the official repository"
  curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
  sh /tmp/get-docker.sh >/tmp/docker-install.log 2>&1 || { tail -20 /tmp/docker-install.log; die "Docker installation failed"; }
  ok "docker installed"
fi
if ! docker compose version >/dev/null 2>&1; then
  die "the docker compose plugin is missing; install it (apt install docker-compose-plugin) and repeat"
fi
command -v openssl >/dev/null 2>&1 || { apt-get update -qq && apt-get install -y -qq openssl; }
command -v curl    >/dev/null 2>&1 || { apt-get update -qq && apt-get install -y -qq curl; }
ok "requirements covered"

# ---------------------------------------------------------------- helpers
pick() { # pick <name>: copy from ./deploy if we run from a checkout, otherwise download it
  local name="$1" src dst
  src="$(dirname "$0")/$name"
  dst="$INSTALL_DIR/$(basename "$name")"
  if [ -f "$src" ]; then cp "$src" "$dst"; else curl -fsS "$REPO_RAW/deploy/$name" -o "$dst" || die "could not fetch $name"; fi
}

pick_to() { # pick_to <name under deploy/> <relative destination>
  local name="$1" dst="$INSTALL_DIR/$2" src
  src="$(dirname "$0")/$name"
  mkdir -p "$(dirname "$dst")"
  if [ -f "$src" ]; then cp "$src" "$dst"; else curl -fsS "$REPO_RAW/deploy/$name" -o "$dst" || die "could not fetch $name"; fi
}

env_get() { # env_get <KEY>
  grep -m1 "^$1=" "$INSTALL_DIR/.env" 2>/dev/null | cut -d= -f2- || true
}

env_ensure() { # env_ensure <KEY> <VALUE>: only sets it when it is not there yet
  grep -q "^$1=" "$INSTALL_DIR/.env" || printf '%s=%s\n' "$1" "$2" >> "$INSTALL_DIR/.env"
}

# A fixed subnet that the host does not route already. The first three octets are distinctive
# enough to spot a collision in `ip route` without needing ipcalc.
host_taken() { ip -o -4 route show 2>/dev/null | grep -q -F "$1"; }

pick_subnet() { # pick_subnet <candidate#1 subnet> <candidate#1 prefix> ... -> prints the subnet
  local subnet prefix
  for cand in "$@"; do
    subnet="${cand%%|*}"; prefix="${cand##*|}"
    if ! host_taken "$prefix"; then printf '%s' "$subnet"; return 0; fi
  done
  printf '%s' "${1%%|*}"
}
subnet_prefix() { local base="${1%/*}"; printf '%s.' "${base%.*}"; }

# ---------------------------------------------------------------- 5. files
say "5/8 preparing $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"/data "$INSTALL_DIR"/tools
[ "$PROXY" = "caddy" ] && mkdir -p "$INSTALL_DIR"/caddy/{data,config}
[ "$PROXY" = "nginx" ] && mkdir -p "$INSTALL_DIR"/nginx/{conf.d,certbot/{conf,www}}

if [ ! -f "$INSTALL_DIR/.env" ]; then
  umask 077
  printf 'ARTEX_PG_PASSWORD=%s\n' "$(openssl rand -hex 16)" > "$INSTALL_DIR/.env"
  umask 022
  ok "PostgreSQL password generated in .env"
else
  ok ".env already existed, leaving it alone"
fi
env_ensure ARTEX_VERSION "$VERSION"
env_ensure ARTEX_DIR "$INSTALL_DIR"
env_ensure ARTEX_DOMAIN "$DOMAIN"
env_ensure ACME_EMAIL "$EMAIL"

# The bind address is the one knob the proxy choice changes: with TLS the panel is only reachable
# through the proxy, without TLS it has to be published.
if [ "$PROXY" = "none" ]; then BIND_ADDR="0.0.0.0"; else BIND_ADDR="127.0.0.1"; fi
env_ensure ARTEX_BIND_ADDR "$BIND_ADDR"

if [ "$DB_MODE" = "external" ]; then
  env_ensure ARTEX_PG_DSN "$DB_DSN"
else
  env_ensure ARTEX_PG_DSN "postgres://artex:$(env_get ARTEX_PG_PASSWORD)@postgres:5432/artex?sslmode=disable"
fi

if [ "$SANDBOX" = "docker" ]; then
  # Two independent secrets: one for the Docker API proxy, one between panel and gateway.
  env_ensure ARTEX_DOCKER_PROXY_TOKEN "$(openssl rand -hex 32)"
  env_ensure ARTEX_GATEWAY_TOKEN "$(openssl rand -hex 32)"
  env_ensure ARTEX_SANDBOX_IMAGE "ghcr.io/offensivecollective/artex-sandbox:$VERSION"
  env_ensure ARTEX_SANDBOX_NETWORK artex-sandbox
  INTERNAL_SUBNET="$(pick_subnet '172.16.16.0/20|172.16.16.' '172.20.16.0/20|172.20.16.' '172.24.16.0/20|172.24.16.')"
  SANDBOX_SUBNET="$(pick_subnet '172.16.100.0/24|172.16.100.' '172.20.100.0/24|172.20.100.' '172.24.100.0/24|172.24.100.')"
  INTERNAL_PREFIX="$(subnet_prefix "$INTERNAL_SUBNET")"
  SANDBOX_PREFIX="$(subnet_prefix "$SANDBOX_SUBNET")"
  # A server that already ran ARTEX keeps its docker network even after /opt/artex is removed.
  # Docker refuses to attach the panel to an address outside the network subnet, so adopt the
  # existing one instead of imposing a freshly picked subnet.
  if docker network inspect "${ARTEX_NETWORK_INTERNAL:-artex-internal}" >/dev/null 2>&1; then
    existing=$(docker network inspect "${ARTEX_NETWORK_INTERNAL:-artex-internal}" --format '{{range .IPAM.Config}}{{.Subnet}}{{end}}' 2>/dev/null | head -1)
    if [ -n "$existing" ] && [ "$existing" != "$INTERNAL_SUBNET" ]; then
      warn "network ${ARTEX_NETWORK_INTERNAL:-artex-internal} already exists on $existing: reusing that subnet"
      INTERNAL_SUBNET="$existing"
      INTERNAL_PREFIX="$(subnet_prefix "$INTERNAL_SUBNET")"
    fi
  fi
  env_ensure ARTEX_INTERNAL_SUBNET "$INTERNAL_SUBNET"
  env_ensure ARTEX_NETWORK_INTERNAL artex-internal
  env_ensure ARTEX_PANEL_IP "${INTERNAL_PREFIX}10"
  env_ensure ARTEX_SANDBOX_SUBNET "$SANDBOX_SUBNET"
  env_ensure ARTEX_SANDBOX_GATEWAY "${SANDBOX_PREFIX}1"
  env_ensure ARTEX_SANDBOX_ALLOW_NET_RAW true
  env_ensure ARTEX_SANDBOX_PROXY_URL auto
  ok "sandbox subnets: panel ${INTERNAL_PREFIX}10 on $INTERNAL_SUBNET, containers on $SANDBOX_SUBNET"
fi
chmod 600 "$INSTALL_DIR/.env"

pick_to tools/curl tools/curl
chmod +x "$INSTALL_DIR/tools/curl"
ok "curl wrapper installed (agent egress goes through the proxy pool)"

if [ "$SANDBOX" = "docker" ]; then
  pick compose.sandbox.yaml
  cp "$INSTALL_DIR/compose.sandbox.yaml" "$INSTALL_DIR/compose.yaml"
else
  case "$PROXY" in
    caddy)
      pick compose.caddy.yaml
      cp "$INSTALL_DIR/compose.caddy.yaml" "$INSTALL_DIR/compose.yaml"
      ;;
    nginx)
      pick compose.nginx.yaml
      cp "$INSTALL_DIR/compose.nginx.yaml" "$INSTALL_DIR/compose.yaml"
      ;;
    none)
      pick compose.none.yaml
      cp "$INSTALL_DIR/compose.none.yaml" "$INSTALL_DIR/compose.yaml"
      ;;
  esac
fi

case "$PROXY" in
  caddy) pick Caddyfile ;;
  nginx)
    pick nginx/app.conf
    pick_to nginx/entrypoint.sh         nginx/entrypoint.sh
    pick_to nginx/entrypoint-certbot.sh nginx/entrypoint-certbot.sh
    chmod +x "$INSTALL_DIR"/nginx/entrypoint*.sh
    ;;
esac

if [ "$PROXY" = "nginx" ] && [ ! -f "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/fullchain.pem" ]; then
  # nginx:alpine has no openssl; the provisional certificate is generated here, on the host.
  mkdir -p "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN"
  openssl req -x509 -nodes -newkey rsa:2048 -days 2 \
    -keyout "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/privkey.pem" \
    -out    "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/fullchain.pem" \
    -subj "/CN=$DOMAIN" >/dev/null 2>&1
  touch "$INSTALL_DIR/nginx/certbot/conf/.selfsigned-$DOMAIN"
  ok "provisional certificate generated (certbot will replace it)"
fi

if [ "$PROXY" = "nginx" ]; then
  sed -e "s/__DOMAIN__/$DOMAIN/g" -e "s/__EMAIL__/$EMAIL/g" \
      "$INSTALL_DIR/app.conf" > "$INSTALL_DIR/nginx/conf.d/app.conf"
  ok "nginx configuration generated"
fi
# The panel runs unprivileged (see the compose user:), so its data directory has to belong
# to it, including the CA and the traffic database it creates on first start.
  [ -d "$INSTALL_DIR/data" ] && chown -R 1000:1000 "$INSTALL_DIR/data"
  ok "files ready in $INSTALL_DIR"

# ---------------------------------------------------------------- 6. sandbox prerequisites
COMPOSE_PROFILE=""
if [ "$SANDBOX" = "docker" ]; then
  say "6/8 sandbox prerequisites"
  [ -e /dev/net/tun ] || die "/dev/net/tun is missing; the sandbox gateway cannot work without it"

  # The gateway routes the sandbox subnet through a TUN device, so the kernel has to forward.
  if [ "$(sysctl -n net.ipv4.ip_forward 2>/dev/null || echo 1)" != "1" ]; then
    warn "net.ipv4.ip_forward was 0; enabling it for the gateway"
    sysctl -w net.ipv4.ip_forward=1 >/dev/null
    printf 'net.ipv4.ip_forward=1\n' > /etc/sysctl.d/99-artex-gateway.conf
    ok "net.ipv4.ip_forward=1 (persisted in /etc/sysctl.d/99-artex-gateway.conf)"
  else
    ok "net.ipv4.ip_forward=1"
  fi

  # The panel reuses the sandbox network when it already exists and creates it without a subnet
  # when it does not, so the fixed subnet the gateway routes has to be laid down here, before the
  # stack starts.
  SANDBOX_NETWORK="$(env_get ARTEX_SANDBOX_NETWORK)"
  SANDBOX_SUBNET="$(env_get ARTEX_SANDBOX_SUBNET)"
  SANDBOX_GATEWAY="$(env_get ARTEX_SANDBOX_GATEWAY)"
  if docker network inspect "$SANDBOX_NETWORK" >/dev/null 2>&1; then
    existing_subnet="$(docker network inspect "$SANDBOX_NETWORK" -f '{{range .IPAM.Config}}{{.Subnet}}{{end}}')"
    if [ "$existing_subnet" = "$SANDBOX_SUBNET" ]; then
      ok "sandbox network $SANDBOX_NETWORK already exists on $existing_subnet"
    else
      warn "sandbox network $SANDBOX_NETWORK exists on $existing_subnet but .env says $SANDBOX_SUBNET"
      warn "the gateway routes $SANDBOX_SUBNET: remove the old network (docker network rm $SANDBOX_NETWORK) and repeat"
    fi
  else
    docker network create \
      --driver bridge \
      --subnet "$SANDBOX_SUBNET" \
      --gateway "$SANDBOX_GATEWAY" \
      --opt com.docker.network.bridge.enable_icc=false \
      --label artex.managed=true \
      "$SANDBOX_NETWORK" >/dev/null
    ok "sandbox network $SANDBOX_NETWORK created on $SANDBOX_SUBNET (ICC disabled)"
  fi

  # The panel asks the Docker API for the sandbox image. The API proxy only allows the endpoints it
  # needs, so a missing image cannot be pulled by the panel: it has to be here before the first task.
  SANDBOX_IMAGE="$(env_get ARTEX_SANDBOX_IMAGE)"
  say "    pulling $SANDBOX_IMAGE on the host"
  if ! docker pull "$SANDBOX_IMAGE" 2>&1 | tail -2; then
    die "could not pull $SANDBOX_IMAGE; the sandbox would answer 404 when creating the first container"
  fi
  ok "sandbox image present on the host"

  [ "$PROXY" != "none" ] && COMPOSE_PROFILE="--profile $PROXY"
else
  say "6/8 sandbox: local (no container isolation requested)"
fi

# ---------------------------------------------------------------- 7. start
say "7/8 bringing the stack up"
cd "$INSTALL_DIR"
# shellcheck disable=SC2086
docker compose --env-file .env $COMPOSE_PROFILE up -d

case "$PROXY" in
  caddy) ok "Caddy will request the certificate as soon as it gets traffic" ;;
  nginx) ok "certbot will request the certificate; it can take a minute" ;;
esac

say "waiting for the panel"
for i in $(seq 1 90); do
  if docker compose --env-file .env exec -T artex curl -fsS http://127.0.0.1:8787/api/health 2>/dev/null | grep -q '"ok":true'; then
    ok "panel up after ${i}s"
    break
  fi
  sleep 2
  if [ "$i" = "90" ]; then docker compose --env-file .env logs --tail 40 artex; die "the panel does not answer"; fi
done

if [ "$SANDBOX" = "docker" ]; then
  say "8/8 checking the sandbox plumbing"
  dsp="$(docker compose --env-file .env ps -q docker-socket-proxy 2>/dev/null || true)"
  [ -n "$dsp" ] || die "the docker-socket-proxy container is not running"
  for i in $(seq 1 30); do
    st="$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{end}}' "$dsp" 2>/dev/null || true)"
    [ "$st" = "healthy" ] && break
    sleep 2
  done
  [ "${st:-}" = "healthy" ] && ok "docker-socket-proxy healthy" || warn "docker-socket-proxy not healthy yet (${st:-no health})"

  gwc="$(docker compose --env-file .env ps -q gateway 2>/dev/null || true)"
  [ -n "$gwc" ] && ok "gateway container running" || die "the gateway container is not running"

  mode_line="$(docker compose --env-file .env logs artex 2>&1 | grep -o 'sandbox\] mode=[a-z]*' | tail -1 || true)"
  case "$mode_line" in
    *mode=docker) ok "panel reports ${mode_line#sandbox] }" ;;
    *) warn "the panel has not logged mode=docker yet; check: docker compose logs artex | grep sandbox" ;;
  esac

  if docker compose --env-file .env logs gateway 2>&1 | grep -q 'policy sync HTTP'; then
    warn "the gateway is not authenticating against the panel: check ARTEX_GATEWAY_TOKEN on both sides"
  else
    ok "gateway is syncing its policy from the panel (no auth errors)"
  fi
fi

# ufw
if [ "$UFW_ACTIVE" = "1" ] && [ "$UFW_MODE" != "no" ]; then
  need_open=""
  [ "$PROXY" = "caddy" ] && need_open="80 443"
  [ "$PROXY" = "nginx" ] && need_open="80 443"
  [ "$PROXY" = "none" ]  && need_open="8787"
  # A leftover from an older install: 8787 must not be reachable from outside when a
  # proxy terminates TLS, because the panel already binds it to 127.0.0.1.
  if [ "$PROXY" != "none" ] && ufw status 2>/dev/null | grep -qE "^8787/tcp .*ALLOW"; then
    warn "ufw 8787 is open but the panel is behind a proxy: that rule is unnecessary"
  fi
  if [ -n "$need_open" ]; then
    if [ "$INTERACTIVE" = "1" ]; then
      ask_yn "    Open ports $need_open in ufw?" "s" && { for p in $need_open; do ufw allow "$p"/tcp >/dev/null; done; ok "ports open"; }
    elif [ "$UFW_MODE" = "yes" ]; then
      for p in $need_open; do ufw allow "$p"/tcp >/dev/null; done; ok "ports open"
    else
      warn "ufw is active: open ports $need_open by hand"
    fi
  fi
fi

# ---------------------------------------------------------------- final
if [ "$PROXY" = "none" ]; then URL="http://$(curl -fsS --max-time 5 https://api.ipify.org 2>/dev/null || echo THIS-MACHINE):8787"
else URL="https://$DOMAIN"; fi

cat <<EOF

${c_bold}ARTEX ${VERSION} installed${c_reset}
  Panel:    $URL
  Data:     $INSTALL_DIR/data
  Compose:  $INSTALL_DIR/compose.yaml
  Sandbox:  $SANDBOX
  Logs:     docker compose -f $INSTALL_DIR/compose.yaml logs -f

Next step: open $URL/setup and create the admin password.
Then, in System Settings -> LLM, configure your provider: without an LLM the
agents do not plan and tasks do not move.

If the certificate is still missing: docker compose -f $INSTALL_DIR/compose.yaml logs -f ${PROXY:-artex}
EOF
