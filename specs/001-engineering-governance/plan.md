# Implementation plan

## Technical context
Go backend, Next.js/TypeScript frontend, GitHub Actions, AGPL-3.0 fork. Remote-only GitHub App access. Existing Go module declares 1.26.10, frontend CI uses Node 22. Integration branch release/panel.

## Constitution check
Specification before implementation: this bootstrap is a governance proposal; no runtime behavior change.
TDD: documentation and workflow checks, no product regression claimed.
Safety: no external target activity, secrets, or public vulnerability details.
Independent review: pending; maintainer controls merge.
Compatibility: preserve main CI and existing jobs.

## Implementation
- Add constitution, agent rules, workflow and ADR.
- Import the official pinned Spec Kit templates and license.
- Add a governance spec, plan and task list, backlog, and upstream comparison guide.
- Align contribution documentation and existing CI triggers; add frontend checks and governance file checks.
- Review changed paths and check base unchanged. Open PR for independent review.

## Validation
Check artifact presence, YAML structure and intended triggers; inspect commit authors, PR diff and Actions results. Mark any unavailable runtime checks NOT RUN. No production deployment. Rollback: revert the PR if merged; until then close the PR without merging.
