#!/usr/bin/env bash
# This script produces release build of project for default platform.
# It produces static C-libraries linkage.
set -euo pipefail

# dockerfile has no access to git repository,
# so set up BUILDVERS outside of dockerfile call.
#   docker build --build-arg "BUILDVERS=$(git describe --tags --always)" -t schwarzlichtbezirk/slotopol:latest .
if [[ -z "${BUILDVERS:-}" ]]; then
  BUILDVERS=$(git describe --tags --always 2>/dev/null || echo "") # try to get build version from git if not set
  if [[ -z "${BUILDVERS:-}" ]]; then
    echo "Warning: BUILDVERS is not set and git describe failed. Use --build-arg 'BUILDVERS=\$(git describe --tags --always)'"
    BUILDVERS="unknown"
  fi
fi

if [[ -z "${BUILDTIME:-}" ]]; then
  BUILDTIME=$(date +'%FT%T.%3NZ') # date/time in UTC ISO-8601
fi

# Determine output binary path: 1st CLI arg -> OUTPUT env var -> GOPATH/bin
OUT_PATH="${1:-${OUTPUT:-}}"
if [[ -z "${OUT_PATH}" ]]; then
  GOBIN="$(go env GOPATH)/bin"
  # Determine binary extension (works both natively and for cross-compilation)
  TARGETOS=$(go env GOOS)
  TARGETARCH=$(go env GOARCH)
  if [[ "${TARGETOS}" == "windows" ]]; then
    APPEXT=".exe"
  else
    APPEXT=""
  fi
  OUT_PATH="${GOBIN}/slot_${TARGETOS}_${TARGETARCH}${APPEXT}"
fi

# Copy application data
APPDATA="$(dirname "$OUT_PATH")/appdata"
mkdir -p "$APPDATA"
cp -ruv "./appdata/"* "$APPDATA"

go env -w CGO_ENABLED=1
go build -o "${OUT_PATH}" -v \
  -tags="jsoniter prod full" \
  -buildvcs=false \
  -trimpath -ldflags="-w -s -linkmode external -extldflags -static \
  -X 'github.com/slotopol/server/config.BuildVers=$BUILDVERS' \
  -X 'github.com/slotopol/server/config.BuildTime=$BUILDTIME'" \
  .
