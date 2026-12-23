#!/bin/bash
set -eu
if [ "$#" -ne 4 ]; then
    echo 'usage: isolated.sh ei|xtest FIXTURE OUTPUT_DIRECTORY EI_HELPER' >&2
    exit 2
fi
script=$(cd -- "$(dirname -- "$0")" && pwd)
export FLUIDUI_TAB_METHOD="$1" FLUIDUI_TAB_FIXTURE="$2" FLUIDUI_TAB_OUTPUT="$3" FLUIDUI_TAB_HELPER="$4" FLUIDUI_TAB_SCRIPT="$script"
mkdir -p -- "$FLUIDUI_TAB_OUTPUT"
runtime=$(mktemp -d /tmp/fluidui-border-runtime.XXXXXX)
cleanup() {
    if mountpoint -q "$runtime/doc"; then
        if ! fusermount3 -u "$runtime/doc" 2> "$runtime/unmount.log" && mountpoint -q "$runtime/doc"; then
            cat "$runtime/unmount.log" >&2
            return
        fi
    fi
    rm -rf -- "$runtime"
}
trap cleanup EXIT
mkdir "$runtime/config" "$runtime/cache" "$runtime/data" "$runtime/state"
env -u DISPLAY -u WAYLAND_DISPLAY -u SESSION_MANAGER \
    XDG_RUNTIME_DIR="$runtime" XDG_CONFIG_HOME="$runtime/config" \
    XDG_CACHE_HOME="$runtime/cache" XDG_DATA_HOME="$runtime/data" XDG_STATE_HOME="$runtime/state" \
    XDG_CURRENT_DESKTOP=FluidUIProbe GTK_USE_PORTAL=0 QT_IM_MODULE=compose \
    GTK_IM_MODULE=gtk-im-context-simple QT_QPA_PLATFORM=offscreen \
    dbus-run-session -- kwin_wayland --virtual --width 2560 --height 1440 --xwayland \
    --socket fluidui-border --no-lockscreen --no-global-shortcuts --no-kactivities \
    --inputmethod /usr/bin/false --exit-with-session "$script/session.sh" \
    > "$FLUIDUI_TAB_OUTPUT/$FLUIDUI_TAB_METHOD-compositor.log" 2>&1
