package ui

// X11's GLFW window and framebuffer dimensions are the same pixel dimensions.
// Reusing the framebuffer snapshot avoids a second XGetWindowAttributes request
// observing a newer resize and producing a spurious letterbox scale/offset.
// Other platforms can have different window/framebuffer coordinate units.
func layoutWindowSize(goos string, framebufferWidth, framebufferHeight int, readWindow func() (int, int, error)) (int, int, error) {
	if goos == "linux" {
		return framebufferWidth, framebufferHeight, nil
	}
	return readWindow()
}
