//go:build linux && !android

package opengl

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/glfw"
)

// Keep GPU work asynchronous between submission and the EGL buffer swap.
// The pre-swap drawable check rejects stale-size frames, and EGL preserves GL
// command order when presenting. Waiting for full GPU idle on every frame
// serialized vertical resizing and produced long frame intervals.
const nativeFrameSync = false

var drawableAPI struct {
	sync.Once
	eglDisplay func() uintptr
	eglSurface func(int32) uintptr
	eglQuery   func(uintptr, uintptr, int32, *int32) uint32
	glDisplay  func() uintptr
	glDrawable func() uintptr
	glQuery    func(uintptr, uintptr, int32, *uint32)
}

func registerDrawableFunction(library uintptr, name string, destination any) bool {
	address, err := purego.Dlsym(library, name)
	if err != nil {
		return false
	}
	purego.RegisterFunc(destination, address)
	return true
}

func loadDrawableAPI() {
	if h, err := purego.Dlopen("libEGL.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL); err == nil {
		if registerDrawableFunction(h, "eglGetCurrentDisplay", &drawableAPI.eglDisplay) &&
			registerDrawableFunction(h, "eglGetCurrentSurface", &drawableAPI.eglSurface) &&
			registerDrawableFunction(h, "eglQuerySurface", &drawableAPI.eglQuery) {
			// Function pointers remain valid for the lifetime of the process.
		} else {
			drawableAPI.eglDisplay = nil
			purego.Dlclose(h)
		}
	}
	if h, err := purego.Dlopen("libGL.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL); err == nil {
		if registerDrawableFunction(h, "glXGetCurrentDisplay", &drawableAPI.glDisplay) &&
			registerDrawableFunction(h, "glXGetCurrentDrawable", &drawableAPI.glDrawable) &&
			registerDrawableFunction(h, "glXQueryDrawable", &drawableAPI.glQuery) {
			// Function pointers remain valid for the lifetime of the process.
		} else {
			drawableAPI.glDisplay = nil
			purego.Dlclose(h)
		}
	}
}

// Called on the graphics thread with the current context. Read both extents
// before drawing and again before presenting to reject a resized backbuffer.
func nativeDrawableSize(fallbackWidth, fallbackHeight int) (width, height int) {
	defer func() { glfw.TraceDrawableSize(fallbackWidth, fallbackHeight, width, height) }()
	drawableAPI.Do(loadDrawableAPI)
	if drawableAPI.eglDisplay != nil {
		display, surface := drawableAPI.eglDisplay(), drawableAPI.eglSurface(0x3059) // EGL_DRAW.
		var w, h int32
		if display != 0 && surface != 0 &&
			drawableAPI.eglQuery(display, surface, 0x3057, &w) != 0 && // EGL_WIDTH.
			drawableAPI.eglQuery(display, surface, 0x3056, &h) != 0 && w > 0 && h > 0 {
			return int(w), int(h)
		}
	}
	if drawableAPI.glDisplay != nil {
		display, surface := drawableAPI.glDisplay(), drawableAPI.glDrawable()
		var w, h uint32
		if display != 0 && surface != 0 {
			drawableAPI.glQuery(display, surface, 0x801D, &w) // GLX_WIDTH.
			drawableAPI.glQuery(display, surface, 0x801E, &h) // GLX_HEIGHT.
			if w > 0 && w <= 1<<31-1 && h > 0 && h <= 1<<31-1 {
				return int(w), int(h)
			}
		}
	}
	return fallbackWidth, fallbackHeight
}

func nativeDrawableHeight(fallback int) int {
	_, height := nativeDrawableSize(1, fallback)
	return height
}

func nativeTraceSkippedPresent(width, height, actualWidth, actualHeight int) {
	glfw.TraceSkippedPresent(width, height, actualWidth, actualHeight)
}
