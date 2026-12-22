#!/usr/bin/env bash
# Builds Callback Sideloader for every target from one host. Pure Go, no cgo,
# so Windows / Linux / SteamOS / Mac all cross-compile from here.
set -euo pipefail
cd "$(dirname "$0")"

VERSION="${1:-dev}"
LDFLAGS="-s -w -X main.version=${VERSION}"
export CGO_ENABLED=0 GOFLAGS=-mod=vendor

rm -rf dist && mkdir -p dist

build() { # GOOS GOARCH outfile
  echo "  $1/$2 -> $3"
  GOOS="$1" GOARCH="$2" go build -trimpath -ldflags "$LDFLAGS" -o "dist/$3" .
}

build windows amd64 CallbackSideloader-windows-x64.exe
build linux   amd64 CallbackSideloader-linux-x64          # Steam Deck / SteamOS + desktop Linux
build linux   arm64 CallbackSideloader-linux-arm64        # future Steam Frame, ARM boxes
build darwin  amd64 CallbackSideloader-mac-x64
build darwin  arm64 CallbackSideloader-mac-arm64

echo "built:"
ls -la dist
