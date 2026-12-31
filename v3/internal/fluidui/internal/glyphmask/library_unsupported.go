//go:build !linux && !darwin && !windows

package glyphmask

type cLong = int
type cULong = uint

func openLibrary() (uintptr, error)                  { return 0, ErrUnavailable }
func librarySymbol(uintptr, string) (uintptr, error) { return 0, ErrUnavailable }
func closeLibrary(uintptr)                           {}
func registerFunc(any, uintptr)                      { panic("FreeType is unavailable on this platform") }
