//go:build darwin && !ios

package media

import (
	"fmt"
	"runtime"
	"structs"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type cmTime struct {
	_         structs.HostLayout
	Value     int64
	Timescale int32
	Flags     uint32
	Epoch     int64
}

func nativeTime(d time.Duration) cmTime {
	return cmTime{Value: int64(d), Timescale: 1000000000, Flags: 1}
}

func (t cmTime) duration() time.Duration {
	if t.Flags&1 == 0 || t.Flags&28 != 0 || t.Timescale <= 0 || t.Value < 0 {
		return 0
	}
	seconds := float64(t.Value) / float64(t.Timescale)
	if seconds >= float64(int64(^uint64(0)>>1))/float64(time.Second) {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

type videoAPI struct {
	release        func(uintptr)
	lock           func(uintptr, uint64) int32
	unlock         func(uintptr, uint64) int32
	width          func(uintptr) uintptr
	height         func(uintptr) uintptr
	stride         func(uintptr) uintptr
	format         func(uintptr) uint32
	base           func(uintptr) unsafe.Pointer
	hostClock      func() uintptr
	clockTime      func(uintptr) cmTime
	pixelFormatKey objc.ID
}

var loadVideoAPI = sync.OnceValues(func() (*videoAPI, error) {
	libs := make(map[string]uintptr)
	for _, name := range []string{"Foundation", "AVFoundation", "CoreVideo", "CoreMedia"} {
		handle, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", name, err)
		}
		libs[name] = handle // Frameworks remain loaded for the process lifetime.
	}
	api := &videoAPI{}
	for _, entry := range []struct {
		library, symbol string
		function        any
	}{
		{"CoreVideo", "CVBufferRelease", &api.release},
		{"CoreVideo", "CVPixelBufferLockBaseAddress", &api.lock},
		{"CoreVideo", "CVPixelBufferUnlockBaseAddress", &api.unlock},
		{"CoreVideo", "CVPixelBufferGetWidth", &api.width},
		{"CoreVideo", "CVPixelBufferGetHeight", &api.height},
		{"CoreVideo", "CVPixelBufferGetBytesPerRow", &api.stride},
		{"CoreVideo", "CVPixelBufferGetPixelFormatType", &api.format},
		{"CoreVideo", "CVPixelBufferGetBaseAddress", &api.base},
		{"CoreMedia", "CMClockGetHostTimeClock", &api.hostClock},
		{"CoreMedia", "CMClockGetTime", &api.clockTime},
	} {
		address, err := purego.Dlsym(libs[entry.library], entry.symbol)
		if err != nil {
			return nil, err
		}
		purego.RegisterFunc(entry.function, address)
	}
	address, err := nativeData(libs["CoreVideo"], "kCVPixelBufferPixelFormatTypeKey")
	if err != nil {
		return nil, err
	}
	api.pixelFormatKey = *(*objc.ID)(address)
	return api, nil
})

// Bind dlsym with a pointer return for data exports. Keeping the native address
// as a pointer avoids a Go uintptr-to-pointer conversion across statements.
func nativeData(handle uintptr, symbol string) (unsafe.Pointer, error) {
	address, err := purego.Dlsym(purego.RTLD_DEFAULT, "dlsym")
	if err != nil {
		return nil, err
	}
	var lookup func(uintptr, string) unsafe.Pointer
	purego.RegisterFunc(&lookup, address)
	pointer := lookup(handle, symbol)
	if pointer == nil {
		return nil, fmt.Errorf("native data symbol %q is unavailable", symbol)
	}
	return pointer, nil
}

func selector(name string) objc.SEL { return objc.RegisterName(name) }
func class(name string) objc.ID     { return objc.ID(objc.GetClass(name)) }
func pool() func() {
	runtime.LockOSThread()
	p := class("NSAutoreleasePool").Send(selector("new"))
	return func() { p.Send(selector("drain")); runtime.UnlockOSThread() }
}

func nsString(s string) objc.ID {
	return class("NSString").Send(selector("stringWithUTF8String:"), s)
}

func nativeError(object objc.ID) error {
	err := object.Send(selector("error"))
	if err == 0 {
		return fmt.Errorf("native video playback failed")
	}
	description := err.Send(selector("localizedDescription"))
	return fmt.Errorf("video: %s", objc.Send[string](description, selector("UTF8String")))
}
