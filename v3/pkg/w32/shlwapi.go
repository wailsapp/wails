//go:build windows

package w32

import (
	"unsafe"
)

var (
	modshlwapi = lazyDLL{name: "shlwapi.dll"}

	procSHCreateMemStream = lazyProc{dll: &modshlwapi, name: "SHCreateMemStream"}
)

func SHCreateMemStream(data []byte) (uintptr, error) {
	ret, _, err := procSHCreateMemStream.Call(
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
	)
	if ret == 0 {
		return 0, err
	}

	return ret, nil
}
