# ADR 0004: Restrict capture service exposure

Status: Recorded (historical decision; documentation pending review)
Date: 2026-12-10
Baseline: v1.0.1 / 5d38e65

## Context
The v1.0.1 changelog documents a correction to service exposure. Unnecessary public exposure of internal services creates security risk.

## Decision
Keep the capture service confined to its intended internal network boundary. Public access is not part of the supported contract.

## Alternatives
Expose an internal service publicly; rejected because it violates least privilege.

## Consequences, validation and rollback
Validate that unauthorized network access is denied using isolated local tests. Do not relax the boundary during maintenance or rollback; use a fixed, reviewed configuration.

This ADR records an existing decision; it does not implement a change or claim new runtime test results.

Source: [Project documentation](../../CHANGELOG.md).
