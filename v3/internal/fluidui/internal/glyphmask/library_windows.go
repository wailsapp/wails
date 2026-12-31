package glyphmask

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/dll"
	"golang.org/x/sys/windows"
)

// Windows keeps C long at 32 bits, including on 64-bit targets.
type cLong = int32
type cULong = uint32

func openLibrary() (uintptr, error) {
	handle, err := dll.Load("libfreetype-6.dll")
	return uintptr(handle), err
}
func librarySymbol(handle uintptr, name string) (uintptr, error) {
	return windows.GetProcAddress(windows.Handle(handle), name)
}
func closeLibrary(handle uintptr) { _ = windows.FreeLibrary(windows.Handle(handle)) }
