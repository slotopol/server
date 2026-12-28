#!/usr/bin/env bash
set -euo pipefail

DST_DIR="${1:-$(go env GOPATH)/bin/appdata}"

# Copy application data
mkdir -p "$DST_DIR"
cp -rupv "./appdata/"* "$DST_DIR"

# Copy snap-files
SRC_DIR="game/slot"
find "$SRC_DIR" -type f -name "*_snap.yaml" | while IFS= read -r src_file; do
  rel_path="${src_file#$SRC_DIR/}"
  dst_file="$DST_DIR/snap/$(dirname "$rel_path").yaml"
  dst_path=$(dirname "$dst_file")
  mkdir -p "$dst_path"
  cp -upv "$src_file" "$dst_file"
done
