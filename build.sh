#!/usr/bin/env zsh
set -euo pipefail

APP_NAME=${APP_NAME:-certgen}
OUT_DIR=${OUT_DIR:-bin}
PKG=${PKG:-.}

mkdir -p "$OUT_DIR"
export CGO_ENABLED=${CGO_ENABLED:-0}

targets=(
  "windows/amd64"
  "linux/amd64"
  "darwin/arm64"
)

for target in "${targets[@]}"; do
  IFS=/ read -r GOOS GOARCH <<<"$target"
  ext=""
  [[ "$GOOS" == "windows" ]] && ext=".exe"
  outfile="$OUT_DIR/${APP_NAME}-${GOOS}-${GOARCH}${ext}"
  echo "==> Building $outfile"
  GOOS="$GOOS" GOARCH="$GOARCH" go build -trimpath -ldflags="-s -w" -o "$outfile" "$PKG"
done

echo "Done. See $OUT_DIR/"
