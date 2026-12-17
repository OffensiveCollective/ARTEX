# Architecture decision records

For a time-limited exception, use the [exception review worksheet](exception-review.md) alongside the standard ADR fields.

| ADR | Status | Date on record | Title |
| --- | --- | --- | --- |
| [0001](0001-spec-driven-development.md) | Proposed | [10 Dec 2026](0001-spec-driven-development.md#L4) | Specification-driven engineering |
| [0002](0002-container-isolation-default.md) | Recorded (documentation pending review) | [10 Dec 2026](0002-container-isolation-default.md#L4) | Container isolation as the installation default |
| [0003](0003-transparent-gateway-configuration.md) | Recorded (documentation pending review) | [10 Dec 2026](0003-transparent-gateway-configuration.md#L4) | Consistent proxy configuration with transparent networking |
| [0004](0004-capture-service-network-boundary.md) | Recorded (documentation pending review) | [10 Dec 2026](0004-capture-service-network-boundary.md#L4) | Restrict capture service exposure |
| [0005](0005-unprivileged-panel.md) | Recorded (documentation pending review) | [10 Dec 2026](0005-unprivileged-panel.md#L4) | Run the panel without elevated privileges |
| [0006](0006-fork-update-provenance.md) | Recorded (documentation pending review) | [10 Dec 2026](0006-fork-update-provenance.md#L4) | Keep updates tied to this fork |

For new decisions use the next sequential number and include status, date, context, decision, alternatives, consequences, validation and rollback. Never silently rewrite an accepted decision; supersede it with a new ADR.

## Recording a decision

Copy the [decision template](template.md) into a numbered file and link it in the table above. The template has no number of its own. Use the same status in the file and in the index.

| What the record establishes | What to cite |
| --- | --- |
| A proposal exists | The proposal and its scope. Keep the decision date empty until there is a decision. |
| A past change was documented | The original commit and the date the record was written. Record the review outcome separately. |
| A maintainer decided | The dated decision, its scope and the reviewed revision. Retain the prior decision when another ADR supersedes it. |

The date in the index comes from the header of each record. [ADR 0001](0001-spec-driven-development.md#L3-L4) gives a date while its status is still proposed. [ADR 0006](0006-fork-update-provenance.md#L3-L5) names an earlier baseline and leaves the documentation under review. Cite a separate decision and its date before describing either record as approved.

For a constitutional amendment, follow the [governance clause](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/.specify/memory/constitution.md#L21-L24). Record any exception separately with its scope, risk, expiry and explicit approval. Authorization and confidentiality remain mandatory. See the [review responsibilities](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/engineering/workflow.md#L13-L20).
