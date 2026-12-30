# Contributing to ARTEX

Use the [project records index](docs/README.md) to find the source for a decision, attribution or release date.

Thanks for taking the time to contribute. ARTEX is released under AGPL-3.0; by opening a pull request you agree that your contribution is licensed the same way.

When citing material from the repository, check the [license inventory](docs/engineering/license-inventory.md) for the separate notices in `web/` and `.specify/`.

## Before you open an issue

Choose the right channel before you write a report.

- **Security concern.** Follow the [private reporting instructions](SECURITY.md#reporting-a-vulnerability). If the private form is unavailable, follow the official email fallback in the security policy or ask the maintainers through GitHub for a private channel. Leave sensitive details out of that request.
- **Conduct concern.** Contact the maintainers privately as described in the [Code of Conduct](CODE_OF_CONDUCT.md#reporting).
- **Public issue.** Search existing issues first. For a bug, check the latest release and note the version or commit.

Keep credentials, customer records and other people's personal data out of reports, including private ones. Before posting publicly, check the title, text, filenames and attachments for private information. If a detail cannot be shared safely, leave it out.

## Reporting a bug

Use the bug report template and include:

- what you expected and what happened,
- exact steps using fictional names and sample data,
- your platform (Docker or binary, OS, architecture), without hostnames or account names.

The [log field](.github/ISSUE_TEMPLATE/bug_report.yml) is optional. If an excerpt is useful, include only the shortest safe portion. Omit it entirely if it could identify someone or reveal private information. The same applies to attachments and their filenames.

## Reporting a documentation error

If a page identifies you without permission or contains incorrect personal information about you, use the [private correction procedure](CODE_OF_CONDUCT.md#correcting-or-removing-personal-information). Keep the request and identifying details out of the public issue form.

Choose **Documentation correction** for a public error such as a broken link, unclear wording, a date or a missing credit. Give the public file path, the heading or lines and the revision you read. If you have a public source, link to the exact passage. An example of a useful reference is `FORK.md`, “Our starting point”, at [`04ab7bfd`](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/FORK.md#L6-L9).

Leave out logs, screenshots and personal information. For sensitive material, use the [private reporting guidance](SECURITY.md#reporting-a-vulnerability).

## Proposing a change

For anything larger than a fix, open an issue describing the problem first. It is cheaper to agree on the approach than to rewrite a pull request.

## Pull requests

For an editorial correction, give the document and section, the source revision, what you checked and the result. For example, “I compared the date in the [1.0.1 heading](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L7) with `published_at` in the [GitHub record](https://api.github.com/repos/OffensiveCollective/ARTEX/releases/477084607). Both give 10 December 2026 in UTC.”

If regression evidence does not apply to a documentation-only change, explain why. Mark any check you did not perform as `NOT RUN`. The [evidence rules](docs/engineering/workflow.md#pull-request-evidence) still apply to every required check.

- One topic per pull request. A fix and a refactor in the same branch are two pull requests.
- Base your branch on the maintainer-designated integration branch (currently `release/panel`) and keep it up to date. Never push directly to the integration branch.
- Explain **what breaks** and **how you verified the fix**. "It works" is not a verification; a failing test that now passes is.
- Add or update tests. Backend: `go build ./...` and `go test` on the packages you touched. Web: `npx tsc --noEmit`.
- Run `gofmt` on Go files. No secrets, no keys, no personal data in code, tests, fixtures or screenshots.
- Do not bundle generated files or a version bump; the maintainer handles releases.

## Check links before sharing a pull request

Read the Markdown source as well as the preview. Check inline links, reference definitions, image sources and attachment names. A harmless label can hide a private repository name, a personal identifier or a signed URL. Being able to open a link while signed in does not establish that it is public.

Use a public file at a fixed commit when it supports the claim. If the evidence is restricted, omit the URL and identifiers. Summarize only what can be shared and mark anything readers cannot verify as unverified. For an accidental disclosure, follow [the private reporting instructions](SECURITY.md) without repeating the exposed value.

See [the confidentiality rules](AGENTS.md) and [the review workflow](docs/engineering/workflow.md).

## Specification and test-first development

Read [AGENTS.md](AGENTS.md), the [constitution](.specify/memory/constitution.md), and the [engineering workflow](docs/engineering/workflow.md). Nontrivial changes require spec, plan, tasks, regression evidence and an independent reviewer. Repository documentation is in English; localized UI strings follow the existing translation system.

## Check the identity shown on a patch

Before sharing a patch, read the full text that the recipient will receive. An author address can appear in the `From` header even when the changed document contains no contact details. Check the subject, message and attribution lines such as `Co-authored-by` as well.

If an address was meant to stay private, pause the handoff and agree on a public attribution with the contributor. Ask the author for a corrected copy. Keep the original private and preserve the agreed credit when handing off the revision.

For public review, identify the revision by its commit and link to the public change when available. Leave private correspondence and personal addresses out of the summary. See the [confidentiality and attribution rules](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15).

## Review

A pull request may be asked to shrink, split or add a test. That is normal; it is not a judgement on the work.

If you submit someone else's patch, check the [patch attribution](docs/engineering/workflow.md#patch-attribution) before opening the pull request. Keep personal contact details and private correspondence out of the description.

## Security

If you notice sensitive information in a public contribution, follow [SECURITY.md](SECURITY.md#reporting-a-vulnerability). Share the location privately and avoid quoting the material in a reply.
