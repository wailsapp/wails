package stage

import (
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

const hasThreadCPU = true

var getThreadTimes = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetThreadTimes")

func threadCPU() time.Duration {
	var created, exited, kernel, user windows.Filetime
	result, _, err := getThreadTimes.Call(^uintptr(1), uintptr(unsafe.Pointer(&created)), uintptr(unsafe.Pointer(&exited)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if result == 0 {
		panic(err)
	}
	ticks := (uint64(kernel.HighDateTime)<<32 | uint64(kernel.LowDateTime)) + (uint64(user.HighDateTime)<<32 | uint64(user.LowDateTime))
	return time.Duration(ticks) * 100 * time.Nanosecond
}
