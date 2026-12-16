# Contributing to ARTEX

Thanks for taking the time to contribute. ARTEX is released under AGPL-3.0; by opening a pull request you agree that your contribution is licensed the same way.

## Before you open an issue

Choose the right channel before you write a report.

- **Security concern.** Follow the [private reporting instructions](SECURITY.md#reporting-a-vulnerability). If the private form is unavailable, ask the maintainers through GitHub for a private channel. Leave the details out of that request.
- **Conduct concern.** Contact the maintainers privately as described in the [Code of Conduct](CODE_OF_CONDUCT.md#reporting).
- **Public issue.** Search existing issues first. For a bug, check the latest release and note the version or commit.

Keep credentials, customer records and other people's personal data out of reports, including private ones. Before posting publicly, check the title, text, filenames and attachments for private information. If a detail cannot be shared safely, leave it out.

## Reporting a bug

Use the bug report template and include:

- what you expected and what happened,
- exact steps using fictional names and sample data,
- the shortest relevant log excerpt, with private details removed,
- your platform (Docker or binary, OS, architecture).

## Proposing a change

For anything larger than a fix, open an issue describing the problem first. It is cheaper to agree on the approach than to rewrite a pull request.

## Pull requests

- One topic per pull request. A fix and a refactor in the same branch are two pull requests.
- Base your branch on the maintainer-designated integration branch (currently `release/panel`) and keep it up to date. Never push directly to the integration branch.
- Explain **what breaks** and **how you verified the fix**. "It works" is not a verification; a failing test that now passes is.
- Add or update tests. Backend: `go build ./...` and `go test` on the packages you touched. Web: `npx tsc --noEmit`.
- Run `gofmt` on Go files. No secrets, no keys, no personal data in code, tests, fixtures or screenshots.
- Do not bundle generated files or a version bump; the maintainer handles releases.

## Specification and test-first development

Read [AGENTS.md](AGENTS.md), the [constitution](.specify/memory/constitution.md), and the [engineering workflow](docs/engineering/workflow.md). Nontrivial changes require spec, plan, tasks, regression evidence and an independent reviewer. Repository documentation is in English; localized UI strings follow the existing translation system.

## Review

A pull request may be asked to shrink, split or add a test. That is normal; it is not a judgement on the work.

If you submit someone else's patch, check the [patch attribution](docs/engineering/workflow.md#patch-attribution) before opening the pull request. Keep personal contact details and private correspondence out of the description.

## Security

If you notice sensitive information in a public contribution, follow [SECURITY.md](SECURITY.md#reporting-a-vulnerability). Share the location privately and avoid quoting the material in a reply.
