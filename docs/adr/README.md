# Architecture decision records

For a time-limited exception, use the [exception review worksheet](exception-review.md) alongside the standard ADR fields.

| ADR | Status | Title |
| --- | --- | --- |
| [0001](0001-spec-driven-development.md) | Proposed | Specification-driven engineering |
| [0002](0002-container-isolation-default.md) | Recorded; pending review | Container isolation as the installation default |
| [0003](0003-transparent-gateway-configuration.md) | Recorded; pending review | Consistent proxy configuration with transparent networking |
| [0004](0004-capture-service-network-boundary.md) | Recorded; pending review | Restrict capture service exposure |
| [0005](0005-unprivileged-panel.md) | Recorded; pending review | Run the panel without elevated privileges |
| [0006](0006-fork-update-provenance.md) | Recorded; pending review | Keep updates tied to this fork |

For new decisions use the next sequential number and include status, date, context, decision, alternatives, consequences, validation and rollback. Never silently rewrite an accepted decision; supersede it with a new ADR.
