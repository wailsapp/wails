package stage

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type captureProbe struct {
	want  bool
	frame *image.RGBA
	err   error
}

type inputGateProbe struct{ active bool }

func (*inputGateProbe) Update(*fluidui.UI) bool        { return false }
func (*inputGateProbe) NeedsFrame(time.Time) bool      { return false }
func (*inputGateProbe) Capture(*image.RGBA, time.Time) {}
func (*inputGateProbe) CaptureFailed(error)            {}
func (p *inputGateProbe) BlocksPhysicalInput() bool    { return p.active }

func TestAutomationBlocksNativeInputOnlyDuringSyntheticInput(t *testing.T) {
	probe := &inputGateProbe{}
	g := &Stage{UI: fluidui.NewUI(), Width: 100, Height: 100, Automation: probe}
	if g.updateAutomation() {
		t.Fatal("idle automation blocked native input")
	}
	probe.active = true
	if !g.updateAutomation() {
		t.Fatal("active synthetic input did not block native input")
	}
}

func (*captureProbe) Update(*fluidui.UI) bool                { return false }
func (p *captureProbe) NeedsFrame(time.Time) bool            { return p.want }
func (p *captureProbe) Capture(img *image.RGBA, _ time.Time) { p.frame = img; p.want = false }
func (p *captureProbe) CaptureFailed(err error)              { p.err = err; p.want = false }

func TestAutomationCapturePreservesRetinaAndIsDemandDriven(t *testing.T) {
	// Use the same native context gate as the other GPU pixel tests.
	backend := glassTestBackend(t, 4, 4, 2)
	_ = backend
	source := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range 16 {
		source.Pix[4*i+i%2] = 255
		source.Pix[4*i+3] = 255
	}
	texture := gpu.NewImageFromImage(source)
	defer texture.Deallocate()
	probe := &captureProbe{}
	g := &Stage{Width: 2, Height: 2, Automation: probe, frameState: frameState{texture: texture}}
	g.captureAutomationFrame()
	if probe.frame != nil {
		t.Fatal("idle automation copied a frame")
	}
	probe.want = true
	g.captureAutomationFrame()
	if probe.err != nil || probe.frame == nil || probe.frame.Bounds() != source.Bounds() || !bytes.Equal(probe.frame.Pix, source.Pix) {
		t.Fatalf("Retina capture lost physical pixels: frame=%v error=%v", probe.frame, probe.err)
	}
}
