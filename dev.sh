#!/usr/bin/env bash
# Development mode: backend (:8787) + traffic proxy (:8788) alongside the frontend next dev (:5173).
# The frontend /api path reverse-proxies to the backend; Ctrl-C stops everything.
#
# For the single-binary (embedded frontend) workflow see the README section on single-binary builds.
set -euo pipefail
cd "$(dirname "$0")"

# On exit, terminate every child process in this process group (backend + frontend).
cleanup() { kill 0 2>/dev/null || true; }
trap cleanup EXIT INT TERM

# Backend (plain go run, no embedded frontend); the work-agent concurrency is set in System Settings.
go run ./cmd/artex -addr :8787 -proxy 127.0.0.1:8788 &

# Frontend with hot reload (Next dev server; /api reverse-proxies to :8787).
( cd web && npm run dev ) &

echo "[dev] backend :8787 / proxy :8788 / frontend http://localhost:5173  (Ctrl-C to stop)"
wait
