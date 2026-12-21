package fluidui

import (
	"image/color"
	"slices"
	"testing"
	"time"
)

// fillRecorder keeps each fill's rectangle and colour.
type fillRecorder struct {
	*recordingGPU
	rects  []Rect
	colors []color.NRGBA
}

func (g *fillRecorder) Fill(b Rect, radius float64, c color.Color) {
	g.rects = append(g.rects, b)
	g.colors = append(g.colors, color.NRGBAModel.Convert(c).(color.NRGBA))
	g.recordingGPU.Fill(b, radius, c)
}

func newFillRecorder(t *testing.T, theme Theme) (*Renderer, *fillRecorder) {
	t.Helper()
	g := &fillRecorder{recordingGPU: &recordingGPU{width: 400, height: 200, scale: 1, opacity: 1}}
	r, err := newGPURenderer(400, 200, 1, theme, g)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	return r, g
}

func TestStatusDotRejectsAnEmptyIDAndAnUnknownTone(t *testing.T) {
	if idNewStatusDot("", StatusDotProps{}).Err() == nil {
		t.Fatal("an empty ID was accepted")
	}
	if idNewStatusDot("dot", StatusDotProps{Tone: "chartreuse"}).Err() == nil {
		t.Fatal("an unknown tone was accepted")
	}
	if err := NewUI().AddTree(idNewStatusDot("dot", StatusDotProps{Tone: "chartreuse"})); err == nil {
		t.Fatal("AddTree took an element whose constructor failed")
	}
}

func TestStatusDotIsAnEightPixelDotCentredInARow(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(idFlexRow("row", idNewStatusDot("dot", StatusDotProps{Tone: ToneSuccess}), idText("name", "Claude Code")).Gap(8).Size(300, 32)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 300, H: 32}); err != nil {
		t.Fatal(err)
	}
	dot, _ := ui.Bounds("dot")
	if dot.W != 8 || dot.H != 8 || dot.Y != 12 {
		t.Fatalf("dot %+v, want 8x8 centred in a 32px row", dot)
	}
	name, _ := ui.Bounds("name")
	if name.X != dot.X+dot.W+8 {
		t.Fatalf("text at %v, want beside the dot", name.X)
	}
}

func TestStatusDotColourComesFromItsTone(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		for tone, want := range map[Tone]color.NRGBA{
			ToneSuccess: toneInk(ToneSuccess, theme), ToneWarning: toneInk(ToneWarning, theme),
			ToneDestructive: theme.Destructive, ToneMuted: theme.MutedForeground, ToneNone: theme.MutedForeground,
		} {
			ui := NewUI()
			var dot *StatusDot
			if err := ui.AddTree(idNewStatusDot("dot", StatusDotProps{Tone: tone}).Into(&dot).WithBounds(Rect{W: 8, H: 8})); err != nil {
				t.Fatal(err)
			}
			r, g := newFillRecorder(t, theme)
			ui.Draw(r)
			if !slices.Contains(g.colors, want) {
				t.Errorf("%s in %v: fills %v, want %v", tone, theme.Dark, g.colors, want)
			}
		}
	}
	var dot *StatusDot
	ui := NewUI()
	if err := ui.AddTree(idNewStatusDot("dot", StatusDotProps{Tone: ToneWarning}).Into(&dot).WithBounds(Rect{W: 8, H: 8})); err != nil {
		t.Fatal(err)
	}
	dot.SetTone(ToneDestructive)
	r, g := newFillRecorder(t, NeutralLight())
	ui.Draw(r)
	if dot.Tone() != ToneDestructive || !slices.Contains(g.colors, NeutralLight().Destructive) {
		t.Fatal("SetTone did not recolour the dot", g.colors)
	}
}

func TestStatusDotPulsesOnlyWhileAskedAndMotionIsAllowed(t *testing.T) {
	ui := NewUI()
	var dot *StatusDot
	if err := ui.AddTree(idNewStatusDot("dot", StatusDotProps{Tone: ToneWarning, Pulse: true}).Into(&dot).WithBounds(Rect{W: 8, H: 8})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 100, H: 100}); err != nil {
		t.Fatal(err)
	}
	if !ui.HasPendingTimers() || !ui.Update(time.Second) {
		t.Fatal("a pulsing dot asked for no frames")
	}
	seen := map[float64]bool{}
	for _, at := range []time.Duration{0, 400 * time.Millisecond, 800 * time.Millisecond} {
		ui.Update(at)
		seen[dot.opacity()] = true
	}
	if len(seen) < 3 || seen[0] {
		t.Fatalf("opacities %v: the pulse should fade without vanishing", seen)
	}
	ui.ReducedMotion = true
	ui.Update(1300 * time.Millisecond)
	if dot.opacity() != 1 || ui.HasPendingTimers() {
		t.Fatal("with reduced motion the dot should be solid and still")
	}
	ui.ReducedMotion = false
	ui.Update(1400 * time.Millisecond) // the window hears motion return
	dot.SetPulse(false)
	if dot.Pulse() || dot.opacity() != 1 || ui.HasPendingTimers() || ui.Update(2*time.Second) {
		t.Fatal("a dot that stopped pulsing still asks for frames")
	}
	dot.SetPulse(true)
	if !ui.HasPendingTimers() {
		t.Fatal("SetPulse(true) did not start the pulse")
	}
}

