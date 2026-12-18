# Where this repository comes from

[OffensiveCollective](https://github.com/OffensiveCollective) maintains this fork of
[RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX).

## Our starting point

Our direct source is **RuoJi6/ARTEX** at [v0.3.39](https://api.github.com/repos/RuoJi6/ARTEX/git/tags/9d37cf9e4e13d826b84c32b02e734465dbacd6ff),
commit [`74bdd6d9084a03043d9557963f573817685ccd13`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13).
Both the [source licence](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/LICENSE#L1-L4)
and [this fork's licence](LICENSE) contain the GNU Affero General Public License, version 3.

The [English notice](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README_EN.md#L721-L729)
and [Chinese notice](https://github.com/RuoJi6/ARTEX/blob/74bdd6d9084a03043d9557963f573817685ccd13/README.md#L742-L750)
at that commit credit **Autumn-27/ARTEX** as the earlier project and name **ChainReactors**
as maintainer of the source fork. We thank RuoJi6 and the earlier contributors for their work.
An [earlier account](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L10-L11)
credited RuoJi6 as the original author. That attribution remains unverified.

## What we add

Our own version line starts at **1.0.0**, which does not match and does not try to match the
original project's numbering.

For versions inherited from RuoJi6/ARTEX, see the [comparison of changelog dates
and upstream publication records](docs/UPSTREAM-RELEASE-DATES.md).

- **Three fixes** upstream does not have yet: the Docker Engine API version that stopped the
  container sandbox from starting on modern hosts, the gateway's policy-routing rule priority that
  left the tunnel silent on hosts that route by policy, and the duplicate rule left behind on every
  restart.
- **Behaviour changes**: idempotent goals, proof that requires a written report, the worker told its
  run budget, goal-quality rules as code, a closing report when a goal ends the task, triggered
  conversations shown under their task, live reload of `no_result` options and the deadline, the
  reason an intent was exhausted, the recording proxy CA trusted by `wget`, and the finding row id
  accepted as proof.
- **Documentation**: governance, security, contributing, issue and PR templates, dependabot, CI,
  and READMEs in Spanish and Portuguese.

## Source history

On 15 December 2026 the [repository record](https://api.github.com/repos/OffensiveCollective/ARTEX) listed RuoJi6/ARTEX as the parent. The [v0.3.39 tag object](https://api.github.com/repos/RuoJi6/ARTEX/git/tags/9d37cf9e4e13d826b84c32b02e734465dbacd6ff) identifies [`74bdd6d9`](https://github.com/RuoJi6/ARTEX/commit/74bdd6d9084a03043d9557963f573817685ccd13) as the source revision.

The following comparisons use fixed commits. In each row the earlier commit is the common ancestor reported by GitHub.

| Earlier revision | Later revision | Commits ahead | Commits behind |
| --- | --- | ---: | ---: |
| RuoJi6 `v0.3.39` | [`1.0.0` at `3c793ec5`](https://github.com/OffensiveCollective/ARTEX/compare/74bdd6d9084a03043d9557963f573817685ccd13...3c793ec5192923051a6b15665d49e11dfb16733c) | 26 | 0 |
| OffensiveCollective `1.0.0` | [`v1.0.1` at `5d38e653`](https://github.com/OffensiveCollective/ARTEX/compare/3c793ec5192923051a6b15665d49e11dfb16733c...5d38e653d4b9af04ff23939366ac528b8e452dc5) | 53 | 0 |

These counts describe Git history. They establish that both releases descend from the recorded source revision. Original authorship and ownership of individual contributions remain unverified by this comparison.

### Which date belongs in a citation?

| Event | Date | Evidence |
| --- | --- | --- |
| GitHub repository creation | 30 November 2026, 17:52:47 UTC | The [repository record](https://api.github.com/repos/OffensiveCollective/ARTEX) gives this value in `created_at`. |
| Start of maintenance stated by the fork | 1 December 2026 | The [notice at v1.0.1](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/README.md#L20) and the [later notice](https://github.com/OffensiveCollective/ARTEX/blob/e4dfb87e95dddf12c1ea89c5a9f74644551bd6cb/README.md#L20) both give this calendar date without a time zone. |
| First publication in this version line | 9 December 2026 | The [1.0.0 release record](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/475493902) gives the publication time in `published_at`. |

Use the date for the event you are describing. The maintenance date is a statement in the notices. The repository timestamp alone cannot establish when that work began.

## Commitment

We aim to propose each change upstream in a separate pull request with its own test.
The [submission record](docs/engineering/upstream-submissions.md) identifies the documents
we could trace to specific proposals. The upstream maintainers decide what to accept.

This repository does not claim to replace the original or take credit for its work.

## How to cite

Cite the exact tag or commit you consulted. This example refers to the
[1.0.0 release](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0).

> ARTEX, OffensiveCollective fork, tag `1.0.0`, [commit `3c793ec5`](https://github.com/OffensiveCollective/ARTEX/commit/3c793ec5192923051a6b15665d49e11dfb16733c). Based on RuoJi6/ARTEX v0.3.39.
