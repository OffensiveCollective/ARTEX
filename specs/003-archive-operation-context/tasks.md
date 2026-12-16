# Tasks: Archive operation context isolation

- [x] Record the observed context race and inspect the integrated source.
- [x] Audit direct writes to the server context and initialization call sites.
- [x] Prepare literal implementation, full regression fixture and specification.
- [ ] Apply only the lifetime invariant and retain the expected RED output.
- [ ] Apply the scoped implementation with merged PR #3's pause path preserved.
- [ ] Record focused and full server race results, build and vet, including all exits.
- [ ] Submit the isolated implementation PR for independent review.
- [ ] Maintainer decides whether to merge.

Fresh runtime verification: NOT RUN by specification author.


## Verified evidence (2026-12-16)

Host: 158.178.145.102, disposable PostgreSQL.

- RED: production at 04ab7bfd + PR test -> build fails (runOneTaskArchiveJobWithContext undefined); with the defect reintroduced at runtime: finding_traffic_test.go:257 FAIL (1.13s).
- GREEN: --- PASS: TestFindingTrafficArchiveV3RoundTripAndRetry (1.77s).
- Whole package -race: 0 WARNING: DATA RACE.
- go vet ./server clean.


## Commands and revision identity (2026-12-16)

The evidence above was produced on 158.178.145.102 (ARM64), disposable PostgreSQL, golang:1.26-bookworm.

- GREEN revision: commit 1015ea7 (this branch, parent 04ab7bfd).
- RED revision: 04ab7bfd (base, without the fix) plus the PR test file.

Commands:

    go vet ./server
    go test ./server/ -race -count=1 -run '^TestFindingTrafficArchiveV3RoundTripAndRetry$' -v
    go test ./server/ -race -count=1

The RED run without the production variant fails to build (runOneTaskArchiveJobWithContext undefined); with the defect reintroduced at runtime it fails at finding_traffic_test.go:257 in 1.13s. The GREEN run of the same command on 1015ea7 passes in 1.77s, and the whole package reports 0 WARNING: DATA RACE.
