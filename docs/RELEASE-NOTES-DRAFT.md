# Release notes and historical reviews

## Publication update of 20 December 2026

[GitHub published v1.0.2](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.2) on 19 December at 01:44:22 UTC. The [tag](https://api.github.com/repos/OffensiveCollective/ARTEX/git/ref/tags/v1.0.2) points to [`b25eaa09`](https://github.com/OffensiveCollective/ARTEX/commit/b25eaa0908e51287bcb61f817f0fab3a94fa7263). The [publication record](RELEASE-RECORDS.md#publication-metadata) gives the dates for all three releases.

| Interval | Merged PRs | Scope |
| --- | ---: | --- |
| [v1.0.1 through 18 December](https://github.com/OffensiveCollective/ARTEX/compare/5d38e653d4b9af04ff23939366ac528b8e452dc5...a457413aea73e1d3c4df4e6a43ab86a6db0042cd) | 92 | Latest historical review below |
| [18 December cutoff to v1.0.2](https://github.com/OffensiveCollective/ARTEX/compare/a457413aea73e1d3c4df4e6a43ab86a6db0042cd...b25eaa0908e51287bcb61f817f0fab3a94fa7263) | 4 | [#97](https://github.com/OffensiveCollective/ARTEX/pull/97), [#101](https://github.com/OffensiveCollective/ARTEX/pull/101), [#102](https://github.com/OffensiveCollective/ARTEX/pull/102), [#103](https://github.com/OffensiveCollective/ARTEX/pull/103) |
| [After v1.0.2 through `39420083`](https://github.com/OffensiveCollective/ARTEX/compare/b25eaa0908e51287bcb61f817f0fab3a94fa7263...39420083bd546d35689fb6ef1a0f3561577ac334) | 5 | Later merges outside the release |

The release page cites 96 distinct merged PRs. These are counts of pull requests. A comparison can also include commits made outside a PR. The dated notes below preserve what reviewers knew at each cutoff. The GitHub release page remains the source for the published announcement.

## Review of 18 December 2026

**Historical draft.** [The full comparison](https://github.com/OffensiveCollective/ARTEX/compare/5d38e653d4b9af04ff23939366ac528b8e452dc5...a457413aea73e1d3c4df4e6a43ab86a6db0042cd) starts at the published tag [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) and ends at [`a457413a`](https://github.com/OffensiveCollective/ARTEX/commit/a457413aea73e1d3c4df4e6a43ab86a6db0042cd). The earlier sections retain their original comparison dates. At this cutoff the publication decision was still pending.

### Changes for readers

**Where to ask for help.** The [community guide index](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/i18n/README.md#project-credits) links to illustrated guides in four languages. Each guide provides text alongside the images. The reporting instructions distinguish a public documentation error from a personal correction or a confidential concern. See [#66](https://github.com/OffensiveCollective/ARTEX/pull/66), [#88](https://github.com/OffensiveCollective/ARTEX/pull/88), [#95](https://github.com/OffensiveCollective/ARTEX/pull/95).

**What to leave out.** The [reporting guide](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/CONTRIBUTING.md#reporting-a-bug) makes logs optional. Filenames, links and attachment metadata can also identify someone. A reader who spots another person's information can [report it privately](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/CODE_OF_CONDUCT.md#correcting-or-removing-personal-information) without quoting the material or identifying that person publicly. See [#59](https://github.com/OffensiveCollective/ARTEX/pull/59), [#67](https://github.com/OffensiveCollective/ARTEX/pull/67), [#86](https://github.com/OffensiveCollective/ARTEX/pull/86), [#89](https://github.com/OffensiveCollective/ARTEX/pull/89).

**How credit works.** The [acknowledgement guidance](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/engineering/data-handling.md#checking-a-public-acknowledgement) covers links, anonymous thanks and requests to omit credit. The [project records](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/README.md#choosing-evidence-for-a-public-credit) identify the sources for authorship claims, license notices and image comparisons. See [#68](https://github.com/OffensiveCollective/ARTEX/pull/68), [#69](https://github.com/OffensiveCollective/ARTEX/pull/69), [#87](https://github.com/OffensiveCollective/ARTEX/pull/87), [#90](https://github.com/OffensiveCollective/ARTEX/pull/90), [#92](https://github.com/OffensiveCollective/ARTEX/pull/92).

**How to read the dates.** The [fork record](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/FORK.md) separates the creation of a repository from maintenance and publication. The [upstream date table](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/UPSTREAM-RELEASE-DATES.md) uses publication times to distinguish releases that share a date. See [#64](https://github.com/OffensiveCollective/ARTEX/pull/64), [#75](https://github.com/OffensiveCollective/ARTEX/pull/75), [#91](https://github.com/OffensiveCollective/ARTEX/pull/91), [#93](https://github.com/OffensiveCollective/ARTEX/pull/93).

### Changes for contributors

The [decision index](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/adr/README.md) distinguishes proposals from recorded decisions. The [bootstrap record](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/specs/001-engineering-governance/tasks.md#bootstrap-record) retains the original review history and the outstanding independent check. The repository also records the integration of the Spec Kit project files. See [#56](https://github.com/OffensiveCollective/ARTEX/pull/56), [#57](https://github.com/OffensiveCollective/ARTEX/pull/57), [#58](https://github.com/OffensiveCollective/ARTEX/pull/58), [#82](https://github.com/OffensiveCollective/ARTEX/pull/82), [#84](https://github.com/OffensiveCollective/ARTEX/pull/84), [#85](https://github.com/OffensiveCollective/ARTEX/pull/85).

### Scope of the update

The [interval after the 17 December supplement](https://github.com/OffensiveCollective/ARTEX/compare/13853f14b05c5f62057b090da5c433d18bacdace...a457413aea73e1d3c4df4e6a43ab86a6db0042cd) contains 42 merged PRs in the repository record. Of these, 31 carry documentation titles. The remaining records cover tests ([#53](https://github.com/OffensiveCollective/ARTEX/pull/53), [#54](https://github.com/OffensiveCollective/ARTEX/pull/54), [#55](https://github.com/OffensiveCollective/ARTEX/pull/55), [#77](https://github.com/OffensiveCollective/ARTEX/pull/77), [#79](https://github.com/OffensiveCollective/ARTEX/pull/79), [#83](https://github.com/OffensiveCollective/ARTEX/pull/83)), maintenance ([#76](https://github.com/OffensiveCollective/ARTEX/pull/76)), project configuration ([#82](https://github.com/OffensiveCollective/ARTEX/pull/82)) and CI ([#80](https://github.com/OffensiveCollective/ARTEX/pull/80), [#81](https://github.com/OffensiveCollective/ARTEX/pull/81), [#94](https://github.com/OffensiveCollective/ARTEX/pull/94)). These counts refer to pull requests. The comparison also includes changes outside PRs.

The review covers editorial changes through 18 December. It does not certify individual PR checks, decisions on proposed policies or release artifacts.

## Original review of 15 December 2026

**Original draft · 15 December 2026.** This is a review of selected changes in a [fixed comparison](https://github.com/OffensiveCollective/ARTEX/compare/5d38e653d4b9af04ff23939366ac528b8e452dc5...04ab7bfd83ce365517758889a1db83f8aa46a3fe). The next version and publication date were unknown on 15 December.

| Reference | Scope |
| --- | --- |
| [Published v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1) | [`5d38e653d4b9af04ff23939366ac528b8e452dc5`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5) on 10 December 2026. The [tag reference](https://api.github.com/repos/OffensiveCollective/ARTEX/git/ref/tags/v1.0.1) identifies the release commit. |
| [End of comparison](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe) | `04ab7bfd83ce365517758889a1db83f8aa46a3fe`. The original selection ends here. The other dated sections have their own cutoffs. |

## Selected changes

- **Contributors.** The [engineering workflow](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L3-L20) describes separate review responsibilities. The [decision index](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/adr/README.md#L3-L12) distinguishes proposals from historical records that await review. [PR #1](https://github.com/OffensiveCollective/ARTEX/pull/1) merged on 11 December UTC in [`0ad16030`](https://github.com/OffensiveCollective/ARTEX/commit/0ad16030e972400ecd5bd89b31b78d89abe48ec2).
- **Maintenance.** [PR #2](https://github.com/OffensiveCollective/ARTEX/pull/2) records a change to the lifetime of the archive worker. It merged on 12 December UTC in [`789e5dc4`](https://github.com/OffensiveCollective/ARTEX/commit/789e5dc459ee0e1169c9fe1afd8d94c2497101a1). No claim about overall reliability follows from this merge.
- **Test coverage.** [PR #3](https://github.com/OffensiveCollective/ARTEX/pull/3) updates how a test represents a paused task. It merged on 12 December UTC in [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). The record establishes a change to a test. It provides no release verdict.

## Contributor notes for review · 17 December 2026

These four documentation changes come from a [separate comparison](https://github.com/OffensiveCollective/ARTEX/compare/04ab7bfd83ce365517758889a1db83f8aa46a3fe...13853f14b05c5f62057b090da5c433d18bacdace) ending at `13853f14`. They describe the guidance available at that revision. The later release record cites these four PRs.

- **Correcting personal information.** If a page identifies you without permission, [contact the maintainers privately](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/CODE_OF_CONDUCT.md#L40-L50). State where the information appears and what should change without copying the details into an issue. [PR #41](https://github.com/OffensiveCollective/ARTEX/pull/41)
- **Sharing a patch.** Check [the author address and message headers](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/CONTRIBUTING.md#L63-L69) before sharing. A patch can expose contact details even if the edited document contains none. [PR #42](https://github.com/OffensiveCollective/ARTEX/pull/42)
- **Choosing a credit.** Reporters can request a public name or alias, anonymous thanks or no acknowledgement. The [credit guidance](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/docs/RELEASE-PROCESS.md#L27-L38) explains how editors handle each preference. [PR #25](https://github.com/OffensiveCollective/ARTEX/pull/25)
- **Requesting a temporary exception.** The [review worksheet](https://github.com/OffensiveCollective/ARTEX/blob/13853f14b05c5f62057b090da5c433d18bacdace/docs/adr/exception-review.md#L3-L24) separates the request, independent review and maintainer decision. It records an expiry date and grants no exception by itself. [PR #29](https://github.com/OffensiveCollective/ARTEX/pull/29)

## Editorial checks

These findings apply to the original 15 December comparison.

| Question | Finding and source |
| --- | --- |
| Which version is the baseline? | Use the [published release record](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1). Both the [README](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README.md#L24-L27) and [example citation](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L36-L38) mention 1.0.0. Those references are unsuitable as evidence for the next version. |
| Which history does the comparison cover? | The [inherited reference](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1157) names a different repository. The original draft used the fixed comparison in the 15 December section. The publication update above separates the subsequent intervals. |
| Are the release checks documented for a future revision? | **Unverified.** [Required checks](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/RELEASE-PROCESS.md#L40-L52) describe the policy. This document contains no certification of artifacts, platforms or test outcomes. |
| Has an independent reviewer or maintainer approved these notes? | **Unverified.** [Review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15) separate authorship, review and publication authority. |

For any later amendment, cite the revision, date, public review and verified limitations. Keep private coordination and confidential evidence outside the release notes under the [confidentiality rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L14).
