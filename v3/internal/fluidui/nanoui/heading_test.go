package nanoui

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

func TestHeadingScaleIsCompactAndBold(t *testing.T) {
	levels := []HeadingLevel{
		HeadingLevel1, HeadingLevel2, HeadingLevel3,
		HeadingLevel4, HeadingLevel5, HeadingLevel6,
	}
	var previous HeadingMetrics
	for i, level := range levels {
		metrics := HeadingStyle(level)
		if metrics.Weight < 600 {
			t.Errorf("level %d weight = %d, want semibold or bolder", level, metrics.Weight)
		}
		if metrics.Size <= 0 || metrics.LineHeight < metrics.Size {
			t.Errorf("level %d metrics = %+v, want a positive line box at least as tall as the face", level, metrics)
		}
		if lead := metrics.LineHeight - metrics.Size; lead < 4 || lead > 8 {
			t.Errorf("level %d leading = %g, want compact 4-8 px", level, lead)
		}
		if i > 0 {
			if metrics.Size >= previous.Size || metrics.LineHeight >= previous.LineHeight {
				t.Errorf("level %d metrics %+v do not step down from %+v", level, metrics, previous)
			}
		}
		previous = metrics
	}
	if got := HeadingStyle(HeadingLevel1); got != (HeadingMetrics{Size: 28, LineHeight: 34, Weight: 700}) {
		t.Fatalf("level 1 metrics = %+v", got)
	}
}

func TestHeadingStyleFallsBackForUnsetOrUnknownLevels(t *testing.T) {
	want := headingScale[DefaultHeadingLevel]
	if got := HeadingStyle(0); got != want {
		t.Fatalf("unset level = %+v, want %+v", got, want)
	}
	if got := HeadingStyle(HeadingLevel(200)); got != want {
		t.Fatalf("unknown level = %+v, want %+v", got, want)
	}
}

func TestNewHeadingAppliesLevelMetrics(t *testing.T) {
	for _, level := range []HeadingLevel{HeadingLevel1, HeadingLevel3, HeadingLevel6} {
		metrics := HeadingStyle(level)
		element := NewHeading("heading", "Heading text", HeadingProps{Level: level})
		w := element.Widget
		if w.Kind != fluidui.TextKind || w.Text != "Heading text" {
			t.Fatalf("level %d widget = %+v", level, w)
		}
		if w.Size != metrics.Size || w.Weight != metrics.Weight {
			t.Fatalf("level %d size/weight = %g/%d, want %g/%d", level, w.Size, w.Weight, metrics.Size, metrics.Weight)
		}
		if w.Flex == nil || w.Flex.Height != fluidui.Px(metrics.LineHeight) || !w.Flex.NoShrink {
			t.Fatalf("level %d flex = %+v, want fixed %g px line box", level, w.Flex, metrics.LineHeight)
		}
		if w.PaintControl == nil {
			t.Fatalf("level %d has no theme-aware text painter", level)
		}
	}
}

func TestHeadingAccessibilityExposesName(t *testing.T) {
	view := fluidui.NewUI()
	element := NewHeading("heading", "Document title", HeadingProps{Level: HeadingLevel1}).
		WithFlex(fluidui.FlexStyle{Width: fluidui.Px(240), Height: fluidui.Px(40), NoShrink: true})
	if err := view.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 320, H: 80}); err != nil {
		t.Fatal(err)
	}
	node := accessibilityNode(t, view, "heading")
	if node.Role != fluidui.AccessibilityText || node.Name != "Document title" {
		t.Fatalf("heading accessibility node = %+v", node)
	}
}

type recordedHeadingText struct {
	text   string
	size   float64
	weight int
	ink    color.NRGBA
}

// headingRecordingGPU reuses the divider test's complete GPU stub and records
// the text run painted by the heading.
type headingRecordingGPU struct {
	*recordingGPU
	texts []recordedHeadingText
}

func (g *headingRecordingGPU) Text(_ fluidui.Rect, text string, size float64, weight int, ink color.Color, _ bool, _ float64) {
	g.texts = append(g.texts, recordedHeadingText{
		text: text, size: size, weight: weight,
		ink: color.NRGBAModel.Convert(ink).(color.NRGBA),
	})
}

