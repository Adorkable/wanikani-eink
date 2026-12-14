#!/bin/sh
# KUAL launcher for WaniKani on the Kindle Paperwhite 2.
# Pauses the Kindle UI (pillow off, the awesome window manager SIGSTOPped,
# as KOReader does by default), runs the app, and restores the UI on any
# exit. Output goes to wanikani.log next to this script (readable over USB;
# it never contains the API token, which lives in /var/local/wanikani).

DIR=/mnt/us/extensions/wanikani
LOG="$DIR/wanikani.log"
BIN=/var/tmp/wanikani
DUMP=/var/tmp/wanikani-fb.dump
PORT=8735 # token paste page
IPT=$(command -v iptables || echo /usr/sbin/iptables)

exec >"$LOG" 2>&1
echo "== $(date)"
cat /etc/prettyversion.txt 2>/dev/null

AWESOME_STOPPED=no
PILLOW_DISABLED=no
FIREWALL_OPEN=no
WAITER=""

restore() {
    echo "== restore"
    [ -n "$WAITER" ] && kill "$WAITER" 2>/dev/null
    [ "$FIREWALL_OPEN" = yes ] && "$IPT" -D INPUT -i wlan0 -p tcp --dport "$PORT" -j ACCEPT
    [ "$AWESOME_STOPPED" = yes ] && killall -CONT awesome
    if [ "$PILLOW_DISABLED" = yes ]; then
        cat "$DUMP" >/dev/fb0
        lipc-set-prop com.lab126.pillow disableEnablePillow enable
    fi
    lipc-set-prop com.lab126.powerd preventScreenSaver 0
    lipc-set-prop com.lab126.appmgrd start app://com.lab126.booklet.home
    rm -f "$DUMP" "$BIN"
    echo "== done"
}
trap restore EXIT
trap 'exit 1' INT TERM HUP

# /mnt/us is FAT; run from /var/tmp so the exec bit is never a question.
cp "$DIR/wanikani" "$BIN" && chmod 755 "$BIN" || exit 1

# Let KUAL's menu close and the home screen settle before we take over.
sleep 2

lipc-set-prop com.lab126.powerd preventScreenSaver 1
cat /dev/fb0 >"$DUMP"
if lipc-set-prop com.lab126.pillow disableEnablePillow disable; then PILLOW_DISABLED=yes; fi
if killall -STOP awesome; then AWESOME_STOPPED=yes; fi
# Let a computer on the same wifi reach the token paste page.
if "$IPT" -I INPUT -i wlan0 -p tcp --dport "$PORT" -j ACCEPT; then FIREWALL_OPEN=yes; fi
echo "pillow disabled: $PILLOW_DISABLED, awesome stopped: $AWESOME_STOPPED, port $PORT open: $FIREWALL_OPEN"

# Optional extra flags (e.g. -waveform 8) from flags.txt, editable over USB.
FLAGS=$(cat "$DIR/flags.txt" 2>/dev/null)
echo "== run $BIN $FLAGS"
"$BIN" -font "$DIR/NotoSansJP-Regular.otf" $FLAGS &
APP=$!

# Power button: the Kindle is about to sleep. Leave cleanly first, so it
# sleeps and wakes to its normal screens.
lipc-wait-event com.lab126.powerd goingToScreenSaver >/dev/null 2>&1 &
WAITER=$!
while kill -0 "$APP" 2>/dev/null; do
    if ! kill -0 "$WAITER" 2>/dev/null; then
        echo "== going to sleep: stopping the app"
        WAITER=""
        kill -TERM "$APP"
        break
    fi
    sleep 1
done
wait "$APP"
echo "== exit status $?"
