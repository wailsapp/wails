//go:build linux || darwin

package glyphmask

import (
	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/nativelib"
)

// C long follows the pointer width on the supported Unix targets.
type cLong = int
type cULong = uint

func openLibrary() (uintptr, error) {
	return nativelib.Open("libfreetype.so.6", "libfreetype.6.dylib", purego.RTLD_NOW|purego.RTLD_LOCAL)
}
func librarySymbol(handle uintptr, name string) (uintptr, error) { return purego.Dlsym(handle, name) }
func closeLibrary(handle uintptr)                                { _ = purego.Dlclose(handle) }
