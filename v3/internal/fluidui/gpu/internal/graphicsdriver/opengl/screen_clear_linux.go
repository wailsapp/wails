//go:build linux && !android

package opengl

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

const nativeBackbufferClear = true

var clearColorAPI struct {
	sync.Once
	set func(float32, float32, float32, float32)
	err error
}

func nativeClearColor(r, g, b, a float32) error {
	clearColorAPI.Do(func() {
		for _, name := range []string{"libGL.so.1", "libGLESv2.so.2"} {
			handle, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_LOCAL)
			if err != nil {
				continue
			}
			if registerDrawableFunction(handle, "glClearColor", &clearColorAPI.set) {
				// Keep the library loaded while its graphics-thread function is used.
				return
			}
			purego.Dlclose(handle)
		}
		clearColorAPI.err = fmt.Errorf("opengl: cannot load glClearColor for native backbuffer clearing")
	})
	if clearColorAPI.err != nil {
		return clearColorAPI.err
	}
	clearColorAPI.set(r, g, b, a)
	return nil
}
