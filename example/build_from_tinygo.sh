#!/bin/sh
set -e
cd "$(dirname "$0")"
install -m644 "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" .
tinygo build -o main.wasm -target wasm -no-debug .
# TinyGo's wasm_exec.js logs this on every released callback; Gooroo releases them each render
sed -i "s@console.error('syscall/js.finalizeRef not implemented');@@" wasm_exec.js
