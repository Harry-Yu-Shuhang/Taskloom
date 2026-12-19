#!/bin/bash
# Build all release archives from a macOS checkout. No downloaded dependencies.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0 COPYFILE_DISABLE=1
version="$(/usr/libexec/PlistBuddy -c 'Print :CFBundleShortVersionString' Assets/Info.plist)"
Scripts/build.sh
node Scripts/prepare.mjs Portable/bundle
mkdir -p .build/dist
out="$PWD/.build/dist"
tmp="$(mktemp -d "$PWD/.build/packages.XXXXXX")"
trap 'rm -rf -- "$tmp"' EXIT
compile() {
    local flags='-s -w -buildid='
    local tag=''
    if [[ "$4" == desktop ]]; then
        tag=desktop
        if [[ "$1" == windows ]]; then flags="$flags -H=windowsgui"; fi
    fi
    GOOS="$1" GOARCH="$2" go build -tags "$tag" -trimpath -buildvcs=false -ldflags="$flags" -o "$3" ./Portable
}
archive() {
    local dest="$out/$1-$version-$platform"
    if [[ "$platform" == linux* ]]; then
        (cd "$stage" && tar --uid 0 --gid 0 --uname root --gname root --no-xattrs -czf "$dest.tar.gz" *)
    else
        # A fresh archive avoids retaining removed files on rebuild.
        (cd "$stage" && zip -Xqr "$tmp/current.zip" .)
        mv "$tmp/current.zip" "$dest.zip"
    fi
}
for platform in macOS-universal windows-amd64 windows-arm64 linux-amd64 linux-arm64; do
    echo "Packaging $platform"
    stage="$tmp/$platform"
    mkdir -p "$stage/docs"
    cp LICENSE THIRD_PARTY_NOTICES.md "$stage"
    cp -R Notices "$stage/"
    cp docs/cli.md "$stage/docs"
    if [[ "$platform" == macOS* ]]; then
        for arch in arm64 amd64; do
            compile darwin "$arch" "$tmp/$arch" cli
        done
        xcrun lipo -create "$tmp/amd64" "$tmp/arm64" -output "$stage/taskloom"
        codesign --force --sign - "$stage/taskloom"
        codesign --verify --strict "$stage/taskloom"
        "$stage/taskloom" version | grep -F "$version"
        cp "$stage/taskloom" .build/taskloom
        archive taskloom-cli
        ditto --norsrc --noextattr .build/Taskloom.app "$stage/Taskloom.app"
        codesign --verify --strict "$stage/Taskloom.app"
    else
        suffix=''
        if [[ "$platform" == windows* ]]; then suffix='.exe'; fi
        compile "${platform%-*}" "${platform#*-}" "$stage/taskloom$suffix" cli
        archive taskloom-cli
        compile "${platform%-*}" "${platform#*-}" "$stage/TaskloomDesktop$suffix" desktop
    fi
    archive Taskloom
done
(cd "$out" && shasum -a 256 *-"$version"-* > SHA256SUMS && shasum -a 256 -c SHA256SUMS)
