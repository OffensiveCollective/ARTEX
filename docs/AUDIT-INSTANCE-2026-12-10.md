# Audit of the installed instance - 2026-12-10

Run against a clean install of 1.0.1 (Ubuntu 24.04 ARM64, Docker 29.10.1) right after the
installer finished, with the panel already set up by the operator.

## The updater: it points at this fork - OK

| Check | Result |
|---|---|
| `OffensiveCollective/ARTEX` inside the panel binary | 4 occurrences |
| `RuoJi6/ARTEX` inside the panel binary | 0 |
| `RuoJi6` in the served HTML | 0 |
| `RuoJi6` in the 12 served javascript bundles | 0 |

The frontend is embedded in the same binary, so both layers are covered: an operator pressing
update talks to this repository, not the original author's.

## Security - one real finding, fixed today

**The recording proxy was published on `0.0.0.0:8788`.** Confirmed from outside: proxying a request
through the server's port 8788 returned 200. That is an open proxy: anyone on the internet could
route traffic through the panel, and every request would land in the traffic database as if it were
the operator's own.

Fixed in `deploy/compose.sandbox.yaml`: the port is now bound to the sandbox bridge gateway
(`${ARTEX_SANDBOX_GATEWAY}:8788`), which only the sandbox containers can reach. Re-checked from
outside afterwards: 000.

The panel port 8787 was correct: bound to 127.0.0.1, unreachable from outside (000).

## Minor findings, to improve

1. **ufw opens 8787/tcp to anywhere.** The panel publishes that port on 127.0.0.1 only, so the rule
   is useless noise in a firewall that should be readable. The installer should not add it.
2. **The panel container runs as root.** Not a break by itself, but the socket proxy and the sandbox
   already exist so the panel does not need to; worth revisiting.
3. **`/api/version` requires a session.** Monitoring and update checks from outside get 401. A small
   unauthenticated endpoint with the version (no other data) would help.

## Operational note: Let's Encrypt rate limit

Installing the same domain several times in one day burns the limit: `429 rateLimited - too many
certificates (5) already issued for this exact set of identifiers in the last 168h`. Caddy falls
back to ZeroSSL and the certificate is issued anyway, so the install is not blocked - but anyone
installing repeatedly on the same host will see that error and should not read it as a failure.
Worth a line in the installer output.

## What was already right

- Images pinned to `1.0.1`, not `latest`: no surprise upgrades.
- Docker socket mounted read-only, through the proxy container.
- Sandbox network with `enable_icc=false` (containers cannot talk to each other).
- Gateway is the only container with `CAP_NET_ADMIN` and host networking.
- `.env` with mode 600 and a generated database password.
- No error lines in the panel or the gateway logs in the first ten minutes.
