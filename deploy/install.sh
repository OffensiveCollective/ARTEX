#!/usr/bin/env bash
#
# ARTEX - instalador para servidores limpios (amd64 y arm64)
#
# Dos formas de usarlo:
#
#   sudo ./deploy/install.sh                    # asistente: pregunta y explica
#   sudo ./deploy/install.sh --yes --domain=panel.example.com --email=yo@example.com
#
# Es idempotente: si algo ya esta hecho, no lo repite. Antes de cambiar nada dice que va a
# hacer, y en modo asistente pide confirmacion.
#
set -euo pipefail

# ---------------------------------------------------------------- valores por defecto
DOMAIN="${ARTEX_DOMAIN:-}"
EMAIL="${ACME_EMAIL:-}"
PROXY=""            # caddy | nginx | none
DB_MODE=""          # container | external
DB_DSN=""
INSTALL_DIR="${ARTEX_DIR:-/opt/artex}"
VERSION="${ARTEX_VERSION:-1.0.0}"
UFW_MODE="auto"     # auto | yes | no
ASSUME_YES=0
INTERACTIVE=1
REPO_RAW="${REPO_RAW:-https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel}"

# ---------------------------------------------------------------- salida
c_reset=$'\033[0m'; c_bold=$'\033[1m'; c_dim=$'\033[2m'; c_ok=$'\033[32m'; c_warn=$'\033[33m'; c_err=$'\033[31m'
say()  { printf '\n%s==>%s %s\n' "$c_bold" "$c_reset" "$*"; }
ok()   { printf '    %s[ok]%s %s\n' "$c_ok" "$c_reset" "$*"; }
warn() { printf '    %s[!]%s %s\n' "$c_warn" "$c_reset" "$*"; }
die()  { printf '\n%s[error]%s %s\n' "$c_err" "$c_reset" "$*" >&2; exit 1; }
ask()  { # ask <pregunta> <defecto>
  local q="$1" d="${2:-}" r
  if [ "$INTERACTIVE" = "0" ]; then printf '%s' "$d"; return; fi
  if [ -n "$d" ]; then printf '%s [%s]: ' "$q" "$d"; else printf '%s: ' "$q"; fi
  read -r r || true
  [ -z "$r" ] && r="$d"
  printf '%s' "$r"
}
ask_yn() { # ask_yn <pregunta> <s|n>
  local q="$1" d="$2" r
  if [ "$INTERACTIVE" = "0" ]; then [ "$d" = "s" ]; return; fi
  printf '%s (%s/%s) [%s]: ' "$q" "s" "n" "$d"
  read -r r || true
  [ -z "$r" ] && r="$d"
  case "$r" in s|S|y|Y|si|sÃ­) return 0 ;; *) return 1 ;; esac
}

# ---------------------------------------------------------------- argumentos
for arg in "$@"; do
  case "$arg" in
    --domain=*)   DOMAIN="${arg#*=}" ;;
    --email=*)    EMAIL="${arg#*=}" ;;
    --proxy=*)    PROXY="${arg#*=}" ;;
    --db=*)       DB_MODE="${arg#*=}" ;;
    --db-dsn=*)   DB_DSN="${arg#*=}" ;;
    --dir=*)      INSTALL_DIR="${arg#*=}" ;;
    --version=*)  VERSION="${arg#*=}" ;;
    --ufw=*)      UFW_MODE="${arg#*=}" ;;
    --yes|-y)     ASSUME_YES=1; INTERACTIVE=0 ;;
    --help|-h)    sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *)            die "argumento desconocido: $arg (usa --help)" ;;
  esac
done
[ "$ASSUME_YES" = "1" ] && INTERACTIVE=0
[ ! -t 0 ] && INTERACTIVE=0

[ "$(id -u)" -eq 0 ] || die "hay que ejecutarlo como root:  sudo $0"

# ---------------------------------------------------------------- 1. inventario
say "1/7 revisando el servidor"
printf '    sistema:   %s %s\n' "$(uname -s)" "$(uname -r)"
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64)  IMG_ARCH="amd64" ;;
  aarch64|arm64) IMG_ARCH="arm64" ;;
  *) warn "arquitectura no probada: $ARCH (las imagenes publicadas son amd64 y arm64)" ; IMG_ARCH="$ARCH" ;;
