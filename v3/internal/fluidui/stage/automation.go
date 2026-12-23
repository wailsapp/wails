package stage

import (
	"fmt"
	"image"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// AppAutomation is implemented by automation.Session. The adapter keeps this
// interface independent of MCP transports, so apps need not import the server.
// All methods run on the app's update/render goroutine.
type AppAutomation interface {
	Update(*fluidui.UI) bool
	NeedsFrame(time.Time) bool
	Capture(*image.RGBA, time.Time)
	CaptureFailed(error)
}

// PhysicalInputGate is optional. Automation implementations use it while a
// synthetic pointer or key sequence is active so host input cannot interleave
// with that sequence. Merely enabling automation must not disable native input.
type PhysicalInputGate interface {
	BlocksPhysicalInput() bool
}

// PointerOwner is optional. An automation that says yes has the pointer to itself: the
// real one, which may be resting anywhere over the window, moves and presses nothing, so
// that a run sees only what it did. Anything else keeps working, keys included.
type PointerOwner interface {
	OwnsPointer() bool
}

// pointerOwned reports whether the real pointer is to be left out.
func (g *Stage) pointerOwned() bool {
	owner, ok := g.Automation.(PointerOwner)
	return ok && owner.OwnsPointer()
}

// FrameRecorder is optional. An automation that has it hears of each frame drawn:
// when, whether it repainted all of the interface or part of it, and the CPU time
// drawing took.
type FrameRecorder interface {
	FrameDrawn(at time.Time, repainted, partial bool, cpu time.Duration)
}

func (g *Stage) recordAutomationFrame(repainted, partial bool, took time.Duration) {
	if recorder, ok := g.Automation.(FrameRecorder); ok {
		recorder.FrameDrawn(time.Now(), repainted, partial, took)
	}
}

// AutomationOverlay is optional; input presenters paint after the widget tree
// and before submission/capture. The overlay never participates in hit testing.
type AutomationOverlay interface {
	DrawOverlay(*fluidui.Renderer, *fluidui.UI)
}

func (g *Stage) drawAutomationOverlay() {
	if painter, ok := g.Automation.(AutomationOverlay); ok {
		painter.DrawOverlay(g.Renderer, g.UI)
	}
}

func (g *Stage) updateAutomation() bool {
	if g.Automation == nil {
		return false
	}
	g.UI.Viewport = fluidui.Rect{W: float64(g.Width), H: float64(g.Height)}
	g.stepScroll(time.Now())
	g.UI.StepTextSelection(g.inputDelta.Seconds())
	if g.Automation.Update(g.UI) {
		g.Invalidate()
	}
	gate, ok := g.Automation.(PhysicalInputGate)
	return ok && gate.BlocksPhysicalInput()
}

func (g *Stage) captureAutomationFrame() {
	if g.Automation == nil || g.texture == nil {
		return
	}
	now := time.Now()
	if !g.Automation.NeedsFrame(now) {
		return
	}
	b := g.texture.Bounds()
	if b.Dx() > 8192 || b.Dy() > 8192 || int64(b.Dx())*int64(b.Dy()) > 16_000_000 {
		g.Automation.CaptureFailed(fmt.Errorf("capture exceeds 8192 pixels per side or 16 megapixels; reduce window size or render scale"))
		return
	}
	pixels := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	g.texture.ReadPixels(pixels.Pix)
	g.Automation.Capture(pixels, now)
}
