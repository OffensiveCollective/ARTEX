# Plan: Archive operation context isolation

Keep the existing server-owned cancellation and production wrappers. In the existing test add the lifetime-context identity invariant before changing the implementation; retain the old write for the RED run. Record its expected invariant failure and any race trace. Then remove the post-construction write and make the three synchronous archive operations receive the explicit test context. Preserve the existing real-pause fixture.

Use the designated disposable PostgreSQL environment and required Go version. Record the pinned base, exact commands, exits, focused RED/GREEN and full-package race results. Build and vet must pass. If any unrelated assertion fails, retain its evidence; do not broaden the scope or waive it.

No change to the API, worker cancellation ownership or persisted formats. Review and rollback through the ordinary isolated PR process; maintainer alone authorizes merge.
