# Production parity: what 0.3.31 production has that a fresh 1.0.1 install does not

Audit run on 2026-12-09 against the live production container (`panel-artx-artex-1`,
`panel-artx:v0.3.31-fase8`) and its database. Purpose: before replacing it, know exactly what would
be lost.

## 1. The pentest toolchain lives inside the production image - BLOCKER

The production image is 3.35 GB because it carries the tools:

| Present in production | Missing from the 1.0.1 panel image |
|---|---|
| nmap, ffuf, sqlmap, nuclei, httpx, subfinder | all of them |
| python3, node, git, wget | python3, node, git, wget |
| feroxbuster, katana, wpscan | already absent in production |

The 1.0.1 panel image is 246 MB: a Go binary, curl, CA certificates and tzdata. In `mode=local` -
the default - the agents run their tools **inside the panel container**, so on a fresh 1.0.1 install
they would have no nmap at all. That is the single biggest gap and it has to be decided, not
discovered in production.

Two ways, and they are not equivalent:

1. **Bake the toolchain into the panel image.** Restores parity, one image to deploy, behaviour
   identical to production. Cost: a 3+ GB image again, and the tools share the panel's namespace.
2. **Container sandbox mode** (`ARTEX_SANDBOX_MODE=docker`). The tools live in `artex-sandbox`, each
   run gets its own container. Cleaner, but it brings the gateway, the TUN device and policy
   routing, and it has not been verified on this host yet.

## 2. Timezone

Production sets `TZ=Europe/Paris`. The 1.0.1 image defaults to `Asia/Shanghai` and the new compose
does not set `TZ`, so logs, schedules and deadlines would shift. Add `TZ` to the compose.

## 3. Mounts

| Production | 1.0.1 compose |
|---|---|
| `data/` | yes |
| `skills/` from the host (editable without rebuilding) | **no** - skills come baked in the image |
| `tools/curl` wrapper | yes (added in 1.0.1) |

Mounting `skills/` from the host is what lets an operator add or fix a skill without a new image.
Worth keeping.

## 4. Behaviour settings that live only in the production database

These are not code defaults; a fresh install does not have them:

```
llm_pool_enabled              = true      LLM failover pool on
llm_pool_bind_fallback        = true      fall back to another profile when one fails
show_egress_ip                = true      show the egress IP in the UI
egress_probe_url              = https://api.ipify.org
global_proxy                  = socks5://...   the production egress proxy
list_facts_bind_worker_v1     = true      worker can list facts
mainagent_prompt_goalless_intent_v1 = true
```

The rest of the production settings are migration markers of the 0.3.31 line and are replaced by
their own in 0.3.39.

## 5. Data that stays in the database anyway

19 LLM profiles, 12 agents with their budgets (worker 40/1800, planner 30/1800, reporter 30/1200,
pentest 80/0, mainagent 25/1800, goals 8/1200), the proxy pool, prompt history. None of this is in
an image: it travels with the database, so upgrading the image over the same database keeps it.

## 6. What 1.0.1 adds on top

Everything in the 1.0.1 changelog: multi-arch images, the version stamped, English by default,
English agent names, the two recovered agents, the language rule, P-01, P-07, the installer with
TLS, the curl wrapper and the documentation.

## Open decision

**Tools**: bake them into the panel image (parity, big image) or move production to container
sandbox mode (isolation, more moving parts, needs verification on this host)?

Nothing in this list is done automatically. The image is built after that decision.
