# Tasks: Sandbox-to-host escape hardening (planning)

Status: Proposed; not started.

- [ ] T01 FR-005: add `ScrubSecrets` in `internal/toolguard/env.go` and use it in `internal/toolguard/bash.go`, `server/customtool.go`, `server/mcpstdio.go`; test env omission.
- [ ] T02 FR-001: `sandboxDisallowedTools()` (Monitor + shell_*) and DisallowedTools on chat/mainagent/planner/worker; drop shell session tools when sandbox enabled; test.
- [ ] T03 FR-004: add `internal/netguard` (DialContext, Transport, SetCheck) and wire webfetch, customtool, traffic.CheckDestination, sandbox_api; test blocked direct/redirect.
- [ ] T04 FR-003: add `sandbox.OpenRegularInRoot` and `agent/confined_fs_tools.go`; use in sandbox_tools and sandbox_attachments; symlink/race tests.
- [ ] T05 FR-002: dockerproxy SandboxUser (default 1000:1000), Lstat bind-source walk, uid:gid allow-list for create/exec; proxy tests; docs.
- [ ] T06 FR-006: Dockerfile non-root + ARTEX_RUN_AS; compose one-shots artex-perms/postgres-roles; pg_dump without ownership; deploy-lib; throwaway stack validation.
- [ ] T07 Update docs/CHANGELOG and STATUS; verify provenance/AGPL notice for upstream-derived files.
