# HTTP request identification

This review covers every Go HTTP request in the repository, the Python and JavaScript scripts, the install scripts, the frontend examples, and the WebFetch / WebSearch implementation of norma v0.4.3 that the application actually uses. The scope includes User-Agent case variants, header construction, proxy forwarding, redirects, and the direct-connection retry that follows a proxy failure.

## Handled

| Channel | Finding and handling |
|---|---|
| Built-in WebFetch | The SDK hardcodes `norma/0.4` on both the initial and the retry request. worker, planner, main and chat all go through the unified session entry point and a local adapter; the SDK tool schema, permissions, static resource limits, proxy, CA verification and HTML / RECON output are preserved. |
| Asset auto-enrichment | `artex-enrich/1.0` removed; HTTP probing now uses the unified policy. |
| Egress connectivity probe | `artex-egress-probe/1.0` was found in addition and has been removed and folded into the unified policy. |
| Static collection / same-origin crawler templates | `spa-api-recon` and `spa-api-recon spider` removed, so urllib no longer fills in its own default UA; entry, download, redirect and retry all follow the same configuration. |
| HTTP custom tool | Had no ARTEX-specific UA, but Go filled in a default when none was set. Now uses the unified policy; explicit template headers take priority. |
| Request replayer | Had no ARTEX-specific UA. Now uses the unified policy; explicit user headers (including empty values) take priority, preserving the ability to configure the original request. |
| Recording proxy | When forwarding a request with no UA, Go inserted a default client identifier. Explicit omission is now preserved and the internal empty header used to suppress the default is not shown in the recording. A random or fixed UA already chosen by the client is kept. |
| GitHub self-update | Two further `artex-selfupdate` instances were found, shared by the version query, the checksum download and the release package download. Both removed; these requests now use the same random browser sample or explicitly configured non-empty UA as everything else, with no default ARTEX name. |
| Frontend mock | `ARTEX-worker/1.0` was example HTTP text only and never sent a request; the line was deleted to avoid misleading anyone. |

## Configuration

The default is a random UA pool. Go and the two standalone Python templates ship the same 20 full browser UA samples, covering the standard desktop formats of Chrome, Edge, Firefox and Safari. A whole sample is picked at random, repeats are allowed, random versions are never assembled, and no AI service is called.

The samples were reviewed and updated on 2026-11-11 to the standard format of recent stable versions of the mainstream browsers:

| Browser | Version | Platform | Count |
|---|---|---|---|
| Chrome | 154 / 155 / 156 / 157 | Windows / macOS / Linux | 12 |
| Edge | 156 / 157 | Windows / macOS | 4 |
| Firefox | 159 | Windows / macOS / Linux | 3 |
| Safari | 27.1 | macOS | 1 |

The normal UA reduction fields of each browser are kept (Chrome's `0.0.0`, the frozen macOS version) and no tool name, random device model, extension marker or custom suffix is added. "Common" means the standard UA format of a mainstream browser; it does not mean the usage share of these 20 samples on any target site has been measured. The browser type and version are still readable from the UA.

Format and version references:

- [Chromium UA Reduction](https://www.chromium.org/updates/ua-reduction/)
- [Chrome stable release notes](https://chromereleases.googleblog.com/search/label/Stable%20updates)
- [Edge UA format](https://learn.microsoft.com/en-us/microsoft-edge/web-platform/user-agent-guidance)
- [Edge stable release notes](https://learn.microsoft.com/en-us/deployedge/microsoft-edge-relnote-stable-channel)
- [Firefox UA format](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/User-Agent/Firefox)
- [Firefox 159 release notes](https://www.firefox.com/en-US/firefox/159.0/releasenotes/)
- [Safari 27.1 release notes](https://developer.apple.com/documentation/safari-release-notes/safari-27_1-release-notes)

- Go picks once per logical HTTP request; WebFetch picks again on every tool call, and redirects, proxied requests and the direct retry after a failure reuse the same value.
- A Python script picks once per run, and entry, concurrent resource downloads and retries reuse the same value; a standalone `fetch()` call picks separately on each call.
- A non-empty, valid `ARTEX_HTTP_USER_AGENT` overrides the random value; empty, whitespace-only or invalid values fall back to the pool. Go uses the system cryptographic random source, and keeps the first non-empty valid sample from the pool if that source fails.
- Python's `--user-agent VALUE` beats the environment variable, and `--user-agent ''` still omits the header explicitly; a UA supplied explicitly by a custom HTTP tool or the replayer (including an empty one) takes priority too, preserving control over the original request.
- A fixed value accepts printable ASCII only, trimmed of leading and trailing spaces; control characters and non-ASCII values fall back to the pool to prevent header injection.

A Go service uses the new configuration after a restart; Docker needs the container recreated after setting it in `.env`. Running a Python template directly inherits the same-named environment variable. The agent OPSEC hints were updated so the old hints do not conflict with the platform policy; rate limiting and similar anomalies still stop the run rather than switching UA and carrying on in the same direction.

UA randomisation does not change TLS, cookies or any other browser characteristic in step with the header, so it cannot make the client unidentifiable; a third-party egress proxy may rewrite the headers again.

## Other channels and boundaries checked

| Channel | Result |
|---|---|
| SDK web search | norma's DDGS backend carries a fixed Firefox 128 browser UA with no ARTEX or norma name; it is only sent to the search service, it is part of the dependency's compatibility strategy, it was left alone, and this environment variable does not control it. No ARTEX-specific UA was found in the Brave / Tavily or DeepSeek searches. |
| Browser automation / runtime_harvest.js | Reuses the browser request headers; at runtime it forwards a copy of the captured headers and carries no ARTEX name. |
| Install scripts | Pull Docker and the release packages with curl, using curl's default UA; no ARTEX name. |
| Frontend examples | Demonstration text only, no real request is sent. |

## Conclusion

No hardcoded ARTEX-specific User-Agent remains in the repository. A random browser sample is the default and `ARTEX_HTTP_USER_AGENT` overrides it; explicit request headers always take priority. UA randomisation is one layer of fingerprint reduction, not anonymity.
