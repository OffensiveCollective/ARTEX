# ADR 0005: Run the panel without elevated privileges

Status: Recorded (historical decision; documentation pending review)
Date: 2026-12-10
Baseline: v1.0.1 / 5d38e65

## Context
The v1.0.1 changelog documents an unprivileged panel and the installation guide separates workload and control-plane services.

## Decision
Preserve the unprivileged panel configuration and restrict permissions to what its documented service responsibilities require.

## Alternatives
Run the panel with elevated privileges by default; rejected because it increases the impact of a service compromise.

## Consequences, validation and rollback
Verify least privilege and required data access in isolated local tests. Do not solve permissions errors by broadening privileges without explicit review. Roll back to a known safe configuration if necessary.

This ADR records an existing decision; it does not implement a change or claim new runtime test results.

Source: [Project documentation](../../CHANGELOG.md).
