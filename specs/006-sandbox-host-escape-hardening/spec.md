# Feature specification: Sandbox-to-host escape hardening (planning)

Status: Proposed; planning only  no implementation authorized by this file.
Upstream source: RuoJi6/ARTEX commit c8a694f1 (v0.3.41, 15 December 2026), `fix(security): close the sandbox-to-host escape chain and harden the control plane` (AGPL-3.0, same LICENSE as this fork; 28 files, +1537/-48).
Branch: docs/006-sandbox-hardening-spec
Baseline: release/panel at b25eaa0908e51287bcb61f817f0fab3a94fa7263

## Purpose

Record the upstream sandbox-to-host escape chain, the six hardening layers in c8a694f1, what this fork already has and what it does not, and the acceptance criteria for a future independently reviewed implementation. This spec is derived from the public commit message and patches; it introduces no runtime behaviour.

## Threat summary (as reported upstream)

An agent reached a root shell inside the control-plane container through host-side interactive shell tools, then used the docker-socket-proxy to bind-mount the host root via a symlinked workspace and to exec with the host docker group GID, and finally started a privileged container. Not independently reproduced in this fork; reported by the upstream maintainer.

## Requirements

- FR-001 (host shell tools): in Docker sandbox mode the control plane must not expose the SDK-injected `shell_*` tools, and `Monitor` plus `shell_*` must be denied per agent session via `DisallowedTools` (the deny stage runs before bypass mode). Upstream: `agent/sandbox_tools.go` `sandboxDisallowedTools()`; `DisallowedTools` added in `agent/chat.go`, `agent/mainagent.go`, `agent/planner.go`, `agent/worker.go`; `server/assembly.go` drops shell session tools when sandbox is enabled.
- FR-002 (docker-socket-proxy): every bind source under `ARTEX_HOST_DATA_DIR` must be Lstat-walked, refusing symlinks, missing paths and wrong types; container create and exec must accept only `ARTEX_SANDBOX_USER` (non-root numeric uid:gid, default 1000:1000). Upstream: `internal/dockerproxy/proxy.go` (Config.SandboxUser, validation, bind-source checks) and tests `proxy_test.go`.
- FR-003 (workspace file tools): sandbox/workspace file operations (Read, Write, Edit, MultiEdit, LS, Glob, Grep) and attachment copy/read must run through an `os.Root` (`sandbox.OpenRegularInRoot`, `OpenRegularInRoot` in `internal/sandbox/path.go`) so symlinks or races cannot leave the workspace. Upstream: `agent/confined_fs_tools.go` (new), `agent/sandbox_tools.go`, `internal/sandbox/path.go`, `server/sandbox_attachments.go`.
- FR-004 (SSRF on direct dials): the recording proxy SSRF policy must also apply to connections the control plane dials directly (WebFetch without/after proxy, custom HTTP tools without a proxy, redirects and DNS rebinding). Upstream: new `internal/netguard/netguard.go`; `internal/webfetch/webfetch.go` `newFetchClient` sets `netguard.DialContext` when Proxy is empty; `server/customtool.go` sets `netguard.Transport()` when no proxy transport; `traffic/traffic.go` adds `CheckDestination`; `server/sandbox_api.go` wires `netguard.SetCheck`.
- FR-005 (secret scrubbing): child processes spawned by the control plane (local Bash, local MCP stdio servers, custom command tools) must not inherit control-plane secrets (`ARTEX_PG_DSN`, `ARTEX_DOCKER_PROXY_TOKEN`, `ARTEX_GATEWAY_TOKEN`, `POSTGRES_PASSWORD`, `ARTEX_PG_APP_PASSWORD`). Upstream: `internal/toolguard/env.go` `ScrubSecrets`; used in `internal/toolguard/bash.go`, `server/customtool.go`, `server/mcpstdio.go`.
- FR-006 (deployment): run the artex container as non-root (`ARTEX_RUN_AS`) with an ownership migration; use a non-superuser Postgres application role created by a one-shot; pg_dump snapshots without ownership. Upstream: `Dockerfile`, `docker-compose.yml`, `.env.example`, `scripts/deploy-lib.sh`, `CHANGELOG.md`.

## Current state in this fork (read at b25eaa09)

| Layer | Status |
| --- | --- |
| FR-001 host shell tools / DisallowedTools | Not present |
| FR-002 docker-socket-proxy SandboxUser + bind checks | Not present |
| FR-003 os.Root confined file tools | Not present |
| FR-004 netguard SSRF direct dials | Not present (`internal/netguard` does not exist) |
| FR-005 ScrubSecrets | Not present |
| FR-006 non-root deployment / non-superuser role | Not present |

## Acceptance scenarios (for the future implementation)

- Given Docker sandbox enabled, shell_* and Monitor are not available to any agent session and a call is refused before bypass mode.
- Given a workspace symlink pointing outside the workspace, Read/Write/Edit/LS/Glob/Grep and attachment copy refuse or stay inside the root, including during a race.
- Given a docker-socket-proxy request to create or exec with a uid:gid other than ARTEX_SANDBOX_USER, or a bind source that is a symlink, the request is rejected.
- Given WebFetch without a proxy, or a custom HTTP tool without a proxy, a blocked SSRF destination is refused; a redirect to a blocked destination is refused.
- Given a child process spawned by the control plane, its environment omits the control-plane secrets listed in FR-005.
- Given an existing installation, upgrade preserves data and the container runs as the configured non-root user; unknown residual checks are recorded as not verified.

## Boundaries / out of scope

- No expansion of offensive capability, targeting, network access or live target activity.
- No automatic adoption of upstream code; implementation needs its own reviewed PR per layer, RED/GREEN tests, and compatibility/rollback assessment for the deployment changes.
- Not validated in this spec: whether the reported escape chain reproduces in this fork; that needs an isolated synthetic test, not a live host.

## Validation plan (future)

Each layer: gofmt, go build ./..., go vet ./..., targeted new tests with -race, full go test ./... -race vs baseline; deployment changes validated in a throwaway stack (not SANTOS/production). Bugs are fixed with tests first (red-green).

## Evidence sources

- Upstream commit: https://github.com/RuoJi6/ARTEX/commit/c8a694f1 (fetched via GitHub API on 19 December 2026).
- This fork: `release/panel` at b25eaa09; checked for presence of each file/function listed above (all absent).
