//go:build (freebsd || linux || netbsd) && !android

package ui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/glfw"
)

func TestOpenGLContextDiagnosticSelection(t *testing.T) {
	for _, test := range []struct {
		goos, value    string
		api            int
		explicit, fail bool
	}{
		{"linux", "", 0, false, false},
		{"linux", "egl", glfw.EGLContextAPI, true, false},
		{"linux", "glx", glfw.NativeContextAPI, true, false},
		{"linux", "auto", 0, false, true},
		{"linux", "gles", 0, false, true},
		{"freebsd", "", 0, false, false},
		{"freebsd", "egl", 0, false, true},
	} {
		api, explicit, err := openGLContextAPI(test.goos, test.value)
		if api != test.api || explicit != test.explicit || (err != nil) != test.fail {
			t.Errorf("%s/%q: api=%d explicit=%t err=%v", test.goos, test.value, api, explicit, err)
		}
	}
}
