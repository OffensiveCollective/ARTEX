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
