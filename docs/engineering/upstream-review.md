# Upstream review register

Snapshot obtained 2026-12-10 using GitHub API. This is a read-only reference, not a merge decision.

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

All three reference repositories reported AGPL-3.0. Preserve original attribution and license notices; see FORK.md.

## Review protocol
1. Fetch reference metadata and pin exact SHAs; never compare mutable branch names alone.
2. Identify common ancestry, inspect candidate diffs and link original commits/issues. Do not equate release numbers across forks.
3. Classify each candidate: maintenance/reliability, UI/localization, defensive safety, incompatible, or out of scope. Do not import capability expansion under maintenance.
4. Record applicability, dependency and data migration implications, licensing, risk, acceptance criteria and independent review.
5. Use a separate issue/spec/PR per approved candidate; test in isolation. No automatic upstream merge.
6. Recheck snapshots when starting an approved change; mark claims as unverified until reproduced.

Initial areas for further comparison: release/build maintenance (RuoJi6), evidence data quality and state consistency (BaaRai), localization and defensive user-facing documentation (artex-global). These are review topics, not verified compatibility or implementation recommendations.
