#!/usr/bin/env bash
set -euo pipefail
dir=$(cd "$(dirname "$0")" && pwd)
if [[ $# -gt 1 ]]; then
    echo "usage: $0 [dectest.zip]" >&2
    exit 2
fi
archive=$(mktemp)
trap 'rm -f "$archive"' EXIT

# The upstream URL is mutable. Verify the 2.62 archive before extracting it.
if [[ $# -eq 1 ]]; then
    cp "$1" "$archive"
else
    curl -fsSL https://speleotrove.com/decimal/dectest.zip -o "$archive"
fi
expected=b70a224cd52e82b7a8150aedac5efa2d0cb3941696fd829bdbe674f9f65c3926
if command -v sha256sum >/dev/null; then
    actual=$(sha256sum "$archive")
else
    actual=$(shasum -a 256 "$archive")
fi
if [[ ${actual%% *} != "$expected" ]]; then
    echo "Unexpected decTest checksum. Verify the fixture release before updating the pin." >&2
    exit 1
fi
unzip -oq "$archive" '*.decTest' -d "$dir"
