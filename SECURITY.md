# Security policy

## Reporting a vulnerability

**Do not open a public issue for a security problem.**

Write to **offensivecollective@protonmail.com** with:

- A description of the issue and the impact you believe it has.
- Steps to reproduce, or a proof of concept.
- The version or commit you tested.
- Whether you intend to publish, and on what timeline.

If you prefer, you can also contact the maintainers privately on [Telegram](https://t.me/Artex_Reloaded).

## What to expect

| Stage | Target |
|---|---|
| Acknowledgement | Within 5 working days |
| Initial assessment | Within 10 working days |
| Fix or mitigation plan | Depends on severity; discussed with you |
| Public disclosure | Coordinated, credit given if you want it |

## Scope

In scope:

- The ARTEX Reloaded code in this repository.
- The Docker image built from this repository.
- Authentication and authorisation flaws in the web UI and API.
- Remote code execution, injection, SSRF and path traversal reachable from the network.
- Secrets accidentally committed to this repository.

Out of scope:

- Vulnerabilities in third-party dependencies with no exploitable path through ARTEX. Report those upstream.
- Findings that require an already-compromised host or an already-authenticated administrator.
- Anything produced by running the tool against a target. ARTEX is a pentesting tool; findings it reports are not vulnerabilities in ARTEX.
- Social engineering, physical access and denial of service by volume.

## Safe harbour

We will not pursue legal action against researchers who act in good faith: they stay within the scope above, they do not exfiltrate data beyond what is needed to prove the issue, they do not degrade service for other users, and they give us reasonable time to fix the problem before publishing.

## Hardening this deployment

If you run ARTEX Reloaded yourself:

- Serve it behind HTTPS. It speaks plain HTTP by default.
- Change the admin password on first login and enable HTTP Basic Auth if the instance is reachable from the internet.
- Keep the PostgreSQL port off the public interface; the bundled compose file already binds the traffic proxy to loopback only.
- Watch the Telegram channel for release notes, and upgrade with ./update.sh.
