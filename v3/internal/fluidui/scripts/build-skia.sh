#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p native/skia
case "$(uname -s)" in
  Darwin) platform=darwin ;;
  Linux) platform=linux ;;
  *) echo "Skia bridge supports macOS and Linux" >&2; exit 1 ;;
esac
case "$(uname -m)" in
  arm64|aarch64) arch=arm64 ;;
  x86_64) arch=amd64 ;;
  *) echo "Unsupported CPU architecture: $(uname -m)" >&2; exit 1 ;;
esac
archive="native/skia/libskia_${platform}_${arch}.a"
curl -fsSL "https://github.com/richardwilkes/cskia/releases/download/v0.142.0/libskia_${platform}_${arch}.a" -o "$archive"
curl -fsSL https://github.com/richardwilkes/cskia/releases/download/v0.142.0/sk_capi.h -o native/skia/sk_capi.h
# Link the upstream PIC archive into a local shared library for purego. Go builds still disable Cgo.
python3 scripts/fetch-skia-headers.py
if [[ "$platform" == darwin ]]; then
  "${CXX:-clang++}" -dynamiclib -std=c++17 -fPIC -I native/skia/headers scripts/skia_bridge.cpp \
    "-Wl,-force_load,$archive" -Wl,-install_name,@rpath/libskia.so \
    -o native/skia/libskia.so.next -framework AppKit -framework CoreText -framework CoreGraphics \
    -framework Metal -framework OpenGL
else
  "${CXX:-g++}" -shared -std=c++17 -fPIC -I native/skia/headers scripts/skia_bridge.cpp \
    -Wl,--whole-archive "$archive" -Wl,--no-whole-archive \
    -o native/skia/libskia.so.next -lfontconfig -lfreetype -ldl -lpthread -l:libGL.so.1
fi
# Keep the established filename on both systems; macOS loads the Mach-O dylib
# by its explicit path regardless of the suffix.
mv native/skia/libskia.so.next native/skia/libskia.so
