# Release process

For the publication dates of `1.0.0` and `v1.0.1` and the history of two entries
under `0.3.2`, see [release records and changelog dates](RELEASE-RECORDS.md).

## Reading this record

The version-specific examples below refer to [v1.0.1](https://github.com/OffensiveCollective/ARTEX/releases/tag/v1.0.1), published on 10 December 2026 at [`5d38e653`](https://github.com/OffensiveCollective/ARTEX/commit/5d38e653d4b9af04ff23939366ac528b8e452dc5). Preserve its [original changelog entry](https://github.com/OffensiveCollective/ARTEX/blob/5d38e653d4b9af04ff23939366ac528b8e452dc5/CHANGELOG.md#L7-L12). Keep later entries in the [unreleased draft](RELEASE-NOTES-DRAFT.md) until a maintainer records a distinct version and publication date. [Version policy](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L10-L12).

## Version and identity

Use the [release description template](RELEASE-DESCRIPTION.md) to check the title, dates, credits and public references before review.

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

## Reporter credit in release notes

Check the reporter's latest private preference against the [credit policy](../SECURITY.md#what-to-expect) before finalizing the wording. Credit belongs with the release that contains the fix.

| Preference | Public wording |
| --- | --- |
| Public name or alias | Use the requested spelling. Include a profile link only if the reporter requested it. |
| Anonymous thanks | Use a neutral acknowledgement such as “We thank the person who reported this issue.” Omit details that might identify them. |
| No acknowledgement | Omit the credit entirely, including any mention of the request. |
| Unclear or conflicting instructions | Confirm privately before naming anyone. Keep the question out of the public draft. |

Review the rendered text, link destinations and acknowledgements together. Keep the private report, contact details and correspondence out of the notes under the [confidentiality rule](https://github.com/OffensiveCollective/ARTEX/blob/04ab7bfd83ce365517758889a1db83f8aa46a3fe/AGENTS.md#L11-L14).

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
4. In `CHANGELOG.md`, give the reviewed entries a new heading with the approved version and actual publication date. Preserve earlier entries and leave an empty `[Unreleased]` heading for subsequent changes.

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
