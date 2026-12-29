//go:build reference

// These check pixels, so they draw with the Cairo CPU renderer, whose native libraries
// ordinary test runs do not need. Run them with: go test -tags reference

package nanoui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSegmentedPaintsReferenceTrackSelectionAndHover(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		gpu := paintSegmentedTrackForTest(t, theme)
		if len(gpu.fills) != 1 {
			t.Fatalf("track fills = %#v, want one", gpu.fills)
		}
		track := gpu.fills[0]
		if track.ink != theme.Muted || track.radius != SegmentedRadius ||
			track.bounds != (fluidui.Rect{W: 300, H: SegmentedHeight}) {
			t.Fatalf("track = %#v, want muted rounded inset", track)
		}

		gpu, _ = paintSegmentForTest(t, theme, true, false, false, false, nil)
		if len(gpu.fills) != 1 {
			t.Fatalf("selected fills = %#v, want the surface", gpu.fills)
		}
		selected := gpu.fills[0]
		if selected.ink != theme.Card || selected.radius != SegmentedSegmentRadius {
			t.Fatalf("selected fill = %#v, want the card surface at the segment radius", selected)
		}
		if len(gpu.shadows) != 1 || gpu.shadows[0].blur != 3 || gpu.shadows[0].bounds.Y != 1 {
			t.Fatalf("selected shadows = %#v, want one 3 px lowered shadow", gpu.shadows)
		}
		wantShadow := uint8(31)
		if theme.Dark {
			wantShadow = 102
		}
		if gpu.shadows[0].ink.A != wantShadow {
			t.Fatalf("shadow alpha = %d, want %d", gpu.shadows[0].ink.A, wantShadow)
		}

		progress := &fluidui.InteractionProgress{Hover: 1}
		gpu, _ = paintSegmentForTest(t, theme, false, true, false, false, progress)
		if len(gpu.fills) != 1 {
			t.Fatalf("hover fills = %#v, want one surface wash", gpu.fills)
		}
		wantAlpha := uint8(89) // 0.35 * 255, rounded.
		if gpu.fills[0].ink.A != wantAlpha || gpu.fills[0].ink.R != theme.Card.R {
			t.Fatalf("hover fill = %#v, want %v at alpha %d", gpu.fills[0].ink, theme.Card, wantAlpha)
		}
		if len(gpu.shadows) != 0 {
			t.Fatalf("unselected hover painted a shadow: %#v", gpu.shadows)
		}
	}
}

func TestSegmentedSelectionEasesAndFocusUsesThemeRing(t *testing.T) {
	for _, amount := range []float64{0, .25, .5, .75, 1} {
		gpu, _ := paintSegmentForTest(t, Light(), amount > 0, false, false, false,
			&fluidui.InteractionProgress{Checked: amount})
		if amount == 0 {
			if len(gpu.fills) != 0 {
				t.Fatalf("progress 0 painted a surface: %#v", gpu.fills)
			}
			continue
		}
		if len(gpu.fills) != 1 {
			t.Fatalf("progress %v fills = %#v", amount, gpu.fills)
		}
		want := uint8(amount*255 + .5)
		if gpu.fills[0].ink.A != want {
			t.Fatalf("progress %v surface alpha = %d, want %d", amount, gpu.fills[0].ink.A, want)
		}
	}

	gpu, _ := paintSegmentForTest(t, Dark(), true, false, true, false,
		&fluidui.InteractionProgress{Checked: 1, Focus: 1})
	if len(gpu.borders) != 1 {
		t.Fatalf("focus borders = %#v, want one ring", gpu.borders)
	}
	ring := gpu.borders[0]
	if ring.ink != Dark().Ring || ring.width != SegmentedFocusWidth ||
		ring.radius != SegmentedSegmentRadius+SegmentedFocusOffset {
		t.Fatalf("focus ring = %#v", ring)
	}
	wantBounds := (fluidui.Rect{W: 100, H: 24}).Inset(-SegmentedFocusOffset)
	if ring.bounds != wantBounds {
		t.Fatalf("focus bounds = %+v, want %+v", ring.bounds, wantBounds)
	}
}

func TestSegmentedDisabledPaintsHalfOpacityAndKeepsSelection(t *testing.T) {
	gpu, widget := paintSegmentForTest(t, Light(), true, true, true, true, nil)
	if len(gpu.opacities) != 1 || gpu.opacities[0] != SegmentedDisabledOpacity {
		t.Fatalf("opacities = %#v, want one %g layer", gpu.opacities, SegmentedDisabledOpacity)
	}
	if len(gpu.borders) != 0 {
		t.Fatalf("disabled segment painted a focus ring: %#v", gpu.borders)
	}
	if len(gpu.fills) != 1 || gpu.fills[0].ink != Light().Card {
		t.Fatalf("disabled selection = %#v, want the retained card surface", gpu.fills)
	}
	if len(gpu.texts) != 1 || gpu.texts[0].weight != SegmentedSelectedWeight ||
		gpu.texts[0].size != SegmentedFontSize || !gpu.texts[0].center {
		t.Fatalf("disabled label = %#v, want centered semibold 13 px text", gpu.texts)
	}
	if widget.Text != "Week" {
		t.Fatalf("label = %q", widget.Text)
	}
}

func paintSegmentedTrackForTest(t *testing.T, theme fluidui.Theme) *segmentedRecordingGPU {
	t.Helper()
	gpu := &segmentedRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 60, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	paintSegmentedTrack(renderer, fluidui.Rect{W: 300, H: SegmentedHeight})
	return gpu
}

func paintSegmentForTest(t *testing.T, theme fluidui.Theme, checked, hovered, focused, disabled bool, progress *fluidui.InteractionProgress) (*segmentedRecordingGPU, *fluidui.Widget) {
	t.Helper()
	widget := &fluidui.Widget{ID: "segment", Text: "Week", Checked: checked, Disabled: disabled}
	widget.Bounds = fluidui.Rect{W: 100, H: 24}
	gpu := &segmentedRecordingGPU{}
	renderer, err := fluidui.NewGPURenderer(uihost.Key{}, 120, 40, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	state := fluidui.ControlState{State: fluidui.State{
		Hovered: hovered, Focused: focused, Disabled: disabled, Checked: checked, Progress: progress,
	}}
	if !paintSegmentedSegment(renderer, widget, state) {
		t.Fatal("segmented painter deferred to the default paint")
	}
	return gpu, widget
}
