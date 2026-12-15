package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestTextMetricsFollowSystemRamp(t *testing.T) {
	for _, tc := range []struct {
		variant TextVariant
		size    float64
		weight  int
	}{
		{TextLargeTitle, 28, 700},
		{TextTitle, 20, 600},
		{TextHeadline, 17, 600},
		{TextLabel, 13, 500},
		{TextBody, 13, 400},
		{TextFootnote, 12, 400},
		{TextCaption, 11, 400},
		{TextVariant(200), 13, 400},
	} {
		size, weight := TextMetrics(tc.variant)
		if size != tc.size || weight != tc.weight {
			t.Errorf("TextMetrics(%d) = %g/%d, want %g/%d", tc.variant, size, weight, tc.size, tc.weight)
		}
	}
}

func TestNewTextUsesSystemSansAndVariant(t *testing.T) {
	e := NewText("text", "Hello", TextProps{Variant: TextHeadline})
	w := e.Widget
	if w.Kind != fluidui.TextKind {
		t.Fatalf("kind = %q, want text", w.Kind)
	}
	if w.Text != "Hello" || w.Size != 17 || w.Weight != 600 {
		t.Fatalf("text = %q size = %g weight = %d", w.Text, w.Size, w.Weight)
	}
	if w.FontFamily != fluidui.SansFont {
		t.Fatalf("font family = %q, want system sans", w.FontFamily)
	}
	if w.PaintControl == nil {
		t.Fatal("text has no tone painter")
	}
}

func TestNewTextOverridesRemainOptIn(t *testing.T) {
	e := NewText("text", "Custom", TextProps{Variant: TextCaption, Size: 15, Weight: 700})
	if e.Widget.Size != 15 || e.Widget.Weight != 700 {
		t.Fatalf("overrides = %g/%d, want 15/700", e.Widget.Size, e.Widget.Weight)
	}
	fallback := NewText("fallback", "Default", TextProps{Variant: TextBody, Size: -1, Weight: -5})
	if fallback.Widget.Size != 13 || fallback.Widget.Weight != 400 {
		t.Fatalf("invalid overrides = %g/%d, want body metrics", fallback.Widget.Size, fallback.Widget.Weight)
	}
}

func TestTextExposesStaticAccessibilityNode(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewText("text", "Readable label", TextProps{})); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 240, H: 80}); err != nil {
		t.Fatal(err)
	}
	for _, node := range view.AccessibilityTree() {
		if node.WidgetID != "text" {
			continue
		}
		if node.Role != fluidui.AccessibilityText || node.Name != "Readable label" {
			t.Fatalf("node = %#v", node)
		}
		if node.ValueText != "" {
			t.Fatalf("static text exposed an editable value: %q", node.ValueText)
		}
		return
	}
	t.Fatal("text is missing from the accessibility tree")
}

func TestTextTonesResolveToReadableThemeColors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := textInk(tc.theme, TextToneDefault); got != tc.theme.Foreground {
				t.Fatalf("default ink = %v, want foreground %v", got, tc.theme.Foreground)
			}
			if got := textInk(tc.theme, TextToneMuted); got != tc.theme.MutedForeground {
				t.Fatalf("muted ink = %v, want muted foreground %v", got, tc.theme.MutedForeground)
			}
			for _, tone := range []TextTone{TextToneDefault, TextToneMuted, TextTonePrimary, TextToneDestructive} {
				ink := textInk(tc.theme, tone)
				if ratio := contrastRatio(ink, tc.theme.Background); ratio < TextMinimumContrast {
					t.Errorf("tone %d on background = %.2f, want >= %.1f", tone, ratio, TextMinimumContrast)
				}
				if ratio := contrastRatio(ink, tc.theme.Card); ratio < TextMinimumContrast {
					t.Errorf("tone %d on card = %.2f, want >= %.1f", tone, ratio, TextMinimumContrast)
				}
			}
		})
	}
}

func TestTextPaintUsesVariantAndThemeTone(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpu := &recordingGPU{}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 200, 100, 1, tc.theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			e := NewText("text", "Accent", TextProps{Variant: TextHeadline, Tone: TextTonePrimary})
			e.Widget.Bounds = fluidui.Rect{X: 8, Y: 10, W: 120, H: 24}
			if !e.Widget.PaintControl(r, e.Widget, fluidui.ControlState{}) {
				t.Fatal("text painter deferred to the default text paint")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("text draws = %d, want 1", len(gpu.texts))
			}
			got := gpu.texts[0]
			if got.text != "Accent" || got.size != 17 || got.weight != 600 || got.center {
				t.Fatalf("text draw = %+v", got)
			}
			if want := textInk(tc.theme, TextTonePrimary); got.ink != want {
				t.Fatalf("ink = %v, want theme-resolved %v", got.ink, want)
			}
		})
	}
}
