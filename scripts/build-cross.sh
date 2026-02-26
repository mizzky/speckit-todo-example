#!/usr/bin/env bash
set -euo pipefail

APP_NAME="todo"
OUT_DIR="${OUT_DIR:-dist}"

mkdir -p "$OUT_DIR"

echo "building linux/amd64..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o "$OUT_DIR/${APP_NAME}-linux-amd64" .

echo "building windows/amd64..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o "$OUT_DIR/${APP_NAME}-windows-amd64.exe" .

echo "done"
ls -lh "$OUT_DIR"
