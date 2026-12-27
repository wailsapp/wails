package stage

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// flushNativeGPU makes Ebitengine run every GPU command queued so far.
//
// The native tests all run inside one Ebitengine Update (see TestMain), so no
// frame ever ends, and Ebitengine runs queued commands only at the end of a
// frame or when pixels are read back. A test that draws frames without reading
// pixels (the carousel tests check geometry only) leaves all of its GPU work
// queued, and the next test to read pixels pays for it: a cold-frame
// test took 115–193 s after the carousel tests and 0.5 s alone. Apps are not
// affected: Ebitengine ends a frame, and runs its commands, after every Draw.
//
// The probe is filled first because Ebitengine answers a read of an image that
// was never drawn with zeros, without running the queue.
func flushNativeGPU() {
	probe := gpu.NewImage(1, 1)
	probe.Fill(color.NRGBA{R: 1, A: 255})
	probe.ReadPixels(make([]byte, 4))
	probe.Deallocate()
}
