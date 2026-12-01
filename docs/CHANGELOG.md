# Changelog

All notable changes to ARTEX Reloaded since OffensiveCollective took over maintenance are documented here.

Format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/). The project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file starts at the point OffensiveCollective forked the project. The full release history inherited from the upstream project is preserved verbatim in [CHANGELOG.upstream.zh.md](CHANGELOG.upstream.zh.md).

---

## [Unreleased]

### Changed

- Repository restructured. Translated READMEs moved to docs/i18n/, long-form documents moved to docs/, and the stray .github file at the repository root removed so that .github/workflows/ could be created.
- English is now the default language. Every shell script, Docker file, Compose file and JSON example comment has been translated from Chinese to English. Chinese is preserved only where it is a deliberate translation (docs/i18n/README.zh.md) or archived upstream material.
- Upstream leftovers removed. The Tencent benchmark Compose file and the upstream branding images are gone.

### Added

- CONTRIBUTING.md, SECURITY.md, CODE_OF_CONDUCT.md and .editorconfig.
- docs/README.md, a documentation index that also links the archived upstream material.
- .github/workflows/ci.yml, a CI pipeline covering the Go build, vet and tests, the frontend build, and a Docker build smoke test.
- Issue templates for bug reports and feature requests, plus a pull request template.
- dependabot.yml for Go modules, npm packages, GitHub Actions and Docker base images.

### Fixed

- reset-password.sh had a corrupted conditional in its argument-parsing loop that made the script fail bash -n. Repaired; all six shell scripts now pass bash -n.

---

## [0.3.32] - 2026-12-01

First release under OffensiveCollective maintenance. This entry corresponds to the code state inherited from the upstream fork; no functional changes were made to the application itself, only to the repository layout and language.

### Notes

- The application code, its behaviour and its AGPL-3.0 licensing are unchanged from the upstream project.
- The original copyright notice is preserved in LICENSE as the licence requires.
