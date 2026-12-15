//go:build (freebsd || linux || netbsd) && !android

package ui

import (
	"fmt"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/glfw"
)

// This diagnostic chooses an existing native context path. It leaves the
// OpenGL/OpenGL ES client API, context version, device policy, and vsync intact.
func (u *glfwBackend) setOpenGLWindowHints() error {
	api, explicit, err := openGLContextAPI(runtime.GOOS, os.Getenv("FLUIDUI_OPENGL_CONTEXT"))
	if err != nil {
		return err
	}
	if err := u.setDefaultOpenGLWindowHints(); err != nil {
		return err
	}
	if explicit {
		return glfw.WindowHint(glfw.ContextCreationAPI, api)
	}
	return nil
}

func openGLContextAPI(goos, requested string) (int, bool, error) {
	if requested == "" {
		return 0, false, nil
	}
	if goos != "linux" {
		return 0, false, fmt.Errorf("FLUIDUI_OPENGL_CONTEXT is a Linux-only diagnostic")
	}
	switch requested {
	case "egl":
		return glfw.EGLContextAPI, true, nil
	case "glx":
		return glfw.NativeContextAPI, true, nil
	default:
		return 0, false, fmt.Errorf("FLUIDUI_OPENGL_CONTEXT must be egl or glx; got %q", requested)
	}
}
