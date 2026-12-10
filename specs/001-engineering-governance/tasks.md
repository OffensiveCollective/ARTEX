# Tasks: Engineering governance bootstrap

- [x] T001 Confirm integration baseline and create isolated branch.
- [x] T002 Add constitution, AGENTS.md, engineering workflow and ADR.
- [x] T003 Add pinned official Spec Kit templates and license, document native CLI limitation.
- [x] T004 Record maintenance backlog and upstream comparison procedure.
- [x] T005 Align contributing documentation and CI, add governance artifact validation.
- [ ] T006 Verify changed paths, commit identity, base SHA and CI status.
- [ ] T007 Open PR and request independent review.
- [ ] T008 Independent reviewer verifies acceptance criteria and records verdict.
- [ ] T009 Maintainer authorizes merge (outside bootstrap execution).

GitHub API verification: the integration baseline was unchanged; all initial changes were documentation and CI configuration, authored by artex-codex[bot]. The six imported Spec Kit blobs matched their upstream hashes. GitHub Issues is disabled; the maintenance backlog is recorded in docs/engineering/backlog.md. Native CLI initialization, CI execution results, independent review and merge approval remain pending. Track results in the PR with explicit PASS/FAIL/NOT RUN.