esac
printf '    maquina:   %s (%s)\n' "$ARCH" "$IMG_ARCH"
printf '    memoria:   %s MB\n' "$(awk '/MemTotal/{print int($2/1024)}' /proc/meminfo)"
printf '    disco /:   %s libres\n' "$(df -h / | awk 'NR==2{print $4}')"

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
  warn "falta:$MISSING"
fi

# imagen publicada para esta arquitectura
if command -v docker >/dev/null 2>&1; then
  if docker manifest inspect "ghcr.io/offensivecollective/artex-panel:$VERSION" >/tmp/_manifest.json 2>/dev/null; then
    if grep -q "\"architecture\": \"$IMG_ARCH\"" /tmp/_manifest.json; then
      ok "la imagen $VERSION existe para $IMG_ARCH"
    else
      warn "la imagen $VERSION no tiene variante $IMG_ARCH; habra que construirla desde el codigo"
    fi
  else
    warn "no pude consultar el manifiesto de la imagen $VERSION (sin red o imagen inexistente)"
  fi
fi

# puertos
port_busy() { ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "[:.]$1\$"; }
for p in 80 443 8787; do port_busy "$p" && warn "el puerto $p ya esta en uso en esta maquina"; done

UFW_ACTIVE=0
command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active" && UFW_ACTIVE=1
[ "$UFW_ACTIVE" = "1" ] && printf '    cortafuegos: ufw activo\n' || printf '    cortafuegos: ufw inactivo o ausente\n'

# ---------------------------------------------------------------- 2. decisiones
say "2/7 configuracion"
if [ -z "$DOMAIN" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Â¿Tienes un dominio apuntando a esta maquina? (dejalo vacio para usar solo IP:8787)\n'
  DOMAIN="$(ask '    dominio' '')"
fi
if [ -n "$DOMAIN" ] && [ -z "$PROXY" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Â¿Con que quieres el certificado TLS?\n'
  printf '      1) Caddy  - automatico, recomendado\n'
  printf '      2) nginx  - nginx + certbot, si ya lo conoces\n'
  printf '      3) sin TLS - solo HTTP en el puerto 8787\n'
  sel="$(ask '    opcion' '1')"
  case "$sel" in 1) PROXY=caddy ;; 2) PROXY=nginx ;; 3) PROXY=none ;; *) PROXY=caddy ;; esac
fi
[ -n "$DOMAIN" ] && [ -z "$PROXY" ] && PROXY="caddy"
[ -z "$DOMAIN" ] && PROXY="none"

if [ "$PROXY" != "none" ] && [ -z "$EMAIL" ] && [ "$INTERACTIVE" = "1" ]; then
  EMAIL="$(ask '    correo para Let'"'"'s Encrypt (avisos de caducidad)' '')"
fi

if [ -z "$DB_MODE" ] && [ "$INTERACTIVE" = "1" ]; then
  printf '    Â¿PostgreSQL?\n'
  printf '      1) levÃ¡ntame uno en Docker (recomendado)\n'
  printf '      2) ya tengo uno, te doy la cadena de conexion\n'
  sel="$(ask '    opcion' '1')"
  case "$sel" in 2) DB_MODE=external ;; *) DB_MODE=container ;; esac
fi
[ -z "$DB_MODE" ] && DB_MODE="container"
if [ "$DB_MODE" = "external" ] && [ -z "$DB_DSN" ]; then
  DB_DSN="$(ask '    DSN (postgres://usuario:clave@host:5432/base?sslmode=disable)' '')"
  [ -n "$DB_DSN" ] || die "sin DSN no puedo continuar"
fi

# ---------------------------------------------------------------- 3. resumen
say "3/7 esto es lo que voy a hacer"
printf '    directorio:   %s\n' "$INSTALL_DIR"
printf '    version:      %s\n' "$VERSION"
printf '    dominio:      %s\n' "${DOMAIN:-(ninguno, se publica el 8787)}"
case "$PROXY" in
  caddy) printf '    proxy:        Caddy, certificado automatico para %s\n' "$DOMAIN" ;;
  nginx) printf '    proxy:        nginx + certbot para %s\n' "$DOMAIN" ;;
  none)  printf '    proxy:        sin proxy, HTTP en el 8787\n' ;;
esac
case "$DB_MODE" in
  container) printf '    base de datos: contenedor PostgreSQL 16\n' ;;
  external)  printf '    base de datos: externa (la que has indicado)\n' ;;
