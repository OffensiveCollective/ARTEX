# Release readiness — assessment at `release/panel` 1c22c024 (18 December 2026)

Status: assessment only; no release is authorized or published by this document. Publication requires explicit owner approval (docs/RELEASE-PROCESS.md).

## Baseline

- Last published release: [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) at `5d38e653d4b9af04ff23939366ac528b8e452dc5` (10 December 2026). Earlier: [1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0) at `3c793ec5` (9 December 2026).
- Current `release/panel` head: `1c22c02494257eee11379ea52ae5b6c825a683d1` (merge of PR #101). Nothing after v1.0.1 has been tagged or published.
- Possible next tag: `v1.0.2` (not created; owner decision).

## Gates from docs/RELEASE-PROCESS.md

| # | Gate | Status at 1c22c024 | Evidence |
| --- | --- | --- | --- |
| 1 | `go build ./...` and `go vet ./...` clean | PASS | CI job Go build, vet and test success on 1c22c024 (run 50403732007) |
| 2 | Unit tests (agent, server, db) without new failures vs baseline | PASS with one known-failure baseline entry | CI Verify Go test results success; baseline reduced to `agent/TestCaptureApprovalLifecycle` (commit 9544dc8c) |
| 3 | web i18n tests green | PASS | CI Frontend build success (npm run test:i18n, build:static, tsc) |
| 4 | docker manifest inspect shows amd64 and arm64 for three images | NOT VERIFIED | No new images built; existing v1.0.1 images only. New build requires Actions variable ARTEX_DOCKER_IMAGE (currently unset) and Docker Hub secrets DOCKERHUB_USERNAME/DOCKERHUB_TOKEN |
| 5 | /api/version answers the version, not dev | PARTIAL | Binary stamping verified at 1.0.1 on 2026-12-09 (docs/VERIFICATION-PENDING.md); not re-verified for a new build. Release workflow smoke-tests this on every docker job |
| 6 | Install on ARM64 test server from published images, panel up over HTTPS, admin, LLM, one task end to end | NOT VERIFIED | Requires published images first; no deploy/installation performed |
| 7 | Applicable items in docs/VERIFICATION-PENDING.md | OPEN | P-01, P-07, P-08 and the live reporter check still require a production-like environment; see that document |

## Blocking configuration observations

- Repository Actions variable `ARTEX_DOCKER_IMAGE` is not set (the release workflow `prepare` job fails validation without it). This is why the historical release runs 48350107567 (v1.0.0) and 48611649895 (v1.0.1) concluded failure even though the releases exist; publication was done outside that workflow.
- Docker Hub secrets (`DOCKERHUB_USERNAME`, `DOCKERHUB_TOKEN`) are required by the `docker` and `docker-publish` jobs; presence cannot be read from the API.
- The version in the tag must follow the exact spelling used in the release record (`v1.0.2`); `cmd/artex/main.go` keeps `version = "dev"` and the build injects `-X main.version`.

## Publishing blockers

1. Owner authorization to cut `v1.0.2` and publish images/release (owner-only gate).
2. Set `ARTEX_DOCKER_IMAGE` and Docker Hub secrets so the release workflow can run, or use the manual build commands from docs/RELEASE-PROCESS.md.
3. Complete gates 4, 5 (new build), 6 and 7 before publication; failures stop the release.

## Rollback

- Published v1.0.1 and 1.0.0 images/releases remain untouched. A replacement requires a distinct version (docs/RELEASE-PROCESS.md).

## Unreleased changes summary (for notes, not a release verdict)

- Maintenance and CI: PRs #52, #53, #54, #55 (baseline and test fixes), #80, #81 (CI gate and baseline reduction), #82 (Spec Kit CLI 1.6), #83, #84-#97, #101 (documents, tests, report export integrity, task screenshot export).
- See CHANGELOG.md [Unreleased] and docs/RELEASE-NOTES-DRAFT.md (currently only up to 13853f14; needs updating before publication).
