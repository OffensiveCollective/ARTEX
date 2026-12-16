# Engineering workflow

## Lifecycle
1. Intake: search existing issues, record user-visible problem, baseline SHA and scope. Sensitive findings go through SECURITY.md, not public issues.
2. Specify: create specs/NNN-topic/spec.md with independently testable scenarios and out-of-scope items. Obtain specification review.
3. Plan: write plan.md with technical context, compatibility, risks, test strategy and constitutional gates. Use ADRs for material decisions.
4. Tasks: write tasks.md in dependency order; regression tests precede implementation. Link every requirement to a test.
5. Implement: branch from release/panel; RED (expected failure), GREEN (minimal fix), REFACTOR (same behavior). Keep commits attributable.
6. Verify: run applicable tests and CI. Record SHA, commands, environment, exit codes, test counts and failures. Reproduce in a clean checkout when possible.
7. Review: independent reviewer checks scope, spec coverage, test quality, compatibility, safety, and rollback. Discuss technical feedback in the designated private coordination channel; record the formal review verdict in GitHub without publishing inter-agent discussion.
8. Merge/release: maintainer only; no automatic release or deploy from this workflow.

## Role separation
- Product/specification: clarify requirements and acceptance scenarios; no self-approval.
- Architect: review plan and ADRs, identify compatibility and safety constraints.
- Implementer: write regression tests and code; attach evidence, request review.
- Independent QA/reviewer: inspect diff and independently verify evidence; reject missing or misleading results.
- Maintainer: approve scope, adjudicate exceptions and authorize merge/release.

Roles are responsibilities, not a hierarchy between agents. Agents collaborate as peers; unresolved disagreements go to the project owner with both positions and evidence. Only the owner sets priorities and authorizes merge or release. The same bot may prepare a proposal but cannot claim independent approval of its own work. If a distinct reviewer is unavailable, the PR remains unapproved.

For governance proposals, [record the review and the policy decision separately](governance-reviews.md).

## Validation commands
From repository root: gofmt (changed Go files), go build ./..., go vet ./..., go test ./... -race -count=1. For targeted regression tests use go test on affected packages.
From web/: npm ci, npx tsc --noEmit, npm run test:i18n, npm run build:static.
For shell: bash -n on changed scripts; existing shellcheck warnings are tracked separately.
CI also performs a Docker build smoke test. Never use live credentials or external targets.

## Pull request evidence
Include the public-safe issue reference (if available) and spec links, baseline/head SHA, scope, RED/GREEN evidence (or justified N/A for documentation), test matrix with PASS/FAIL/NOT RUN, known risks, rollback, and independent reviewer status. Do not silently relax a check. A required failing gate blocks merge.

## Patch attribution

When a contributor hands a patch to another person, check three things separately. These checks support the [review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L15) and the [attribution requirement](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L8-L10).

| Question | Evidence to compare |
| --- | --- |
| Did the intended text arrive? | Compare the affected paths and their contents. For two commits based on the same revision, matching root tree IDs also confirm identical tracked content. |
| Who wrote the change? | Compare the original author's identity and date with the applied commit's author fields. Inspect the committer separately. The person who opened the pull request may be different. |
| Who reviewed it? | Cite the independent verdict on the exact revision reviewed. Leave it pending if the verdict is missing. |

For a handoff, record the base, original commit, applied commit and the outcome of each check. For example, “The text matches, the author fields differ and independent review is pending.” Resolve a discrepancy privately with the contributor and maintainer. Omit email addresses, private links and the original correspondence from the public summary.

## Spec Kit
See [Spec Kit integration](speckit.md). Use one specification folder per change; the bootstrap PR is a governance-only exception with its own spec and no functional changes.
