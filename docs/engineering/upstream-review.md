# Upstream review register

Snapshot obtained 2026-12-10 using GitHub API. This is a read-only reference, not a merge decision.

See the [README image comparison](media-provenance.md) for the source revisions, matching files and limits of the attribution evidence.

| Repository | Branch | Observed HEAD | Role |
| --- | --- | --- | --- |
| OffensiveCollective/ARTEX | release/panel | 5d38e653d4b9af04ff23939366ac528b8e452dc5 | Integration baseline |
| RuoJi6/ARTEX | main | c556195791832f207986059bbac46abf7737696e | Direct source repository |
| BaaRai/ARTEX | main | f2723d43a27d422cf73dfbbd9941fa08025d8bd3 | Community continuation |
| jiwoochris/artex-global | main | 06b36d7219244c5e2b6467394f60eca160c785cf | Localized edition |

### What the credits establish

The [earlier register](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/upstream-review.md#L5-L10) described RuoJi6/ARTEX as an original developer continuation. The [fork record](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L3-L9) establishes which repository supplied the base. The following comparison keeps the 10 December commit IDs above and cites the credits again at the revisions reviewed on 15 December 2026.

| Repository | Credit in its own README | 10 December snapshot | 15 December comparison |
| --- | --- | --- | --- |
| RuoJi6/ARTEX | Names Autumn-27/ARTEX as the earlier project and ChainReactors as maintainer | [`c5561957`, line 721](https://github.com/RuoJi6/ARTEX/blob/c556195791832f207986059bbac46abf7737696e/README_EN.md#L721) | [`c8a694f1`, line 721](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/README_EN.md#L721) |
| BaaRai/ARTEX | Describes a community continuation and credits Autumn-27 | [`f2723d43`, line 1179](https://github.com/BaaRai/ARTEX/blob/f2723d43a27d422cf73dfbbd9941fa08025d8bd3/README.md#L1179) | [`17c136ee`, line 1225](https://github.com/BaaRai/ARTEX/blob/17c136eed74fa0c2d8c51e1a76edf38323e41023/README.md#L1225) |
| jiwoochris/artex-global | Describes a localized edition of Autumn-27/ARTEX | [`06b36d72`, line 31](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/README.md#L31) | Same revision |

The cited wording is unchanged in each pair. The BaaRai credit moved from line 1179 to line 1225. These statements document how each project describes its origins. The identity of the original developer remains unverified by this comparison.

All three reference repositories reported AGPL-3.0. Preserve original attribution and license notices as described in the [fork record](../../FORK.md).

### Locating the BaaRai credit across revisions

The 15 December comparison and the [license review](attribution-sources.md#root-license-comparison) cite different revisions of the same README. The following check on 17 December 2026 compared the full source line, including its link destinations.

| Public record | BaaRai/ARTEX README | Result |
| --- | --- | --- |
| Credit comparison above | [`17c136ee`, line 1225](https://github.com/BaaRai/ARTEX/blob/17c136eed74fa0c2d8c51e1a76edf38323e41023/README.md#L1225) | Reference wording |
| License review | [`f90fb235`, line 1225](https://github.com/BaaRai/ARTEX/blob/f90fb235d8664a83a96008f2a0d53eb3e93f0cb5/README.md#L1225) | Identical line at the same location |
| Later snapshot | [`9c5069c6`, line 1246](https://github.com/BaaRai/ARTEX/blob/9c5069c6534391fd9ee656457cd8d53c6e9aa185/README.md#L1246) | Identical line 21 lines lower |

Cite the line in the revision you consulted. The credit still describes a community continuation in all three snapshots. These links document the wording of that statement only.

## Credits checked on 18 December 2026

**20 December check.** The four community guides have identical Git blob IDs at [`a457413a`](https://github.com/OffensiveCollective/ARTEX/commit/a457413aea73e1d3c4df4e6a43ab86a6db0042cd) and [`39420083`](https://github.com/OffensiveCollective/ARTEX/commit/39420083bd546d35689fb6ef1a0f3561577ac334). The upstream references below retain their original dates.

Use the [fork record](../../FORK.md#our-starting-point) to identify the direct source at `74bdd6d9`. The following comparisons concern the credit lines at later snapshots. See the [notice inventory](license-inventory.md#notice-comparison-on-18-december-2026) for the corresponding license files.

| Reference | What the cited text supports | Editorial decision |
| --- | --- | --- |
| [RuoJi6/ARTEX · `c8a694f1`](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/README_EN.md#L721) | The notice names Autumn-27/ARTEX as the earlier project and ChainReactors as maintainer of that edition. | Retain both roles and identify OffensiveCollective separately as maintainer of this fork. |
| [BaaRai/ARTEX · `9c5069c6`](https://github.com/BaaRai/ARTEX/blob/9c5069c6534391fd9ee656457cd8d53c6e9aa185/README.md#L1246) | The continuation credits Autumn-27. The corresponding passage was at [line 1225](https://github.com/BaaRai/ARTEX/blob/17c136eed74fa0c2d8c51e1a76edf38323e41023/README.md#L1225) in the earlier review. | Use line 1246 with the new revision. Preserve older links with their original revision. |
| [jiwoochris/artex-global · `06b36d72`](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/README.md#L31) | The project describes itself as a localized edition. | Cite it as a comparison source. The notice alone cannot establish that a specific translation was imported. |

The four community guides at `a457413a` give the same account of the project's origins in [English](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/i18n/community/README.md#L28-L39), [Spanish](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/i18n/community/README.es.md#L28-L39), [Portuguese](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/i18n/community/README.pt.md#L28-L39) and [Chinese](https://github.com/OffensiveCollective/ARTEX/blob/a457413aea73e1d3c4df4e6a43ab86a6db0042cd/docs/i18n/community/README.zh.md#L28-L39). This review concerns attribution only. No upstream change was adopted through this comparison.

## Contributor policies reviewed on 15 December 2026

The links below identify the exact revisions compared. The 10 December snapshot above remains a historical record. This review covers written policies only. The availability of private forms and actual handling of reports remain unverified.

| Question | Reference documents | Guidance for this fork |
| --- | --- | --- |
| Where should a sensitive report go? | [BaaRai](https://github.com/BaaRai/ARTEX/blob/f90fb235d8664a83a96008f2a0d53eb3e93f0cb5/SECURITY.md#L13-L27) links to its own form. [artex-global](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/SECURITY.en.md#L14-L19) describes a fallback if private reporting is unavailable. | Link to [our reporting policy](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/SECURITY.md#L3-L7). Keep repository-specific form URLs out of borrowed text. If needed, ask the maintainers for a private channel without disclosing details. |
| What belongs in a public attachment? | [BaaRai's contributor guide](https://github.com/BaaRai/ARTEX/blob/f90fb235d8664a83a96008f2a0d53eb3e93f0cb5/CONTRIBUTING.md#L5-L9) covers screenshots and private URLs. | Apply [our privacy rules](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/CONTRIBUTING.md#L24-L31) to the attachment as well as the message. Omit an attachment if it would expose personal or confidential material. |
| Who receives a conduct report? | [artex-global](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/CODE_OF_CONDUCT.en.md#L38-L40) also points to its security contact. | Retain the [private maintainer route](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/CODE_OF_CONDUCT.md#L24-L26) for conduct reports here. |
| What terms does a contributor see? | [RuoJi6](https://github.com/RuoJi6/ARTEX/blob/c8a694f17f98f2fd5a75aa424481e67e9f16bd9a/README_EN.md#L725-L729) mentions a commercial licence alongside AGPL-3.0. [artex-global](https://github.com/jiwoochris/artex-global/blob/06b36d7219244c5e2b6467394f60eca160c785cf/CONTRIBUTING.en.md#L317-L321) names AGPL-3.0 for contributions. | Cite [this fork's contribution notice](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/CONTRIBUTING.md#L1-L3). Whether additional upstream terms apply here remains unverified. |

## Review protocol
1. Fetch reference metadata and pin exact SHAs; never compare mutable branch names alone.
2. Identify common ancestry, inspect candidate diffs and link original commits/issues. Do not equate release numbers across forks.
3. Classify each candidate: maintenance/reliability, UI/localization, defensive safety, incompatible, or out of scope. Do not import capability expansion under maintenance.
4. Record applicability, dependency and data migration implications, licensing, risk, acceptance criteria and independent review.
5. Use a separate issue/spec/PR per approved candidate; test in isolation. No automatic upstream merge.
6. Recheck snapshots when starting an approved change; mark claims as unverified until reproduced.

Initial areas for further comparison: release/build maintenance (RuoJi6), evidence data quality and state consistency (BaaRai), localization and defensive user-facing documentation (artex-global). These are review topics, not verified compatibility or implementation recommendations.

## License and attribution review of 15 December 2026

The [source comparison](attribution-sources.md) preserves the snapshot above and adds a separate dated review. It distinguishes the direct fork base from earlier project credits, records the matching root license files and identifies the separate Spec Kit notice. Original authorship and additional licensing claims remain unverified.
