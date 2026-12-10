# ARTEX Constitution

## I. Specification before implementation
Every nontrivial change MUST have an issue, a versioned specification with measurable acceptance criteria, a plan and ordered tasks. The specification states what and why, the plan explains how. Unresolved assumptions are explicitly recorded and material unknowns block implementation.

## II. Test-first and reproducibility
Every behavior change MUST have a regression test that fails for the expected reason before the fix and passes afterwards. Use deterministic synthetic fixtures and isolated environments. Keep existing coverage intact. Record commands, exit codes and commit SHA; distinguish passed, failed and not run.

## III. Safety, privacy and authorization
Maintain explicit scope, consent, isolation, operator oversight and bounded resource use. Never run tests against public or third-party targets or production systems. Do not introduce offensive capability under a maintenance issue. No secrets, private evidence or customer data in public artifacts. Report sensitive defects according to SECURITY.md.

## IV. Small, reviewable and compatible changes
One concern per PR. Preserve public interfaces, storage integrity and existing behavior unless a specification explicitly approves a change and describes migration/rollback. Avoid speculative abstractions. Record significant tradeoffs in an ADR. Preserve upstream attribution and license notices.

## V. Independent review and human control
The specification, implementation and independent review roles MUST be distinguishable. A reviewer must not be the same agent or identity that implemented the change; disclose conflicts. Only a maintainer may authorize merging, publishing or deployment. Passing CI is necessary but not sufficient.

## VI. Evidence and operational reliability
A release requires verified build/test results and a documented rollback path. Do not report unverified claims as facts, hide failures or bypass required checks. Keep release and demo deployments outside ordinary PR validation.

## Governance
This constitution applies to every contributor and agent. It takes precedence over local workflow instructions, except applicable security policy and maintainer-approved restrictions. Amendments require a separate PR, rationale, version increment, independent review and maintainer approval. Exceptions require a scoped ADR, risk assessment, expiry and explicit maintainer approval; authorization and confidentiality requirements cannot be waived.

Version: 1.0.0 (proposed) | Date: 2026-12-10 | Ratification: pending maintainer review.
