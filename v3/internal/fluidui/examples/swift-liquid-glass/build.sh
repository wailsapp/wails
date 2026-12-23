#!/bin/sh
set -eu
source_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_dir=$(CDPATH= cd -- "$source_dir/../.." && pwd)
app_dir=${1:-"$repo_dir/artifacts/swift-liquid-glass.app"}
mkdir -p "$app_dir/Contents/MacOS" "$app_dir/Contents/Resources"
xcrun swiftc -O -parse-as-library -target "$(uname -m)-apple-macosx13.0" \
    -framework Cocoa -framework Metal -framework MetalKit \
    "$source_dir/App.swift" "$source_dir/GlassRenderer.swift" \
    -o "$app_dir/Contents/MacOS/LiquidGlass"
cp "$source_dir/Shaders.metal" "$app_dir/Contents/Resources/Shaders.metal"
cat > "$app_dir/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>LiquidGlass</string>
<key>CFBundleIdentifier</key><string>dev.fluidui.swift-liquid-glass</string>
<key>CFBundleName</key><string>Liquid Glass</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>LSMinimumSystemVersion</key><string>13.0</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
PLIST
printf '%s\n' "$app_dir"
