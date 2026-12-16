## What this changes

<!-- Describe the change and why it matters. For an editorial correction, identify the document and section. -->

## Why

<!-- The problem being solved. Link the issue if there is one. -->

Issue: #

Specification / plan / tasks:

Baseline SHA / head SHA:

## How it was tested

<!-- Commands run, scenarios exercised, or a description of manual verification. -->
<!-- For documentation, record the source revision or public record, the comparison you made and the result.
For a corrected link, give the destination you checked. For a corrected date, name the field you compared.
Mark unperformed checks NOT RUN. Keep restricted sources private. -->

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
- [ ] I agree my contribution is licensed under AGPL-3.0
