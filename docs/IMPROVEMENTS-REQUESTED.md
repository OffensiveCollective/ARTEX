# Requested improvements

Changes asked for by the operator that are not implemented yet. Nothing here is a promise with a
date: it is the list we work from, and each entry says what "done" looks like.

---

## 1. Delete every proxy at once - requested 2026-12-09

**Problem.** The proxy pool is filled with dozens (often a hundred) of entries. When they die, the
only way to clean up is one by one, which takes a long time and gets abandoned half way.

**Requested.** A way to clear the list in one action.

**Proposal, to be refined before building:**

1. A **selection column** in the proxy pool table: a checkbox per row plus a header checkbox that
   selects everything currently filtered.
2. A **bulk action bar** that appears with the selection, showing "N selected", with *Delete
   selected* and *Remove all* (the second one always asks for confirmation, and tells how many will
   go).
3. *Remove all* clears only what the current filter shows - "all enabled", "all dead", "all" - so a
   temporary filter cannot destroy entries the operator meant to keep.
4. Keep it out of reach of the agent: an LLM must not be able to wipe the egress list through a
   tool call.

**Done when:** with 100 entries loaded, the list can be emptied in two clicks, the confirmation says
how many will be deleted, and the API behind it is covered by a test that refuses the action when
the request is malformed.

---

## 2. First page in English, with a language control that explains itself - requested 2026-12-09

**Problem.** The first URL anyone opens showed Chinese, and the control to change language was
Chinese as well, so a visitor who does not read Chinese had no way to know it was a language
control.

**Fixed in code** (not yet in a published image): English is the default, the tab title and
`<html lang>` are English, the language menu lists **English** first and **简体中文** second - each
written in its own script, with the current one marked - so the control is readable whichever
language you land in.

**Still to check on a real deployment:** first visit in a clean browser profile shows English, and
the menu is legible in both languages.

---

## 3. Spanish and Portuguese for the whole interface - requested 2026-12-09

Work in progress on branches `i18n/es` and `i18n/pt`, each with its plan in
`docs/i18n/TRANSLATION-ES.md` and `TRANSLATION-PT.md`. The message catalog is a pair
`[chinese, english]` per key, so a third language means converting it to a per-language record
first. English stays the fallback: a missing key must never fall back to Chinese.

---

## 4. An agent must never mistake our own egress IP for the target's - requested 2026-12-10

**This is the most dangerous kind of defect so far**, because it does not fail loudly: it produces a
critical finding with a confident narrative, and a human has to catch it afterwards.

### What happens

An agent reports remote code execution as **confirmed**, with network callbacks as its only evidence,
and the callbacks come from one of **our own proxy exits**. The payload never executed on the target:
our own traffic reached our own listener. The finding is written as if the address belonged to the
target, severity critical, with a step-by-step narrative that reads as solid work.

It is not a one-off: the same mistake has appeared in more than one finding across different tasks.

### Why it repeats

The agents have no concept of *our* egress. They see "a request arrived at my listener from an
address" and infer "the target executed code". With a proxy in the middle that address is the proxy.
Nothing in the prompt, in the tools or in the panel tells them otherwise, and nothing in the review
gate checks the claim.

### What to fix, in three layers

**1. The prompt (planner, worker, pentest, reporter).** A hard rule, in the same style as the others:

> An out-of-band callback only proves execution if the source address belongs to the target. Before
> calling anything confirmed, compare the callback source against the proxy pool in use and against
> the target known ranges. If it matches an egress proxy it proves nothing: say "unconfirmed". Never
> write "confirmed via callback" without that comparison.

**2. The product, so the rule is not just advice.** The panel already knows every pool exit:

- when a finding cites an address, resolve it against the pool egress addresses and their ranges;
- if it matches, mark the finding `unverified-oob` and cap the severity at `info` until reproduced;
- show it on the finding: "this address is one of your own proxies".

**3. The review gate.** The reporter and any verifier must reject a finding that claims confirmed
code execution on out-of-band evidence whose source is not the target, and say why. That verdict has
to be visible and auditable, never a silent rewrite.

### Acceptance criteria

A test that reproduces the case: a finding whose only evidence is a callback from a pool address must
come out `unverified`, not `critical`; and a finding whose callback comes from an address outside
the pool must still be able to reach `critical`.

### Why this matters more than the other items

A false positive costs the operator one review. A false positive labelled critical, in a report that
leaves the house, costs credibility - and it is indistinguishable from fabrication when the reader
does the check we failed to do.
---

## 5. Two tasks burned an LLM quota in one night without producing anything - requested 2026-12-10

Measured on the production database, not estimated.

### What the numbers say

```
129,020 successful calls, 2,112 errors (1.6%), 3,420 calls that returned 0 tokens
per day: Dec 9 -> 7,482 | Dec 10 -> 6,318 | Dec 8 -> 3,909
per task: 14,653 (task 8), 14,157 (18), 14,043 (17), 8,697 (29), 7,851 (34)
plus 19,930 with no task: planner and compactor on their own
peak hours: 1,800-1,900 calls per hour, about 25 per minute sustained
```

The loop signature, identical tool results repeating:

| Same result | Times |
|---|---|
| `{"assets":null,"count":0}` (list_assets empty) | 3,644 |
| `Todos have been modified successfully...` | 1,728 |
| `(command produced no output)` | 1,597 |
| `{"facts":[],"has_more":false,"total":0}` | 927 |
| `tool execution interrupted` | 702 |
| `cap de intents abiertos alcanzado (40/40)` | 480 |

That last one matters: an agent told "no more intents, cap reached" tried again 480 times. Every
refusal costs a call.

**It was not errors that burned the quota, it was doing the same thing again.** 1.6% of calls failed.

### The ladder, cheapest first

**Step 1 - deterministic, no LLM, free.** Detect the repeat and refuse to send the identical call
again. Do not close anything: block the retry and inject one short note - "you asked list_assets
three times, it returned empty three times; change approach or close the intent". This alone stops
most of the 3,644 repeats.

**Step 2 - one call, to a supervisor.** If it keeps going, hand it over with a **compact digest**,
never the transcript: intent, goal, the last five tool results, how many times they repeat, budget
left. One closed question: pivot, close, or tell the operator. One escalation costs one call; the
loop costs 25 a minute.

**Step 3 - budget.** If the supervisor does not answer, answers badly, or the task budget is gone,
close with a reason and record the fact. Only here do we kill work, and with an explanation.

### Three conditions, or the escalation becomes the problem

1. **Not the same agent.** The planner that got stuck has the same blind spot. This fork already
   carries a Supervisor and a Verifier agent; they are seeded and connected to nothing.
2. **A digest, not the history.** Sending 40 results and 300 facts to the supervisor spends what the
   worker saved.
3. **Bounded.** One escalation per intent, three per task, a ceiling per hour.

### What each layer is worth

| Layer | Cost | What it stops |
|---|---|---|
| Repeat guard | free | the identical retry (3,644 + 1,728 + 1,597 cases) |
| Empty response ends the turn | free | 3,420 calls that returned nothing |
| Terminal refusals | free | the 480 "cap reached" retries |
| Supervisor escalation | 1 call | work that needs a pivot, not a kill |
| Call budget and rate limit | free | the worst case: 25/min for eighteen hours |
| Cost visibility per task | free | noticing before the quota is gone |

Acceptance: replaying a task that repeats a tool call must stop before the fourth identical result,
and a task that loops must never reach the per-task budget without an escalation having been tried.
