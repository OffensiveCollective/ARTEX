# Tasks: Archive worker lifetime and package logging

Checked tasks record source inspection and implementation already present in merged PR #2, not independent runtime results.

- [x] T001 Confirm the merged implementation and pin its integration commit.
- [x] T002 Trace owned cancellation from New through Close (FR-001, FR-002).
- [x] T003 Trace archive worker cancellation and WaitGroup accounting (FR-003).
- [x] T004 Verify the default logger wrapper and supplied logger path against the socket packaging regression (FR-004, FR-005).
- [x] T005 Verify the lifecycle regression assertions and inspect changed chat-resolution test cleanup (FR-001, FR-002, FR-005).
- [x] T006 Write retrospective specification, plan and tasks with acceptance scenarios.
- [ ] T007 Independently review the three documentation files against the merged source and original PR #2 review finding.
- [ ] T008 Retain independently executed build, vet, focused race tests and complete server race-test output, including any residual failures.
- [ ] T009 Review the documentation-only PR and record the independent verdict; maintainer decides whether to merge.

## Verification status

Source inventory checked against release/panel 04ab7bfd. Fresh Go, Docker and PostgreSQL runtime verification: NOT RUN by the documentation author. This PR changes no source or tests and waives no required check.
