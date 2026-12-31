//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import (
	"os"
	"testing"
)

func TestGTKGLDefaultAvoidsVulkanAndRespectsOverrides(t *testing.T) {
	t.Setenv("GSK_RENDERER", "")
	t.Setenv("GDK_DISABLE", "dmabuf")
	configureGTKRenderer(true)
	if os.Getenv("GDK_DISABLE") != "dmabuf" {
		t.Fatal("overwrote the user's GDK settings")
	}
	if err := os.Unsetenv("GDK_DISABLE"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GSK_RENDERER", "vulkan")
	configureGTKRenderer(true)
	if _, set := os.LookupEnv("GDK_DISABLE"); set {
		t.Fatal("disabled the renderer requested by the user")
	}
	t.Setenv("GSK_RENDERER", "")
	configureGTKRenderer(true)
	if os.Getenv("GSK_RENDERER") != "gl" || os.Getenv("GDK_DISABLE") != "vulkan" {
		t.Fatal("default OpenGL window still initialises Vulkan")
	}
}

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
