#!/usr/bin/env bash
# Reproducible build of cluck.exe (Windows x64).
set -euo pipefail
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -buildid=" -o dist/cluck.exe ./cmd/cluck
