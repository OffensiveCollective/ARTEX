# Dates in the inherited changelog

The [fork record](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L6-L9) identifies RuoJi6/ARTEX `v0.3.39` as the base. The [source changelog](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/CHANGELOG.md#L7-L205) and the [copy in this fork at v1.0.1](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L53-L251) contain the same 16 version headings and dates in the range `v0.3.15` through `v0.3.39`.

On 15 December 2026, the [upstream release list](https://api.github.com/repos/RuoJi6/ARTEX/releases?per_page=100) contained 25 published records in that range. Matching the tag names to the headings after removing the leading `v` gave 14 matching dates, two differing dates and nine records without a corresponding heading. The dates below use the UTC calendar day of GitHub's `published_at` field.

## Two headings have different dates

| Upstream tag | Source heading | Heading in this fork | Published upstream (UTC) |
| --- | --- | --- | --- |
| `v0.3.39` | [2026-12-09](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/CHANGELOG.md#L7) | [2026-12-09](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L53) | [2026-12-08](https://api.github.com/repos/RuoJi6/ARTEX/releases/474004444) |
| `v0.3.15` | [2026-10-07](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/CHANGELOG.md#L205) | [2026-10-07](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L251) | [2026-10-09](https://api.github.com/repos/RuoJi6/ARTEX/releases/407396052) |

The discrepancies already appear in the source. Their cause is unverified. Cite the heading for the date printed in the document and the release record for the date of publication.

## Nine published versions have no individual heading

Both documents go from `0.3.28` directly to `0.3.18`. Compare the [source section](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/CHANGELOG.md#L161-L174) with the [inherited section](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L207-L220). Each link below identifies an upstream publication in that gap.

| Upstream release record | Published upstream (UTC) |
| --- | --- |
| [`v0.3.19`](https://api.github.com/repos/RuoJi6/ARTEX/releases/410572816) | 2026-10-12 |
| [`v0.3.20`](https://api.github.com/repos/RuoJi6/ARTEX/releases/411353242) | 2026-10-13 |
| [`v0.3.21`](https://api.github.com/repos/RuoJi6/ARTEX/releases/413513737) | 2026-10-15 |
| [`v0.3.22`](https://api.github.com/repos/RuoJi6/ARTEX/releases/416838869) | 2026-10-19 |
| [`v0.3.23`](https://api.github.com/repos/RuoJi6/ARTEX/releases/418038644) | 2026-10-20 |
| [`v0.3.24`](https://api.github.com/repos/RuoJi6/ARTEX/releases/424042923) | 2026-10-26 |
| [`v0.3.25`](https://api.github.com/repos/RuoJi6/ARTEX/releases/428223293) | 2026-10-29 |
| [`v0.3.26`](https://api.github.com/repos/RuoJi6/ARTEX/releases/432411883) | 2026-11-03 |
| [`v0.3.27`](https://api.github.com/repos/RuoJi6/ARTEX/releases/434979927) | 2026-11-05 |

This comparison covers headings and publication dates only. It leaves the historical entries intact. Whether an individual change appears under another heading remains unverified.