func TestHeadingPaintUsesThemeForeground(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme fluidui.Theme
	}{
		{"light", Light()},
		{"dark", Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gpu := &headingRecordingGPU{recordingGPU: &recordingGPU{}}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 80, 1, tc.theme, gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()

			level := HeadingLevel3
			metrics := HeadingStyle(level)
			heading := NewHeading("heading", "Heading text", HeadingProps{Level: level})
			heading.Widget.Bounds = fluidui.Rect{X: 4, Y: 6, W: 200, H: metrics.LineHeight}
			if !heading.Widget.PaintControl(r, heading.Widget, fluidui.ControlState{}) {
				t.Fatal("heading painter declined the text run")
			}
			if len(gpu.texts) != 1 {
				t.Fatalf("painted %d text runs, want 1", len(gpu.texts))
			}
			got := gpu.texts[0]
			if got.text != "Heading text" || got.size != metrics.Size || got.weight != metrics.Weight {
				t.Fatalf("text run = %+v, want size %g weight %d", got, metrics.Size, metrics.Weight)
			}
			if got.ink != tc.theme.Foreground {
				t.Fatalf("heading ink = %v, want theme foreground %v", got.ink, tc.theme.Foreground)
			}
			if contrast(got.ink, tc.theme.Background) < 4.5 || contrast(got.ink, tc.theme.Card) < 4.5 {
				t.Fatalf("heading contrast %.2f/%.2f is below 4.5", contrast(got.ink, tc.theme.Background), contrast(got.ink, tc.theme.Card))
			}
		})
	}
}

func TestDisabledHeadingUsesMutedThemeInk(t *testing.T) {
	theme := Light()
	gpu := &headingRecordingGPU{recordingGPU: &recordingGPU{}}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 320, 80, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()

	heading := NewHeading("heading", "Heading text", HeadingProps{Level: HeadingLevel4})
	heading.Widget.Bounds = fluidui.Rect{X: 0, Y: 0, W: 200, H: HeadingStyle(HeadingLevel4).LineHeight}
	heading.Widget.PaintControl(r, heading.Widget, fluidui.ControlState{State: fluidui.State{Disabled: true}})
	if len(gpu.texts) != 1 || gpu.texts[0].ink != theme.MutedForeground {
		t.Fatalf("disabled heading paint = %+v, want muted foreground %v", gpu.texts, theme.MutedForeground)
	}
}

func TestShowcaseIncludesHeadingHierarchyAndExistingSections(t *testing.T) {
	view := fluidui.NewUI()
	view.SetSkin(Skin())
	if err := view.AddTree(NewShowcase()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: ShowcaseWidth, H: ShowcaseHeight}); err != nil {
		t.Fatal(err)
	}
	ids := []string{
		"nanoui-heading-level-1", "nanoui-heading-level-2", "nanoui-heading-level-3",
		"nanoui-heading-level-4", "nanoui-heading-level-5", "nanoui-heading-level-6",
		"nanoui-heading-context::title",
	}
	for _, id := range ids {
		widget, ok := view.Lookup(id)
		if !ok || widget.Kind != fluidui.TextKind {
			t.Fatalf("%s missing or not a heading text widget", id)
		}
		if bounds, ok := view.Bounds(id); !ok || bounds.W <= 0 || bounds.H <= 0 {
			t.Fatalf("%s bounds = %+v, present=%t", id, bounds, ok)
		}
	}
	// The shared showcase must continue to mount the earlier port sections.
	for _, id := range []string{
		"nanoui-card-overview", "nanoui-scrollview-title", "nanoui-divider-horizontal",
		"scroll-view-normal", "nanoui-heading-hierarchy",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("showcase lost %s", id)
		}
	}
}

func TestDemoIncludesHeadingSection(t *testing.T) {
	view := fluidui.NewUI()
	if err := view.AddTree(NewDemo()); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 900}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{
		"nanoui-heading-level-1", "nanoui-heading-level-6", "scroll-view-normal",
	} {
		if _, ok := view.Lookup(id); !ok {
			t.Fatalf("demo is missing %s", id)
		}
	}
}

// Keep the heading ramp honest about its semantic contrast claim even when a
// caller adjusts the base palette.
func TestHeadingRampMaintainsReadableContrast(t *testing.T) {
	for _, theme := range []fluidui.Theme{Light(), Dark()} {
		for level := HeadingLevel1; level <= HeadingLevel6; level++ {
			metrics := HeadingStyle(level)
			if metrics.Weight < 600 {
				t.Fatalf("level %d is not bold enough: %d", level, metrics.Weight)
			}
			if ratio := contrast(theme.Foreground, theme.Card); ratio < 4.5 {
				t.Fatalf("level %d card contrast = %.2f", level, ratio)
			}
		}
	}
}
