#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p .build
tmp="$(mktemp -d .build/mac.XXXXXX)"
trap 'rm -rf -- "$tmp"' EXIT
app="$tmp/Taskloom.app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
cp Assets/Info.plist "$app/Contents/Info.plist"
node Scripts/prepare.mjs "$app/Contents/Resources"
xcrun swift Scripts/Icon.swift
iconutil --convert icns .build/Taskloom.iconset --output "$app/Contents/Resources/Taskloom.icns"
for arch in arm64 x86_64; do
    xcrun swiftc -swift-version 5 -target "$arch-apple-macos13.0" -O Sources/*.swift \
      -o "$tmp/$arch" -framework AppKit -framework WebKit
done
xcrun lipo -create "$tmp/arm64" "$tmp/x86_64" -output "$app/Contents/MacOS/Taskloom"
codesign --force --sign - "$app" >/dev/null
codesign --verify --strict "$app"
if [[ -e .build/Taskloom.app ]]; then mv .build/Taskloom.app "$tmp/prior.app"; fi
mv "$app" .build/Taskloom.app
printf 'Built %s/.build/Taskloom.app\n' "$PWD"
