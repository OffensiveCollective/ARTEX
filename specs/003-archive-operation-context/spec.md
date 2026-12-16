# Specification: Archive operation context isolation

Status: Proposed; runtime acceptance pending.
Base: 04ab7bfd83ce365517758889a1db83f8aa46a3fe.

## Requirements and acceptance
- FR-001: Preserve the server lifetime context after initialization. The existing round-trip fixture must retain the same cancelled context throughout its synchronous archive and restore operations.
- FR-002: Preserve the no-argument production entry points and their use of server lifetime. The internal operation context is explicit for the synchronous fixture; no endpoint or setting changes.
- FR-003: Preserve the real pause transition from merged PR #3 and every round-trip, rollback/retry, metadata, exact-byte, shared-body and access-control assertion.
- FR-004: The observed context read/write pair must not recur in the focused and full server race tests. Record all remaining failures separately, without relaxing any gate.

Out of scope: Other worker lifetimes, credential processing, callback ownership, archive format changes, new capabilities, CI exceptions and release operations.

Evidence: merged CI run 48903273131, Go job 150399596957; server/finding_traffic_test.go:252; server/credentials.go:51; server/task_archives.go:90–115,129,188,287. No fresh runtime result is claimed.
