//go:build windows || darwin || android || (linux && !android)

package gpu

import "github.com/wailsapp/wails/v3/internal/fluidui/gpu/internal/ui"

// Host owns the native window and event loop. Hosted rendering creates
// no GLFW window. This experimental API supports one GPU session per process.
type Host = ui.Host
type HostFrame = ui.HostFrame
type HostInput = ui.HostInput
