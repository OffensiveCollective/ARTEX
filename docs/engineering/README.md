# Governance records

Use the [contributor instructions](../../AGENTS.md) for responsibilities and the [workflow](workflow.md#role-separation) for review roles. The [decision index](../adr/README.md) lists individual records. Each record has its own status.

## What the repository records on 15 December 2026

[Commit `0ad16030`](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2) integrated the governance documents on 11 December 2026. The table compares that commit with [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). The Git blob ID of each document is unchanged between these two commits.

| Document | At integration | At the reviewed revision | Recorded status |
| --- | --- | --- | --- |
| Constitution (`502d773c`) | [Governance clause](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/.specify/memory/constitution.md#L21-L24) | [Version and ratification](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L21-L24) | Version 1.0.0 proposed. Ratification pending maintainer review. |
| ADR 0001 (`490bdb21`) | [Original status](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/docs/adr/0001-spec-driven-development.md#L1-L4) | [Reviewed status](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/0001-spec-driven-development.md#L1-L4) | Proposed, dated 10 December 2026. |

A separate ratification or acceptance decision is **unverified** in this comparison. Cite the dated decision and the version it covers before reporting a change of status.

## Where to record a later decision

- **Amendment.** The [governance clause](../../.specify/memory/constitution.md#governance) calls for a separate pull request, a rationale, a version increment, independent review and maintainer approval.
- **Exception.** Record scope, risk, expiry and explicit maintainer approval in an ADR. The same clause excludes waivers of authorization and confidentiality.
- **Replacement decision.** Follow the [supersession rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L12). Preserve the earlier accepted record and link to its replacement.
