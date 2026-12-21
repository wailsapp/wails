// Package window puts toolkit content in Wails windows. It is the only place
// where package ui meets pkg/application.
//
// A window comes from app.Window.NewFluidUIWindow, as it does in any Wails application,
// and Content is what it shows. NewWindow and View are the layer beneath, for this
// module's hosts.
//
// NewWindow hosts a retained View in a Wails-owned GTK4 OpenGL window on Linux,
// Metal window on macOS, or Direct3D window on Windows. Multiple native windows
// share the host lifecycle. UI callbacks
// and View.Update run on the render thread (GTK main thread on Linux, a worker
// on macOS and Windows); enqueue external work instead of mutating widgets from service/event
// goroutines. Native IME and accessibility support
// retain the limitations documented by fluidui/wailsui.
package window
