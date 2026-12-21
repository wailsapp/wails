//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import "testing"

func TestGTKIsAskedForItsOpenGLRendererOnlyWithNVIDIA(t *testing.T) {
	for _, c := range []struct {
		asked  string
		nvidia bool
		want   string
	}{
		{"", true, "gl"},
		{"", false, ""},
		{"vulkan", true, ""}, // the person's own choice stands
		{"cairo", false, ""},
	} {
		if got := gskRenderer(c.asked, c.nvidia); got != c.want {
			t.Errorf("asked %q, NVIDIA %v: %q, want %q", c.asked, c.nvidia, got, c.want)
		}
	}
}
