package skia

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/dll"
	"golang.org/x/sys/windows"
)

const LibraryName = "skia.dll"

func openLibrary(path string) (uintptr, error) {
	h, err := dll.Load(path)
	return uintptr(h), err
}

func openHarfbuzzLibrary() (uintptr, error) { return openLibrary("libharfbuzz-0.dll") }

func librarySymbol(handle uintptr, name string) (uintptr, error) {
	return windows.GetProcAddress(windows.Handle(handle), name)
}

func closeLibrary(handle uintptr) { _ = windows.FreeLibrary(windows.Handle(handle)) }
