//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSwitchPaintsReferenceTrackAndKnobColors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		for _, checked := range []bool{false, true} {
			name := tc.name + "/off"
			if checked {
				name = tc.name + "/on"
			}
			t.Run(name, func(t *testing.T) {
				gpu, _ := paintSwitchForTest(t, tc.theme, checked, false, false, nil)
				if len(gpu.fills) != 2 {
					t.Fatalf("fills = %#v, want a track and a knob", gpu.fills)
				}
				track := gpu.fills[0]
				knob := gpu.fills[1]
				wantTrack := tc.theme.Muted
				if checked {
					wantTrack = switchOnInk(tc.theme)
				}
				if track.ink != wantTrack {
					t.Fatalf("track = %v, want %v", track.ink, wantTrack)
				}
				if track.bounds != (fluidui.Rect{W: SwitchWidth, H: SwitchHeight}) || track.radius != SwitchHeight/2 {
					t.Fatalf("track = %+v, want a 40 × 24 pill", track.bounds)
				}
				if knob.ink != switchKnobInk(tc.theme) {
					t.Fatalf("knob = %v, want %v", knob.ink, switchKnobInk(tc.theme))
				}
				if knob.bounds.W != SwitchKnobSize || knob.bounds.H != SwitchKnobSize || knob.radius != SwitchKnobSize/2 {
					t.Fatalf("knob = %+v, want a 20 px circle", knob.bounds)
				}
				wantX := float64(SwitchKnobInset)
				if checked {
					wantX = SwitchWidth - SwitchKnobInset - SwitchKnobSize
				}
				if knob.bounds.X != wantX || knob.bounds.Y != SwitchKnobInset {
					t.Fatalf("knob origin = (%v,%v), want (%v,%v)", knob.bounds.X, knob.bounds.Y, wantX, float64(SwitchKnobInset))
				}
			})
		}
	}
}

func TestSwitchAnimatesKnobTravelWithEasedProgress(t *testing.T) {
	for _, amount := range []float64{0, .25, .5, .75, 1} {
		progress := &fluidui.InteractionProgress{Checked: amount}
		gpu, _ := paintSwitchForTest(t, Light(), amount > 0, false, false, progress)
		if len(gpu.fills) != 2 {
			t.Fatalf("progress %v: fills = %#v", amount, gpu.fills)
		}
		wantX := float64(SwitchKnobInset) + (SwitchWidth-2*SwitchKnobInset-SwitchKnobSize)*amount
		if got := gpu.fills[1].bounds.X; got != wantX {
			t.Fatalf("progress %v: knob x = %v, want %v", amount, got, wantX)
		}
		wantTrack := mixInk(Light().Muted, switchOnInk(Light()), amount)
		if got := gpu.fills[0].ink; got != wantTrack {
			t.Fatalf("progress %v: track = %v, want %v", amount, got, wantTrack)
		}
	}
}

func TestSwitchFocusRingUsesThemeAccent(t *testing.T) {
	gpu, _ := paintSwitchForTest(t, Dark(), false, false, true, nil)
	if len(gpu.borders) != 1 {
		t.Fatalf("focus borders = %#v, want one ring", gpu.borders)
	}
	ring := gpu.borders[0]
	if ring.ink != Dark().Ring {
		t.Fatalf("ring ink = %v, want theme ring %v", ring.ink, Dark().Ring)
	}
	if ring.width != 3 || ring.radius != SwitchHeight/2+3 {
		t.Fatalf("ring = %+v, want a 3 px ring outside the pill", ring)
	}
	if want := (fluidui.Rect{X: -3, Y: -3, W: SwitchWidth + 6, H: SwitchHeight + 6}); ring.bounds != want {
		t.Fatalf("ring bounds = %+v, want %+v", ring.bounds, want)
	}
}

func TestSwitchDisabledKeepsGeometryAtHalfOpacity(t *testing.T) {
	gpu, _ := paintSwitchForTest(t, Light(), true, true, true, nil)
	if len(gpu.opacities) != 1 || gpu.opacities[0] != .5 {
		t.Fatalf("opacities = %#v, want one 0.5 layer", gpu.opacities)
	}
	if len(gpu.borders) != 0 {
		t.Fatalf("disabled switch painted a focus ring: %#v", gpu.borders)
	}
	if len(gpu.fills) != 2 || gpu.fills[1].bounds.X != SwitchWidth-SwitchKnobInset-SwitchKnobSize {
		t.Fatalf("disabled switch lost its checked geometry: %#v", gpu.fills)
	}
}

func paintSwitchForTest(t *testing.T, theme fluidui.Theme, checked, disabled, focused bool, progress *fluidui.InteractionProgress) (*switchRecordingGPU, fluidui.Element) {
	t.Helper()
	sw := NewSwitch("switch", SwitchProps{Checked: checked, Disabled: disabled})
	sw.Widget.Bounds = fluidui.Rect{W: SwitchWidth, H: SwitchHeight}
	gpu := &switchRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 80, 80, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	state := fluidui.ControlState{State: fluidui.State{
		Checked: checked, Disabled: disabled, Focused: focused, Progress: progress,
	}}
	if !sw.Widget.PaintControl(renderer, sw.Widget, state) {
		t.Fatal("switch painter deferred to the default paint")
	}
	return gpu, sw
}
