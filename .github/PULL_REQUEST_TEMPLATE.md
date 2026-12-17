## What this changes

<!-- Describe the change and why it matters. For an editorial correction, identify the document and section. -->

## Why

<!-- Explain the problem. Include only public references. Omit private links, identifiers and discussions. -->

Public issue or brief summary:

Specification / plan / tasks (public links only):

Base commit SHA:

Head commit SHA:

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

<!-- Record RED/GREEN evidence or explain why it does not apply to a documentation change.
Use PASS, FAIL or NOT RUN for each check. Give the reason for any NOT RUN entry.
Include only evidence suitable for public review. -->

| Check | Result | Evidence |
| --- | --- | --- |
| Regression | | |
| CI | | |

Known risks, compatibility and rollback:

## Independent review

<!-- Keep the verdict pending until a separate reviewer records a decision.
Link the formal review for the commit reviewed. If the head changes, keep the earlier verdict tied to its original commit.
Record the new head separately. For partial reviews, identify the paths or sections covered and list what remains open.
A repeated link to an earlier review cannot establish a second review. Replace the placeholder with the full SHA before recording a verdict. -->

- Review request (pending or requested):
- Review still needed for the current head:

| Reviewed commit SHA | Scope reviewed | Independent reviewer and public review | Verdict and date (UTC) |
| --- | --- | --- | --- |
| Pending | Pending | Pending | Pending |

## Checklist

- [ ] One concern per pull request
- [ ] Repository documentation is in English; localized UI strings follow existing conventions
- [ ] Scope, authorization, privacy and isolation preserved
- [ ] Independent review requested; no self-approval
- [ ] No secrets, tokens or personal data committed
- [ ] I checked link destinations and attachments for private data in the Markdown source and preview (see `CONTRIBUTING.md`)
- [ ] I agree my contribution is licensed under AGPL-3.0
