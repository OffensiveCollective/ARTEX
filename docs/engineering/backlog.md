# Maintenance backlog

Baseline: release/panel at 5d38e653d4b9af04ff23939366ac528b8e452dc5 (2026-12-10).

Priorities are proposed, based on a static review; they are not proof of reproduced defects. Each item requires an issue or private report, a specification, acceptance tests and independent review. No product implementation is authorized by this document.

| ID | Priority | Topic | Acceptance evidence |
| --- | --- | --- | --- |
| M01 | P0 | CI and release reproducibility | CI covers the integration branch; release configuration and artifact contracts validated in isolated dry runs; no publication without approval. |
| M02 | P1 | Report text and evidence integrity | Synthetic Unicode and report fixtures remain intact; no real customer data. |
| M03 | P1 | Resource consumption and operator limits | Documented limits respected in isolated tests with simulated workloads; operator cancellation and failure reporting remain reliable. |
| M04 | P1 | Persistence and concurrency reliability | Deterministic local regression tests cover data consistency, failure handling and recovery. |
| M05 | P1 | Installer portability and validation | Clean isolated install checks across supported platforms; clear and actionable failure messages. |
| M06 | P2 | Upstream maintenance and localization | Candidate changes reviewed for licensing, compatibility, scope and regression evidence before selective adoption. |
| M07 | P2 | Native Spec Kit CLI initialization | Reviewed local generation, reproducible pinned version, diff and smoke tests without overwriting governance. |

Sensitive findings must not be described in public issues or PRs. Route them through SECURITY.md. Priorities may be revised after reproducible evidence; no blanket merge of upstream branches.
