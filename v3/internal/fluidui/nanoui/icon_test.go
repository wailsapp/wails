package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/color"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

type recordedIcon struct {
	bounds fluidui.Rect
	glyph  lucide.Icon
	width  float64
	ink    color.NRGBA
}

type iconRecordingGPU struct {
	recordingGPU
	icons []recordedIcon
}

func (g *iconRecordingGPU) DrawIcon(bounds fluidui.Rect, glyph lucide.Icon, width float64, ink color.NRGBA) {
	g.icons = append(g.icons, recordedIcon{bounds: bounds, glyph: glyph, width: width, ink: ink})
}

func paintIconElement(t *testing.T, element fluidui.Element, theme fluidui.Theme, bounds fluidui.Rect) *iconRecordingGPU {
	t.Helper()
	gpu := &iconRecordingGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 240, 120, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	element.Widget.Paint(r, bounds)
	return gpu
}

func TestNewIconDefaultsFollowNanoUI(t *testing.T) {
	icon := NewIcon("icon", lucide.Search, IconProps{})
	if icon.Widget.Kind != fluidui.CustomKind || icon.Widget.Paint == nil {
		t.Fatalf("icon is not a custom-painted leaf: %#v", icon.Widget)
	}
	style := icon.Widget.Flex
	if style == nil || style.Width != fluidui.Px(DefaultIconSize) || style.Height != fluidui.Px(DefaultIconSize) || !style.NoShrink {
		t.Fatalf("icon flex = %+v, want a non-shrinking %g px square", style, float64(DefaultIconSize))
	}
	if icon.Widget.Accessibility == nil || icon.Widget.Accessibility.Role != fluidui.AccessibilityPresentation {
		t.Fatalf("icon accessibility = %#v, want presentation", icon.Widget.Accessibility)
	}

	gpu := paintIconElement(t, icon, Light(), fluidui.Rect{W: DefaultIconSize, H: DefaultIconSize})
	if len(gpu.icons) != 1 {
		t.Fatalf("DrawIcon calls = %d, want 1", len(gpu.icons))
	}
	got := gpu.icons[0]
	if got.bounds != (fluidui.Rect{W: DefaultIconSize, H: DefaultIconSize}) || got.glyph != lucide.Search {
		t.Fatalf("icon draw = %+v, want a 16 px Search square", got)
	}
	if want := IconStrokeWidth(IconWeightRegular) * (DefaultIconSize / 24.0); got.width != want {
		t.Fatalf("regular stroke = %g, want %g scaled from the 24-unit viewBox", got.width, want)
	}
	if got.ink != Light().Foreground {
		t.Fatalf("default ink = %v, want theme foreground %v", got.ink, Light().Foreground)
	}
}

func TestIconWeightsUseProportionalStrokes(t *testing.T) {
	cases := []struct {
		weight IconWeight
		width  float64
	}{
		{IconWeightRegular, 1.75},
		{IconWeightMedium, 2},
		{IconWeightSemibold, 2.25},
		{IconWeightBold, 2.5},
		{IconWeight(99), 1.75},
	}
	for _, tc := range cases {
		if got := IconStrokeWidth(tc.weight); got != tc.width {
			t.Errorf("IconStrokeWidth(%d) = %g, want %g", tc.weight, got, tc.width)
		}
		icon := NewIcon("icon", lucide.Bell, IconProps{Weight: tc.weight})
		gpu := paintIconElement(t, icon, Light(), fluidui.Rect{W: DefaultIconSize, H: DefaultIconSize})
		want := tc.width * (DefaultIconSize / 24.0)
		if len(gpu.icons) != 1 || gpu.icons[0].width != want {
			t.Fatalf("weight %d draw = %+v, want stroke %g", tc.weight, gpu.icons, want)
		}
	}
}

