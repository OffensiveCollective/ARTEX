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

## Specification and test-first development

Read [AGENTS.md](AGENTS.md), the [constitution](.specify/memory/constitution.md), and the [engineering workflow](docs/engineering/workflow.md). Nontrivial changes require spec, plan, tasks, regression evidence and an independent reviewer. Repository documentation is in English; localized UI strings follow the existing translation system.

## Check the identity shown on a patch

Before sharing a patch, read the full text that the recipient will receive. An author address can appear in the `From` header even when the changed document contains no contact details. Check the subject, message and attribution lines such as `Co-authored-by` as well.

If an address was meant to stay private, pause the handoff and agree on a public attribution with the contributor. Ask the author for a corrected copy. Keep the original private and preserve the agreed credit when handing off the revision.

For public review, identify the revision by its commit and link to the public change when available. Leave private correspondence and personal addresses out of the summary. See the [confidentiality and attribution rules](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15).

## Review

A pull request may be asked to shrink, split or add a test. That is normal; it is not a judgement on the work.

## Security

Do not open a public issue for a security problem. See [SECURITY.md](SECURITY.md).
