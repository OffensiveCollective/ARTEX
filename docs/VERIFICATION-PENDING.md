# Verification pending a production-like environment

This page exists so nothing is left waiting in someone's head. Everything below is **already
implemented and committed** in this branch; what is missing is running it against a real
environment and recording the result.

The test panel runs the published `1.0.0` image, which does not contain these changes. A dev image
built from this branch is enough to run them; it does not have to be published.

---

## P-01 - the first planning round runs with a seed intent

**Status:** fixed in code (`server/engine.go`, `firstPlanningRoundWanted`).
**Why it was wrong:** a seeded task skipped the first planner round, so the worker executed the
operator's objective as if it were one step and nothing decomposed it.

**To verify:**

1. Create a task with `seed_first_intent: true` and a broad objective.
2. Watch the panel log: the planning round must appear (`[planner] ... 规划中`) **and** the worker
   must claim the seed intent at the same time.
3. Confirm the task ends with several goals written by the goals agent, not just the seed.

**Pass:** planner round logged before the seed intent finishes, and goals > 1 for a broad
objective. **Fail:** no planner round until the seed finishes.

---

## P-07 - a task does not close with findings that have no report

**Status:** fixed in code (`server/engine.go`, `ExplorationStore.CountUndocumentedFindings`).
**Why it was wrong:** closing only required "no open goal, no active intent, ever had one", so a
task could close in seconds with findings nobody had written up.

**To verify:**

1. Run a task until it produces a finding and write no report for it.
2. Cancel or let the goals drain so the close condition is reached.
3. The task must stay open and show once: "*N hallazgo(s) sin informe: la tarea no se cierra hasta
   que se documenten*".
4. Write the report: the next evaluation closes the task.
5. To check the safety valve: leave the findings undocu­mented and confirm the task closes on the
   second evaluation with the log line `[close] task N se cierra con M hallazgo(s) sin informe`.

**Pass:** blocked once, message present, closes after the report. **Fail:** closes while the report
is missing, or never closes at all.

---

## P-08 - exhausted intents: measure before and after

**Status:** half done. The reason is recorded (#261), the worker is told its run budget (#268) and
the agent budgets from the old test stack are ported (worker 40 turns / 1800 s, planner 30 / 1800,
reporter 30 / 1200, and the rest). **The measurement is missing.**

**Baseline to beat** (old test stack, upstream defaults): task 30 had 28 exhausted intents against
29 done; task 28 had 11 exhausted. Roughly half the workers' work was thrown away.

**To measure:**

1. With the new budget in place, run 3 tasks of similar scope against an allowed target.
2. For each, record: intents done, intents exhausted, and the reason recorded for each exhausted
   one (`exhausted_reason`).
3. Compare against the baseline above.

**Pass:** exhausted intents clearly below half, and every exhausted intent has a reason an operator
can act on. **Fail:** ratio unchanged - then the next step is the criterion itself: split the intent
before it runs out, or hand the partial result back as a fact the planner can reuse.

---

## Also waiting on an image

| Change | What to verify |
|---|---|
| Multi-arch build | `docker pull` + `docker manifest inspect` shows `amd64` and `arm64`; boot on one of each |
| Version stamp | `/api/version` answers `1.0.1`, not `dev` |
| English by default | UI opens in English, tab title in English, Chinese only when selected |
| Agent language | a task with an English objective produces English goals, facts and reports |
| Agent names | the twelve agents have English names in the agent manager |
| curl wrapper | `docker exec artex curl https://api.ipify.org` answers with a pool address, `ARTEX_RAW=1` with the server's |
| Sandbox mode | `ARTEX_SANDBOX_MODE=docker` on the ARM64 host: sandbox created by the panel, tools run inside, egress through the pool |

---

## What is needed to run all of this

A dev image from this branch, pushed nowhere:

```bash
VERSION=dev PLATFORMS=linux/arm64 PUSH=0 ./scripts/build-images.sh
```

and a test panel pointed at it. No release, no tag, no publication.

---

## Reporter: a finding must end with its report - fixed in code, not yet seen live

**What was wrong.** On a clean install the first LLM profile saved was not marked active, so
`applyLLM` never built the chat agent; `startTriggeredRun` then returned on a nil chat agent
without a log line while the trigger had already been marked as fired. The reporter's trigger was
also seeded with `OnToolCall` only.

**What changed.** The first profile saved becomes the active one; a missing provider is logged; the
reporter trigger fires `OnFinding` as well (commit a883e9a).

**How to verify, on a deployment built from this branch:**

1. Load a clean database and start the panel with no LLM profile configured.
2. Create one profile through the UI. The log must show `[llm] sin perfil activo: el perfil N pasa
   a ser el global`.
3. Run a task that records a finding.
4. Check: `select id, status, length(report) from findings` - the report must be non-empty and the
   status must leave `pending`; `select count(*) from activity where worker like '%report%'` must be
   greater than zero.
5. Negative case: start with no profile at all and confirm the activity shows the dropped trigger
   instead of silence.

---

## Version stamp - verified 2026-12-09

Built from this branch with `VERSION=1.0.1` and started against a throwaway database:

```
$ ./dist/release/artex-linux-arm64 -addr 127.0.0.1:18087
  版本 1.0.1  ·  linux/arm64  ·  go1.26.11  ·  监听 127.0.0.1:18087

$ curl -s http://127.0.0.1:18087/api/health
  {"ok":true}
```

Both architectures compile from the same tree (`linux/arm64` 46,858,402 bytes, `linux/amd64`
49,279,138 bytes, 23 occurrences of `1.0.1` in each), so the image built on top will not answer
`dev` again. `/api/version` needs a token (401 without it), which is why the banner above is the
evidence.

Still to check on the built image: `docker manifest inspect` showing `amd64` and `arm64`.

---

## Release assets - built and verified 2026-12-09

```
artex-darwin-amd64.zip     910b239dd835df0aec324a9900377473a36878ba447c73123f815f754bfda6a8
artex-darwin-arm64.zip     a624d009ff5cb3196d8fb3b3f6a6ec1773189e13a7f84564bb2278e2ff1ea8a2
artex-linux-amd64.zip      54b440ecdfc38aac7b5490c5f61e0cc43c9a807f845595dc3b2b4c843610c97c
artex-linux-arm64.zip      9dead931beafffdef539a051e3291a3d031850454409340e0d2c11016dab4878
artex-windows-amd64.zip    d5916e8a8340cad8d820cbeb6636a407c04cd26f406bdce6fabf458b4211855a
```

`sha256sum -c SHA256SUMS` on all five: OK. Built from this branch with `VERSION=1.0.1`, so the
release upload is a matter of attaching them.

## What still blocks the release

Two gates and the publication itself need the panel image:

1. `docker manifest inspect` must list `amd64` and `arm64` for the three images.
2. The reporter fix has to be seen writing a report on a deployment built from this branch.

Both wait for the operator's authorisation to build. Nothing else is pending.
