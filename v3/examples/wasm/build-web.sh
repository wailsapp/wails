#!/bin/sh
# Builds the example as a static web page in ./dist.
set -eu
cd "$(dirname "$0")"
wails=../..

rm -rf dist
mkdir -p dist/wails
cp assets/index.html dist/
cp "$wails/pkg/application/wasm/wails_wasm.js" dist/
cp "$wails/internal/assetserver/bundledassets/runtime.js" dist/wails/

# wasm_exec.js must come from the compiler that builds the module.
if [ "${COMPILER:-go}" = tinygo ]; then
    cp "$(tinygo env TINYGOROOT)/targets/wasm_exec.js" dist/
    tinygo build -target wasm -no-debug -tags production -o dist/app.wasm .
else
    cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/
    GOOS=js GOARCH=wasm go build -tags production -trimpath -ldflags "-s -w" -o dist/app.wasm .
fi
