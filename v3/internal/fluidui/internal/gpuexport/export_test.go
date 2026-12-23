package gpuexport

import (
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func validOptions() Options {
	return Options{
		Width: 772, Height: 636, Scale: 1, Frames: 1, FPS: 30, TestOnlySoftware: true,
		RenderFrame: func(*fluidui.Renderer, int) error { return nil },
		FramePath:   func(int) string { return "frame.png" },
	}
}

func TestExportRequiresExplicitSoftwareBeforeGraphicsInitialization(t *testing.T) {
	options := validOptions()
	options.TestOnlySoftware = false
	evidence, err := Run(options)
	if err == nil || !strings.Contains(err.Error(), "hardware readback is disabled") {
		t.Fatalf("hardware export error = %v", err)
	}
	if evidence.Initialized || evidence.Readbacks != 0 || evidence.CompletedFrames != 0 {
		t.Fatalf("rejected export initialised graphics: %+v", evidence)
	}
}

func TestExportReadbackRequiresVerifiedSoftwareEvidence(t *testing.T) {
	for _, device := range []gpudevice.Info{
		{},
		{Verified: true, TestOnlySoftware: true},
		{Software: true, TestOnlySoftware: true},
		{Verified: true, Software: true},
	} {
		if _, err := readFramebuffer(nil, device); err == nil || !strings.Contains(err.Error(), "verified software device") {
			t.Fatalf("device %+v was allowed to access the framebuffer: %v", device, err)
		}
	}
	verified := gpudevice.Info{Verified: true, Software: true, TestOnlySoftware: true}
	if _, err := readFramebuffer(nil, verified); err == nil || !strings.Contains(err.Error(), "no framebuffer") {
		t.Fatalf("verified device did not reach target validation: %v", err)
	}
}

func TestExportRejectsInvalidTargetsAndSequences(t *testing.T) {
	if err := validOptions().validate(); err != nil {
		t.Fatal(err)
	}
	retina := validOptions()
	retina.Width, retina.Height, retina.Scale = 4096, 2160, 2
	if err := retina.validate(); err != nil {
		t.Fatalf("maximum Retina window rejected: %v", err)
	}
	for _, change := range []func(*Options){
		func(o *Options) { o.Width = 0 },
		func(o *Options) { o.Height = 2161 },
		func(o *Options) { o.Width = 4097 },
		func(o *Options) { o.Scale = math.NaN() },
		func(o *Options) { o.Scale = math.Inf(1) },
		func(o *Options) { o.Scale = .1 },
		func(o *Options) { o.Width, o.Height, o.Scale = 1, 1, .5 },
		func(o *Options) { o.Frames = 0 },
		func(o *Options) { o.Frames = 1801 },
		func(o *Options) { o.FPS = 61 },
		func(o *Options) { o.RenderFrame = nil },
		func(o *Options) { o.FramePath = nil },
	} {
		options := validOptions()
		change(&options)
		if err := options.validate(); err == nil {
			t.Errorf("invalid export options accepted: %+v", options)
		}
	}
}
