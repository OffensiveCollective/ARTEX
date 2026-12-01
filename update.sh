#!/usr/bin/env bash
# ARTEX update script: (1) Docker update (pull the new image and rebuild)  (2) local build update (rebuild the binary)
# Mirrors install.sh: install handles the first deployment, update handles upgrades to a new version.
# No manual DB migration is needed - artex re-runs schema.sql idempotently on every start (including
# ADD COLUMN / CREATE INDEX IF NOT EXISTS), so "restart is the migration". Data (the pgdata volume,
# ./data and ./skills) is unaffected.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

# -- Optional: sync the repository to the latest code (compose file, scripts and local build all rely on it) --
sync_repo(){
  [ -d .git ] && command -v git >/dev/null 2>&1 || { warn "Not a git working copy, skipping git pull"; return; }
  [ "$(ask 'Pull the latest code (git pull --ff-only)? (y/n)' y)" = y ] || return
  if ! git pull --ff-only; then
    warn "git pull could not fast-forward (local changes or diverged branch) - resolve it by hand and retry; continuing with the current code"
  fi
}

# -- (1) Docker update --------------------------
update_docker(){
  command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1 \
    || die "docker / docker compose not found; deploy first with ./install.sh"
  [ -f .env ] || die ".env not found; run ./install.sh to complete the first deployment"

  # Optional: upgrade to a specific image tag (leave empty to keep ARTEX_TAG from .env, defaulting to latest)
  local tag; tag="$(ask 'Target image tag (Enter keeps .env / latest)' '')"
  if [ -n "$tag" ]; then
    if grep -q '^ARTEX_TAG=' .env; then
      sed -i.bak "s|^ARTEX_TAG=.*|ARTEX_TAG=${tag}|" .env && rm -f .env.bak
    else
      printf '\nARTEX_TAG=%s\n' "$tag" >> .env
    fi
    ok "ARTEX_TAG set to ${tag}"
  fi

  # Only touch artex: postgres stays pinned at 16-alpine and does not need to follow the upgrade
  # (pulling it only wastes bandwidth, and a major-version bump carries compatibility risk). artex declares
  # depends_on postgres, so bringing up the named service starts postgres if needed and leaves a running
  # instance untouched without recreating it.
  info "Pulling the new image (artex only)..."
  docker compose pull artex
  info "Recreating and starting (artex migrates the schema on restart)..."
  docker compose up -d artex
  ok "Update complete -> http://localhost:8787"
  info "Logs: docker compose logs -f artex"
  info "Prune old images (optional): docker image prune -f"
}

# -- (2) Local build update ---------------------
update_local(){
  command -v go >/dev/null 2>&1 || die "Go not found (>=1.26): https://go.dev/dl/"
  [ -f config.json ] || warn "config.json not found - for a first deployment use ./install.sh instead"
  ok "Go: $(go version)"

  if command -v npm >/dev/null 2>&1; then
    info "Rebuilding frontend static assets..."
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && cp -r web/out server/webui/dist
    info "Recompiling the embedded single binary..."
    CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
  else
    warn "npm not found: building the backend **without the embedded frontend** (run the frontend separately with npm run dev)"
    CGO_ENABLED=0 go build -o artex ./cmd/artex
  fi
  ok "Build complete -> ./artex"
  warn "Restart the running artex process for the change to take effect (the schema migrates on restart)"
}

echo "=============================="
echo "  ARTEX update"
echo "  1) Docker update (pull the new image and rebuild)"
echo "  2) Local update (rebuild with go)"
echo "=============================="
case "$(ask 'Choose' 1)" in
  1) sync_repo; update_docker ;;
  2) sync_repo; update_local ;;
  *) die "Invalid choice" ;;
esac
