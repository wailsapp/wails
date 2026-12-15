package fluidui

import (
	"encoding/json"
	"image/color"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTooltipTextCollapsesOnlyCSSWhitespace(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"", ""},
		{" \t\n\r\f ", ""},
		{" \tKeep\nthis\u00a0pair\r\ntogether \f", "Keep this\u00a0pair together"},
		{"Keep\vvertical\u2003space", "Keep\vvertical\u2003space"},
	} {
		if got := collapseTooltipWhitespace(tc.text); got != tc.want {
			t.Errorf("normalize %q: got %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestTooltipTextBalancesWithoutSplittingNonbreakingRuns(t *testing.T) {
	measure := func(text string) float64 { return float64(utf8.RuneCountInString(text)) * 6 }
	for _, tc := range []struct {
		name, text string
		width      float64
		want       []string
	}{
		{"balanced", "one two three four five six", 120, []string{"one two three", "four five six"}},
		{"nonbreaking space", "a b\u00a0c d", 18, []string{"a", "b\u00a0c", "d"}},
		{"long word", "longword", 6, []string{"longword"}},
		{"combining mark", "a e\u0301 b", 12, []string{"a", "e\u0301", "b"}},
		{"joined emoji", "a 👨‍👩‍👧‍👦 b", 12, []string{"a", "👨‍👩‍👧‍👦", "b"}},
		{"flag cluster", "a 🇦🇺 b", 6, []string{"a", "🇦🇺", "b"}},
		// This tests Unicode break boundaries only, not font fallback/rendering.
		{"ideographic breaks", "你好世界", 12, []string{"你好", "世界"}},
		{"over six lines stays greedy", strings.Repeat("word ", 7) + "end", 24, []string{"word", "word", "word", "word", "word", "word", "word", "end"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tooltipTextLines(tc.text, tc.width, measure); !slices.Equal(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTooltipTextSoftHyphenUsesVisibleAdvanceAtBreak(t *testing.T) {
	measure := func(text string) float64 {
		width := 0.
		for _, ch := range text {
			switch ch {
			case '\u00ad': // Discretionary hyphens are invisible unless selected.
			case '\u2010':
				width += 5
			case 'i':
				width++ // A continuation can be narrower than the visible hyphen.
			default:
				width += 6
			}
		}
		return width
	}
	greedyPrefix := strings.Repeat("zzzz ", 7)
	greedyLines := []string{"zzzz", "zzzz", "zzzz", "zzzz", "zzzz", "zzzz", "zzzz"}
	for _, tc := range []struct {
		name, text string
		width      float64
		want       []string
	}{
		{"unbroken", "abc\u00addef", 36, []string{"abcdef"}},
		{"normal space after soft hyphen", "foo\u00ad bar", 18, []string{"foo", "bar"}},
		{"leading soft hyphen", "\u00adfoo bar", 18, []string{"foo", "bar"}},
		{"trailing soft hyphen", "foo bar\u00ad", 18, []string{"foo", "bar"}},
		{"thin continuation fits past hyphen", "ab\u00adi zz", 16, []string{"abi", "zz"}},
		{"balanced break", "abc\u00addef", 23, []string{"abc‐", "def"}},
		{"multiple breaks", "ab\u00adcd\u00adef", 17, []string{"ab‐", "cd‐", "ef"}},
		{"greedy fits visible hyphen", greedyPrefix + "a bc\u00adde", 29, append(slices.Clone(greedyLines), "a bc‐", "de")},
		{"greedy reserves visible hyphen", greedyPrefix + "a bc\u00adde", 28, append(slices.Clone(greedyLines), "a", "bcde")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lines := tooltipTextLines(tc.text, tc.width, measure)
			visible := make([]string, len(lines))
			for i, line := range lines {
				visible[i] = strings.ReplaceAll(line, "\u00ad", "")
				if width := measure(line); width > tc.width {
					t.Errorf("line %q advances %g past limit %g", line, width, tc.width)
				}
			}
			if !slices.Equal(visible, tc.want) {
				t.Fatalf("visible lines = %q, want %q", visible, tc.want)
			}
		})
	}
}

func TestTooltipTextWhitespaceOnlyHasNoWrappedRows(t *testing.T) {
	ui, trigger, r, gpu := tooltipTextFixture(t)
	trigger.Tooltip = " \t\n\r\f "
	ui.drawTooltip(r)
	if ui.tooltip.size != (Rect{W: 24, H: 12}) || len(ui.tooltip.text.lines) != 0 || gpu.texts != 0 || gpu.fills != 1 {
		t.Fatalf("collapsed empty text drew a row: size=%+v lines=%q text=%d fills=%d", ui.tooltip.size, ui.tooltip.text.lines, gpu.texts, gpu.fills)
	}
	measured := gpu.measurements
	ui.drawTooltip(r)
	if gpu.measurements != measured || gpu.texts != 0 {
		t.Fatal("empty wrapped layout was not cached without text rows")
	}
	trigger.TooltipOptions.MaxWidth = 0
	ui.drawTooltip(r)
	if ui.tooltip.size.H != 28 || len(gpu.labels) != 1 || gpu.labels[0].text != trigger.Tooltip || !gpu.centered[0] {
		t.Fatal("legacy whitespace-only tooltip changed its original row")
	}
}

// Reuse the existing GPU text recorder; only measurement counting is new.
type tooltipTextGPU struct {
	*componentIconGPU
	measurements int
	centered     []bool
}

func (g *tooltipTextGPU) Measure(text string, size float64, weight int) (float64, float64) {
	g.measurements++
	return g.componentIconGPU.Measure(text, size, weight)
}

func (g *tooltipTextGPU) Text(bounds Rect, text string, size float64, weight int, ink color.Color, center bool, spacing float64) {
	g.centered = append(g.centered, center)
	g.componentIconGPU.Text(bounds, text, size, weight, ink, center, spacing)
}

func tooltipTextFixture(t *testing.T) (*UI, *Widget, *Renderer, *tooltipTextGPU) {
	t.Helper()
	r, recorder := componentRenderer(t, NeutralLight())
	gpu := &tooltipTextGPU{componentIconGPU: recorder}
	r.gpu = gpu
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 400}
	trigger := &Widget{ID: "help", Kind: ButtonKind, Bounds: Rect{20, 200, 100, 32},
		Tooltip:        "Native text wraps to keep every word readable when the available width changes.",
		TooltipOptions: &TooltipOptions{MaxWidth: 220, CollisionPadding: 8}}
	addWidget(t, ui, trigger)
	if !ui.FocusWidget(trigger.ID) {
		t.Fatal("could not focus tooltip trigger")
	}
	return ui, trigger, r, gpu
}

func TestTooltipTextSharedFixturesRouteLinesThroughGPU(t *testing.T) {
	data, err := os.ReadFile("testdata/tooltip-text.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		Name, Text      string
		Width, MaxWidth float64
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) < 5 {
		t.Fatalf("plain shared fixtures lost original cases: count = %d", len(fixtures))
	}
	for _, tc := range fixtures {
		t.Run(tc.Name, func(t *testing.T) {
			ui, trigger, r, gpu := tooltipTextFixture(t)
			ui.Viewport.W, trigger.Tooltip, trigger.TooltipOptions.MaxWidth = tc.Width, tc.Text, tc.MaxWidth
			ui.drawTooltip(r)
			bounds := ui.tooltipBounds(trigger)
			if bounds.W > min(tc.MaxWidth, tc.Width-16) || bounds.H != 12+16*float64(len(gpu.labels)) {
				t.Fatalf("wrapped border box does not fit lines/viewport: %+v, %d lines", bounds, len(gpu.labels))
			}
			var lines []string
			for index, call := range gpu.labels {
				want := Rect{bounds.X + 12, bounds.Y + 6 + 16*float64(index), bounds.W - 24, 16}
				if call.bounds != want || call.ink != r.Theme.Background || call.opacity != 1 || gpu.centered[index] != (len(gpu.labels) == 1) {
					t.Errorf("line %d drawing = %+v, want bounds %+v with tooltip foreground", index, call, want)
				}
				lines = append(lines, call.text)
			}
			got, wantText := strings.Join(lines, " "), collapseTooltipWhitespace(tc.Text)
			if strings.Contains(wantText, "\u00ad") {
				got = strings.ReplaceAll(got, "\u2010 ", "")
				wantText = strings.ReplaceAll(wantText, "\u00ad", "")
			}
			if got != wantText {
				t.Fatalf("wrapping lost text/nonbreaking spaces: %q", got)
			}
			if gpu.fills != 1 || gpu.bitmaps != 0 || gpu.texts != len(lines) {
				t.Fatalf("GPU routing: fills=%d text=%d bitmaps=%d", gpu.fills, gpu.texts, gpu.bitmaps)
			}
			assertOnlyGPUStorage(t, r)
			// Browser/native tests consume the fixture's exact font-dependent
			// bounds and lines. This recorder deliberately uses synthetic advances.
		})
	}
}

func TestTooltipTextMaximumWidthValidationIsAtomic(t *testing.T) {
	for _, width := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		ui := NewUI()
		valid := &Widget{ID: "valid", Kind: ButtonKind}
		invalid := &Widget{ID: "invalid", Kind: ButtonKind, Tooltip: "Help", TooltipOptions: &TooltipOptions{MaxWidth: width}}
		if err := ui.AddWidgets(valid, invalid); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid MaxWidth %v registered or partly mutated the tree", width)
		}
	}
}

func TestTooltipTextMaximumWidthAndViewportReflow(t *testing.T) {
	ui, trigger, r, _ := tooltipTextFixture(t)
	wide := ui.prepareTooltipText(r, trigger)
	ui.Viewport.W = 160
	narrow := ui.prepareTooltipText(r, trigger)
	if wide.size.W != 220 || narrow.size.W != 144 || narrow.size.H <= wide.size.H {
		t.Fatalf("viewport failed to reflow: wide=%+v narrow=%+v", wide.size, narrow.size)
	}
	trigger.TooltipOptions.DisableCollisions = true
	if got := ui.prepareTooltipText(r, trigger); got.size != wide.size || !slices.Equal(got.lines, wide.lines) {
		t.Fatal("DisableCollisions did not preserve configured text width")
	}
	trigger.TooltipOptions.DisableCollisions = false
	for _, tc := range []struct{ viewport, maximum float64 }{{20, 220}, {400, 1}, {400, 24}} {
		ui.Viewport.W, trigger.TooltipOptions.MaxWidth = tc.viewport, tc.maximum
		if got := ui.prepareTooltipText(r, trigger); got.size.W != 24 {
			t.Fatalf("padding minimum violated at viewport=%g maximum=%g: %+v", tc.viewport, tc.maximum, got.size)
		}
	}
}

func TestTooltipTextLayoutCacheTracksMeasurementInputs(t *testing.T) {
	for _, change := range []struct {
		name   string
		mutate func(*UI, *Widget, *Renderer)
	}{
		{"text", func(_ *UI, w *Widget, _ *Renderer) { w.Tooltip += " More help." }},
		{"font", func(_ *UI, _ *Widget, r *Renderer) { r.Font = "changed font" }},
		{"font file", func(_ *UI, _ *Widget, r *Renderer) { r.fontFile = "changed.ttf" }},
		{"density", func(_ *UI, _ *Widget, r *Renderer) { r.scale = 1.25 }},
		{"maximum", func(_ *UI, w *Widget, _ *Renderer) { w.TooltipOptions.MaxWidth = 180 }},
		{"viewport", func(ui *UI, _ *Widget, _ *Renderer) { ui.Viewport.W = 160 }},
		{"padding", func(ui *UI, w *Widget, _ *Renderer) { ui.Viewport.W = 230; w.TooltipOptions.CollisionPadding = 20 }},
	} {
		t.Run(change.name, func(t *testing.T) {
			ui, trigger, r, gpu := tooltipTextFixture(t)
			ui.drawTooltip(r)
			initial := gpu.measurements
			ui.drawTooltip(r)
			if initial == 0 || gpu.measurements != initial {
				t.Fatal("unchanged tooltip remeasured its text")
			}
			change.mutate(ui, trigger, r)
			ui.drawTooltip(r)
			if gpu.measurements == initial {
				t.Fatal("measurement input changed but cached text layout was reused")
			}
			updated := gpu.measurements
			ui.drawTooltip(r)
			if gpu.measurements != updated {
				t.Fatal("updated layout was not cached")
			}
		})
	}
}

func TestTooltipTextCacheReusesEffectiveWidthButNotRenderer(t *testing.T) {
	ui, trigger, r, gpu := tooltipTextFixture(t)
	ui.drawTooltip(r)
	initial := gpu.measurements
	ui.Viewport.W = 500 // The maximum remains 220, so the line layout is unchanged.
	trigger.TooltipOptions.Side = TooltipBottom
	ui.drawTooltip(r)
	if gpu.measurements != initial {
		t.Fatal("position or uncapped viewport change invalidated text measurements")
	}
	_, _, replacement, other := tooltipTextFixture(t)
	ui.drawTooltip(replacement)
	if other.measurements == 0 || gpu.measurements != initial {
		t.Fatal("replacement renderer did not measure its own tooltip")
	}
}

func TestTooltipTextShortZeroAndManualCompatibility(t *testing.T) {
	ui, trigger, r, gpu := tooltipTextFixture(t)
	trigger.Tooltip = "Help"
	ui.drawTooltip(r)
	if ui.tooltip.size != (Rect{W: 48, H: 28}) || len(gpu.labels) != 1 || gpu.labels[0].text != "Help" {
		t.Fatalf("short text geometry changed: %+v %+v", ui.tooltip.size, gpu.labels)
	}
	trigger.Tooltip = "  Keep\tthis\ntext unchanged  "
	trigger.TooltipOptions.MaxWidth = 0
	ui.Viewport.W = 50
	gpu.labels = nil
	gpu.centered = nil
	ui.drawTooltip(r)
	if ui.tooltip.size.H != 28 || ui.tooltip.size.W <= ui.Viewport.W || len(gpu.labels) != 1 || gpu.labels[0].text != trigger.Tooltip || !gpu.centered[0] {
		t.Fatal("zero maximum opted legacy tooltip into normalization or wrapping")
	}
	trigger.TooltipBounds = Rect{11, 13, 140, 40}
	trigger.TooltipOptions.MaxWidth = 24
	gpu.labels = nil
	gpu.centered = nil
	ui.drawTooltip(r)
	legacy, other := componentRenderer(t, NeutralLight())
	legacy.Tooltip(trigger.TooltipBounds, trigger.Tooltip)
	if !slices.Equal(gpu.labels, other.labels) || ui.tooltipBounds(trigger) != trigger.TooltipBounds || !gpu.centered[0] {
		t.Fatal("manual TooltipBounds no longer paint the legacy unwrapped text")
	}
}

func TestTooltipTextReflowUpdatesPointerBounds(t *testing.T) {
	ui, trigger, r, _ := tooltipTextFixture(t)
	ui.drawTooltip(r)
	oldBounds := ui.tooltipBounds(trigger)
	ui.Viewport.W = 160
	ui.drawTooltip(r)
	bounds := ui.tooltipBounds(trigger)
	x, y := bounds.X+2, bounds.Y+2
	if bounds.H <= oldBounds.H || oldBounds.Contains(x, y) {
		t.Fatalf("fixture did not expose newly grown text region: old=%+v new=%+v", oldBounds, bounds)
	}
	clicks := 0
	addWidget(t, ui, &Widget{ID: "covered", Kind: ButtonKind, Bounds: bounds, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	ui.PointerMove(x, y)
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if clicks != 0 || ui.tooltipOwner() != trigger || ui.focused != trigger.ID {
		t.Fatal("newly grown tooltip text lost ownership or clicked the covered control")
	}
}