esac
[ -n "$MISSING" ] && printf '    instalare:    %s\n' "$MISSING"
[ "$UFW_ACTIVE" = "1" ] && printf '    ufw:          %s\n' "$UFW_MODE"

if [ "$INTERACTIVE" = "1" ]; then
  ask_yn "    Â¿Sigo?" "s" || die "cancelado por el usuario"
fi

# ---------------------------------------------------------------- 4. requisitos
say "4/7 instalando lo que falta"
if ! command -v docker >/dev/null 2>&1; then
  warn "instalando Docker desde el repositorio oficial"
  curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
  sh /tmp/get-docker.sh >/tmp/docker-install.log 2>&1 || { tail -20 /tmp/docker-install.log; die "fallo la instalacion de Docker"; }
  ok "docker instalado"
fi
if ! docker compose version >/dev/null 2>&1; then
  die "falta el plugin docker compose; instalalo (apt install docker-compose-plugin) y repite"
fi
command -v openssl >/dev/null 2>&1 || { apt-get update -qq && apt-get install -y -qq openssl; }
command -v curl    >/dev/null 2>&1 || { apt-get update -qq && apt-get install -y -qq curl; }
ok "requisitos cubiertos"

# ---------------------------------------------------------------- 5. ficheros
say "5/7 preparando $INSTALL_DIR"
mkdir -p "$INSTALL_DIR"/data "$INSTALL_DIR"/tools
[ "$PROXY" = "caddy" ] && mkdir -p "$INSTALL_DIR"/caddy/{data,config}
[ "$PROXY" = "nginx" ] && mkdir -p "$INSTALL_DIR"/nginx/{conf.d,certbot/{conf,www}}

if [ ! -f "$INSTALL_DIR/.env" ]; then
  umask 077
  printf 'ARTEX_PG_PASSWORD=%s\n' "$(openssl rand -hex 16)" > "$INSTALL_DIR/.env"
  umask 022
  ok "contrasena de PostgreSQL generada en .env"
else
  ok ".env ya existia, lo respeto"
fi
grep -q '^ARTEX_VERSION=' "$INSTALL_DIR/.env" || printf 'ARTEX_VERSION=%s\n' "$VERSION" >> "$INSTALL_DIR/.env"
grep -q '^ARTEX_DIR='     "$INSTALL_DIR/.env" || printf 'ARTEX_DIR=%s\n' "$INSTALL_DIR" >> "$INSTALL_DIR/.env"
grep -q '^ARTEX_DOMAIN='  "$INSTALL_DIR/.env" || printf 'ARTEX_DOMAIN=%s\n' "$DOMAIN" >> "$INSTALL_DIR/.env"
grep -q '^ACME_EMAIL='    "$INSTALL_DIR/.env" || printf 'ACME_EMAIL=%s\n' "$EMAIL" >> "$INSTALL_DIR/.env"
if [ "$DB_MODE" = "external" ]; then
  grep -q '^ARTEX_PG_DSN=' "$INSTALL_DIR/.env" || printf 'ARTEX_PG_DSN=%s\n' "$DB_DSN" >> "$INSTALL_DIR/.env"
fi
chmod 600 "$INSTALL_DIR/.env"

pick() { # pick <nombre>: copia desde ./deploy si existe, si no lo descarga
  local name="$1" src dst
  src="$(dirname "$0")/$name"
  dst="$INSTALL_DIR/$(basename "$name")"
  if [ -f "$src" ]; then cp "$src" "$dst"; else curl -fsS "$REPO_RAW/deploy/$name" -o "$dst" || die "no pude obtener $name"; fi
}

pick_to tools/curl                tools/curl
chmod +x "$INSTALL_DIR/tools/curl"
ok "envoltorio de curl instalado (el trafico de los agentes egresa por el pool)"

pick_to() { # pick_to <nombre en deploy/> <ruta destino relativa>
  local name="$1" dst="$INSTALL_DIR/$2" src
  src="$(dirname "$0")/$name"
  mkdir -p "$(dirname "$dst")"
  if [ -f "$src" ]; then cp "$src" "$dst"; else curl -fsS "$REPO_RAW/deploy/$name" -o "$dst" || die "no pude obtener $name"; fi
}

