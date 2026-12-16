# Release process

How a version is cut. One page, because a release that needs a long document to explain is a
release nobody can repeat.

## Version and identity

- **One number, in one place.** `1.0.1` is passed to the build as `VERSION=1.0.1`; the binary is
  stamped with it (`-X main.version`), `/api/version` returns it, the image tags carry it. If the
  binary does not carry the version, the build stops.
- **Git tags.** Copy the exact spelling from the release record. The release titled
  [ARTEX v1.0.0](https://github.com/OffensiveCollective/ARTEX/releases/tag/1.0.0) used the tag
  [`1.0.0`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/1.0.0).
  The next release used [`v1.0.1`](https://api.github.com/repos/OffensiveCollective/ARTEX/git/refs/tags/v1.0.1),
  including the leading `v`.
- **Image tags**: `1.0.1`, `v1.0.1` (alias, same digest) and `latest`. Docker convention is the bare
  number, the `v` alias is there so a copy-pasted git tag still pulls.
- **English everywhere**: release notes, CHANGELOG, commit messages, documentation. Spanish and
  Portuguese UI are not part of this release.

## What is published

| Artifact | Tags |
|---|---|
| `ghcr.io/offensivecollective/artex-panel` | `1.0.1`, `latest` - **linux/amd64 + linux/arm64** |
| `ghcr.io/offensivecollective/artex-sandbox` | `1.0.1`, `latest` - both architectures |
| `ghcr.io/offensivecollective/artex-gateway` | `1.0.1`, `latest` - both architectures |
| Standalone binaries | `artex-1.0.1-{linux,darwin}-{amd64,arm64}.zip`, `artex-1.0.1-windows-amd64.zip`, `SHA256SUMS` |

No artifact goes out single-arch: an image that exists for one architecture only is a bug, and it is
the bug 1.0.0 shipped with.

## Build

```bash
docker run --privileged --rm tonistiigi/binfmt --install amd64      # once per host
VERSION=1.0.1 PLATFORMS=linux/amd64,linux/arm64 PUSH=1 ./scripts/build-images.sh
./build.sh --version 1.0.1                                          # binaries + zips
```

The panel image copies a prebuilt binary per architecture, so the Go build comes first; the sandbox
and gateway build from source and need the emulator for the `apt` layer only.

## Gates - all of them before anything is published

1. `go build ./...` and `go vet ./...` clean.
2. Unit tests: `agent`, `server`, `db` (isolated database per package) - no new failures against
   the recorded baseline.
3. `web` i18n tests green.
4. `docker manifest inspect` shows **amd64 and arm64** for the three images.
5. `/api/version` on the built image answers `1.0.1`, not `dev`.
6. Install on the ARM64 test server from the published images only (no local build): panel up over
   HTTPS, admin created, LLM configured, one task run end to end.
7. The verification items in [VERIFICATION-PENDING.md](VERIFICATION-PENDING.md) that apply.

A failure at any gate stops the release. Nothing is published "and fixed later".

## Publish order

1. Push the images (tags are immutable once published, so this is the point of no return).
2. Create the GitHub release **as a draft**, upload the assets, then publish - GitHub rejects
   uploads to an already published release.
3. Verify from a clean machine: `docker pull` both architectures, `sha256sum -c SHA256SUMS`.
4. Update `CHANGELOG.md`: move `[Unreleased]` to `[1.0.1]` with the date.

## Rollback

- `1.0.0` images and the previous release stay in place; nothing is deleted.
- Preserve published tags and their original references under the
  [version policy](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L10-L12).
  Keep existing digests tied to the same content. A replacement needs a distinct version.
  The earlier [`1.0.2` example](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/docs/RELEASE-PROCESS.md#L62-L66)
  has no verified publication decision in this record.

## Not in this release

- Spanish and Portuguese UI.
- Bulk proxy deletion (see [IMPROVEMENTS-REQUESTED.md](IMPROVEMENTS-REQUESTED.md)).
