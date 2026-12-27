#!/bin/sh
# Leaves the page, with Val compiled for the browser, in the folder given.
set -e
out=${1:-site}
mkdir -p "$out"
GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o "$out/val.wasm" .
cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/index.html "$out/"
cp testdata/mi_mama_me_mima.pcm "$out/frase.pcm"
