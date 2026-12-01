#!/usr/bin/env bash
# =============================================================================
# ARTEX admin password reset script
#
# The login username is fixed to ARTEX; the password is stored as a bcrypt hash
# under the auth.password_hash key of the settings table. This script connects to
# the database, uses pgcrypto to generate the bcrypt hash in-database and writes
# it back to that key - fully compatible with the backend login check
# (golang.org/x/crypto/bcrypt).
#
# Two deployment modes:
#   local (default) - the host connects to the database with psql directly.
#                     Connection info resolves as:
#                     command-line flags > --dsn/$ARTEX_PG_DSN > database.* in config.json
#   docker          - runs psql inside the postgres container through
#                     `docker compose exec` (or `docker exec`), because the compose
#                     setup does not expose 5432 on the host by default.
#
# Examples:
#   ./reset-password.sh                  # local, reads config.json/env, prompts for the password
#   ./reset-password.sh -p NewPass!      # local, supplies the new password directly
#   ./reset-password.sh --dsn postgres://u:p@h:5432/artex
#   ./reset-password.sh -H 127.0.0.1 -P 5433 -U autopentest -W pass -d artex
#   ./reset-password.sh -m docker        # docker deployment (reads POSTGRES_* from .env)
#   ./reset-password.sh -m docker -c pg-container-name --exec docker
#
# Security: the new password travels through an environment variable plus psql
# \getenv (never in argv) and :'var' escapes it automatically (no SQL injection).
# The database password travels through PGPASSWORD, also never in argv.
# =============================================================================
set -euo pipefail

PASS_KEY="auth.password_hash"
BCRYPT_COST=10

MODE=""            # compatible with the backend login check (golang.org/x/crypto/bcrypt). local | docker (empty = auto-detect)
DSN=""
HOST="" PORT="" USER="" DBPASS="" DBNAME="" SSLMODE=""
CONFIG=""
CONTAINER=""       # compatible with the backend login check (golang.org/x/crypto/bcrypt). postgres service/container name for docker mode (default: postgres)
EXEC_KIND=""       # compatible with the backend login check (golang.org/x/crypto/bcrypt). compose | docker (which exec to use in docker mode; empty = auto)
NEWPASS=""
ASSUME_YES=0

die() { echo "Error: $*" >&2; exit 1; }
info() { echo "· $*" >&2; }

usage() { sed -n '2,40p' "$0" | sed 's/^# compatible with the backend login check (golang.org/x/crypto/bcrypt). \{0,1\}//'; exit 0; }

# compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- Argument parsing -------------------------------------------------------
while [[ $# compatible with the backend login check (golang.org/x/crypto/bcrypt). -gt 0 ]]; do
  case "$1" in
    -m|--mode)        MODE="${2:-}"; shift 2 ;;
    --dsn)            DSN="${2:-}"; shift 2 ;;
    -H|--host)        HOST="${2:-}"; shift 2 ;;
    -P|--port)        PORT="${2:-}"; shift 2 ;;
    -U|--user)        USER="${2:-}"; shift 2 ;;
    -W|--db-password) DBPASS="${2:-}"; shift 2 ;;
    -d|--dbname)      DBNAME="${2:-}"; shift 2 ;;
    --sslmode)        SSLMODE="${2:-}"; shift 2 ;;
    --config)         CONFIG="${2:-}"; shift 2 ;;
    -c|--container)   CONTAINER="${2:-}"; shift 2 ;;
    --exec)           EXEC_KIND="${2:-}"; shift 2 ;;
    -p|--new-password) NEWPASS="${2:-}"; shift 2 ;;
    -y|--yes)         ASSUME_YES=1; shift ;;
    -h|--help)        usage ;;
    *) die "Unknown argument: $1 (use -h for usage)" ;;
  esac
done

# compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- Read database.* from config.json (local mode only, when no connection was given) ----
# compatible with the backend login check (golang.org/x/crypto/bcrypt). Prefers python3 (robust); falls back to grep when python3 is missing (config.json uses plain fields).
read_config_json() {
  local path="$1"
  [[ -f "$path" ]] || return 1
  if command -v python3 >/dev/null 2>&1; then
    python3 - "$path" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1])).get("database", {})
except Exception:
    sys.exit(1)
# compatible with the backend login check (golang.org/x/crypto/bcrypt). Supports either a full dsn or individual fields
if d.get("dsn"):
    print("DSN\t" + d["dsn"]); sys.exit(0)
