package fluidui

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func richTooltipFixture(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 400}
	trigger := idButton("help", "Help").WithBounds(Rect{150, 180, 100, 32}).
		WithTooltipOptions(TooltipOptions{MaxWidth: 240}).WithTooltipContent(
		idText("title", "Save changes").FontSize(12).Weight(600).Height(Px(16)),
		idFlexRow("shortcut",
			idText("label", "Shortcut").FontSize(12), idNewKbd("key", "Ctrl+S")).Gap(8).Align(AlignCenter),
	)
	if err := ui.AddTree(trigger); err != nil {
		t.Fatal(err)
	}
	return ui, trigger.Widget
}

func TestRichTooltipRetainedLayoutThemeAndDismissal(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		ui, trigger := richTooltipFixture(t)
		r, gpu := themeProbeRenderer(t, theme)
		ui.MeasureWidget = r.MeasureWidget
		content := ui.tooltipContent(trigger)
		if content.Open || ui.visible(ui.byID["title"]) {
			t.Fatal("closed tooltip content entered the visible tree")
		}
		if err := ui.Focus(trigger.ID); err != nil {
			t.Fatal(err)
		}
		ui.drawTooltip(r)
		if !content.Open || ui.Focused() != trigger.ID || ui.tooltipBounds(trigger) != content.Bounds || content.Bounds.H <= 28 || content.Bounds.W > 240 {
			t.Fatalf("rich tooltip state/layout: open=%v bounds=%+v focus=%s", content.Open, content.Bounds, ui.Focused())
		}
		for _, id := range []string{"title", "label", "key"} {
			child := ui.byID[id]
			bounds := ui.worldBounds(child)
			if !content.Bounds.Contains(bounds.X, bounds.Y) || bounds.X+bounds.W > content.Bounds.X+content.Bounds.W || bounds.Y+bounds.H > content.Bounds.Y+content.Bounds.H {
				t.Fatalf("%s escaped tooltip bounds: %+v %+v", id, bounds, content.Bounds)
			}
			want := theme.Background
			if theme.Dark {
				want = theme.PopoverForeground
			}
			if gpu.text[child.Text] != want {
				t.Fatalf("%s did not use the tooltip foreground", id)
			}
			if err := ui.Focus(id); err == nil {
				t.Fatalf("descriptive tooltip child %s accepted focus", id)
			}
		}
		if r.Theme != theme || len(ui.overlays) != 0 || slices.Contains(ui.paintOrder(), ui.byID["key"]) {
			t.Fatal("tooltip leaked its theme or content into ordinary overlays/paint order")
		}
		opacity, ink := .2, theme.Background
		if theme.Dark {
			opacity, ink = .1, theme.PopoverForeground
		}
		key := ui.worldBounds(ui.byID["key"])
		if !slices.Contains(gpu.shapes, themeShape{key, theme.Corner(RadiusSM), alpha(ink, opacity)}) || r.inTooltip {
			t.Fatal("keyboard shortcut lost tooltip tint or leaked rendering context")
		}
		ui.KeyDown(KeyEscape, false)
		if content.Open || ui.tooltipOwner() != nil || ui.Focused() != trigger.ID {
			t.Fatal("Escape did not dismiss content and preserve trigger focus")
		}
	}
}

func TestRichTooltipHoverDoesNotClickCoveredWidgets(t *testing.T) {
	ui, trigger := richTooltipFixture(t)
	r, _ := gpuRoutingRenderer(t, 400, 400, 1, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	ui.PointerMove(200, 195)
	ui.drawTooltip(r)
	b := ui.tooltipBounds(trigger)
	clicks := 0
	addWidget(t, ui, &Widget{ID: "covered", Kind: ButtonKind, Bounds: b, OnEvent: func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}})
	ui.PointerMove(200, 178)
	ui.PointerMove(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	if clicks != 0 || ui.tooltipOwner() != trigger {
		t.Fatal("rich tooltip lost hover ownership or activated a covered control")
	}
	if err := ui.Remove(trigger.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"help", "help::tooltip", "title", "shortcut", "label", "key"} {
		if ui.byID[id] != nil {
			t.Fatalf("removing trigger retained child %s", id)
		}
	}
	if ui.tooltipOwner() != nil {
		t.Fatal("removing trigger retained tooltip ownership")
	}
}

func TestRichTooltipValidationIsAtomic(t *testing.T) {
	for _, child := range []Element{
		idButton("child", "Action"), idInput("child"),
		{Widget: &Widget{ID: "child", Kind: TextKind, Draggable: true}},
		{Widget: &Widget{ID: "child", Kind: FlexKind, DropTypes: []string{"card"}}},
		{Widget: &Widget{ID: "child", Kind: CustomKind, component: &componentHooks{key: func(*UI, *Widget, Key, Modifiers) bool { return true }}}},
	} {
		ui := NewUI()
		if err := ui.AddTree(idButton("help", "Help").WithTooltipContent(child)); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("interactive child %s registered or partially mutated UI", child.Widget.Kind)
		}
	}
	ui := NewUI()
	label := idText("label", "Duplicate")
	if err := ui.AddTree(idButton("help", "Help").WithTooltipContent(label, label)); err == nil || len(ui.widgets) != 0 {
		t.Fatal("repeated tooltip content registered or partially mutated UI")
	}
	cycle := idFlexRow("cycle")
	cycle.Children = []Element{cycle}
	cycle.Children[0].Children = cycle.Children
	if err := ui.AddTree(idButton("help", "Help").WithTooltipContent(cycle)); err == nil || len(ui.widgets) != 0 {
		t.Fatal("cyclic tooltip content registered or partially mutated UI")
	}
	for _, width := range []float64{-1, math.Inf(1), math.NaN()} {
		if err := ui.AddTree(idButton("help", "Help").WithTooltip("Help").WithTooltipOptions(TooltipOptions{MaxWidth: width})); err == nil || len(ui.widgets) != 0 {
			t.Fatal("invalid maximum width registered")
		}
	}
}

