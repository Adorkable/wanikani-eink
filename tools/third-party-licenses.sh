#!/usr/bin/env bash
# Write the licenses of every third-party Go module compiled into the given
# packages (built for the Kindle/reMarkable: linux/arm). Their BSD licenses
# require the text to travel with the binaries.
# Usage: tools/third-party-licenses.sh <output file> <package>...   (packages relative to backend/)
set -euo pipefail
cd "$(dirname "$0")/.."
GO="${GO:-go}"
out="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
shift

{
    echo "Third-party software compiled into this app, and its licenses."
    echo
    echo "================================================================"
    echo "Go runtime and standard library ($("$GO" env GOVERSION))"
    echo "================================================================"
    cat "$("$GO" env GOROOT)/LICENSE"
    echo
    (cd backend && GOOS=linux GOARCH=arm GOARM=7 "$GO" list -deps \
        -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}|{{.Dir}}{{end}}{{end}}' "$@") |
        sort -u |
        while IFS='|' read -r mod dir; do
            [ -n "$mod" ] || continue
            echo "================================================================"
            echo "$mod"
            echo "================================================================"
            if [ -f "$dir/LICENSE" ]; then
                cat "$dir/LICENSE"
            else
                echo "(no LICENSE file found in the module)"
            fi
            echo
        done
} > "$out"
