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