case "$PROXY" in
  caddy)
    pick compose.caddy.yaml
    cp "$INSTALL_DIR/compose.caddy.yaml" "$INSTALL_DIR/compose.yaml"
    pick Caddyfile
    ;;
  nginx)
    pick compose.nginx.yaml
    cp "$INSTALL_DIR/compose.nginx.yaml" "$INSTALL_DIR/compose.yaml"
    pick nginx/app.conf
    pick_to nginx/entrypoint.sh        nginx/entrypoint.sh
    pick_to nginx/entrypoint-certbot.sh nginx/entrypoint-certbot.sh
    chmod +x "$INSTALL_DIR"/nginx/entrypoint*.sh
    ;;
  none)
    pick compose.none.yaml
    cp "$INSTALL_DIR/compose.none.yaml" "$INSTALL_DIR/compose.yaml"
    ;;
esac

if [ "$PROXY" = "nginx" ] && [ ! -f "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/fullchain.pem" ]; then
  # nginx:alpine no trae openssl; el certificado provisional se genera aqui, en el host.
  mkdir -p "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN"
  openssl req -x509 -nodes -newkey rsa:2048 -days 2 \
    -keyout "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/privkey.pem" \
    -out    "$INSTALL_DIR/nginx/certbot/conf/live/$DOMAIN/fullchain.pem" \
    -subj "/CN=$DOMAIN" >/dev/null 2>&1
  touch "$INSTALL_DIR/nginx/certbot/conf/.selfsigned-$DOMAIN"
  ok "certificado provisional generado (certbot lo sustituira)"
fi

if [ "$PROXY" = "nginx" ]; then
  sed -e "s/__DOMAIN__/$DOMAIN/g" -e "s/__EMAIL__/$EMAIL/g" \
      "$INSTALL_DIR/app.conf" > "$INSTALL_DIR/nginx/conf.d/app.conf"
  ok "configuracion de nginx generada"
fi
ok "ficheros listos en $INSTALL_DIR"

# ---------------------------------------------------------------- 6. arranque
say "6/7 levantando el stack"
cd "$INSTALL_DIR"
docker compose --env-file .env up -d

case "$PROXY" in
  caddy) ok "Caddy pedira el certificado en cuanto reciba trafico" ;;
  nginx) ok "certbot pedira el certificado; puede tardar un minuto" ;;
esac

say "7/7 esperando a que el panel responda"
HEALTH_URL="http://127.0.0.1:8787/api/health"
for i in $(seq 1 90); do
  if docker compose --env-file .env exec -T artex curl -fsS http://127.0.0.1:8787/api/health 2>/dev/null | grep -q '"ok":true'; then
    ok "panel arriba en ${i}s"
    break
  fi
  sleep 2
  if [ "$i" = "90" ]; then docker compose --env-file .env logs --tail 40 artex; die "el panel no responde"; fi
done

# ufw
if [ "$UFW_ACTIVE" = "1" ] && [ "$UFW_MODE" != "no" ]; then
  need_open=""
  [ "$PROXY" = "caddy" ] && need_open="80 443"
  [ "$PROXY" = "nginx" ] && need_open="80 443"
  [ "$PROXY" = "none" ]  && need_open="8787"
  if [ -n "$need_open" ]; then
    if [ "$INTERACTIVE" = "1" ]; then
      ask_yn "    Â¿Abro los puertos $need_open en ufw?" "s" && { for p in $need_open; do ufw allow "$p"/tcp >/dev/null; done; ok "puertos abiertos"; }
    elif [ "$UFW_MODE" = "yes" ]; then
      for p in $need_open; do ufw allow "$p"/tcp >/dev/null; done; ok "puertos abiertos"
    else
      warn "ufw activo: abre a mano los puertos $need_open"
    fi
  fi
fi

# ---------------------------------------------------------------- final
if [ "$PROXY" = "none" ]; then URL="http://$(curl -fsS --max-time 5 https://api.ipify.org 2>/dev/null || echo ESTA-MAQUINA):8787"
else URL="https://$DOMAIN"; fi

cat <<EOF

${c_bold}ARTEX ${VERSION} instalado${c_reset}
  Panel:    $URL
  Datos:    $INSTALL_DIR/data
  Compose:  $INSTALL_DIR/compose.yaml
  Logs:     docker compose -f $INSTALL_DIR/compose.yaml logs -f

Siguiente paso: abre $URL/setup y crea la contrasena de administrador.
Despues, en System Settings -> LLM, configura tu proveedor: sin LLM los
agentes no planifican y las tareas no avanzan.

Si el certificado aun no esta: docker compose -f $INSTALL_DIR/compose.yaml logs -f ${PROXY:-artex}
EOF




