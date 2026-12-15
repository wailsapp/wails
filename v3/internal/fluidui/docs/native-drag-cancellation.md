# Native tab-drag Escape cancellation

Escape cancellation remains unverified for KWin/Xwayland (`agui-vzn`). The
2026-11-01 investigation reproduced a missing cancellation callback in both
FluidUI and a plain GTK4 drag source. No application workaround was installed.
Native Wayland acceptance from the earlier window-transfer work is separate.

## What was exercised

A disposable KWin 6.7.5 session ran its own Xwayland, D-Bus and configuration
with GTK 4.22.5, Qt 6.11.2 and NVIDIA OpenGL. It never used the user's display,
keyboard grabs, global key polling or personal windows. The maintained
`wailsui/cmd/tabcancelcheck` fixture mounts the actual workspace and native window
manager. It records native drag start/end, cancellation, detached-window creation,
layout equality and retained text.

The driver requests keyboard and pointer capabilities from KWin's EIS service,
waits for resumed devices, then sends Linux `KEY_ESC` down/up events. KWin maps
capability bits 1 and 2 to keyboard and pointer respectively.
[Source: KWin EIS backend](https://github.com/KDE/kwin/blob/master/src/plugins/eis/eisbackend.cpp).

Normal Escape reached GTK and the toolkit before each drag. After native drag
start, both XTest and compositor-level libei Escape failed to produce a native
cancel/end callback within three seconds. The keyboard remained resumed. A
plain GTK4 `GtkDragSource` with string content reproduced the failure, so neither
FluidUI's private token type nor GPU rendering is necessary to reproduce it.
This does not identify KWin alone as the cause or prove physical-keyboard behavior.

The focused 1×1 InputOnly X window belonged to the same X client as the fixture;
the earlier attribution to a KWin-owned window was incorrect. A diagnostic
resolved both that window and the drag IPC window through public
`gdk_x11_surface_lookup_for_display`. Both supported the `GdkSurface::event`
signal. Scoped callbacks received non-key events but no Escape, so this public
routing option did not repair cancellation. The diagnostic patch is retained as
evidence and is not applied to production.

The driver preserves failures before releasing the pointer for cleanup. An end
callback caused by cleanup is not counted as successful Escape cancellation.
The fixture's retained content remained intact while the unsuccessful drag was
pending. All owned processes exited afterward.

## Reproduce

Requirements: GTK4/Wails native build dependencies, KWin with its virtual backend
and EIS plugin, Xwayland, libei development headers/library, xdotool, Python D-Bus,
Python Xlib and PyGObject GTK4. No installed desktop settings are changed.

From `fluidui/wailsui`, build the fixture:

```sh
go build -o /tmp/fluidui-tabcancel ./cmd/tabcancelcheck
```

From the repository root, build the small input helper and run the isolated
comparison. Supply absolute paths for the fixture, output directory and helper:

```sh
cc -O2 fluidui/scripts/linux-tab-cancel/input_ei.c \
  $(pkg-config --cflags --libs libei-1.0) -o /tmp/fluidui-tab-input

fluidui/scripts/linux-tab-cancel/isolated.sh ei \
  /tmp/fluidui-tabcancel /tmp/fluidui-tab-ei /tmp/fluidui-tab-input

fluidui/scripts/linux-tab-cancel/isolated.sh xtest \
  /tmp/fluidui-tabcancel /tmp/fluidui-tab-xtest /tmp/fluidui-tab-input
```

To isolate the standard GTK control, pass the absolute path to
`scripts/linux-tab-cancel/plain_gtk.py` as the fixture. A nonzero exit and
`passed: false` record a failure; assertions are not retried or relaxed. Keep
separate output directories so later trials do not overwrite earlier failures.

Reports, native logs and the optional public-event diagnostic patch are retained
in `artifacts/native-tab-cancel`. The remaining prerequisite is a supported
GTK/Xwayland/compositor path that delivers cancellation to the native source.
The bead stays open; no external issue or message was sent.
