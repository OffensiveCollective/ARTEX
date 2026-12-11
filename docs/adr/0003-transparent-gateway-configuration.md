# ADR 0003: Consistent proxy configuration with transparent networking

Status: Recorded (historical decision; documentation pending review)
Date: 2026-12-10
Baseline: v1.0.1 / 5d38e65

## Context
The v1.0.1 changelog records a conflict between explicit proxy environment settings and transparent networking.

## Decision
Preserve the shipped configuration decision: do not inject conflicting proxy environment settings when transparent networking is selected. This does not authorize bypassing any network control or operator policy.

## Alternatives
Configure multiple overlapping network mechanisms by default; rejected because their interaction is ambiguous.

## Consequences, validation and rollback
Configuration must remain consistent and fail safely. Verify in an isolated synthetic environment that configured access restrictions remain enforced; do not broaden network access. Any future change requires a separate reviewed proposal.

This ADR records an existing decision; it does not implement a change or claim new runtime test results.

Source: [Project documentation](../../CHANGELOG.md).
