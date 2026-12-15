# Unreleased changes since v1.0.1

**Editorial draft · 15 December 2026.** This is a review of selected changes in a [fixed comparison](https://github.com/OffensiveCollective/ARTEX/compare/5d38e653d4b9af04ff23939366ac528b8e452dc5...04ab7bfd83ce365517758889a1db83f8aa46a3fe). The next version, publication date and maintainer authorization are **unverified**.

| Reference | Scope |
| --- | --- |
| [Published v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) | [`5d38e653d4b9af04ff23939366ac528b8e452dc5`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5) on 10 December 2026. The [tag reference](https://api.github.com/repos/OffensiveCollective/ARTEX/git/ref/tags/v1.0.1) identifies the release commit. |
| [End of comparison](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe) | `04ab7bfd83ce365517758889a1db83f8aa46a3fe`. Later changes and unmerged work fall outside this draft. |

## Selected changes

- **Contributors.** The [engineering workflow](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L3-L20) describes separate review responsibilities. The [decision index](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L3-L12) distinguishes proposals from historical records that await review. [PR #1](https://github.com/OffensiveCollective/ARTEX/pull/1) merged on 11 December UTC in [`0ad16030`](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2).
- **Maintenance.** [PR #2](https://github.com/OffensiveCollective/ARTEX/pull/2) records a change to the lifetime of the archive worker. It merged on 12 December UTC in [`789e5dc4`](https://github.com/OffensiveCollective/ARTEX/commit/789e5dc459ee0e1169c9fe1afd8d94c2497101a1). No claim about overall reliability follows from this merge.
- **Test coverage.** [PR #3](https://github.com/OffensiveCollective/ARTEX/pull/3) updates how a test represents a paused task. It merged on 12 December UTC in [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). The record establishes a change to a test. It provides no release verdict.

## Editorial checks

| Question | Finding and source |
| --- | --- |
| Which version is the baseline? | Use the [published release record](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1). Both the [README](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README.md#L24-L27) and [example citation](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L36-L38) mention 1.0.0. Those references are unsuitable as evidence for the next version. |
| Which history does the comparison cover? | The [inherited reference](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1157) names a different repository. This draft and the new heading use the fixed comparison above. |
| Are the release checks documented for a future revision? | **Unverified.** [Required checks](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/RELEASE-PROCESS.md#L40-L52) describe the policy. This document contains no certification of artifacts, platforms or test outcomes. |
| Has an independent reviewer or maintainer approved these notes? | **Unverified.** [Review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15) separate authorship, review and publication authority. |

For the final record, cite the approved revision, date, public review and any verified limitations. Keep private coordination and confidential evidence outside the release notes under the [confidentiality rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L14).
