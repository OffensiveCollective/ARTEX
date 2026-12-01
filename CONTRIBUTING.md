# Contributing to ARTEX Reloaded

Thanks for taking the time to contribute. This project is maintained by [OffensiveCollective](https://github.com/OffensiveCollective) and is a fork of [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX) under AGPL-3.0.

## Before you start

- Read the [README](README.md) and the [documentation index](docs/README.md).
- Check existing issues and pull requests before opening a new one.
- For anything security related, follow [SECURITY.md](SECURITY.md) instead of opening a public issue.
- This project is for authorised security testing only. Do not open issues or pull requests that add capability aimed at unauthorised access.

## Ways to contribute

| Type | How |
|---|---|
| Bug report | Open an issue using the bug template: steps to reproduce, expected versus actual, version and platform. |
| Feature request | Open an issue using the feature template: describe the problem you want solved, not just the solution. |
| Documentation | Fixes and clarifications to the README, the docs tree and the translations. |
| Translation | Spanish, Portuguese and Chinese are maintained on a best-effort basis; corrections are welcome. |
| Code | Open a pull request against `main`. Keep it focused: one concern per pull request. |

## Development setup

```bash
git clone https://github.com/OffensiveCollective/ARTEX.git
cd ARTEX
./dev.sh    # backend :8787 + traffic proxy :8788 + frontend :5173
```

Requirements:

- Go 1.26 or newer
- Node.js 22.x and npm
- PostgreSQL 16 (Docker is the easiest way to get one)

## Before opening a pull request

```bash
go vet ./...
go test ./...
cd web && npm ci && npm run build:static && cd ..
```

Every shell script must still parse:

```bash
for f in install.sh start.sh update.sh build.sh dev.sh reset-password.sh; do bash -n "$f" || exit 1; done
```

## Commit style

Conventional Commits, scoped by area when it helps:

```
feat(agent): support resuming a task from a snapshot
fix(web): close the response body when a client disconnects
docs(i18n): fix relative links in the translated READMes
chore(deps): bump golang.org/x/net
```

## Coding conventions

- Go: `gofmt` and `go vet` clean. Keep packages under `internal/` unless there is a reason to export them.
- Frontend: TypeScript, functional components, no default exports from page files.
- Shell: `set -euo pipefail`, quote every expansion, and keep user-facing strings in English.
- Comments explain why, not what. If a line needs a comment to explain what it does, rewrite the line.

## Licensing of contributions

By opening a pull request you agree that your contribution is licensed under AGPL-3.0, the same licence as the project.

## Questions

Open a discussion or reach out on [Telegram](https://t.me/Artex_Reloaded). For anything that should not be public, write to offensivecollective@protonmail.com.
