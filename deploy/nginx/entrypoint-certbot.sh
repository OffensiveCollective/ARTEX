#!/bin/sh
# certbot para ARTEX: pide el certificado la primera vez y luego renueva cada 12 h.
# nginx detecta el cambio de fichero y se recarga solo (ver nginx/entrypoint.sh).
set -eu

DOMAIN="${ARTEX_DOMAIN:?falta ARTEX_DOMAIN}"
EMAIL="${ACME_EMAIL:-}"
WEBROOT=/var/www/certbot
CERT="/etc/letsencrypt/live/$DOMAIN/fullchain.pem"

common="--webroot -w $WEBROOT -d $DOMAIN --non-interactive --agree-tos --keep-until-expiring"
if [ -n "$EMAIL" ]; then
  common="$common --email $EMAIL"
else
  common="$common --register-unsafely-without-email"
fi

# esperar a que nginx sirva el reto
i=0
while [ $i -lt 60 ]; do
  if wget -q -O /dev/null "http://nginx/.well-known/acme-challenge/ping" 2>/dev/null || \
     wget -q -O /dev/null "http://nginx/healthz" 2>/dev/null; then
    break
  fi
  i=$((i+1)); sleep 2
done

# Si el certificado que hay es el provisional autofirmado, se tira y se pide uno real.
STAMP="/etc/letsencrypt/.selfsigned-$DOMAIN"
if [ -f "$STAMP" ]; then
  echo "[certbot] el certificado actual es el provisional del instalador; lo sustituyo"
  rm -rf "/etc/letsencrypt/live/$DOMAIN" "/etc/letsencrypt/archive/$DOMAIN" "/etc/letsencrypt/renewal/$DOMAIN.conf"
fi

if [ ! -f "$CERT" ]; then
  echo "[certbot] pidiendo certificado para $DOMAIN"
  # shellcheck disable=SC2086
  if certbot certonly $common; then
    rm -f "$STAMP"
    echo "[certbot] certificado emitido"
  else
    echo "[certbot] fallo la emision; revisa DNS y el puerto 80. Sigo con el provisional"
  fi
else
  echo "[certbot] ya habia certificado; solo renuevo"
fi

trap 'exit 0' TERM INT
while :; do
  sleep 12h &
  wait $! || true
  # shellcheck disable=SC2086
  certbot renew $common --quiet || true
done

