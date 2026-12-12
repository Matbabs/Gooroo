#!/bin/sh
# wasm_exec.js moved from misc/wasm to lib/wasm in Go 1.24
set -e
cd "$(dirname "$0")"
GOROOT="$(go env GOROOT)"
install -m644 "$GOROOT/lib/wasm/wasm_exec.js" . 2>/dev/null || install -m644 "$GOROOT/misc/wasm/wasm_exec.js" .
GOOS=js GOARCH=wasm go build -o main.wasm .
