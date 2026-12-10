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

**This is the most dangerous defect found so far**, because it does not fail loudly: it produces a
critical finding with a confident narrative, and a human has to catch it afterwards.

### What happened

Production reported, as **CRITICAL**, an ASP.NET ViewState deserialization RCE on
`cashier.etoro.com`, "confirmed via HTTP callbacks from server IP 65.111.3.227 (Ashburn, VA) to
webhook.site".

65.111.3.227 is **one of our own proxy pool exits**. The 65.111.0.0/16 block is the commercial SOCKS
provider, not eToro infrastructure. So the callback came from the proxy the agent was using, not
from the target: the payload never executed anywhere; our own traffic reached our own listener.

It is not the first time. Finding #24 already said "no working OOB egress on 216.26.254.219" -
another pool IP presented as if it belonged to the target.

### Why it repeats

The agents have no concept of *our* egress. They see "a request arrived at my listener from IP X" and
infer "the target executed code". With a proxy in the middle, X is the proxy. Nothing in the prompt,
in the tools or in the panel tells them otherwise, and nothing in the review gate checks the claim.

### What to fix, in three layers

**1. The prompt (planner, worker, pentest, reporter).** A hard rule, in the same style as the others:

> An out-of-band callback only proves execution if the source IP belongs to the target. Before
> calling anything confirmed, compare the callback source IP against the proxy pool in use and
> against the target known ranges. If it matches an egress proxy it proves nothing: say
> "unconfirmed". Never write "confirmed via callback from server IP" without that comparison.

**2. The product, so the rule is not just advice.** The panel already knows every pool exit:

- when a finding cites an IP, resolve it against the pool egress IPs and the pool ASN ranges;
- if it matches, mark the finding `unverified-oob` and drop the severity to `info` until reproduced;
- show it in the finding card: "this IP is one of your proxies".

**3. The review gate.** The reporter and any verifier must reject a finding that claims confirmed
code execution on out-of-band evidence whose source is not the target, and say why. That verdict has
to be visible and auditable, not a silent rewrite.

### Acceptance criteria

A test that reproduces the case: a finding whose only evidence is a callback from a pool IP must come
out as `unverified`, not `critical`; and a finding with a callback from an IP outside the pool must
still be able to reach `critical`.

### Why this matters more than the other items

A false positive costs the operator one review. A false positive labelled CRITICAL, in a report that
goes to a client, costs credibility - and it is indistinguishable from fabrication when the reviewer
does the check we failed to do.