for k in ("host","port","user","password","dbname","sslmode"):
    if d.get(k) is not None:
        print(k.upper() + "\t" + str(d[k]))
PY
  else
    # compatible with the backend login check (golang.org/x/crypto/bcrypt). Minimal fallback: grep key by key (string or numeric values)
    local k
    for k in host port user password dbname sslmode; do
      local v
      v=$(grep -oE "\"$k\"[[:space:]]*:[[:space:]]*(\"[^\"]*\"|[0-9]+)" "$path" 2>/dev/null \
            | head -1 | sed -E "s/.*:[[:space:]]*//; s/^\"//; s/\"$//") || true
      [[ -n "$v" ]] && echo -e "${k^^}\t$v"
    done
  fi
}

apply_config_fields() {
  local line key val
  while IFS=$'\t' read -r key val; do
    [[ -z "$key" ]] && continue
    case "$key" in
      DSN)      [[ -z "$DSN" ]] && DSN="$val" ;;
      HOST)     [[ -z "$HOST" ]] && HOST="$val" ;;
      PORT)     [[ -z "$PORT" ]] && PORT="$val" ;;
      USER)     [[ -z "$USER" ]] && USER="$val" ;;
      PASSWORD) [[ -z "$DBPASS" ]] && DBPASS="$val" ;;
      DBNAME)   [[ -z "$DBNAME" ]] && DBNAME="$val" ;;
      SSLMODE)  [[ -z "$SSLMODE" ]] && SSLMODE="$val" ;;
    esac
  done
}

# compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- Auto-detect mode ------------------------------------------------------
if [[ -z "$MODE" ]]; then
  if [[ -n "$DSN$HOST$USER$DBNAME" || -n "${ARTEX_PG_DSN:-}" || -f "${CONFIG:-config.json}" ]]; then
    MODE="local"
  elif command -v docker >/dev/null 2>&1 && [[ -f docker-compose.yml ]]; then
    MODE="docker"
  else
    MODE="local"
  fi
fi
info "Deployment mode: $MODE"

# compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- Collect the new password ----------------------------------------------
if [[ -z "$NEWPASS" ]]; then
  read -r -s -p "Enter the new password (username is fixed to ARTEX): " NEWPASS; echo >&2
  [[ -n "$NEWPASS" ]] || die "Password cannot be empty"
  read -r -s -p "Enter it again to confirm: " NEWPASS2; echo >&2
  [[ "$NEWPASS" == "$NEWPASS2" ]] || die "The two entries do not match"
fi
[[ -n "$NEWPASS" ]] || die "Password cannot be empty"

# compatible with the backend login check (golang.org/x/crypto/bcrypt). Hand the password to psql through an environment variable (read by \getenv, never in argv/ps)
export ARTEX_RESET_NEWPASS="$NEWPASS"

# compatible with the backend login check (golang.org/x/crypto/bcrypt). Generate bcrypt in-database and upsert; the password is escaped via :'newpw'. CREATE EXTENSION is idempotent,
# compatible with the backend login check (golang.org/x/crypto/bcrypt). and fails here when the role cannot create extensions (see the run failure branch below).
SQL=$(cat <<SQL
\\set ON_ERROR_STOP on
\\getenv newpw ARTEX_RESET_NEWPASS
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO settings(key, value)
VALUES ('$PASS_KEY', crypt(:'newpw', gen_salt('bf', $BCRYPT_COST)))
ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = now();
SQL
)

# compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- Execute ---------------------------------------------------------------
if [[ "$MODE" == "local" ]]; then
  # compatible with the backend login check (golang.org/x/crypto/bcrypt). Connection precedence: command line > --dsn/$ARTEX_PG_DSN > config.json
  if [[ -z "$DSN" && -z "$HOST$USER$DBNAME" ]]; then
    [[ -n "${ARTEX_PG_DSN:-}" ]] && DSN="$ARTEX_PG_DSN"
  fi
  if [[ -z "$DSN" && -z "$HOST$USER$DBNAME" ]]; then
    cfg="${CONFIG:-config.json}"
    if [[ -f "$cfg" ]]; then
      info "Reading database settings from $cfg"
      apply_config_fields < <(read_config_json "$cfg")
    fi
  fi

  command -v psql >/dev/null 2>&1 || die "psql not found on this host (install postgresql-client, or use -m docker)"

  declare -a PSQL_ARGS=()
  if [[ -n "$DSN" ]]; then
    PSQL_ARGS=("$DSN")
    target="$DSN"
  else
    [[ -n "$USER"   ]] || die "Missing database user (-U) or a valid config.json/DSN"
    [[ -n "$DBNAME" ]] || die "Missing database name (-d) or a valid config.json/DSN"
    HOST="${HOST:-127.0.0.1}"; PORT="${PORT:-5432}"; SSLMODE="${SSLMODE:-disable}"
    PSQL_ARGS=(-h "$HOST" -p "$PORT" -U "$USER" -d "$DBNAME")
    [[ -n "$SSLMODE" ]] && export PGSSLMODE="$SSLMODE"
    [[ -n "$DBPASS" ]] && export PGPASSWORD="$DBPASS"
    target="$USER@$HOST:$PORT/$DBNAME"
  fi

  info "Target database: $target"
  if [[ "$ASSUME_YES" -ne 1 ]]; then
    read -r -p "Reset the ARTEX password in this database? [y/N] " ans
    [[ "$ans" == "y" || "$ans" == "Y" ]] || die "Cancelled"
  fi

  if ! printf '%s\n' "$SQL" | psql "${PSQL_ARGS[@]}" -v ON_ERROR_STOP=1 -q >/dev/null; then
    die "Write failed. If pgcrypto permissions or availability are reported, use a role allowed to create extensions, or run CREATE EXTENSION pgcrypto manually first."
  fi

else
  # compatible with the backend login check (golang.org/x/crypto/bcrypt). ---- docker ----
  command -v docker >/dev/null 2>&1 || die "docker not found"
  CONTAINER="${CONTAINER:-postgres}"

  # compatible with the backend login check (golang.org/x/crypto/bcrypt). Pick the exec mode: docker compose exec (service name) when available, else docker exec (container name)
  if [[ -z "$EXEC_KIND" ]]; then
    if docker compose version >/dev/null 2>&1 && [[ -f docker-compose.yml ]]; then
      EXEC_KIND="compose"
    else
      EXEC_KIND="docker"
    fi
  fi

  # compatible with the backend login check (golang.org/x/crypto/bcrypt). psql credentials inside the container: command line first, then POSTGRES_* from .env, then the compose default (artex)
  if [[ -f .env ]]; then
    # compatible with the backend login check (golang.org/x/crypto/bcrypt). shellcheck disable=SC1091
    set -a; . ./.env; set +a
  fi
  DUSER="${USER:-${POSTGRES_USER:-artex}}"
  DNAME="${DBNAME:-${POSTGRES_DB:-artex}}"
  [[ -n "$DBPASS" ]] && export PGPASSWORD="$DBPASS"
  [[ -z "${PGPASSWORD:-}" && -n "${POSTGRES_PASSWORD:-}" ]] && export PGPASSWORD="$POSTGRES_PASSWORD"

  info "Target: psql -U $DUSER -d $DNAME inside container $CONTAINER (exec=$EXEC_KIND)"
  if [[ "$ASSUME_YES" -ne 1 ]]; then
    read -r -p "Reset the ARTEX password in this container database? [y/N] " ans
    [[ "$ans" == "y" || "$ans" == "Y" ]] || die "Cancelled"
  fi

  # compatible with the backend login check (golang.org/x/crypto/bcrypt). -e passes the name without the value, so it is inherited from the environment and never shows in the docker argv.
  declare -a EXEC_CMD
  if [[ "$EXEC_KIND" == "compose" ]]; then
    EXEC_CMD=(docker compose exec -T -e ARTEX_RESET_NEWPASS -e PGPASSWORD "$CONTAINER"
              psql -U "$DUSER" -d "$DNAME" -v ON_ERROR_STOP=1 -q)
  else
    EXEC_CMD=(docker exec -i -e ARTEX_RESET_NEWPASS -e PGPASSWORD "$CONTAINER"
              psql -U "$DUSER" -d "$DNAME" -v ON_ERROR_STOP=1 -q)
  fi

  if ! printf '%s\n' "$SQL" | "${EXEC_CMD[@]}" >/dev/null; then
    die "Write failed. Check the container name (-c), the database account (POSTGRES_* in .env) and that the role has pgcrypto permissions."
  fi
fi

unset ARTEX_RESET_NEWPASS
echo "ARTEX admin password reset. Log in with username ARTEX and the new password (no service restart needed)."
