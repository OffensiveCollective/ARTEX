# GitHub Spec Kit integration

Upstream: https://github.com/github/spec-kit
Pinned release: v1.5.0
Upstream commit: [`5e688358d1b016b4ea9ff0c06d463e0a526bdecf`](https://github.com/github/spec-kit/commit/5e688358d1b016b4ea9ff0c06d463e0a526bdecf)

Root tree: [`769e685c4c5324e088ca88b691ece94309d5c1df`](https://api.github.com/repos/github/spec-kit/git/trees/769e685c4c5324e088ca88b691ece94309d5c1df)

See the [license comparison](attribution-sources.md#spec-kit) for the retained notice.

This repository uses the official upstream templates in .specify/templates/, with the ARTEX constitution in .specify/memory/constitution.md. The upstream MIT license is retained in .specify/LICENSE. The ARTEX project remains AGPL-3.0.

## Remote-first workflow
Use the official templates to draft specs/NNN-topic/spec.md, plan.md and tasks.md. Review the constitution, resolve ambiguities, check traceability, and require independent review before implementation and merge. Manual use works with remote GitHub connectors and does not require executing any upstream script.

## Native CLI (separate reviewed local setup)
In an isolated checkout, review the pinned source and its dependencies before installation. The official v1.5.0 README documents installing specify-cli with uv and initializing a project using the --integration option. Use a disposable checkout to inspect the generated Codex integration (codex) and its .agents/skills files before adding them to a feature branch. Do not overwrite the ARTEX constitution, AGENTS.md or existing specs. Record the exact CLI version, generated file diff and smoke test results.

Native initialization and agent command execution have not been performed by the remote-only bootstrap. Full CLI/skill installation is not a verified outcome of this PR.

## Updates
Review new releases individually. Pin the version, preserve licensing, compare templates and run local smoke tests; no automatic upgrade or execution of downloaded scripts.