func TestStatusDotLabelIsItsNameAndTooltip(t *testing.T) {
	ui := NewUI()
	var dot *StatusDot
	if err := ui.AddTree(idFlexRow("row",
		idNewStatusDot("dot", StatusDotProps{Tone: ToneWarning, Pulse: true, Label: "Agent running"}).Into(&dot),
		idNewStatusDot("plain", StatusDotProps{Tone: ToneSuccess})).Size(200, 40)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 200, H: 40}); err != nil {
		t.Fatal(err)
	}
	node := accessibleNode(t, ui, "dot")
	if node.Role != AccessibilityImage || node.Name != "Agent running" {
		t.Fatalf("node %+v", node)
	}
	if slices.ContainsFunc(ui.AccessibilityTree(), func(n AccessibilityNode) bool { return n.WidgetID == "plain" }) {
		t.Fatal("a dot with no label should be decoration")
	}
	dot.SetLabel("Idle")
	if accessibleNode(t, ui, "dot").Name != "Idle" || dot.Label() != "Idle" {
		t.Fatal("SetLabel did not rename the dot")
	}
	for _, w := range ui.focusOrder() {
		if w.ID == "dot" && ui.tabStop(w) {
			t.Fatal("a status dot is not a keyboard stop")
		}
	}
	b, _ := ui.Bounds("dot")
	ui.PointerMove(b.X+4, b.Y+4)
	ui.Update(5 * time.Second)
	ui.Update(10 * time.Second)
	if ui.tooltip.owner != "dot" {
		t.Fatalf("pointing at the dot showed no tooltip (owner %q)", ui.tooltip.owner)
	}
}

func TestToneDestructiveAccentsAnyElement(t *testing.T) {
	theme := NeutralDark()
	w := &Widget{Kind: BadgeKind, Tone: ToneDestructive}
	if ink, ok := w.accent(theme); !ok || ink != theme.Destructive {
		t.Fatal("ToneDestructive is not the theme's destructive colour", ink)
	}
	if !validTone(ToneDestructive) || validTone("chartreuse") {
		t.Fatal("tone validation")
	}
	if slices.Contains(Tones(), ToneDestructive) {
		t.Fatal("Tones lists accent tones only")
	}
}

func TestStatusDotLetsPressesThroughToItsRow(t *testing.T) {
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	rows := NewProperty([]string{"claude", "codex"})
	chosen := NewProperty("")
	list := idList("agents", rows, func(name string) Element {
		return idFlexRow("row", idNewStatusDot("dot", StatusDotProps{Tone: ToneSuccess, Label: "Idle"}), idText("name", name)).Gap(8).Height(Px(32))
	}).Key(func(name string) string { return name }).Select(chosen).Size(300, 100)
	header := idFlexRow("more-header", idNewStatusDot("more-dot", StatusDotProps{Tone: ToneWarning, Label: "Running"}), idText("more-name", "Claude Code")).Gap(8).Trigger("more")
	header.Widget.OnKey = func(Key, Modifiers) bool { return false } // a keyboard stop, as a ToolCall's header is
	disclosure := idNewCollapsible("more", CollapsibleProps{}, header, idNewCollapsibleContent("more-body", idText("more-text", "Details")))
	if err := ui.AddTree(idFlexColumn("root", list, disclosure).Size(300, 300)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if err := ui.Layout(Rect{W: 300, H: 300}); err != nil {
		t.Fatal(err)
	}
	var dot *Widget
	for _, w := range ui.widgets {
		if w.Kind == CustomKind && w.Tooltip == "Idle" {
			dot = w
			break
		}
	}
	b := ui.worldBounds(dot)
	ui.PointerMove(b.X+4, b.Y+4)
	if ui.Hovered() != dot.ID {
		t.Fatal("the pointer is not over the dot, so it cannot show its tooltip")
	}
	ui.PointerDown(b.X+4, b.Y+4)
	ui.PointerUp(b.X+4, b.Y+4)
	if chosen.Get() != "claude" {
		t.Fatalf("clicking the dot in a row chose %q, not the row", chosen.Get())
	}
	b = ui.worldBounds(ui.byID["more-dot"])
	ui.PointerDown(b.X+4, b.Y+4)
	ui.PointerUp(b.X+4, b.Y+4)
	if !ui.byID["more"].Open {
		t.Fatal("clicking the dot in a trigger row did not open what it triggers")
	}
}
