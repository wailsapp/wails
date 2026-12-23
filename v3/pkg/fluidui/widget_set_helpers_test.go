package fluidui

import (
	"image/color"
	"testing"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Helpers for the tests of the widgets that came from Borealis: a backend that records
// what a painter drew, and a laid-out UI holding some elements.

type actionContentCall struct {
	bounds, clip Rect
	glyph        lucide.Icon
	text         string
	ink          color.NRGBA
	opacity      float64
}

// This backend records geometry/state only. Live GPU captures verify pixels.
type actionContentGPU struct {
	uihost.Backend[Rect]
	icons, labels    []actionContentCall
	fills, borders   []actionContentCall
	clip             Rect
	opacity          float64
	polygons         int
	polygonOpacities []float64
}

func (*actionContentGPU) Close() {}
func (g *actionContentGPU) Fill(b Rect, _ float64, ink color.Color) {
	g.fills = append(g.fills, g.paintCall(b, ink))
}
func (g *actionContentGPU) Border(b Rect, _ float64, _ float64, ink color.Color) {
	g.borders = append(g.borders, g.paintCall(b, ink))
}
func (g *actionContentGPU) paintCall(b Rect, ink color.Color) actionContentCall {
	return actionContentCall{bounds: b, ink: color.NRGBAModel.Convert(ink).(color.NRGBA), opacity: g.opacity}
}
func (*actionContentGPU) Shadow(Rect, float64, float64, color.Color) {}
func (g *actionContentGPU) Polygon([][2]float64, color.Color) {
	g.polygons++
	g.polygonOpacities = append(g.polygonOpacities, g.opacity)
}
func (g *actionContentGPU) Clip(b Rect, _ float64, draw func()) {
	previous := g.clip
	g.clip = b
	draw()
	g.clip = previous
}
func (g *actionContentGPU) Opacity(opacity float64, draw func()) {
	previous := g.opacity
	g.opacity *= opacity
	draw()
	g.opacity = previous
}
func (*actionContentGPU) Measure(text string, size float64, _ int) (float64, float64) {
	return float64(utf8.RuneCountInString(text)) * size / 2, size
}
func (g *actionContentGPU) Text(b Rect, text string, _ float64, _ int, ink color.Color, _ bool, _ float64) {
	if text != "" {
		g.labels = append(g.labels, actionContentCall{bounds: b, clip: g.clip, text: text, ink: color.NRGBAModel.Convert(ink).(color.NRGBA), opacity: g.opacity})
	}
}
func (g *actionContentGPU) DrawIcon(b Rect, icon lucide.Icon, _ float64, ink color.NRGBA) {
	g.icons = append(g.icons, actionContentCall{bounds: b, clip: g.clip, glyph: icon, ink: ink, opacity: g.opacity})
}

func paintActionContent(t *testing.T, theme Theme, element Element, state ControlState) *actionContentGPU {
	t.Helper()
	gpu := &actionContentGPU{opacity: 1}
	r, err := NewGPURenderer(uihost.Key{}, 300, 100, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	paint := element.Widget.PaintControl
	if paint == nil || !paint(r, element.Widget, state) {
		t.Fatal("action painter did not claim the control")
	}
	return gpu
}

func testUI(t *testing.T, elements ...Element) *UI {
	t.Helper()
	view := NewUI()
	view.SetSkin(sizedSkin{}) // natural sizes without a text measurer
	if err := view.AddTree(idNewFlex("root", FlexStyle{Direction: Column, Gap: 8}, elements...)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(Rect{W: 400, H: 700}); err != nil {
		t.Fatal(err)
	}
	return view
}
func enter(t *testing.T, view *UI, id, value string) {
	t.Helper()
	if err := view.Focus(id); err != nil {
		t.Fatal(err)
	}
	w, _ := view.Lookup(id)
	if err := view.SetSelection(id, 0, len([]rune(w.Text))); err != nil {
		t.Fatal(err)
	}
	view.TextInput(value)
	view.KeyDown(KeyEnter, false)
}
func click(t *testing.T, view *UI, id string) {
	t.Helper()
	b, ok := view.Bounds(id)
	if !ok {
		t.Fatal(id)
	}
	view.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	view.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	view.PointerUp(b.X+b.W/2, b.Y+b.H/2)
}

// contrastRatio is the WCAG contrast between two colours.
func contrastRatio(a, b color.NRGBA) float64 { return contrast(a, b) }

// sizedSkin paints nothing and gives controls a desktop skin's natural sizes, so a UI
// laid out without a text measurer still has buttons and fields of a usable height.
type sizedSkin struct{ DefaultSkin }

func (sizedSkin) Metrics() Metrics {
	return Metrics{
		ControlHeight: 32, ButtonHeight: 32, ToggleHeight: 32,
		TextareaHeight: 88, SliderHeight: 22, ProgressHeight: 6,
		CheckboxSize: 16, RadioSize: 16, SwitchWidth: 34, SwitchHeight: 20,
		EditorFontSize: 13, MenuFontSize: 13, ControlRadius: 6, Gap: 8, TextSize: 13, DisabledOpacity: .45,
		TabHeight: 26, TabListHeight: 32, TabListGap: 2,
	}
}
