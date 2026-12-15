//go:build linux || darwin

package skia

import (
	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/nativelib"
)

const LibraryName = "libskia.so"

func openLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
}

func openHarfbuzzLibrary() (uintptr, error) {
	return nativelib.Open("libharfbuzz.so.0", "libharfbuzz.0.dylib", purego.RTLD_NOW|purego.RTLD_LOCAL)
}

func librarySymbol(handle uintptr, name string) (uintptr, error) {
	return purego.Dlsym(handle, name)
}

func closeLibrary(handle uintptr) { _ = purego.Dlclose(handle) }
