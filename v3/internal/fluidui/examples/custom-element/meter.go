package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"time"
)

// levelMeter lives outside the core package and only uses public contracts.
// Layout owns geometry; input/update own value; paint only reads those fields.
type levelMeter struct {
	value             float64
	track             fluidui.Rect
	dragging, animate bool
}

var (
	_ fluidui.CustomElement              = (*levelMeter)(nil)
	_ fluidui.CustomElementInput         = (*levelMeter)(nil)
	_ fluidui.CustomElementUpdater       = (*levelMeter)(nil)
	_ fluidui.CustomElementLifecycle     = (*levelMeter)(nil)
	_ fluidui.CustomElementAccessibility = (*levelMeter)(nil)
)

func newLevelMeter(id, label string, value float64) (fluidui.Element, *levelMeter) {
	meter := &levelMeter{value: value}
	element := fluidui.NewCustomElement(meter, fluidui.CustomElementOptions{
		Focusable:     true,
		Accessibility: &fluidui.AccessibilityOptions{Role: fluidui.AccessibilitySlider, Label: &label},
	}).ID(id).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(128), NoShrink: true})
	return element, meter
}
func (*levelMeter) Measure(fluidui.ElementConstraints) fluidui.ElementSize {
	return fluidui.ElementSize{Width: 360, Height: 128}
}
func (m *levelMeter) Layout(size fluidui.ElementSize) {
	m.track = fluidui.Rect{X: 24, Y: 78, W: math.Max(0, size.Width-48), H: 8}
}
func (m *levelMeter) Paint(r *fluidui.Renderer, p fluidui.CustomPaintContext) {
	r.Fill(p.Bounds.Inset(4), 10, r.Theme.Muted)
	if p.State.Focused {
		r.Border(p.Bounds.Inset(2), 12, 2, r.Theme.Ring)
	}
	label := fmt.Sprintf("Output level    %.0f%%", m.value)
	if p.State.Disabled {
		label += "  ·  Disabled"
	}
	r.Text(fluidui.Rect{X: p.Bounds.X + 24, Y: p.Bounds.Y + 22, W: math.Max(0, p.Bounds.W-48), H: 28}, label, 16, 500, r.Theme.Foreground, false)
	track := m.track
	track.X += p.Bounds.X
	track.Y += p.Bounds.Y
	r.Fill(track, 4, r.Theme.Border)
	fill := track
	fill.W *= m.value / 100
	color := r.Theme.Primary
	if p.State.Disabled {
		color = r.Theme.MutedForeground
	}
	r.Fill(fill, 4, color)
	r.Fill(fluidui.Rect{X: fill.X + fill.W - 7, Y: fill.Y - 3, W: 14, H: 14}, 7, color)
}
func (m *levelMeter) set(value float64, c fluidui.CustomElementContext) {
	m.value = math.Max(0, math.Min(100, value))
	c.Invalidate()
}
func (m *levelMeter) HandleEvent(c fluidui.CustomElementContext, e fluidui.CustomElementEvent) bool {
	switch e.Kind {
	case fluidui.CustomPointer:
		switch e.Pointer.Phase {
		case fluidui.PointerPress:
			m.dragging = true
			m.animate = false
		case fluidui.PointerCancel:
			m.dragging = false
			return true
		}
		if m.dragging && m.track.W > 0 {
			m.set(100*(e.Pointer.X-m.track.X)/m.track.W, c)
		}
		if e.Pointer.Phase == fluidui.PointerRelease {
			m.dragging = false
		}
		return true
	case fluidui.CustomKeyDown:
		m.animate = false
		switch e.Key {
		case fluidui.KeyLeft, fluidui.KeyDown:
			m.set(m.value-5, c)
		case fluidui.KeyRight, fluidui.KeyUp:
			m.set(m.value+5, c)
		case fluidui.KeyHome:
			m.set(0, c)
		case fluidui.KeyEnd:
			m.set(100, c)
		default:
			return false // Tab/Escape remain native.
		}
		return true
	}
	return false
}
func (m *levelMeter) Update(c fluidui.CustomElementContext, elapsed time.Duration) bool {
	if !m.animate || !c.Visible() || !c.Enabled() || c.ReducedMotion() {
		return false
	}
	m.value = 50 + 40*math.Sin(elapsed.Seconds())
	return true
}
func (m *levelMeter) Removed() { m.dragging, m.animate = false, false }
func (m *levelMeter) Accessibility() fluidui.CustomAccessibility {
	return fluidui.CustomAccessibility{
		Range:     &fluidui.AccessibilityRange{Min: 0, Max: 100, Value: m.value},
		ValueText: fmt.Sprintf("%.0f percent", m.value),
		Actions:   fluidui.AccessibilityIncrement | fluidui.AccessibilityDecrement,
	}
}
func (m *levelMeter) PerformAccessibilityAction(c fluidui.CustomElementContext, action fluidui.AccessibilityAction) bool {
	switch action {
	case fluidui.AccessibilityIncrement:
		m.set(m.value+5, c)
	case fluidui.AccessibilityDecrement:
		m.set(m.value-5, c)
	default:
		return false
	}
	m.animate = false
	return true
}
