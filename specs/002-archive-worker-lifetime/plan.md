# Implementation plan: Archive worker lifetime and package logging

Retrospective record of PR #2 on release/panel. No implementation change is proposed by this documentation PR.

## Technical design

1. server/server.go:54–55, 187–188, 338–346: retain a private cancelServer function, derive the server context with context.WithCancel, cancel it at Close, and join the archive and proxy workers before the caller closes the Manager.
2. server/task_archives.go:60–75: retain WaitGroup accounting and stop processing once the server context is cancelled, including the loop boundary and the wait select.
3. server/task_archive_package.go:522–531, 595: preserve the packaging entry point; delegate to writeTaskArchivePackageWithLogger with the default logger. The helper uses the supplied logger for skipped-entry diagnostics and falls back to log.Default when nil.
4. server/task_archive_package_test.go:180–199: capture diagnostics with a private logger writing to the local buffer; preserve package assertions.
5. server/task_archive_lifecycle_test.go:11–68: exercise New and Close with a live parent; bound waits and retain cleanup so a failing regression does not leave the fixture running.
6. server/chat_llm_resolve_test.go:19–22, 70–73: defer Server.Close and register Manager.Close as test cleanup.

## Constitution and compatibility

This repairs missing documentation after an already merged change; it is not a claim that the original specification-before-implementation gate was satisfied. Keep the existing API, archive format and normal logging behavior. Do not broaden shutdown guarantees beyond the workers actually joined by Close. Preserve test expectations and required CI gates. No external targets, live credentials or production services are used.

## Independent verification

Record checkout SHA, Go version, and exit status for each command in an authorized disposable PostgreSQL test environment:

```sh
git rev-parse HEAD
go version
go build ./...
go vet ./server
go test ./server/ -race -count=1 -run '^(TestServerCloseStopsArchiveWorkerWithoutParentCancellation|TestTaskArchivePackageSkipsUnixSocket)$'
go test ./server/ -race -count=1
```

Compare the documentation to the six files in PR #2 and inspect required PR checks. Report PASS, FAIL or NOT RUN separately. A clean focused test is not a clean full suite.

## Review and rollback

The documentation PR must contain exactly the three Markdown files under specs/002-archive-worker-lifetime/. Independent review is pending. The maintainer alone authorizes merge; reverting these documents leaves the integrated runtime behavior unchanged.
