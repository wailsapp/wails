package fluidui

import (
	"fmt"
	"testing"
)

type defaultHoverProbe struct {
	ui     *UI
	button *Widget
	r      *Renderer
	gpu    *recordingGPU
}

func newDefaultHoverProbe(t *testing.T, theme Theme, explicit bool) defaultHoverProbe {
	t.Helper()
	r, gpu := gpuRoutingRenderer(t, 200, 80, 1, theme)
	ui := NewUI()
	button := &Widget{ID: "button", Kind: ButtonKind, Text: "Save", Bounds: Rect{20, 20, 100, 36}}
	if explicit {
		button.Variant = Default
	}
	addWidget(t, ui, button)
	return defaultHoverProbe{ui, button, r, gpu}
}

func (p defaultHoverProbe) draw(t *testing.T, now float64, inside bool) uint64 {
	t.Helper()
	p.ui.AnimationTime = now
	x, y := -10.0, -10.0
	if inside {
		x, y = 70, 38
	}
	p.ui.PointerMove(x, y)
	p.gpu.geometryHash, p.gpu.fills = 0, 0
	p.ui.Draw(p.r)
	if p.gpu.fills != 1 {
		t.Fatalf("button must submit one background fill, got %d", p.gpu.fills)
	}
	return p.gpu.geometryHash
}

func defaultHoverPair(t *testing.T, theme Theme, disabled bool) [2]defaultHoverProbe {
	t.Helper()
	pair := [2]defaultHoverProbe{newDefaultHoverProbe(t, theme, false), newDefaultHoverProbe(t, theme, true)}
	for _, probe := range pair {
		probe.button.Disabled = disabled
	}
	return pair
}

func drawDefaultHoverPair(t *testing.T, pair [2]defaultHoverProbe, now float64, inside bool) uint64 {
	t.Helper()
	got, want := pair[0].draw(t, now, inside), pair[1].draw(t, now, inside)
	if got != want {
		t.Errorf("time=%g inside=%v: omitted Variant submitted a different fill from Default", now, inside)
	}
	return want
}

func checkInstantDefaultHover(t *testing.T, theme Theme, disabled bool) {
	t.Helper()
	pair := defaultHoverPair(t, theme, disabled)
	idle := drawDefaultHoverPair(t, pair, 0, false)
	hover := drawDefaultHoverPair(t, pair, 0, true)
	exited := drawDefaultHoverPair(t, pair, 0, false)
	if (hover != idle) == disabled {
		t.Errorf("hover changed=%v with disabled=%v", hover != idle, disabled)
	}
	if exited != idle {
		t.Error("hover exit did not restore the idle fill")
	}
}

func checkAnimatedDefaultHover(t *testing.T, theme Theme, disabled bool) {
	t.Helper()
	pair := defaultHoverPair(t, theme, disabled)
	for _, probe := range pair {
		probe.ui.Motion = DefaultMotion()
	}
	idle := drawDefaultHoverPair(t, pair, 0, false)
	entered := drawDefaultHoverPair(t, pair, 0, true)
	midpoint := drawDefaultHoverPair(t, pair, .07, true)
	settled := drawDefaultHoverPair(t, pair, .2, true)
	exiting := drawDefaultHoverPair(t, pair, .2, false)
	exitMidpoint := drawDefaultHoverPair(t, pair, .27, false)
	exited := drawDefaultHoverPair(t, pair, .4, false)
	if entered != idle || exiting != settled || exited != idle {
		t.Error("hover animation jumped at a pointer boundary or did not settle back to idle")
	}
	if (settled != idle) == disabled {
		t.Errorf("settled hover changed=%v with disabled=%v", settled != idle, disabled)
	}
	for _, middle := range []uint64{midpoint, exitMidpoint} {
		if disabled && middle != idle {
			t.Error("disabled button changed fill during the hover animation")
		}
		if !disabled && (middle == idle || middle == settled) {
			t.Error("hover midpoint must submit a fill distinct from both animation endpoints")
		}
	}
}

func TestButtonDefaultHoverParity(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for _, disabled := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/disabled=%v", theme.Dark, disabled), func(t *testing.T) {
				t.Run("instant", func(t *testing.T) { checkInstantDefaultHover(t, theme, disabled) })
				t.Run("animated", func(t *testing.T) { checkAnimatedDefaultHover(t, theme, disabled) })
			})
		}
	}
}
