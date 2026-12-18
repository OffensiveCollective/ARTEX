# Tasks: Engineering governance bootstrap

- [x] T001 Confirm integration baseline and create isolated branch.
- [x] T002 Add constitution, AGENTS.md, engineering workflow and ADR.
- [x] T003 Add pinned official Spec Kit templates and license, document native CLI limitation.
- [x] T004 Record maintenance backlog and upstream comparison procedure.
- [x] T005 Align contributing documentation and CI, add governance artifact validation.
- [x] T006 Verify changed paths, commit identity, base SHA and CI status.
- [x] T007 Open PR and request independent review.
- [ ] T008 Independent reviewer verifies acceptance criteria and records verdict.
- [x] T009 Maintainer authorizes merge (outside bootstrap execution).

## Bootstrap record

[PR #1](https://github.com/OffensiveCollective/ARTEX/pull/1) opened on 10 December 2026. Its [first commit](https://github.com/OffensiveCollective/ARTEX/commit/214b68696e2a427ca8dc29aa9d253d0eef7ee2f2) started from the [specified baseline](spec.md). The base advanced before the merge.

| Task | Evidence |
| --- | --- |
| T006 | The [final comparison](https://github.com/OffensiveCollective/ARTEX/compare/b293890fdf828ca8fc26e3bb457a2be7aca6c0b8...a7598659a6df129c5fa9acf45366f0e92e40a698) covered 26 files. The PR author was `artex-codex[bot]`. [CI on the reviewed commit](https://github.com/OffensiveCollective/ARTEX/actions/runs/48694698162) **failed**. Five checks passed and one failed. T006 records verification of that result. |
| T007 | The [review request](https://github.com/OffensiveCollective/ARTEX/pull/1#issuecomment-7603728407) and the [review history](../../docs/engineering/governance-reviews.md#worked-example-from-pull-request-1) are public. |
| T008 | `black-hak` [approved the final revision](https://github.com/OffensiveCollective/ARTEX/pull/1#pullrequestreview-6300654211) on 11 December. This task remains open because the record does not establish independent verification of every [acceptance scenario](spec.md#acceptance-scenarios). |
| T009 | The maintainer authorized the merge in that review and [merged the PR](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2) on 11 December 2026. |

The merge covered the bootstrap PR. Separate decisions remain pending for the [constitution](../../.specify/memory/constitution.md#governance) and [ADR 0001](../../docs/adr/0001-spec-driven-development.md). See the [maintenance backlog](../../docs/engineering/backlog.md) for subsequent work.
