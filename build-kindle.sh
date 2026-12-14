#!/usr/bin/env bash
# Build WaniKani for the Kindle Paperwhite 2 as a KUAL extension folder:
#   build/kindle/wanikani/  ->  copy to the Kindle's extensions/ over USB.
set -euo pipefail
cd "$(dirname "$0")"
GO="${GO:-go}"
VERSION="$(tr -d ' \r\n' < VERSION)"
OUT=build/kindle/wanikani
rm -rf "$OUT"
mkdir -p "$OUT"

echo "== tests"
(cd backend && "$GO" test ./...)

echo "== wanikani $VERSION (linux/arm, ARMv7)"
(cd backend && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
    "$GO" build -trimpath -ldflags "-s -w -X github.com/Adorkable/rmwani-kani/backend/core.Version=$VERSION" \
    -o "../$OUT/wanikani" ./cmd/kindle)

cp kindle/app/launch.sh kindle/app/menu.json "$OUT/"
# KUAL shows the extension's version: take it from VERSION.
awk -v v="$VERSION" '{ sub(/<version>[^<]*<\/version>/, "<version>" v "</version>") } 1' \
    kindle/app/config.xml > "$OUT/config.xml"
cp app/fonts/NotoSansJP-Regular.otf "$OUT/"
cp app/fonts/OFL.txt "$OUT/FONT-LICENSE.txt"
cp LICENSE "$OUT/LICENSE.txt"
tools/third-party-licenses.sh "$OUT/THIRD-PARTY-LICENSES.txt" ./cmd/kindle
: > "$OUT/flags.txt"

echo "== built $OUT ($("$GO" version))"
ls -l "$OUT"
