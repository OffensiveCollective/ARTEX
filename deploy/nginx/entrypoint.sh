#!/bin/sh
# nginx para ARTEX: arranca, y recarga sola cuando certbot renueva el certificado.
#
# Si todavia no hay certificado real, genera uno autofirmado para que el 443 pueda
# arrancar; cuando certbot lo sustituya, este bucle recarga nginx sin intervencion.
set -eu

DOMAIN="${ARTEX_DOMAIN:?falta ARTEX_DOMAIN}"
LE_DIR="/etc/letsencrypt/live/$DOMAIN"
CERT="$LE_DIR/fullchain.pem"

if [ ! -f "$CERT" ]; then
  echo "[nginx] falta el certificado para $DOMAIN."
  echo "[nginx] el instalador genera uno provisional antes de arrancar; si has llegado"
  echo "[nginx] aqui sin el, crealo con:  openssl req -x509 -nodes -newkey rsa:2048 -days 2 \\"
  echo "[nginx]   -keyout $LE_DIR/privkey.pem -out $CERT -subj \"/CN=$DOMAIN\""
  exit 1
fi

echo "[nginx] arrancando"
nginx -g 'daemon off;' &
NGINX_PID=$!

# recarga cuando cambie el certificado (certbot escribe en el volumen compartido)
(
  last="$(stat -c %Y "$CERT" 2>/dev/null || echo 0)"
  while sleep 60; do
    now="$(stat -c %Y "$CERT" 2>/dev/null || echo 0)"
    if [ "$now" != "$last" ]; then
      echo "[nginx] certificado actualizado; recargando"
      nginx -s reload || true
      last="$now"
    fi
  done
) &

wait $NGINX_PID

