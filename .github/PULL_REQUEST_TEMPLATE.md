## What this changes

<!-- One or two sentences. What behaviour changes, and why. -->

## Why

<!-- The problem being solved. Link the issue if there is one. -->

Issue: #

Specification / plan / tasks:

Baseline SHA / head SHA:

## How it was tested

<!-- Commands run, scenarios exercised, or a description of manual verification. -->

- [ ] go vet ./...
- [ ] go test ./...
- [ ] bash -n passes on every shell script I touched
- [ ] Frontend builds (cd web && npm ci && npm run build:static) if I touched it

## Evidence and risk

<!-- Record RED/GREEN evidence (or justified N/A); commands, results, and NOT RUN items. -->

| Check | Result | Evidence |
| --- | --- | --- |
| Regression | | |
| CI | | |

Compatibility / rollback:

Independent reviewer and verdict (pending until independently verified):

## Checklist

- [ ] One concern per pull request
- [ ] Repository documentation is in English; localized UI strings follow existing conventions
- [ ] Scope, authorization, privacy and isolation preserved
- [ ] Independent review requested; no self-approval
- [ ] No secrets, tokens or personal data committed
- [ ] I checked link destinations and attachments for private data in the Markdown source and preview (see `CONTRIBUTING.md`)
- [ ] I agree my contribution is licensed under AGPL-3.0
