package stage

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var systemParametersInfo = windows.NewLazySystemDLL("user32.dll").NewProc("SystemParametersInfoW")

func readReducedMotion() (bool, error) {
	var enabled int32 // Win32 BOOL is 32 bits, including on 64-bit Windows.
	const spiGetClientAreaAnimation = 0x1042
	ok, _, err := systemParametersInfo.Call(spiGetClientAreaAnimation, 0, uintptr(unsafe.Pointer(&enabled)), 0)
	if ok == 0 {
		return false, fmt.Errorf("read client-area animation preference: %w", err)
	}
	return enabled == 0, nil
}
