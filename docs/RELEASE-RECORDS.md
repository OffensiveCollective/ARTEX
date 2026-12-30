# Release records and changelog dates

Two passages in the `0.3.2` section of the [v1.0.1 changelog](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1100-L1118) were added to the document in December 2026. The section heading is dated 20 August 2026.

## When the wording changed

The [upstream changelog](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/CHANGELOG.md#L1054-L1058) and the [copy at 1.0.0](https://github.com/OffensiveCollective/ARTEX/blob/3c793ec5192923051a6b15665d49e11dfb16733c/CHANGELOG.md#L1054-L1058) share Git blob `38aae69f4530ca11fbfa7f4f02ecc20a1ab2928a`. Both already contain the August heading.

The table follows the order of the edits. The file displays the later addition first.

| Commit date (UTC) | Before the edit | Text added | Location in v1.0.1 |
| --- | --- | --- | --- |
| 9 Dec 2026 | [`a883e9a6`](https://github.com/OffensiveCollective/ARTEX/blob/a883e9a61f81a2dee3df5e0fd7de67b7683329f0/CHANGELOG.md#L1120-L1124) | [`e9d96de0`](https://github.com/OffensiveCollective/ARTEX/blob/e9d96de01698abbf7504a73977c520f65d84ef77/CHANGELOG.md#L1058-L1063) | [Lines 1111–1116](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1111-L1116) |
| 10 Dec 2026 | [`928d3c7a`](https://github.com/OffensiveCollective/ARTEX/blob/928d3c7af3772176403761007c0a4c97e248066e/CHANGELOG.md#L1054-L1063) | [`9a710e29`](https://github.com/OffensiveCollective/ARTEX/blob/9a710e293797d546d3620d2778ae091cef26e55b/CHANGELOG.md#L1058-L1062) | [Lines 1104–1108](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1104-L1108) |

The surrounding text matches across the two tags. Compare [1.0.0 from line 7](https://github.com/OffensiveCollective/ARTEX/blob/3c793ec5192923051a6b15665d49e11dfb16733c/CHANGELOG.md#L7-L1055) with [v1.0.1 from line 53](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L53-L1101). The matching text resumes at [line 1056](https://github.com/OffensiveCollective/ARTEX/blob/3c793ec5192923051a6b15665d49e11dfb16733c/CHANGELOG.md#L1056) and [line 1118](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L1118) respectively.

These dates establish when the wording entered the changelog. The first release to include each underlying change remains unverified. When citing the passages, link to the exact lines and leave that attribution open.

## Publication metadata

First reviewed on 15 December 2026. The 20 December update adds v1.0.2. Use GitHub's `published_at` field for publication dates. The links below preserve the exact tag spellings and identify the commits used for this comparison.

| Tag reference | Commit | Published (UTC) | GitHub release record |
| --- | --- | --- | --- |
| [`1.0.0`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/1.0.0) | [`3c793ec5`](https://github.com/OffensiveCollective/ARTEX/blob/3c793ec5192923051a6b15665d49e11dfb16733c/CHANGELOG.md#L5-L7) | 9 Dec 2026, 16:33:26 | [475493902](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/475493902) |
| [`v1.0.1`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/v1.0.1) | [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L7-L10) | 10 Dec 2026, 18:03:58 | [477084607](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/477084607) |
| [`v1.0.2`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/ref/tags/v1.0.2) | [`b25eaa09`](https://github.com/OffensiveCollective/ARTEX/commit/b25eaa0908e51287bcb61f817f0fab3a94fa7263) | 19 Dec 2026, 01:44:22 | [488681826](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/488681826) |

All three records report `immutable: true`, `draft: false` and `prerelease: false`. Each lists five ZIP files and one `SHA256SUMS` file with SHA-256 digest fields. This review covers the metadata only. File contents and checksum agreement remain unverified.

### When a record changes after publication

The first release illustrates why the choice of timestamp matters. On 9 December 2026, GitHub recorded an update **13 minutes and 49 seconds after publication**. The publication and update times coincide for the next two releases.

| Release record | Date (UTC) | `created_at` | `published_at` | `updated_at` |
| --- | --- | --- | --- | --- |
| [1.0.0](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/475493902) | 9 Dec 2026 | 15:24:55 | 16:33:26 | 16:47:15 |
| [v1.0.1](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/477084607) | 10 Dec 2026 | 18:01:01 | 18:03:58 | 18:03:58 |
| [v1.0.2](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/488681826) | 19 Dec 2026 | 01:10:02 | 01:44:22 | 01:44:22 |

The first two rows preserve the 17 December observations. The third was checked on 20 December 2026. Cite `published_at` for the publication event. The later timestamp alone cannot tell us which field changed or whether any file changed.
