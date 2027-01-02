package appimage

import (
	"fmt"
	"strings"
)

// Launcher renders the Wails-owned AppRun for the primary executable.
func Launcher(binary string) []byte {
	return []byte(fmt.Sprintf(launcher, "'"+strings.ReplaceAll(binary, "'", "'\"'\"'")+"'"))
}

// launcher starts the application from $APPDIR/usr/lib, where the path relocateWebKitHelpers writes into the WebKit
// library resolves, and sets the environment AppImageKit's AppRun would. AppImageKit's AppRun changes directory to
// $APPDIR/usr instead, which cannot be made to work with WebKit's sandbox.
// WEBKIT_INJECTED_BUNDLE_PATH, which release builds honour, points WebKit at the
// bundled injected bundle: the path compiled into the library is the build
// machine's, missing on other distros and a different WebKit build on the same one.
// GTK_PATH, GDK_PIXBUF_MODULE_FILE and GTK_IM_MODULE_FILE point GTK at the bundled
// modules and loaders instead of the host's, which may need newer libraries than
// the bundled ones.
const launcher = `#!/bin/sh
set -e

APPDIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
OWD="${OWD:-$PWD}"
export OWD
usr="$APPDIR/usr"
export PATH="$usr/bin:$PATH"
export LD_LIBRARY_PATH="$usr/lib:$usr/lib/x86_64-linux-gnu:$usr/lib/aarch64-linux-gnu:$usr/lib64${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}"
export XDG_DATA_DIRS="$usr/share:${XDG_DATA_DIRS:-/usr/local/share:/usr/share}"
export GSETTINGS_SCHEMA_DIR="$usr/share/glib-2.0/schemas"
for bundle in "$usr"/lib*/webkit*gtk-*/injected-bundle/*.so "$usr"/lib*/*/webkit*gtk-*/injected-bundle/*.so; do
	if [ -e "$bundle" ]; then
		export WEBKIT_INJECTED_BUNDLE_PATH="${bundle%%/*}/"
		break
	fi
done
for gtk in "$usr"/lib/gtk-*.0; do
	if [ -d "$gtk" ]; then export GTK_PATH="$gtk"; break; fi
done
for cache in "$usr"/lib/gdk-pixbuf-2.0/*/loaders.cache; do
	if [ -f "$cache" ]; then export GDK_PIXBUF_MODULE_FILE="$cache"; break; fi
done
for cache in "$usr"/lib/gtk-3.0/*/immodules.cache; do
	if [ -f "$cache" ]; then export GTK_IM_MODULE_FILE="$cache"; break; fi
done
cd "$usr/lib"
exec "$usr/bin/"%s "$@"
`
