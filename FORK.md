# Where this repository comes from

This project is a fork of [RuoJi6/ARTEX](https://github.com/RuoJi6/ARTEX), maintained by
[OffensiveCollective](https://github.com/OffensiveCollective).

## Our starting point

- Base: **ARTEX v0.3.39**, commit `74bdd6d9084a03043d9557963f573817685ccd13`.
- Licence: **AGPL-3.0**, the same as the original project. The full text is in `LICENSE`.
- Author of the original project: **RuoJi6**. The architecture, the engine, the interface and the
  idea are theirs. Without their work this repository would not exist.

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

## Commitment

Every change we make here is proposed upstream as a separate pull request with its own test. If it
is accepted, good; if not, it stays here. This repository does not claim to replace the original and
does not claim credit for its work.

## How to cite

> ARTEX, OffensiveCollective fork (v1.0.0), based on ARTEX v0.3.39 by RuoJi6.
