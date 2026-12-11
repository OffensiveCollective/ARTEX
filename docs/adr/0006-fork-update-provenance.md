# ADR 0006: Keep updates tied to this fork

Status: Recorded (historical decision; documentation pending review)
Date: 2026-12-10
Baseline: v1.0.1 / 5d38e65

## Context
The v1.0.1 changelog records a correction to update provenance. This fork has an independent release line.

## Decision
Use this fork as the source of its updates and preserve the release identity and immutable version policy.

## Alternatives
Select another fork or the original upstream automatically; rejected because release identities and compatibility differ.

## Consequences, validation and rollback
Verify the expected repository and version using mocked release metadata. No automatic upstream adoption. Preserve published artifact digests and follow the documented rollback policy.

This ADR records an existing decision; it does not implement a change or claim new runtime test results.

Source: [Project documentation](../RELEASE-PROCESS.md).
