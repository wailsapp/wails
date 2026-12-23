package nanoui

import (
	"image"
	"image/color"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type recordedFill struct {
	bounds fluidui.Rect
	radius float64
	ink    color.NRGBA
}

type recordedText struct {
	bounds  fluidui.Rect
	text    string
	size    float64
	weight  int
	ink     color.NRGBA
	center  bool
	spacing float64
}

// recordingGPU implements just enough of uihost.Backend[fluidui.Rect] to observe the
// divider's and text's drawing calls without requiring a native graphics device.
type recordingGPU struct {
	fills []recordedFill
	texts []recordedText
}

func (g *recordingGPU) Close()            {}
func (g *recordingGPU) Clear(color.Color) {}
func (g *recordingGPU) Fill(b fluidui.Rect, radius float64, ink color.Color) {
	g.fills = append(g.fills, recordedFill{bounds: b, radius: radius, ink: color.NRGBAModel.Convert(ink).(color.NRGBA)})
}
func (g *recordingGPU) Border(fluidui.Rect, float64, float64, color.Color) {}
func (g *recordingGPU) Clip(_ fluidui.Rect, _ float64, draw func())        { draw() }
func (g *recordingGPU) Opacity(_ float64, draw func())                     { draw() }
func (g *recordingGPU) Outside(_ fluidui.Rect, _ float64, draw func())     { draw() }
func (g *recordingGPU) Portal(draw func())                                 { draw() }
func (g *recordingGPU) Measure(string, float64, int) (float64, float64) {
	return 0, 0
}
func (g *recordingGPU) Text(b fluidui.Rect, text string, size float64, weight int, ink color.Color, center bool, spacing float64) {
	g.texts = append(g.texts, recordedText{
		bounds: b, text: text, size: size, weight: weight,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA), center: center, spacing: spacing,
	})
}
func (g *recordingGPU) Line([][2]float64, float64, color.Color)                 {}
func (g *recordingGPU) Polygon([][2]float64, color.Color)                       {}
func (g *recordingGPU) Shadow(fluidui.Rect, float64, float64, color.Color)      {}
func (g *recordingGPU) Bitmap(*image.RGBA, fluidui.Rect, fluidui.Rect)          {}
func (g *recordingGPU) NewLayer(int, int) (uihost.Backend[fluidui.Rect], error) { return g, nil }
func (g *recordingGPU) DrawLayer(uihost.Backend[fluidui.Rect], fluidui.Rect, fluidui.Rect) error {
	return nil
}
func (g *recordingGPU) Flush() {}

func TestNewDividerMatchesNanoUIProportions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		element fluidui.Element
		width   fluidui.Length
		height  fluidui.Length
	}{
		{"horizontal", NewDivider("divider"), fluidui.Percent(100), fluidui.Px(DividerThickness)},
		{"vertical", NewVerticalDivider("divider"), fluidui.Px(DividerThickness), fluidui.Percent(100)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := tc.element.Widget
			if w == nil || w.Kind != fluidui.CustomKind || w.Paint == nil {
				t.Fatalf("divider is not a custom-painted widget: %#v", w)
			}
			if w.Flex == nil || w.Flex.Width != tc.width || w.Flex.Height != tc.height || !w.Flex.NoShrink {
				t.Fatalf("divider flex = %+v, want width %+v height %+v", w.Flex, tc.width, tc.height)
			}
			if w.Accessibility == nil || w.Accessibility.Role != fluidui.AccessibilityPresentation {
				t.Fatalf("divider accessibility = %+v, want presentation", w.Accessibility)
			}
		})
	}
}

func TestDividerIsPresentationOnly(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewDivider("divider")); err != nil {
		t.Fatal(err)
	}
	if nodes := view.AccessibilityTree(); len(nodes) != 0 {
		t.Fatalf("presentational divider exposed %d accessibility nodes: %+v", len(nodes), nodes)
	}
}

func TestNanoUIThemesUseSystemPalettes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		theme   fluidui.Theme
		dark    bool
		border  color.NRGBA
		surface color.NRGBA
	}{
		{"light", Light(), false, fluidui.RGB(0xd2d2d7), fluidui.RGB(0xffffff)},
		{"dark", Dark(), true, fluidui.RGB(0x48484a), fluidui.RGB(0x2c2c2e)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.theme.Dark != tc.dark || tc.theme.Border != tc.border || tc.theme.Card != tc.surface {
				t.Fatalf("theme = %+v, want dark=%t border=%v card=%v", tc.theme, tc.dark, tc.border, tc.surface)
			}
		})
	}
}
