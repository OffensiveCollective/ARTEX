# Unreleased changes since v1.0.1

**Original draft · 15 December 2026.** This is a review of selected changes in a [fixed comparison](https://github.com/OffensiveCollective/ARTEX/compare/5d38e653d4b9af04ff23939366ac528b8e452dc5...04ab7bfd83ce365517758889a1db83f8aa46a3fe). The next version, publication date and maintainer authorization are **unverified**.

| Reference | Scope |
| --- | --- |
| [Published v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) | [`5d38e653d4b9af04ff23939366ac528b8e452dc5`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5) on 10 December 2026. The [tag reference](https://api.github.com/repos/OffensiveCollective/ARTEX/git/ref/tags/v1.0.1) identifies the release commit. |
| [End of comparison](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe) | `04ab7bfd83ce365517758889a1db83f8aa46a3fe`. The selected changes below stop here. Later contributor notes have their own cutoff. |

## Selected changes

- **Contributors.** The [engineering workflow](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L3-L20) describes separate review responsibilities. The [decision index](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L3-L12) distinguishes proposals from historical records that await review. [PR #1](https://github.com/OffensiveCollective/ARTEX/pull/1) merged on 11 December UTC in [`0ad16030`](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2).
- **Maintenance.** [PR #2](https://github.com/OffensiveCollective/ARTEX/pull/2) records a change to the lifetime of the archive worker. It merged on 12 December UTC in [`789e5dc4`](https://github.com/OffensiveCollective/ARTEX/commit/789e5dc459ee0e1169c9fe1afd8d94c2497101a1). No claim about overall reliability follows from this merge.
- **Test coverage.** [PR #3](https://github.com/OffensiveCollective/ARTEX/pull/3) updates how a test represents a paused task. It merged on 12 December UTC in [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). The record establishes a change to a test. It provides no release verdict.

## Contributor notes for review · 17 December 2026

These four documentation changes come from a [separate comparison](https://github.com/OffensiveCollective/ARTEX/compare/04ab7bfd83ce365517758889a1db83f8aa46a3fe...13853f14b05c5f62057b090da5c433d18bacdace) ending at `13853f14`. They describe the guidance available at that revision. Inclusion in a future release remains unconfirmed.

- **Correcting personal information.** If a page identifies you without permission, [contact the maintainers privately](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/CODE_OF_CONDUCT.md#L40-L50). State where the information appears and what should change without copying the details into an issue. [PR #41](https://github.com/OffensiveCollective/ARTEX/pull/41)
- **Sharing a patch.** Check [the author address and message headers](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/CONTRIBUTING.md#L63-L69) before sharing. A patch can expose contact details even if the edited document contains none. [PR #42](https://github.com/OffensiveCollective/ARTEX/pull/42)
- **Choosing a credit.** Reporters can request a public name or alias, anonymous thanks or no acknowledgement. The [credit guidance](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/docs/RELEASE-PROCESS.md#L27-L38) explains how editors handle each preference. [PR #25](https://github.com/OffensiveCollective/ARTEX/pull/25)
- **Requesting a temporary exception.** The [review worksheet](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/docs/adr/exception-review.md#L3-L24) separates the request, independent review and maintainer decision. It records an expiry date and grants no exception by itself. [PR #29](https://github.com/OffensiveCollective/ARTEX/pull/29)

## Editorial checks

These findings apply to the original 15 December comparison.

| Question | Finding and source |
| --- | --- |
| Which version is the baseline? | Use the [published release record](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1). Both the [README](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README.md#L24-L27) and [example citation](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L36-L38) mention 1.0.0. Those references are unsuitable as evidence for the next version. |
| Which history does the comparison cover? | The [inherited reference](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1157) names a different repository. This draft and the new heading use the fixed comparison above. |
| Are the release checks documented for a future revision? | **Unverified.** [Required checks](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/RELEASE-PROCESS.md#L40-L52) describe the policy. This document contains no certification of artifacts, platforms or test outcomes. |
| Has an independent reviewer or maintainer approved these notes? | **Unverified.** [Review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15) separate authorship, review and publication authority. |

For the final record, cite the approved revision, date, public review and any verified limitations. Keep private coordination and confidential evidence outside the release notes under the [confidentiality rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L14).
