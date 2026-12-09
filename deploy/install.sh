#!/usr/bin/env bash
#
# Instalacion de ARTEX en un servidor limpio, con TLS automatico.
#
#   sudo ARTEX_DOMAIN=panel.example.com ACME_EMAIL=yo@example.com ./deploy/install.sh
#
# Que hace, en orden:
#   1. comprueba el sistema y que el dominio apunte a esta maquina;
#   2. instala Docker si falta;
#   3. crea /opt/artex con sus permisos, secretos y ficheros de compose;
#   4. genera la contrasena de PostgreSQL y la guarda en .env (modo 600);
#   5. levanta postgres, el panel y Caddy, y espera a que el panel responda;
#   6. imprime la URL y el siguiente paso (crear el administrador).
#
# Variables:
#   ARTEX_DOMAIN    obligatoria - el dominio publico del panel
#   ACME_EMAIL      recomendada - correo para Let's Encrypt
#   ARTEX_VERSION   por defecto 1.0.0 - etiqueta de la imagen del panel
#   ARTEX_DIR       por defecto /opt/artex
#   SKIP_DOCKER     por defecto 0; 1 no intenta instalar Docker
#
set -euo pipefail

ARTEX_DOMAIN="${ARTEX_DOMAIN:-}"
ACME_EMAIL="${ACME_EMAIL:-}"
ARTEX_VERSION="${ARTEX_VERSION:-1.0.0}"
ARTEX_DIR="${ARTEX_DIR:-/opt/artex}"
SKIP_DOCKER="${SKIP_DOCKER:-0}"
REPO_RAW="${REPO_RAW:-https://raw.githubusercontent.com/OffensiveCollective/ARTEX/release/panel}"

say() { printf '\n==> %s\n' "$*"; }
die() { printf '\nerror: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "hay que ejecutarlo como root (sudo)"
[ -n "$ARTEX_DOMAIN" ] || die "falta ARTEX_DOMAIN, por ejemplo: sudo ARTEX_DOMAIN=panel.example.com ./deploy/install.sh"

say "1/6 comprobando el dominio $ARTEX_DOMAIN"
if ! getent hosts "$ARTEX_DOMAIN" >/dev/null 2>&1; then
  die "el dominio $ARTEX_DOMAIN no resuelve por DNS; crea el registro A antes de seguir"
fi
resolved="$(getent hosts "$ARTEX_DOMAIN" | awk '{print $1}' | head -1)"
public="$(curl -fsS --max-time 10 https://api.ipify.org || true)"
if [ -n "$public" ] && [ "$resolved" != "$public" ]; then
  printf '    aviso: %s resuelve a %s y la IP publica de esta maquina es %s\n' "$ARTEX_DOMAIN" "$resolved" "$public"
  printf '    Let'"'"'s Encrypt fallara si no coinciden. Continuo en 10 s (Ctrl-C para abortar).\n'
  sleep 10
fi

say "2/6 docker"
if ! command -v docker >/dev/null 2>&1; then
  [ "$SKIP_DOCKER" = "1" ] && die "docker no esta instalado y SKIP_DOCKER=1"
  printf '    instalando Docker...\n'
  curl -fsSL https://get.docker.com -o /tmp/get-docker.sh
  sh /tmp/get-docker.sh >/tmp/docker-install.log 2>&1 || { tail -20 /tmp/docker-install.log; die "fallo la instalacion de Docker"; }
fi
docker compose version >/dev/null 2>&1 || die "falta el plugin docker compose"
printf '    docker %s, compose %s\n' "$(docker --version | awk '{print $3}' | tr -d ,)" "$(docker compose version | awk '{print $4}')"

say "3/6 preparando $ARTEX_DIR"
mkdir -p "$ARTEX_DIR"/{data,caddy/data,caddy/config}
if [ ! -f "$ARTEX_DIR/.env" ]; then
  umask 077
  printf 'ARTEX_PG_PASSWORD=%s\n' "$(openssl rand -hex 16)" > "$ARTEX_DIR/.env"
fi
umask 022
grep -q '^ARTEX_DOMAIN=' "$ARTEX_DIR/.env" || printf 'ARTEX_DOMAIN=%s\n' "$ARTEX_DOMAIN" >> "$ARTEX_DIR/.env"
grep -q '^ACME_EMAIL=' "$ARTEX_DIR/.env" || printf 'ACME_EMAIL=%s\n' "$ACME_EMAIL" >> "$ARTEX_DIR/.env"
grep -q '^ARTEX_VERSION=' "$ARTEX_DIR/.env" || printf 'ARTEX_VERSION=%s\n' "$ARTEX_VERSION" >> "$ARTEX_DIR/.env"
grep -q '^ARTEX_DIR=' "$ARTEX_DIR/.env" || printf 'ARTEX_DIR=%s\n' "$ARTEX_DIR" >> "$ARTEX_DIR/.env"
chmod 600 "$ARTEX_DIR/.env"

say "4/6 escribiendo compose y Caddyfile"
if [ -f ./deploy/compose.yaml ]; then
  cp ./deploy/compose.yaml "$ARTEX_DIR/compose.yaml"
  cp ./deploy/Caddyfile "$ARTEX_DIR/Caddyfile"
else
  curl -fsS "$REPO_RAW/deploy/compose.yaml" -o "$ARTEX_DIR/compose.yaml" || die "no pude descargar compose.yaml"
  curl -fsS "$REPO_RAW/deploy/Caddyfile" -o "$ARTEX_DIR/Caddyfile" || die "no pude descargar el Caddyfile"
fi

say "5/6 levantando el stack"
cd "$ARTEX_DIR"
docker compose up -d

say "6/6 esperando a que el panel responda"
for i in $(seq 1 60); do
  if docker compose exec -T artex curl -fsS http://127.0.0.1:8787/api/health 2>/dev/null | grep -q '"ok":true'; then
    printf '    panel arriba tras %s s\n' "$i"
    break
  fi
  sleep 2
  [ "$i" = "60" ] && { docker compose logs --tail 30 artex; die "el panel no responde"; }
done

cat <<EOF

================ ARTEX instalado ================
Panel:    https://$ARTEX_DOMAIN
Datos:    $ARTEX_DIR/data
Compose:  $ARTEX_DIR/compose.yaml

El certificado tarda unos segundos en emitirse; si el navegador da error,
espera y mira:  docker compose -f $ARTEX_DIR/compose.yaml logs -f caddy

Siguiente paso: abre https://$ARTEX_DOMAIN/setup y crea la contrasena de
administrador. Despues entra en System Settings -> LLM y configura tu perfil;
sin LLM los agentes no planifican.
==================================================
EOF

