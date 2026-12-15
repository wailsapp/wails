#!/bin/bash
set -eu
/usr/libexec/at-spi-bus-launcher --launch-immediately > "$FLUIDUI_TAB_OUTPUT/$FLUIDUI_TAB_METHOD-atspi.log" 2>&1 &
/usr/libexec/at-spi2-registryd > "$FLUIDUI_TAB_OUTPUT/$FLUIDUI_TAB_METHOD-registry.log" 2>&1 &
for ((attempt = 0; attempt < 100; attempt++)); do
    if busctl --user call org.kde.KWin /KWin org.kde.KWin supportInformation \
        > "$FLUIDUI_TAB_OUTPUT/$FLUIDUI_TAB_METHOD-support.txt" 2>/dev/null; then
        exec /usr/bin/python3 "$FLUIDUI_TAB_SCRIPT/drag.py" "$FLUIDUI_TAB_METHOD" "$FLUIDUI_TAB_FIXTURE" "$FLUIDUI_TAB_OUTPUT" "$FLUIDUI_TAB_HELPER"
    fi
    sleep .1
done
echo 'Private KWin did not become ready within ten seconds' >&2
exit 1
