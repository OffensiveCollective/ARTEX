# Governance records

Use the [contributor instructions](../../AGENTS.md) for responsibilities and the [workflow](workflow.md#role-separation) for review roles. The [decision index](../adr/README.md) lists individual records. Each record has its own status.

## What the repository records on 15 December 2026

[Commit `0ad16030`](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2) integrated the governance documents on 11 December 2026. The table compares that commit with [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). The Git blob ID of each document is unchanged between these two commits.

| Document | At integration | At the reviewed revision | Recorded status |
| --- | --- | --- | --- |
| Constitution (`502d773c`) | [Governance clause](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/.specify/memory/constitution.md#L21-L24) | [Version and ratification](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L21-L24) | Version 1.0.0 proposed. Ratification pending maintainer review. |
| ADR 0001 (`490bdb21`) | [Original status](https://github.com/OffensiveCollective/ARTEX/blob/0ad16030e972400ecd5bd89b31b78d89abe48ec2/docs/adr/0001-spec-driven-development.md#L1-L4) | [Reviewed status](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/0001-spec-driven-development.md#L1-L4) | Proposed, dated 10 December 2026. |

A separate ratification or acceptance decision is **unverified** in this comparison. Cite the dated decision and the version it covers before reporting a change of status.

## What changed when the index was revised?

[PR #56](https://github.com/OffensiveCollective/ARTEX/pull/56) added dates and clarified which reviews were outstanding. Compare the [earlier index](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L3-L10) with the [six entries at `e4dfb87e`](https://github.com/OffensiveCollective/ARTEX/blob/e4dfb87e95dddf12c1ea89c5a9f74644551bd6cb/docs/adr/README.md#L5-L12). The index changed, but the two proposals below kept their earlier wording.

| Record | Evidence at `e4dfb87e` | What remains to be established |
| --- | --- | --- |
| Constitution 1.0.0 | [Version and ratification](https://github.com/OffensiveCollective/ARTEX/blob/e4dfb87e95dddf12c1ea89c5a9f74644551bd6cb/.specify/memory/constitution.md#L21-L24) · `502d773c` | A maintainer decision on that version |
| ADR 0001 | [Status and date](https://github.com/OffensiveCollective/ARTEX/blob/e4dfb87e95dddf12c1ea89c5a9f74644551bd6cb/docs/adr/0001-spec-driven-development.md#L3-L4) · `490bdb21` | A dated decision on the proposal |

The short identifiers are Git blob IDs. Both full IDs match the 15 December snapshot. The [review history of PR #1](governance-reviews.md#worked-example-from-pull-request-1) shows why a pull request approval alone cannot answer either question.

## Where to record a later decision

- **Amendment.** The [governance clause](../../.specify/memory/constitution.md#governance) calls for a separate pull request, a rationale, a version increment, independent review and maintainer approval. Use the [amendment record](governance-reviews.md#recording-an-amendment).
- **Exception.** Use the [exception worksheet](../adr/exception-review.md) to record scope, risk, expiry and explicit maintainer approval in an ADR. The same clause excludes waivers of authorization and confidentiality.
- **Replacement decision.** Follow the [supersession rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L12). Preserve the earlier accepted record and link to its replacement.
