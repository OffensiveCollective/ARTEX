# Maintenance backlog

Baseline: release/panel at 5d38e653d4b9af04ff23939366ac528b8e452dc5 (2026-12-10).

Priorities are proposed. This index supplements, rather than replaces, existing measured findings and requested improvements. Follow the source document for its evidence, acceptance criteria and verification status; do not treat static observations as reproduced defects. Each item requires an issue or private report, a specification, acceptance tests and independent review. No product implementation is authorized by this document.

| ID | Priority | Topic | Acceptance evidence |
| --- | --- | --- | --- |
| M01 | P0 | CI and release reproducibility | CI covers the integration branch; release configuration and artifact contracts validated in isolated dry runs; no publication without approval. |
| M02 | P1 | Report text and evidence integrity | Synthetic Unicode and report fixtures remain intact; no real customer data. |
| M03 | P1 | Resource consumption and operator limits | Documented limits respected in isolated tests with simulated workloads; operator cancellation and failure reporting remain reliable. |
| M04 | P1 | Persistence and concurrency reliability | Deterministic local regression tests cover data consistency, failure handling and recovery. |
| M05 | P1 | Installer portability and validation | Clean isolated install checks across supported platforms; clear and actionable failure messages. |
| M06 | P2 | Upstream maintenance and localization | Candidate changes reviewed for licensing, compatibility, scope and regression evidence before selective adoption. |
| M07 | P2 | Native Spec Kit CLI initialization | Reviewed local generation, reproducible pinned version, diff and smoke tests without overwriting governance. |

## Existing source of truth

- M01/M05: [Release process](../RELEASE-PROCESS.md) and [Installation](../INSTALL.md).
- M02/M04: [Verification pending](../VERIFICATION-PENDING.md) and [Test run, 2026-12-09](../TEST-RUN-2026-12-09.md).
- M03: [Requested improvements](../IMPROVEMENTS-REQUESTED.md), items 1, 4 and 5, and [Verification pending](../VERIFICATION-PENDING.md), P-08. Keep the existing acceptance criteria and measured baseline; do not duplicate or silently supersede them.
- Cross-cutting evidence: [Instance audit, 2026-12-10](../AUDIT-INSTANCE-2026-12-10.md) and [Test run, 2026-12-09](../TEST-RUN-2026-12-09.md).
- M06: [Upstream review](upstream-review.md); M07: [Spec Kit integration](speckit.md).

Sensitive findings must not be described in public issues or PRs. Route them through SECURITY.md. Priorities may be revised after reproducible evidence; no blanket merge of upstream branches.
