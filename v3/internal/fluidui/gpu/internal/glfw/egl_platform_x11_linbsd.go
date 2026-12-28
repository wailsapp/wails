//go:build (freebsd || linux || netbsd) && !android

package glfw

import (
	"fmt"
	"strings"

	"github.com/ebitengine/purego"
)

const eglPlatformX11 = 0x31D5
const eglPlatformX11Screen = 0x31D6

func createEGLX11Display() (uintptr, error) {
	egl := &_glfw.platformContext.egl
	if err := requireEGLX11Extensions(goString(egl.QueryString(_EGL_NO_DISPLAY, _EGL_EXTENSIONS))); err != nil {
		return 0, err
	}
	getDisplay := egl.GetProcAddress("eglGetPlatformDisplayEXT")
	createSurface := egl.GetProcAddress("eglCreatePlatformWindowSurfaceEXT")
	if getDisplay == 0 || createSurface == 0 {
		return 0, fmt.Errorf("glfw: egl: explicit X11 platform entry points unavailable: %w", APIUnavailable)
	}
	purego.RegisterFunc(&egl.GetPlatformDisplay, getDisplay)
	purego.RegisterFunc(&egl.CreatePlatformWindowSurface, createSurface)
	return eglX11Display(egl.GetPlatformDisplay, _glfw.platformWindow.display, int32(_glfw.platformWindow.screen)), nil
}

func requireEGLX11Extensions(extensions string) error {
	hasBase, hasX11 := false, false
	for _, extension := range strings.Fields(extensions) {
		hasBase = hasBase || extension == "EGL_EXT_platform_base"
		hasX11 = hasX11 || extension == "EGL_EXT_platform_x11"
	}
	if !hasBase || !hasX11 {
		return fmt.Errorf("glfw: egl: explicit EGL_EXT_platform_base and EGL_EXT_platform_x11 required; platform autodetection disabled: %w", APIUnavailable)
	}
	return nil
}

func eglX11Display(getDisplay func(uint32, uintptr, *int32) uintptr, display uintptr, screen int32) uintptr {
	// Pass the existing Xlib Display pointer and screen explicitly. In particular,
	// never reinterpret it as a Wayland display based on process environment.
	attributes := [...]int32{eglPlatformX11Screen, screen, _EGL_NONE}
	return getDisplay(eglPlatformX11, display, &attributes[0])
}
