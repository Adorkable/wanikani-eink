#!/usr/bin/env bash
# Copy the built app to a reMarkable 2 over SSH (USB cable: 10.11.99.1).
# The SSH password is in Settings > General > Help > About >
# Copyrights and licenses, at the bottom of the first page.
#
# Usage: ./install-remarkable.sh [host]     default host: root@10.11.99.1
# The API token is entered in the app itself (setup screen, or
# Settings → API token), which saves it readable by its owner only.
set -euo pipefail
cd "$(dirname "$0")"

HOST="${1:-root@10.11.99.1}"
CONF=/home/root/.config/wanikani-rm

# -f, not -x: Git Bash on Windows never sees the Linux binary as executable.
BUNDLE=build/remarkable/wanikani # a local build
[ -d "$BUNDLE" ] || BUNDLE=wanikani # an unzipped release: wanikani/ next to this script
if [ ! -f "$BUNDLE/backend/entry" ] || [ ! -f "$BUNDLE/resources.rcc" ]; then
    echo "No app to install: run ./build-remarkable.sh first, or run this script from an unzipped release." >&2
    exit 1
fi

echo "Checking the tablet (you may be asked for the SSH password)…"
# Find xovi's extension home. AppLoad reads apps from <exthome>/appload, which
# may not exist until the first app is installed. Installers put xovi in
# different places (/home/root/xovi for the classic installer; Vellum may differ).
state="$(ssh "$HOST" "
    X=''
    [ -d /home/root/xovi/exthome ] && X=/home/root/xovi/exthome
    [ -z \"\$X\" ] && X=\$(find /home/root -type d -name exthome 2>/dev/null | head -n 1)
    echo \"exthome=\$X\"
    echo 'appload files:'; find /home/root -name '*appload*' 2>/dev/null | head -n 20")"
EXTHOME="$(printf '%s\n' "$state" | sed -n 's/^exthome=//p')"
if [ -z "$EXTHOME" ]; then
    echo "Couldn't find xovi's 'exthome' folder on the tablet. What the tablet reported:" >&2
    printf '%s\n' "$state" >&2
    exit 1
fi
APPS="$EXTHOME/appload"
echo "Installing into $APPS"

STAGE="$(mktemp -d)"
trap 'rm -rf "$STAGE"' EXIT
cp -r "$BUNDLE" "$STAGE/wanikani"

echo "Copying the app…"
# Also tightens a token file left by older versions of this script, which
# saved it with tar's permissions (readable by other users).
tar -C "$STAGE" -cf - . | ssh "$HOST" "set -e
    rm -rf $APPS/wanikani
    mkdir -p $APPS
    T=\$(mktemp -d)
    tar -C \$T -xf -
    mv \$T/wanikani $APPS/wanikani
    chmod 755 $APPS/wanikani/backend/entry
    if [ -f $CONF/token ]; then chmod 600 $CONF/token; fi
    rm -rf \$T"

cat <<EOF

Installed to $APPS/wanikani.
When updating, tap reload in AppLoad so the new version loads; otherwise
AppLoad keeps showing the old screens.
Then start WaniKani. On first start it asks for your
WaniKani API token (permissions: reviews:create, study_materials:create,
study_materials:update).
EOF
