//go:build linux && (cgo || purego || fluidui) && !gtk3 && !android && !server

package wailsui

import "os"

// A FluidUI window draws with OpenGL, and GTK puts the picture on screen with its own
// renderer. Recent GTK picks its Vulkan renderer, and with NVIDIA's driver that renderer
// brings each OpenGL frame across at a cost that grows with the window: a FluidUI window
// of 1440x900 drawing 6 ms frames ran at 31-34 frames a second on Wayland, and at 60
// with GTK's OpenGL renderer, which takes the picture as it is. So with that driver,
// FluidUI programs ask GTK for its OpenGL renderer, before GTK starts. GSK_RENDERER set
// by the person running the program is kept.
func init() {
	configureGTKRenderer(nvidiaDriver())
}

func configureGTKRenderer(nvidia bool) {
	if renderer := gskRenderer(os.Getenv("GSK_RENDERER"), nvidia); renderer != "" {
		_ = os.Setenv("GSK_RENDERER", renderer)
		// Even with the GL renderer GDK can initialise a second graphics
		// stack for Vulkan interop. Both sides of this window use GL.
		if _, set := os.LookupEnv("GDK_DISABLE"); !set {
			_ = os.Setenv("GDK_DISABLE", "vulkan")
		}
	}
}

// gskRenderer is the renderer to ask GTK for, given the one already asked for and
// whether NVIDIA's driver is loaded, or "" to leave GTK to choose.
func gskRenderer(asked string, nvidia bool) string {
	if asked != "" || !nvidia {
		return ""
	}
	return "gl"
}

// nvidiaDriver reports whether NVIDIA's own driver is loaded, open kernel module or not.
func nvidiaDriver() bool {
	_, err := os.Stat("/proc/driver/nvidia/version")
	return err == nil
}
