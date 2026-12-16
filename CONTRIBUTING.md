# Contributing to ARTEX

Thanks for taking the time to contribute. ARTEX is released under AGPL-3.0; by opening a pull request you agree that your contribution is licensed the same way.

## Before you open an issue

- Search the existing issues first.
- Reproduce on the latest release and note the version or commit.
- Never paste API keys, passwords, tokens or customer data. Redact logs.

## Reporting a bug

Use the bug report template and include:

- what you expected and what happened,
- exact steps, and the command or HTTP request if there is one,
- the relevant log lines with secrets removed,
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

## Check links before sharing a pull request

Read the Markdown source as well as the preview. Check inline links, reference definitions, image sources and attachment names. A harmless label can hide a private repository name, a personal identifier or a signed URL. Being able to open a link while signed in does not establish that it is public.

Use a public file at a fixed commit when it supports the claim. If the evidence is restricted, omit the URL and identifiers. Summarize only what can be shared and mark anything readers cannot verify as unverified. For an accidental disclosure, follow [the private reporting instructions](SECURITY.md) without repeating the exposed value.

See [the confidentiality rules](AGENTS.md) and [the review workflow](docs/engineering/workflow.md).

## Specification and test-first development

Read [AGENTS.md](AGENTS.md), the [constitution](.specify/memory/constitution.md), and the [engineering workflow](docs/engineering/workflow.md). Nontrivial changes require spec, plan, tasks, regression evidence and an independent reviewer. Repository documentation is in English; localized UI strings follow the existing translation system.

## Review

A pull request may be asked to shrink, split or add a test. That is normal; it is not a judgement on the work.

## Security

Do not open a public issue for a security problem. See [SECURITY.md](SECURITY.md).
