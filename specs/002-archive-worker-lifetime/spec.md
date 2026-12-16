# Feature specification: Archive worker lifetime and package logging

Status: Retrospective documentation of merged PR #2.
Baseline: release/panel at 04ab7bfd83ce365517758889a1db83f8aa46a3fe.

## Purpose

Record the cancellation ownership and package logging behavior already integrated by PR #2. This documentation does not introduce new runtime behavior.

## Requirements and acceptance scenarios

- FR-001: New derives its own cancellable context from the caller context and stores its cancellation function. Given a live parent, closing the server cancels its own context but not the parent. Evidence: server/server.go:54–55, 187–188; server/task_archive_lifecycle_test.go:11–68.
- FR-002: Close invokes the stored cancellation function, waits for archiveWG and proxyPoolWG, then performs its existing cleanup. The caller retains responsibility for Manager.Close. Given a live parent and a started archive worker, Close returns and the archive worker finishes. Evidence: server/server.go:338–346; server/task_archive_lifecycle_test.go:26–68.
- FR-003: The archive worker observes the server context at its loop boundary and during its wait. The goroutine registers with archiveWG and defers Done. Evidence: server/task_archives.go:60–75.
- FR-004: The existing writeTaskArchivePackage entry point uses the default logger; the internal helper accepts a supplied logger and uses the default if nil. Given a package with an unsupported Unix socket, packaging skips that entry, logs its relative path through the supplied logger and preserves the package assertions. Evidence: server/task_archive_package.go:522–531, 595; server/task_archive_package_test.go:180–199.
- FR-005: The socket packaging regression uses a local buffer and private logger rather than redirecting process-wide output. The two chat-resolution tests changed in PR #2 arrange Server.Close before Manager cleanup. Evidence: server/task_archive_package_test.go:180–189; server/chat_llm_resolve_test.go:19–22, 70–73.

## Boundaries

This contract covers archive-worker shutdown and packaging-test log isolation only. It does not claim that all server goroutines are joined, that repeated or concurrent calls to Close have been tested, or that all tests are race-free. No archive format, schema, public endpoint, dependency, capability, release or deployment is changed by this documentation PR.

## Validation

TestServerCloseStopsArchiveWorkerWithoutParentCancellation checks that Close returns with a live parent, the parent remains uncancelled, the server context is cancelled, and the archive worker finishes. TestTaskArchivePackageSkipsUnixSocket checks the diagnostic and package contents. Independent validation remains required; no fresh runtime result is claimed here.
