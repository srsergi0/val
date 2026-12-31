#!/bin/sh
# Leaves the page, with Val compiled for the browser, in the folder given. It needs TinyGo and wasm-opt (binaryen): she is
# drawn more than twice as fast as with the usual compiler.
set -e
out=${1:-site}
mkdir -p "$out"
tinygo build -target wasm -opt 2 -no-debug -panic trap -o "$out/val.wasm" .
cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" web/index.html "$out/"
cp testdata/mi_mama_me_mima.pcm "$out/frase.pcm"
