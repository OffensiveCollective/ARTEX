# Test targets

A scan that finds nothing because the target does not answer is not a product defect. This page
lists the public targets we accept for functional tests, and what each one is actually good for
**as measured**, with the date. Read the measured section before opening a bug.

Authorisation: every host below is a public playground published for this purpose. Nothing else is
in scope. Do not point a task at a host the operator has not listed here.

## Mandatory procedure

Before blaming ARTEX, prove the target answers **from the host, without ARTEX in the path**:

```bash
curl -s -o /dev/null -m 15 -w '%{http_code}\n' http://TARGET/
# and, if the test is about egress through the pool, from inside the panel:
docker compose exec artex curl -s -o /dev/null -m 20 -w '%{http_code}\n' http://TARGET/
```

If the host does not reach it, the target is wrong, not the product. Write down the date and the
numbers: a target that is down today is usually up next month.

## Targets by use

| Use | Target |
|---|---|
| HTTP/HTTPS and general egress | `example.com`, `httpbin.org` |
| Open ports | `example.com` (80/443), `portquiz.net` (answers on any port) |
| MITM/TLS | `https://example.com`, `https://httpbin.org/get` |
| Egress identity | `https://am.i.mullvad.net/json`, `https://api.ipify.org` |
| SQL injection | `testphp.vulnweb.com`, `demo.testfire.net`, `zero.webappsecurity.com` |
| XSS | `testphp.vulnweb.com`, `xss-game.appspot.com` |
| Path discovery, vulnerability scanning | `testphp.vulnweb.com`, `demo.testfire.net` |
| DNS | `dns.google`, `1.1.1.1` |

## Measured on 2026-12-09 (ARTEX 1.0.0, sandbox install on 158.178.145.102)

| Target | Result | Evidence |
|---|---|---|
| `example.com` | **up** | `http://` 200, `https://` 200; `nmap -p80,443` -> open/open |
| `httpbin.org` | **up** | `http://` 200, `https://` 200 |
| `portquiz.net` | **up** | `http://` 200, `:8080` 200 |
| `xss-game.appspot.com` | **up, and injectable** | all six levels 200; `level1/frame?query=<script>alert(1)</script>` returns the payload unescaped inside `<b>...</b>` |
| `demo.testfire.net` | **up, no injection found by hand** | 200; `POST /doLogin` answers 302 with an identical body for `admin`, `admin'`, `1' OR '1'='1`, `admin'--`; `search.jsp?query=` returns no SQL error |
| `zero.webappsecurity.com` | **up** | 200; `/search.html` without its expected parameters answers 400 |
| `scanme.nmap.org` | **unreachable from this datacentre** | host `curl` to :80 and :443 times out; a container with `--network host` (no ARTEX involved) reports 22/80/443/9929/31337 filtered, while `example.com` from the same container is open |
| `testphp.vulnweb.com` | **down** | TCP 80 and 443 closed from the host, `curl` 000 on `/`, `/listproducts.php?cat=1` and `https://`; **502 from six different pool exits**; timeout from a third network. Same minute: `demo.testfire.net` and `httpbin.org` answer 200 through the same pool, so the path is fine and the target is not |

So today the SQLi target in the table is not usable, and the verifiable injection target is
`xss-game.appspot.com` (reflected XSS in the `query` parameter of level 1). Retest
`testphp.vulnweb.com` before opening any bug about "the agents find nothing".

## The proxy pool, and how to prove egress goes through it

The panel's egress is only "through the pool" if the exit IP changes. Measured on the same install:

- 100 enabled SOCKS5 exits imported (`POST /api/settings/proxy-pool/import`), strategy `random`,
  rotation every 600 s, fail threshold 5, cooldown 180 s.
- With the first entry active, `curl https://am.i.mullvad.net/json` from inside the panel answers
  `"ip":"216.26.234.135"`; activating another entry answers `65.111.1.216`; the server's own address
  is `158.178.145.102`. The IP changing is the proof.
- `am.i.mullvad.net` reports `mullvad_exit_ip: false`. That is expected: the pool is a commercial
  SOCKS provider, not a Mullvad exit. It does not mean egress is direct - check the IP.

```bash
# what the panel egresses as, without and with the pool
curl -s https://api.ipify.org; echo                                   # the server
docker compose exec artex curl -s https://am.i.mullvad.net/json        # the pool
```
