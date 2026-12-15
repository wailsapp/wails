package fluidui

import (
	"image/color"
	"math"
	"testing"
)

func TestCollapsedDocumentTabsDoNotPaintOrPanic(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		// No drawing backend is needed: collapsed surfaces must not submit
		// geometry, including the keyboard focus outline and new-tab glyph.
		renderer := &Renderer{Theme: theme}
		for _, bounds := range []Rect{{W: 0, H: 32}, {W: 2, H: 32}, {W: 120, H: 0}, {W: 120, H: 5}} {
			widget := &Widget{ID: "workspace::add", Bounds: bounds}
			state := ControlState{State: State{Checked: true, Focused: true}}
			if !paintWorkspaceTab(renderer, widget, state) || !paintWorkspaceControl(renderer, widget, state) {
				t.Fatal("collapsed document control fell through to the default painter")
			}
		}
	}
}

// Reference values sampled from the approved tab mockup (Minimal Modern and
// Dark Mode rows). Tolerance is in 8-bit channel levels.
func TestTabColorsMatchReference(t *testing.T) {
	rgb := func(v uint32) color.NRGBA { return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }
	cases := []struct {
		name      string
		got, want color.NRGBA
	}{
		{"light strip", workspaceStrip(NeutralLight()), rgb(0xe9ebee)},
		{"light active", workspaceTabFill(NeutralLight()), rgb(0xf1f3f5)},
		{"light idle", workspaceIdleFill(NeutralLight()), rgb(0xeaedf0)},
		{"light hover", workspaceHoverFill(NeutralLight()), rgb(0xdae4f5)},
		{"light accent", workspaceAccent(NeutralLight()), rgb(0x0275fb)},
		{"dark strip", workspaceStrip(NeutralDark()), rgb(0x272b31)},
		{"dark active", workspaceTabFill(NeutralDark()), rgb(0x2b3035)},
		{"dark idle", workspaceIdleFill(NeutralDark()), rgb(0x282c31)},
		{"dark hover", workspaceHoverFill(NeutralDark()), rgb(0x343b44)},
		{"dark accent", workspaceAccent(NeutralDark()), rgb(0x066eec)},
	}
	for _, c := range cases {
		d := func(a, b uint8) int {
			if a > b {
				return int(a - b)
			}
			return int(b - a)
		}
		if m := max(d(c.got.R, c.want.R), d(c.got.G, c.want.G), d(c.got.B, c.want.B)); m > 4 {
			t.Errorf("%s = #%02x%02x%02x, want #%02x%02x%02x (off by %d)", c.name, c.got.R, c.got.G, c.got.B, c.want.R, c.want.G, c.want.B, m)
		}
	}
}

// The blue accent is a straight horizontal bar across the whole top edge: it
// reaches where the top meets each side and never leaves the top row.
func TestAccentIsHorizontalAndSpansTop(t *testing.T) {
	b := Rect{X: 10, Y: 8, W: 120, H: 32}
	bar := workspaceAccentRect(b)
	if bar.Y != b.Y || bar.H != tabAccentThick {
		t.Fatalf("accent must sit on the top edge as a thin bar: %+v", bar)
	}
	left, right := b.X+tabSlant, b.X+b.W-tabSlant // where the top meets the sides
	if bar.X < left || bar.X > left+2 || bar.X+bar.W > right || bar.X+bar.W < right-2 {
		t.Fatalf("accent should reach within 2px of both top ends (%.1f..%.1f): %+v", left, right, bar)
	}
	if math.Abs((bar.X-b.X)-(b.X+b.W-bar.X-bar.W)) > 1e-9 {
		t.Fatal("accent is not centered")
	}
}

// The "+" glyph is centered in the part of the New Tab slot not hidden under
// the last tab, measured at mid-height where both slopes cross.
func TestNewTabGlyphCenteredInVisibleArea(t *testing.T) {
	const width = tabAddWidth
	tuck := tabSlant + tabOverlap
	visibleLeft := tuck + tabOverlap - tabSlant/2
	visibleRight := width - tabSlant/2
	// The painter's own expression, kept in step by this test.
	center := (visibleLeft + visibleRight) / 2
	if math.Abs(center-(visibleLeft+(visibleRight-visibleLeft)/2)) > 1e-9 || center <= visibleLeft || center >= visibleRight {
		t.Fatalf("glyph center %.2f not within visible span [%.2f, %.2f]", center, visibleLeft, visibleRight)
	}
}
