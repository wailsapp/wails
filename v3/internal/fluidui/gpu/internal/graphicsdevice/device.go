// This file is installed by fluidui's pinned Ebitengine preparation script.
package graphicsdevice

import "sync/atomic"

// Info describes the device created by the renderer, not a requested adapter.
type Info struct {
	API         string
	Description string
	Vendor      string
	VendorID    uint32
	DeviceID    uint32
	Software    bool
	Known       bool
}

var current atomic.Pointer[Info]

// Set publishes an immutable snapshot from the graphics initialization thread.
func Set(info Info) { current.Store(&info) }

func Read() Info {
	if info := current.Load(); info != nil {
		return *info
	}
	return Info{}
}
