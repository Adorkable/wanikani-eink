#!/usr/bin/env bash
# Build the AppLoad bundle for reMarkable 2 into build/remarkable/wanikani/.
# Needs: Go, and Qt's rcc (from Qt 6, or the one inside PySide6).
set -euo pipefail
cd "$(dirname "$0")"

find_rcc() {
    if [ -n "${RCC:-}" ]; then echo "$RCC"; return; fi
    for c in .venv/Lib/site-packages/PySide6/rcc.exe \
             .venv/lib/python3*/site-packages/PySide6/Qt/libexec/rcc \
             "$(command -v rcc 2>/dev/null || true)"; do
        if [ -n "$c" ] && [ -x "$c" ]; then echo "$(cd "$(dirname "$c")" && pwd)/$(basename "$c")"; return; fi
    done
    echo "rcc not found. Install Qt 6 or run: uv venv .venv && uv pip install --python .venv PySide6-Essentials" >&2
    exit 1
}
RCC_BIN="$(find_rcc)"
VERSION="$(tr -d ' \r\n' < VERSION)"

OUT=build/remarkable/wanikani
rm -rf "$OUT"
mkdir -p "$OUT/backend"

echo "== tests"
(cd backend && go test ./...)
if command -v node >/dev/null; then node --test 'app/test/*.test.mjs'; fi

echo "== backend $VERSION (linux/arm, ARMv7)"
(cd backend && GOOS=linux GOARCH=arm GOARM=7 CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w -X github.com/Adorkable/rmwani-kani/backend/core.Version=$VERSION" \
    -o "../$OUT/backend/entry" ./cmd/appload)

echo "== resources.rcc"
# zlib, not zstd: the tablet's Qt may lack zstd support.
(cd app && "$RCC_BIN" --binary --compress-algo zlib -o "../$OUT/resources.rcc" application.qrc)

cp app/manifest.json app/icon.png "$OUT/"
cp app/fonts/OFL.txt "$OUT/FONT-LICENSE.txt"
cp LICENSE "$OUT/LICENSE.txt"
tools/third-party-licenses.sh "$OUT/THIRD-PARTY-LICENSES.txt" ./cmd/appload

echo "== built $OUT"
ls -l "$OUT" "$OUT/backend"
