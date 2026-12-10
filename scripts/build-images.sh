#!/usr/bin/env bash
#
# Build the ARTEX images for one or more architectures.
#
# Why this exists: the Dockerfile does NOT compile Go. It copies a prebuilt binary from
# dist/<arch>/artex, so a multi-arch image needs one binary per architecture, each built with
# the version stamped in. Doing that by hand is how an image ends up reporting "dev".
#
# Usage:
#   VERSION=1.0.1 ./scripts/build-images.sh            # build locally, no push
#   VERSION=1.0.1 PUSH=1 ./scripts/build-images.sh     # build and push to $REGISTRY
#   VERSION=1.0.1 PLATFORMS=linux/arm64 ./scripts/build-images.sh
#
# Environment:
#   VERSION    required, without the leading "v" (1.0.1)
#   PLATFORMS  default linux/amd64,linux/arm64
#   REGISTRY   default ghcr.io/offensivecollective
#   PUSH       default 0; 1 pushes the manifest list
#   SKIP_WEB   default 0; 1 reuses the existing server/webui/dist (faster rebuilds)
#
set -euo pipefail

VERSION="${VERSION:-}"
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64}"
REGISTRY="${REGISTRY:-ghcr.io/offensivecollective}"
PUSH="${PUSH:-0}"
SKIP_WEB="${SKIP_WEB:-0}"

if [ -z "$VERSION" ]; then
  echo "error: VERSION is required, e.g. VERSION=1.0.1 $0" >&2
  exit 2
fi

cd "$(dirname "$0")/.."

echo "==> version $VERSION, platforms $PLATFORMS, registry $REGISTRY, push=$PUSH"

if [ "$SKIP_WEB" != "1" ]; then
  echo "==> building the frontend (static export)"
  ( cd web && npm ci --silent && npm run build:static )
  rm -rf server/webui/dist
  mkdir -p server/webui/dist
  cp -r web/out/. server/webui/dist/
fi

if [ ! -d server/webui/dist ] || [ -z "$(ls -A server/webui/dist 2>/dev/null)" ]; then
  echo "error: server/webui/dist is empty; run without SKIP_WEB=1 once" >&2
  exit 3
fi

# One binary per architecture, built with the version stamped in.
IFS=',' read -ra PLATLIST <<< "$PLATFORMS"
for platform in "${PLATLIST[@]}"; do
  arch="${platform#linux/}"
  if [ "$arch" = "$platform" ]; then
    echo "error: only linux/* platforms are supported here (got $platform)" >&2
    exit 4
  fi
  echo "==> building dist/$arch/artex (version $VERSION)"
  mkdir -p "dist/$arch"
  # Compile in a Go container when the host has no toolchain. The Dockerfile does not compile Go:
  # this is the only place the version gets stamped into the binary, so a missing toolchain here
  # stops the whole release with "go: command not found" after the frontend has already been built.
  if command -v go >/dev/null 2>&1; then
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" \
      go build -tags embedui -trimpath \
      -ldflags "-s -w -X main.version=$VERSION" \
      -o "dist/$arch/artex" ./cmd/artex
  else
    echo "    (no go on the host: building in golang:1.26-bookworm)"
    docker run --rm -v "$PWD:/src" -w /src \
      -v "${GOMODCACHE:-/opt/panel-qa/gomod}:/go/pkg/mod" \
      -v "${GOCACHE:-/opt/panel-qa/gocache}:/root/.cache/go-build" \
      -e GOMAXPROCS=2 -e CGO_ENABLED=0 -e GOOS=linux -e GOARCH="$arch" -e V="$VERSION" \
      golang:1.26-bookworm sh -c 'go build -buildvcs=false -tags embedui -trimpath -ldflags "-s -w -X main.version=$V" -o dist/$GOARCH/artex ./cmd/artex'
  fi
  if ! strings "dist/$arch/artex" | grep -qx "$VERSION"; then
    echo "error: dist/$arch/artex does not carry version $VERSION" >&2
    exit 5
  fi
done

echo "==> building the panel image"
build_args=()
for platform in "${PLATLIST[@]}"; do
  build_args+=(--platform "$platform")
done

if [ "$PUSH" = "1" ]; then
  docker buildx build "${build_args[@]}" -f Dockerfile \
    -t "$REGISTRY/artex-panel:$VERSION" \
    -t "$REGISTRY/artex-panel:latest" \
    --push .
else
  # Without --push, buildx can only load a single platform into the local store.
  if [ "${#PLATLIST[@]}" -gt 1 ]; then
    echo "note: more than one platform without PUSH=1; building and loading only ${PLATLIST[0]}"
    docker buildx build --platform "${PLATLIST[0]}" -f Dockerfile \
      -t "$REGISTRY/artex-panel:$VERSION" --load .
  else
    docker buildx build "${build_args[@]}" -f Dockerfile \
      -t "$REGISTRY/artex-panel:$VERSION" --load .
  fi
fi

echo "==> done. Verify the stamp with:"
echo "    docker run --rm --entrypoint /app/artex $REGISTRY/artex-panel:$VERSION -addr :0 --version"
echo "    (or: curl -s http://<panel>/api/version after deployment)"