func TestIconFrameCentersSymbolAndUsesThemeColor(t *testing.T) {
	accent := color.NRGBA{R: 10, G: 132, B: 255, A: 255}
	icon := NewIcon("icon", lucide.Star, IconProps{Size: 16, Frame: 28, Color: accent})
	style := icon.Widget.Flex
	if style == nil || style.Width != fluidui.Px(28) || style.Height != fluidui.Px(28) {
		t.Fatalf("framed icon flex = %+v, want a 28 px square", style)
	}
	gpu := paintIconElement(t, icon, Light(), fluidui.Rect{X: 10, Y: 20, W: 28, H: 28})
	if len(gpu.icons) != 1 {
		t.Fatalf("DrawIcon calls = %d, want 1", len(gpu.icons))
	}
	got := gpu.icons[0]
	if got.bounds != (fluidui.Rect{X: 16, Y: 26, W: 16, H: 16}) {
		t.Fatalf("framed icon bounds = %+v, want the symbol centered at 16x16", got.bounds)
	}
	if got.ink != accent {
		t.Fatalf("framed icon ink = %v, want %v", got.ink, accent)
	}

	dark := NewIcon("dark", lucide.Moon, IconProps{})
	painted := paintIconElement(t, dark, Dark(), fluidui.Rect{W: DefaultIconSize, H: DefaultIconSize})
	if len(painted.icons) != 1 || painted.icons[0].ink != Dark().Foreground {
		t.Fatalf("dark ink = %+v, want %v", painted.icons, Dark().Foreground)
	}
}

func TestIconInvalidInputStaysQuietAndNonInteractive(t *testing.T) {
	t.Run("invalid glyph", func(t *testing.T) {
		gpu := paintIconElement(t, NewIcon("icon", lucide.Invalid, IconProps{}), Light(), fluidui.Rect{W: 16, H: 16})
		if len(gpu.icons) != 0 {
			t.Fatalf("invalid glyph painted %d icons", len(gpu.icons))
		}
	})
	t.Run("transparent colour", func(t *testing.T) {
		gpu := paintIconElement(t, NewIcon("icon", lucide.Search, IconProps{Color: color.NRGBA{}}), Light(), fluidui.Rect{W: 16, H: 16})
		if len(gpu.icons) != 0 {
			t.Fatalf("transparent colour painted %d icons", len(gpu.icons))
		}
	})
	t.Run("empty bounds", func(t *testing.T) {
		gpu := paintIconElement(t, NewIcon("icon", lucide.Search, IconProps{}), Light(), fluidui.Rect{})
		if len(gpu.icons) != 0 {
			t.Fatalf("empty bounds painted %d icons", len(gpu.icons))
		}
	})
	t.Run("invalid size and frame", func(t *testing.T) {
		icon := NewIcon("icon", lucide.Search, IconProps{Size: math.NaN(), Frame: -4})
		if icon.Widget.Flex.Width != fluidui.Px(DefaultIconSize) || icon.Widget.Flex.Height != fluidui.Px(DefaultIconSize) {
			t.Fatalf("invalid size flex = %+v", icon.Widget.Flex)
		}
		gpu := paintIconElement(t, icon, Light(), fluidui.Rect{W: DefaultIconSize, H: DefaultIconSize})
		if len(gpu.icons) != 1 || gpu.icons[0].bounds.W != DefaultIconSize {
			t.Fatalf("fallback draw = %+v", gpu.icons)
		}
	})
	t.Run("frame smaller than glyph", func(t *testing.T) {
		icon := NewIcon("icon", lucide.Search, IconProps{Size: 16, Frame: 8})
		if icon.Widget.Flex.Width != fluidui.Px(16) || icon.Widget.Flex.Height != fluidui.Px(16) {
			t.Fatalf("small frame flex = %+v, want the glyph to fit", icon.Widget.Flex)
		}
	})
	t.Run("unsupported backend", func(t *testing.T) {
		gpu := &recordingGPU{}
		r, err := fluidui.NewGPURenderer(uihost.Key{}, 100, 100, 1, Light(), gpu)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		NewIcon("icon", lucide.Search, IconProps{}).Widget.Paint(r, fluidui.Rect{W: 16, H: 16})
	})
}

func TestIconOptionalLabelAddsSemantics(t *testing.T) {
	icon := NewIcon("icon", lucide.Search, IconProps{Label: "Search"})
	options := icon.Widget.Accessibility
	if options == nil || options.Role != fluidui.AccessibilityText || options.Label == nil || *options.Label != "Search" {
		t.Fatalf("labelled icon accessibility = %#v", options)
	}
	if icon.Widget.Kind == fluidui.ButtonKind {
		t.Fatal("a standalone icon must not become an interactive control")
	}
}

func TestIconDemoIncludesDefaultAndFramedStates(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"icon-demo-search", "icon-demo-bell", "icon-demo-star", "icon-demo-framed"} {
		w, ok := view.Lookup(id)
		if !ok || w.Kind != fluidui.CustomKind || w.Paint == nil {
			t.Fatalf("%s missing or not a painted icon", id)
		}
	}
	if w, ok := view.Lookup("nanoui-demo-icon-title"); !ok || w.Text != "Icon" {
		t.Fatalf("icon demo section title = %#v, present=%t", w, ok)
	}
}
