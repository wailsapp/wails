//go:build reference

package fluidui

import (
	"bytes"
	"math"
	"testing"
)

// A value that becomes NaN after the widget was added draws as nothing done.
func TestNaNDrawsAsTheBottomOfTheRange(t *testing.T) {
	b := Rect{X: 10, Y: 10, W: 80, H: 52}
	draw := func(paint func(r *Renderer, value float64), value float64) []byte {
		r, err := NewRenderer(100, 72, 1, NeutralLight())
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		r.Clear()
		paint(r, value)
		return bytes.Clone(r.Image().Pix)
	}
	for name, paint := range map[string]func(*Renderer, float64){
		"progress": func(r *Renderer, v float64) { r.Progress(b, v) },
		"slider":   func(r *Renderer, v float64) { r.Slider(b, v, State{}) },
		"dial": func(r *Renderer, v float64) {
			paintDial(r, &Widget{Kind: SliderKind, Bounds: b, Max: 1, Value: v}, ControlState{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			if !bytes.Equal(draw(paint, math.NaN()), draw(paint, 0)) {
				t.Fatal("NaN does not draw as zero")
			}
		})
	}
}
