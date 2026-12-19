# Plan: Sandbox-to-host escape hardening (planning)

Status: Proposed. No implementation authorized.
Baseline: release/panel b25eaa09; upstream reference RuoJi6/ARTEX c8a694f1.

## Order of work (each layer a separate one-topic PR, red-green tests first)

1. FR-005 secret scrubbing (`internal/toolguard/env.go` ScrubSecrets + callers in bash/customtool/mcpstdio). Smallest, no deployment change. Test: env scrub unit test.
2. FR-001 host shell tools: `sandboxDisallowedTools()` + DisallowedTools in chat/mainagent/planner/worker + dropShellSessionTools in assembly when sandbox enabled. Tests: session tool list excludes shell_*/Monitor in Docker sandbox mode.
3. FR-004 SSRF direct dials: new `internal/netguard` (DialContext, Transport, SetCheck), webfetch direct transport, customtool no-proxy transport, traffic.CheckDestination, sandbox_api wiring. Tests: blocked host refused direct + redirect.
4. FR-003 os.Root confined files: `sandbox.OpenRegularInRoot`, `agent/confined_fs_tools.go`, sandbox_tools + sandbox_attachments. Tests: symlink/race escapes refused.
5. FR-002 docker-socket-proxy: SandboxUser (default 1000:1000) + Lstat bind-source walk + only allowed uid:gid for create/exec. Tests: proxy_test.go. Docs: ARTEX_SANDBOX_USER in .env.example.
6. FR-006 deployment: Dockerfile non-root + ARTEX_RUN_AS, compose one-shots (artex-perms, postgres-roles), deploy-lib, pg_dump without ownership. Requires deployment review and a throwaway stack test; do not apply to running servers without explicit owner approval.

## Compatibility and risk

- Layers 1-5 are Go-only and can be validated with unit tests and the existing CI; layer 6 changes deployment and upgrade paths.
- The docker-socket-proxy default user change can break existing installations that used a different sandbox uid; needs docs and migration note.
- netguard adds a new package; check it also covers IPv6 and link-local ranges and DNS rebinding, per upstream tests.
- No offensive capability change; no network boundary change beyond applying the existing SSRF policy to direct dials.

## Validation

Per layer: gofmt, go build ./..., go vet ./..., targeted -race tests, full go test ./... -race vs baseline; CI on the PR and merge. Layer 6: thrý...
