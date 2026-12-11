# ADR 0002: Container isolation as the installation default

Status: Recorded (historical decision; documentation pending review)
Date: 2026-12-10
Baseline: v1.0.1 / 5d38e65

## Context
The installation guide and v1.0.1 changelog document separated panel and workload environments. The panel should not include workload toolchains by default.

## Decision
Preserve the documented container sandbox as the recommended default; retain explicit operator choice where supported. Isolation is a safety boundary, not a substitute for authorization.

## Alternatives
Run workloads in the panel by default; rejected because it couples workload and control-plane responsibilities.

## Consequences, validation and rollback
Independent maintenance and isolation of the panel and workload environment. Validate with synthetic local fixtures that workload activity cannot access unrelated data or control-plane services; preserve operator scope and limits. Any change to the default requires a reviewed ADR and a rollback plan.

This ADR records an existing decision; it does not implement a change or claim new runtime test results.

Source: [Project documentation](../INSTALL.md).