func TestTooltipBalancedTextAndUnicodeBreaks(t *testing.T) {
	measure := func(s string) float64 { return float64(utf8.RuneCountInString(s)) * 6 }
	for _, tc := range []struct {
		text  string
		width float64
		want  []string
	}{
		{"one two three four five six", 120, []string{"one two three", "four five six"}},
		{"a b\u00a0c d", 18, []string{"a", "b\u00a0c", "d"}},
		{"longword", 6, []string{"longword"}},
		{"你好世界", 12, []string{"你好", "世界"}},
		{"a e\u0301 b", 12, []string{"a", "e\u0301", "b"}},
		{strings.Repeat("word ", 7) + "end", 24, []string{"word", "word", "word", "word", "word", "word", "word", "end"}},
	} {
		if got := tooltipTextLines(tc.text, tc.width, measure); !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %q, want %q", tc.text, got, tc.want)
		}
	}
	if got := collapseTooltipWhitespace(" \tKeep\nthis\u00a0pair\r\ntogether \f"); got != "Keep this\u00a0pair together" {
		t.Fatalf("CSS whitespace normalisation changed nonbreaking text: %q", got)
	}
}

func TestRichTooltipAncestryAndTextContext(t *testing.T) {
	for _, kind := range []Kind{FlexKind, ScrollAreaKind, DialogKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			ui.Viewport = Rect{W: 400, H: 400}
			trigger := idButton("help", "Help").WithBounds(Rect{20, 40, 100, 32}).
				WithTooltipOptions(TooltipOptions{MaxWidth: 240}).WithTooltipContent(idText("text", "Save changes").FontSize(12))
			parent := Element{Widget: &Widget{ID: "parent", Kind: kind, Bounds: Rect{20, 20, 280, 200}, ContentHeight: 600, HideClose: true}, Children: []Element{trigger}}
			if err := ui.AddTree(idNewDirection("rtl", RightToLeft, parent).WithFontFamily(MonospaceFont)); err != nil {
				t.Fatal(err)
			}
			if kind == DialogKind {
				if err := ui.OpenOverlay("parent"); err != nil {
					t.Fatal(err)
				}
			}
			if err := ui.Focus("help"); err != nil {
				t.Fatal(err)
			}
			gpu := &styledRecordingGPU{recordingGPU: recordingGPU{width: 400, height: 400, scale: 1, opacity: 1}}
			r, err := newGPURenderer(400, 400, 1, NeutralDark(), gpu)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			ui.MeasureWidget = r.MeasureWidget
			ui.drawTooltip(r)
			if !slices.Contains(gpu.text, styledTextRecord{"Save changes", MonospaceFont, RightToLeft}) {
				t.Fatal("portal lost inherited font/direction")
			}
			content := ui.tooltipContent(trigger.Widget)
			if content.Bounds.W != 144 || ui.worldBounds(ui.byID["text"]).X != content.Bounds.X+12 {
				t.Fatalf("portal geometry includes ancestor offset or lost font measurement: %+v", content.Bounds)
			}
			if kind == ScrollAreaKind {
				if err := ui.ScrollTo("parent", 0, 20); err != nil {
					t.Fatal(err)
				}
			} else {
				ui.KeyDown(KeyEscape, false)
			}
			if content.Open || ui.tooltipOwner() != nil || ui.Focused() != "help" {
				t.Fatal("dismissal lost trigger focus or retained content")
			}
			if kind == DialogKind && !ui.byID["parent"].Open {
				t.Fatal("Escape dismissed modal together with tooltip")
			}
		})
	}
}

