# syntax=docker/dockerfile:1
#
# Runtime image (no compilation inside the image): installs common tooling and ships a **pre-built Linux single binary**.
# The binary is cross-compiled by the CI binaries job (pure Go, no QEMU) and placed per target architecture in
# the build-context path dist/<TARGETARCH>/artex. That way a multi-arch build only emulates the apt layer for arm64
# instead of emulating the Next/Go compile, which is far faster.
#
# When building the image locally by hand, prepare the binary first:
#   cd web && npm run build:static && cd ..
#   cp -r web/out server/webui/dist
#   CGO_ENABLED=0 GOARCH=amd64 go build -tags embedui -o dist/amd64/artex ./cmd/artex
#   docker build -t artex:local .
FROM python:3.12-slim-bookworm
ARG TARGETARCH
# Common tooling: ripgrep / curl / vim, plus a set of recon staples (add or remove as needed).
# Node 22.x is installed from NodeSource, matching the major used by the frontend build.
RUN apt-get update && apt-get install -y --no-install-recommends \
      ca-certificates ripgrep curl wget vim git jq unzip \
      tzdata \
      dnsutils iputils-ping netcat-openbsd inetutils-telnet whois nmap \
    && curl -fsSL https://deb.nodesource.com/setup_22.x | bash - \
    && apt-get install -y --no-install-recommends nodejs \
    && rm -rf /var/lib/apt/lists/*
# Playwright MCP and CLI are installed globally so the runtime can call playwright-mcp directly without an npx download.
# The matching chromium version and its system dependencies must be installed through playwright-mcp own install-browser,
# otherwise a version mismatch between the global playwright and the playwright-core bundled with @playwright/mcp leaves no browser executable.
RUN npm install -g @playwright/mcp@latest @playwright/cli@latest \
    && playwright-mcp --version \
    && playwright-cli --help \
    && playwright-mcp install-browser --with-deps chromium \
    && playwright-cli install-browser chromium \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /app
ENV TZ=Asia/Shanghai
# Pre-built binary for the target architecture (dist/amd64/artex or dist/arm64/artex)
COPY dist/${TARGETARCH}/artex /app/artex
# Supervised start script: it decides from the exit code whether to relaunch, and the in-page one-click update relies on it to swap the binary.
# It also forwards SIGTERM to artex: docker stop only signals PID 1,
# so without forwarding artex never sees it, cannot shut down gracefully and is SIGKILLed after ten seconds.
COPY start.sh /app/start.sh
RUN chmod +x /app/artex /app/start.sh
COPY skills/ /app/skills/
# Persistence point for data/ (SQLite + jwt.key)
VOLUME ["/app/data"]
EXPOSE 8787 8788
ENTRYPOINT ["/app/start.sh"]
CMD ["-addr", ":8787", "-proxy", ":8788"]
