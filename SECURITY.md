# Security policy

## Reporting a vulnerability

**Do not open a public issue for a security problem.**

Use this repository's [private vulnerability reporting form](https://github.com/OffensiveCollective/ARTEX/security/advisories/new): **Security -> Report a vulnerability**. If the form is unavailable, email **offensivecollective@protonmail.com** with the subject `Private security report request`, the affected project, and a short non-sensitive summary, or ask the maintainers through GitHub for a private channel without disclosing details. Request a suitable private channel before sending sensitive information.

Please include:

- a description of the issue and the impact you believe it has,
- steps to reproduce, or a proof of concept,
- the version or commit you tested,
- anything you need to disclose about how you found it.

Never include live credentials, customer data or third-party personal data in the report; redact what you must.

For a checklist on minimizing personal data, recording corrections and reviewing retention, see the [contributor data handling guide](docs/engineering/data-handling.md).

## What to expect

- Acknowledgement of the report, and a rough assessment once it is reproduced.
- Credit in the release notes when the fix ships, unless you ask otherwise. In the private report, tell us how you would like to be credited. You can give a public name or alias, request anonymous thanks, or ask us to omit the acknowledgement.
- No legal action against good-faith research on your own deployments. Testing a system you do not own or have written permission to test is out of scope.

## Changing how you are credited

Before publication, send your latest preference in the same private conversation. If you want a profile link, say so explicitly. An account name or signature alone does not tell us how you want to appear in public. If the instructions conflict, maintainers will [confirm the wording privately](docs/RELEASE-PROCESS.md#reporter-credit-in-release-notes) before naming anyone.

If a published credit identifies you without permission or contains incorrect personal information, follow the [private correction instructions](CODE_OF_CONDUCT.md#correcting-or-removing-personal-information). Give the location and the requested change in private. Leave the report itself out of the request.

Maintainers can use the [retention review guide](docs/engineering/data-handling.md#when-to-review-a-record) when a report closes or a credit preference changes. Keep the report and the public wording separate.

## Supported versions

The latest release is supported. Older releases are not patched.

The [contribution guide](CONTRIBUTING.md#pull-requests) identifies `release/panel` as the integration branch. A change on that branch may still be unpublished. Check the [release record](https://github.com/OffensiveCollective/ARTEX/releases) for the version in question before describing a fix as available.