func TestRichTooltipExplicitCloseRemovalAndReflow(t *testing.T) {
	ui, trigger := richTooltipFixture(t)
	r, _ := themeProbeRenderer(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	trigger.Tooltip = "Fallback"
	_ = ui.Focus(trigger.ID)
	ui.drawTooltip(r)
	content := ui.tooltipContent(trigger)
	if err := ui.OpenOverlay(content.ID); err == nil {
		t.Fatal("tooltip opened independently of trigger")
	}
	if err := ui.CloseOverlay(content.ID); err != nil {
		t.Fatal(err)
	}
	if content.Open || ui.tooltipOwner() != nil || ui.Focused() != trigger.ID {
		t.Fatal("explicit close lost focus or retained tooltip")
	}
	ui.dismissedTooltip = ""
	ui.requestTooltip(trigger, true)
	ui.byID["title"].Text = "A longer description"
	ui.drawTooltip(r)
	if content.Bounds.W != 144 {
		t.Fatalf("text update did not remeasure content: %+v", content.Bounds)
	}
	if err := ui.Remove(content.ID); err != nil {
		t.Fatal(err)
	}
	ui.drawTooltip(r)
	if ui.tooltip.size != (Rect{W: 72, H: 28}) || ui.tooltipOwner() != trigger {
		t.Fatal("removing rich content did not restore plain tooltip")
	}
}

func TestRichTooltipFitsShortProseAndGrowingChildren(t *testing.T) {
	for _, tc := range []struct{ grow, width float64 }{{0, 220}, {1, 220}, {0, 0}, {1, 0}} {
		ui := NewUI()
		ui.Viewport = Rect{W: 400, H: 400}
		trigger := idButton("help", "Help").WithBounds(Rect{100, 180, 100, 32}).
			WithTooltipOptions(TooltipOptions{MaxWidth: tc.width}).WithTooltipContent(
			idNewTypography("prose", "Saved", TypographyProps{Style: SmallText}).Grow(tc.grow),
		)
		if err := ui.AddTree(trigger); err != nil {
			t.Fatal(err)
		}
		r, _ := themeProbeRenderer(t, NeutralLight())
		ui.MeasureWidget = r.MeasureWidget
		_ = ui.Focus("help")
		ui.drawTooltip(r)
		if b := ui.tooltipContent(trigger.Widget).Bounds; b.W != 59 || b.H != 32 {
			t.Fatalf("grow=%g, width=%g: tooltip did not shrink to short prose: %+v", tc.grow, tc.width, b)
		}
		if tc.width > 0 {
			ui.byID["prose"].Text = "Keep your work safe while you move between projects."
			ui.drawTooltip(r)
			wide := ui.tooltipContent(trigger.Widget).Bounds
			ui.Viewport.W = 140
			ui.drawTooltip(r)
			narrow := ui.tooltipContent(trigger.Widget).Bounds
			if narrow.W != 140 || narrow.H <= wide.H || ui.tooltipOwner() != trigger.Widget || ui.Focused() != trigger.Widget.ID {
				t.Fatalf("open rich tooltip did not reflow while retaining ownership: wide=%+v narrow=%+v", wide, narrow)
			}
		}
	}
}

func TestWrappedTooltipReflowsAndPreservesShortGeometry(t *testing.T) {
	r, gpu := themeProbeRenderer(t, NeutralLight())
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 400}
	w := idButton("help", "Help").WithBounds(Rect{150, 180, 100, 32}).WithTooltip("Help").WithTooltipOptions(TooltipOptions{MaxWidth: 200})
	if err := ui.AddTree(w); err != nil {
		t.Fatal(err)
	}
	_ = ui.Focus("help")
	ui.drawTooltip(r)
	if ui.tooltip.size != (Rect{W: 48, H: 28}) {
		t.Fatalf("short tooltip changed geometry: %+v", ui.tooltip.size)
	}
	w.Widget.Tooltip = "Native text wraps to keep every word readable when the available width changes."
	ui.drawTooltip(r)
	wide := ui.tooltip.size
	if wide.H <= 28 || wide.W != 200 {
		t.Fatalf("long tooltip did not wrap: %+v", wide)
	}
	ui.Viewport.W = 140
	ui.drawTooltip(r)
	if ui.tooltip.size.W != 140 || ui.tooltip.size.H <= wide.H {
		t.Fatalf("narrow viewport did not reflow: wide=%+v narrow=%+v", wide, ui.tooltip.size)
	}
	if len(gpu.text) < 5 {
		t.Fatal("wrapped lines were not submitted as native text")
	}
}
