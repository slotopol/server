#!/usr/bin/env bash
# This script compiles project for Linux amd64.
# It produces static C-libraries linkage.
set -euo pipefail

# Copy application data
DST_DIR="$(go env GOPATH)/bin"
./task/sync-snaps.sh $DST_DIR/appdata

if [[ -z "${BUILDVERS:-}" ]]; then
  BUILDVERS=$(git describe --tags --always)
fi

if [[ -z "${BUILDTIME:-}" ]]; then
  BUILDTIME=$(date +'%FT%T.%3NZ') # date/time in UTC ISO-8601
fi

GOOS=linux
GOARCH=amd64
CGO_ENABLED=1
go build -o "$DST_DIR/slot_linux_x64" -v \
  -tags="jsoniter prod full" \
  -buildvcs=false \
  -trimpath -ldflags="-w -s -linkmode external -extldflags -static \
  -X 'github.com/slotopol/server/config.BuildVers=$BUILDVERS' \
  -X 'github.com/slotopol/server/config.BuildTime=$BUILDTIME'" \
  .
