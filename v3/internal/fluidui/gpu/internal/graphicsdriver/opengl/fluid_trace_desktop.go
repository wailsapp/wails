//go:build !android && !ios

package opengl

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/glfw"

func traceNativeFrameSync() func() { return glfw.TraceNativeFrameSync() }
