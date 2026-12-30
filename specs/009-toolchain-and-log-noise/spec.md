# Feature 009 — Toolchain in the image and proxy log noise

## Problema
1. La imagen v1.0.2 no trae `ffuf`, `nmap` ni `git`; en producción hubo que instalarlos a mano y se pierden al recrear el contenedor. `npx` tampoco existe, así que el MCP `browser` falla en bucle (desactivado a mano).
2. Los logs del panel se llenan de `read tcp ...: connection reset by peer` y de un `debug.Stack()` adjunto a un simple `EOF`.

## Referencia upstream
- `wpsec/ARTEX-Pro` → `Dockerfile`: `ffuf` 2.3.0 y `sqlmap` con **sha256 por arquitectura** y wordlists empaquetadas.
- `sresarehumantoo/ARTEX-CC` → `Dockerfile`: `ffuf` 2.1.0 y `nuclei` verificados con sha256.
- `BaaRai/ARTEX` → `traffic/proxy_log_quiet.go`: formatter que descarta el stack de go-mitmproxy en `context canceled` y deja `context deadline exceeded` en una línea.

## Requisitos
- FR-001: `Dockerfile` instala `ffuf` (versión + sha256 fijas por arquitectura), `git`, `dnsutils`, `netcat-openbsd`; `nmap` con `setcap cap_net_raw+ep`.
- FR-002: el preflight de arranque (#119) informa el inventario real de binarios.
- FR-003: ningún error de transporte adjunta `debug.Stack()`; solo los panics recuperados.
- FR-004: los `connection reset by peer` del proxy de captura salen en nivel `debug`, agregados por 60 s, no como `error`.
- FR-005: si el MCP configurado depende de `npx` y no existe, el panel lo deshabilita con aviso al arrancar (no en cada tool call).

## Tests primero
- `TestPreflightReportsMissingBinaries` (ya cubierto por #119).
- `TestTransportErrorHasNoStack`.
- `TestProxyResetIsAggregated`.
- `TestMCPNpxMissingDisablesServer`.
