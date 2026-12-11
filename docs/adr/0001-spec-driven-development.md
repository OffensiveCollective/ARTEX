# ADR 0001: Specification-driven engineering

Status: Proposed
Date: 2026-12-10

## Context
ARTEX is a fork with its own release line and multiple upstream references. The current default branch is release/panel; historical contribution instructions and CI triggers target main. Changes require reproducible acceptance evidence and distinct review.

## Decision
Adopt GitHub Spec Kit conventions and a pinned upstream template baseline, test-first development, ADRs, a repository-wide AGENTS.md, and independent review. Use release/panel as the integration base unless the maintainer changes it. Preserve main CI coverage as well. Keep ordinary PRs separate from release and deployment workflows.

## Alternatives
- Ad hoc issue-to-code workflow: low overhead but poor traceability and inconsistent test evidence.
- Full automated agent orchestration: more infrastructure and permission exposure than needed for the initial adoption.
- Native Spec Kit CLI initialization: useful in a reviewed local checkout; the initial remote-only bootstrap imports official templates without claiming CLI execution.

## Consequences
Adds small documentation and validation overhead. Independent reviewer and branch rules remain maintainer responsibilities. Existing code behavior is unchanged by this decision. Future changes require spec, plan, tasks and tests. The baseline can be rolled back by reverting the governance PR; any later branch protection changes need separate approval.
