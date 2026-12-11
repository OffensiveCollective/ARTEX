# Feature specification: Engineering governance bootstrap

Status: Proposed
Branch: chore/spec-driven-development
Baseline: 5d38e653d4b9af04ff23939366ac528b8e452dc5

## User stories
- P1: As maintainer, I want one explicit workflow for humans and agents so that changes have reproducible acceptance evidence.
- P1: As reviewer, I want isolated changes, test evidence and independent sign-off so that an agent cannot self-approve.
- P1: As contributor, I want CI to cover the actual integration branch and existing main branch without releasing or deploying.
- P2: As maintainer, I want a prioritized maintenance backlog and repeatable upstream comparison.

## Acceptance scenarios
- Given a clean checkout of this branch, AGENTS.md, constitution, ADR, engineering workflow and official Spec Kit templates exist and link to one another.
- Given a PR targeting release/panel or main, the CI workflow is configured to run its existing Go, frontend, shell and Docker jobs, plus governance checks. No new release or deployment action is introduced.
- Given the governance PR diff, no product source, version, dependency lockfile or release definition is changed.
- Given the PR evidence, the maintainer can identify the bot author, exact baseline and head, tests executed and independent review status.
- Given a sensitive finding, the workflow directs it to private reporting instead of public disclosure.

## Requirements
FR-001: Repository-wide agent instructions and a versioned constitution.
FR-002: Official pinned Spec Kit templates with license and provenance; clearly distinguish manual use from native CLI execution.
FR-003: Test-first workflow and an independent reviewer gate in the documented process.
FR-004: CI coverage for release/panel and main; check governance artifacts and frontend tests.
FR-005: Prioritized, non-sensitive maintenance backlog and upstream review process.
FR-006: An unmerged PR; no direct change to the integration branch.

## Out of scope
Product fixes, releases, deployments, branch protection changes, permission changes and private vulnerability details. Native CLI installation is deferred to a reviewed local environment.
