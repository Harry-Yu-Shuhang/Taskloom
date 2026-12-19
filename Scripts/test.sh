#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
out="$(mktemp -d "${TMPDIR:-/tmp}/taskloom-tests.XXXXXX")"
trap 'rm -rf -- "$out"' EXIT
node Scripts/prepare.mjs Portable/bundle
for file in Web/*.js; do
    node --check "$file"
done
node --test Tests/*.test.js
export GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
go test -count=1 ./Portable
go test -count=1 -tags desktop ./Portable
go vet ./Portable
go vet -tags desktop ./Portable
if [[ "$(uname -s)" == Darwin ]]; then
    for suite in Inventory Skills; do
        xcrun swiftc -swift-version 5 "Sources/$suite.swift" "Tests/${suite}Tests.swift" -o "$out/$suite"
        "$out/$suite"
    done
fi
