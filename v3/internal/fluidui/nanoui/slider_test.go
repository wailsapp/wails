package nanoui

import (
	"fmt"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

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
