package nanoui

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"testing"
)

func TestNanoSliderPaintUsesReferenceGeometryAndTheme(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{{"light", Light()}, {"dark", Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			backend := &sliderRecordingGPU{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 40, 1, tc.theme, backend)
			if err != nil {
				t.Fatal(err)
			}
			paintNanoSlider(r, fluidui.Rect{X: 10, Y: 0, W: 200, H: SliderHeight}, .25, fluidui.ControlState{
				State: fluidui.State{Hovered: true, Focused: true, Progress: &fluidui.InteractionProgress{Hover: .5, Focus: .75}},
			})
			r.Close()
			assertSliderPaintFills(t, backend, tc.theme)
			assertSliderPaintFeedback(t, backend, tc.theme)
		})
	}
}

func assertSliderPaintFills(t *testing.T, backend *sliderRecordingGPU, theme fluidui.Theme) {
	t.Helper()
	if len(backend.fills) != 3 {
		t.Fatalf("fills = %d, want track, accent range and thumb", len(backend.fills))
	}
	track, accent, thumb := backend.fills[0], backend.fills[1], backend.fills[2]
	if track.bounds != (fluidui.Rect{X: 19, Y: 9, W: 182, H: SliderTrackHeight}) || track.radius != 2 || track.ink != theme.Muted {
		t.Errorf("track = %+v, want slim themed track", track)
	}
	if accent.bounds != (fluidui.Rect{X: 19, Y: 9, W: 45.5, H: SliderTrackHeight}) || accent.ink != theme.Primary {
		t.Errorf("accent range = %+v", accent)
	}
	if thumb.bounds != (fluidui.Rect{X: 56, Y: 2, W: SliderKnobSize, H: SliderKnobSize}) || thumb.radius != 9 || thumb.ink != theme.Card {
		t.Errorf("thumb = %+v", thumb)
	}
}

func assertSliderPaintFeedback(t *testing.T, backend *sliderRecordingGPU, theme fluidui.Theme) {
	t.Helper()
	if len(backend.shadows) != 1 || backend.shadows[0].blur != 4 || len(backend.borders) != 2 {
		t.Fatalf("hover/focus effects: shadows=%+v borders=%+v", backend.shadows, backend.borders)
	}
	if backend.borders[0].color != mixInk(theme.Border, theme.Primary, .5) {
		t.Errorf("hover border = %v", backend.borders[0].color)
	}
	thumb := backend.fills[2]
	if backend.borders[1].bounds != thumb.bounds.Inset(-3) || backend.borders[1].color != sliderAlpha(theme.Ring, .65*.75) {
		t.Errorf("focus ring = %+v", backend.borders[1])
	}
}

func TestNewSliderRetainsNativeRangeActionsAndAccessibleValue(t *testing.T) {
	var changed float64
	e := NewSlider("volume", SliderProps{
		Value: 50, Max: 100, Step: 5, Label: "Output volume", Description: "Controls playback level.",
		FormatValue: func(value float64) string { return fmt.Sprintf("level %.0f", value) },
		OnChange:    func(value float64) { changed = value },
	})
	if e.Widget.Kind != fluidui.SliderKind || e.Widget.Min != 0 || e.Widget.Max != 100 || e.Widget.Step != 5 || e.Widget.Flex.Height != fluidui.Px(SliderHeight) {
		t.Fatalf("native slider settings = %+v", e.Widget)
	}
	view := fluidui.NewUI()
	if err := view.AddTree(e); err != nil {
		t.Fatal(err)
	}
	nodes := view.AccessibilityTree()
	if len(nodes) != 1 || nodes[0].Role != fluidui.AccessibilitySlider || nodes[0].Name != "Output volume" || nodes[0].Description != "Controls playback level." {
		t.Fatalf("accessible slider = %+v", nodes)
	}
	if nodes[0].Range == nil || *nodes[0].Range != (fluidui.AccessibilityRange{Min: 0, Max: 100, Value: 50}) || nodes[0].ValueText != "level 50" {
		t.Fatalf("accessible range/value = %+v", nodes[0])
	}
	if !view.PerformAccessibilityAction(nodes[0].ID, fluidui.AccessibilityIncrement) || e.Widget.Value != 55 || changed != 55 {
		t.Fatalf("increment did not use native step/events: value=%v changed=%v", e.Widget.Value, changed)
	}
}

func TestNewSliderDefaultsAndInvalidPaintFraction(t *testing.T) {
	e := NewSlider("default-volume", SliderProps{})
	if e.Widget.Max != 100 || e.Widget.Step != 1 || e.Widget.Accessibility == nil || *e.Widget.Accessibility.Label != "default-volume" {
		t.Fatalf("zero-value defaults = %+v", e.Widget)
	}
	for _, tc := range []struct{ value, want float64 }{{math.NaN(), 0}, {-1, 0}, {2, 1}} {
		if got := clampSlider(tc.value, 0, 1); got != tc.want {
			t.Errorf("clampSlider(%v) = %v, want %v", tc.value, got, tc.want)
		}
	}
}

func TestNanoSliderPaintShrinksThumbWhilePressed(t *testing.T) {
	backend := &sliderRecordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 40, 1, Light(), backend)
	if err != nil {
		t.Fatal(err)
	}
	paintNanoSlider(r, fluidui.Rect{W: 200, H: SliderHeight}, .5, fluidui.ControlState{Pressed: true})
	r.Close()
	if len(backend.fills) != 3 || backend.fills[2].bounds.W != SliderKnobSize-1 || backend.fills[2].bounds.H != SliderKnobSize-1 {
		t.Fatalf("pressed thumb = %+v", backend.fills)
	}
}

type sliderBorder struct {
	bounds fluidui.Rect
	radius float64
	width  float64
	color  color.NRGBA
}

type sliderShadow struct {
	bounds fluidui.Rect
	radius float64
	blur   float64
}

type sliderRecordingGPU struct {
	recordingGPU
	borders []sliderBorder
	shadows []sliderShadow
}

func (b *sliderRecordingGPU) Border(bounds fluidui.Rect, radius, width float64, ink color.Color) {
	b.borders = append(b.borders, sliderBorder{bounds, radius, width, color.NRGBAModel.Convert(ink).(color.NRGBA)})
}
func (b *sliderRecordingGPU) Shadow(bounds fluidui.Rect, radius, blur float64, _ color.Color) {
	b.shadows = append(b.shadows, sliderShadow{bounds, radius, blur})
}
