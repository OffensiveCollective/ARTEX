# Upstream review register

Snapshot obtained 2026-12-10 using GitHub API. This is a read-only reference, not a merge decision.

| Repository | Branch | Observed HEAD | Role |
| --- | --- | --- | --- |
| OffensiveCollective/ARTEX | release/panel | 5d38e653d4b9af04ff23939366ac528b8e452dc5 | Integration baseline |
| RuoJi6/ARTEX | main | c556195791832f207986059bbac46abf7737696e | Original developer continuation |
| BaaRai/ARTEX | main | f2723d43a27d422cf73dfbbd9941fa08025d8bd3 | Community continuation |
| jiwoochris/artex-global | main | 06b36d7219244c5e2b6467394f60eca160c785cf | Global edition |

All three reference repositories reported AGPL-3.0. Preserve original attribution and license notices; see FORK.md.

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
