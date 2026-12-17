# Documentation proposed upstream

Snapshot taken on 15 December 2026 for the [fork commitment](../../FORK.md#commitment). These two submissions document part of the fork's contribution history. Coverage of other changes is unverified.

Both proposals came from OffensiveCollective/ARTEX on 8 December 2026 and targeted [RuoJi6/ARTEX at `74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13). Both were open at the time of this review.

| Upstream pull request | Scope of this comparison | Revision proposed |
| --- | --- | --- |
| [#262](https://github.com/RuoJi6/ARTEX/pull/262) | Community documents and contributor templates | [`d602cfc2`](https://github.com/OffensiveCollective/ARTEX/commit/d602cfc25eee9ea2b970a78e04274f1645bf12b1) |
| [#263](https://github.com/RuoJi6/ARTEX/pull/263) | Spanish and Portuguese READMEs in the repository root | [`4e43984e`](https://github.com/OffensiveCollective/ARTEX/commit/4e43984eac7954f1890ed05e1440b8ae4ee22890) |

## Which versions were submitted?

Compare the file at each proposal's head with the same path in the [fork at `04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/commit/04ab7bfd83ce365517758889a1db83f8aa46a3fe). Each link opens that file at the recorded commit. The labels abbreviate the Git blob IDs. “Same” means the full blob IDs match.

| PR | Path | Proposal | Fork | Content |
| --- | --- | --- | --- | --- |
| #262 | `.github/ISSUE_TEMPLATE/bug_report.yml` | [`4da66f5d78`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/.github/ISSUE_TEMPLATE/bug_report.yml) | [`4da66f5d78`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.github/ISSUE_TEMPLATE/bug_report.yml) | Same |
| #262 | `.github/ISSUE_TEMPLATE/config.yml` | [`6ef37e0dd8`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/.github/ISSUE_TEMPLATE/config.yml) | [`6ef37e0dd8`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.github/ISSUE_TEMPLATE/config.yml) | Same |
| #262 | `.github/ISSUE_TEMPLATE/feature_request.yml` | [`adbf6bf08f`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/.github/ISSUE_TEMPLATE/feature_request.yml) | [`adbf6bf08f`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.github/ISSUE_TEMPLATE/feature_request.yml) | Same |
| #262 | `.github/PULL_REQUEST_TEMPLATE.md` | [`4a3b3cce41`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/.github/PULL_REQUEST_TEMPLATE.md) | [`0d2c706b23`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.github/PULL_REQUEST_TEMPLATE.md) | Different |
| #262 | `CODE_OF_CONDUCT.md` | [`b614094a83`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/CODE_OF_CONDUCT.md) | [`b614094a83`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/CODE_OF_CONDUCT.md) | Same |
| #262 | `CONTRIBUTING.md` | [`1a252fdf6c`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/CONTRIBUTING.md) | [`63b96bc25f`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/CONTRIBUTING.md) | Different |
| #262 | `SECURITY.md` | [`443a5bb3a9`](https://github.com/OffensiveCollective/ARTEX/blob/d602cfc25eee9ea2b970a78e04274f1645bf12b1/SECURITY.md) | [`443a5bb3a9`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/SECURITY.md) | Same |
| #263 | `README_ES.md` | [`2a61f8ecdd`](https://github.com/OffensiveCollective/ARTEX/blob/4e43984eac7954f1890ed05e1440b8ae4ee22890/README_ES.md) | [`2a61f8ecdd`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README_ES.md) | Same |
| #263 | `README_PT.md` | [`e153987344`](https://github.com/OffensiveCollective/ARTEX/blob/4e43984eac7954f1890ed05e1440b8ae4ee22890/README_PT.md) | [`e153987344`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README_PT.md) | Same |

For the two differing files, cite the proposal column when describing what upstream received. The fork also links to [localized files under `docs/i18n/`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/README.md#L6-L9). Those paths are outside the comparison for #263. Matching file contents alone cannot establish upstream acceptance.

## Follow-up on 17 December 2026

At [`d199a93c`](https://github.com/OffensiveCollective/ARTEX/commit/d199a93cda9c9004a4f445ae14eb454ed84ddd96), all nine files in the comparison differ from their submitted versions. The pull request template and contribution guide already differed on 15 December. The other seven files have since changed in this fork.

| Proposal | Document in the fork | Git blob on 17 December |
| --- | --- | --- |
| #262 | [`.github/ISSUE_TEMPLATE/bug_report.yml`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/.github/ISSUE_TEMPLATE/bug_report.yml) | `0b6e0fb3786dafa096438c8798e9f33cb8d5d921` |
| #262 | [`.github/ISSUE_TEMPLATE/config.yml`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/.github/ISSUE_TEMPLATE/config.yml) | `a209df5e2612486e5483c5165fd9320c08bd567e` |
| #262 | [`.github/ISSUE_TEMPLATE/feature_request.yml`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/.github/ISSUE_TEMPLATE/feature_request.yml) | `9b222213ff04fbbf74f028a77f6e288532be8dff` |
| #262 | [`.github/PULL_REQUEST_TEMPLATE.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/.github/PULL_REQUEST_TEMPLATE.md) | `13d4835591aa0f326c03e494b40aee3f55795787` |
| #262 | [`CODE_OF_CONDUCT.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/CODE_OF_CONDUCT.md) | `c77443dc3e2acdef1fd21d7491bab842216c8024` |
| #262 | [`CONTRIBUTING.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/CONTRIBUTING.md) | `40e0a6636216823a4cd7095c95d65985bb0606c1` |
| #262 | [`SECURITY.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/SECURITY.md) | `669794115d3c2021332f31d7117324572dc5c75b` |
| #263 | [`README_ES.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/README_ES.md) | `1ac7e9c92c87bdadd63d96ad9ee551cdb123904d` |
| #263 | [`README_PT.md`](https://github.com/OffensiveCollective/ARTEX/blob/d199a93cda9c9004a4f445ae14eb454ed84ddd96/README_PT.md) | `fae8245a3388ec2dacc1983635daf51c2dca38aa` |

To quote what the upstream reviewers received, use the **Proposal** column in the earlier comparison. For a later change in this fork, use the dated file above. The heads of [#262](https://github.com/RuoJi6/ARTEX/pull/262) and [#263](https://github.com/RuoJi6/ARTEX/pull/263) still matched the proposed revisions at this check. Both proposals were open.
