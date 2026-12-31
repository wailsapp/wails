package view

import (
	"strings"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

const longText = "This sentence is long enough that it has to wrap on to several lines inside a narrow card, and none of it may be clipped."

func (h *harness) bounds(id string) fluidui.Rect {
	h.t.Helper()
	bounds, ok := h.native.UI.Bounds(id)
	if !ok {
		h.t.Fatalf("no bounds for %s", id)
	}
	return bounds
}

func TestDismissibleAlertCloses(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "a", "type": "alert", "props": {"title": "T", "message": "M", "dismissible": true}}`)
	id := viewdoc.WidgetID("a")
	h.press(id + "::dismiss")
	h.settle()
	if !h.widget(id).Hidden {
		t.Fatal("the alert stayed open")
	}
}

type recordingClipboard struct {
	mu   sync.Mutex
	text string
}

func (c *recordingClipboard) ReadText() (string, error) { return "", nil }
func (c *recordingClipboard) WriteText(text string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.text = text
	return nil
}

func TestCopyableCodeCopiesItsLiveText(t *testing.T) {
	bindings := NewBindings()
	text := fluidui.NewProperty("first")
	Bind(bindings, "t.text", text)
	h := mountNodes(t, bindings, `{"id": "c", "type": "code", "props": {"copyable": true, "block": true},
	  "bindings": {"text": {"source": "t.text", "mode": "oneWay"}}}`)
	clipboard := &recordingClipboard{}
	h.native.UI.Clipboard = clipboard
	text.Set("second")
	h.settle()
	h.press(viewdoc.WidgetID("c") + "::copy")
	if clipboard.text != "second" {
		t.Fatalf("copied %q", clipboard.text)
	}
}

func TestAccordionGroupKeepsOneOpen(t *testing.T) {
	section := func(id string) string {
		return `{"id": "` + id + `", "type": "accordion", "props": {"title": "` + id + `", "group": "g", "open": true}, "children": [{"id": "` + id + `t", "type": "text"}]}`
	}
	h := mountNodes(t, NewBindings(), section("one"), section("two"), `{"id": "alone", "type": "accordion", "props": {"title": "x", "open": true}}`)
	one, two, alone := viewdoc.WidgetID("one"), viewdoc.WidgetID("two"), viewdoc.WidgetID("alone")
	if !h.widget(one).Open || h.widget(two).Open {
		t.Fatalf("a file opening both must show the first: %v %v", h.widget(one).Open, h.widget(two).Open)
	}
	h.press(two + "::trigger")
	h.settle()
	if h.widget(one).Open || !h.widget(two).Open {
		t.Fatalf("opening two: one %v, two %v", h.widget(one).Open, h.widget(two).Open)
	}
	if !h.widget(alone).Open {
		t.Fatal("an accordion outside the group closed")
	}
}

func TestThemeToggleVariantsSwitchTheAppearance(t *testing.T) {
	t.Run("switch", func(t *testing.T) {
		h := mountNodes(t, NewBindings(), `{"id": "t", "type": "theme-toggle", "props": {"variant": "switch"}, "events": {"click": "t.fire"}}`)
		id := viewdoc.WidgetID("t")
		if h.widget(id).Kind != fluidui.SwitchKind {
			t.Fatalf("kind = %v", h.widget(id).Kind)
		}
		h.press(id)
		h.settle()
		h.settle()
		if !h.native.Theme.Dark || !h.widget(id).Checked {
			t.Fatalf("dark %v, checked %v", h.native.Theme.Dark, h.widget(id).Checked)
		}
		<-h.fired
		h.press(id)
		h.settle()
		h.settle()
		if h.native.Theme.Dark || h.widget(id).Checked {
			t.Fatal("the second press did not return to light")
		}
	})
	t.Run("segmented", func(t *testing.T) {
		h := mountNodes(t, NewBindings(), `{"id": "t", "type": "theme-toggle", "props": {"variant": "segmented"}}`)
		id := viewdoc.WidgetID("t")
		if !h.widget(id + "::light").Checked {
			t.Fatal("light is not marked")
		}
		h.press(id + "::dark")
		h.settle()
		h.settle()
		if !h.native.Theme.Dark || !h.widget(id+"::dark").Checked || h.widget(id+"::light").Checked {
			t.Fatalf("dark %v", h.native.Theme.Dark)
		}
		h.press(id + "::dark") // Pressing the side already chosen changes nothing.
		h.settle()
		h.settle()
		if !h.native.Theme.Dark || !h.widget(id+"::dark").Checked {
			t.Fatal("pressing dark again left dark")
		}
		h.press(id + "::light")
		h.settle()
		h.settle()
		if h.native.Theme.Dark {
			t.Fatal("light did not switch back")
		}
		h.press(id + "::system")
		h.settle()
		if !h.widget(id+"::system").Checked || h.widget(id+"::light").Checked || h.widget(id+"::dark").Checked {
			t.Fatal("System is not the side marked")
		}
		if h.view.appearance != AppearanceSystem {
			t.Fatalf("appearance %v after System", h.view.appearance)
		}
	})
}

func TestReadoutsFollowTheirControl(t *testing.T) {
	bindings := NewBindings()
	level := fluidui.NewProperty(10.)
	Bind(bindings, "t.level", level)
	h := mountNodes(t, bindings,
		`{"id": "s", "type": "slider", "props": {"label": "L", "showValue": true}, "bindings": {"value": {"source": "t.level", "mode": "twoWay"}}}`,
		`{"id": "p", "type": "progress", "props": {"label": "L", "showValue": true}, "bindings": {"value": {"source": "t.level", "mode": "oneWay"}}}`,
		`{"id": "plain", "type": "progress"}`,
		`{"id": "busy", "type": "progress", "props": {"indeterminate": true, "showValue": true}}`)
	level.Set(60)
	h.settle()
	if got := h.view.control("s").Value; got != 60 {
		t.Fatalf("slider = %v", got)
	}
	if got := h.view.control("p").Value; got != .6 {
		t.Fatalf("progress = %v", got)
	}
	for _, id := range []string{"s", "p"} {
		h.widget(viewdoc.WidgetID(id) + "::head::value")
	}
	if control := h.view.control("plain"); control.Kind != fluidui.ProgressKind || control.ID != viewdoc.WidgetID("plain") {
		t.Fatalf("a plain progress changed shape: %+v", control.ID)
	}
	if busy := h.view.control("busy"); !busy.Indeterminate {
		t.Fatal("indeterminate was lost")
	}
	if _, ok := h.native.UI.Lookup(viewdoc.WidgetID("busy") + "::head::value"); ok {
		t.Fatal("work of unknown length has no percentage")
	}
}

func TestChoiceLabelsKeepSetChoiceWorking(t *testing.T) {
	bindings := NewBindings()
	choice := fluidui.NewProperty("b")
	Bind(bindings, "t.choice", choice)
	h := mountNodes(t, bindings,
		`{"id": "r", "type": "radio-group", "props": {"label": "Plan", "options": ["a", "b"]}, "bindings": {"value": {"source": "t.choice", "mode": "twoWay"}}}`,
		`{"id": "g", "type": "toggle-group", "props": {"label": "Side", "options": ["a", "b"]}, "bindings": {"value": {"source": "t.choice", "mode": "twoWay"}}}`)
	radio, toggle := viewdoc.WidgetID("r"), viewdoc.WidgetID("g")
	if h.widget(radio+"::caption").Text != "Plan" || h.widget(toggle+"::caption").Text != "Side" {
		t.Fatal("a caption is missing")
	}
	if !h.widget(radio+"::row1::option1").Checked || !h.widget(toggle+"::option1").Checked {
		t.Fatal("the bound choice is not shown")
	}
	h.press(toggle + "::option0")
	h.settle()
	if choice.Get() != "a" || !h.widget(radio+"::row0::option0").Checked {
		t.Fatalf("choice = %q", choice.Get())
	}
}

func TestWrappedTextTakesTheHeightItNeeds(t *testing.T) {
	for _, family := range []string{skins.Borealis, skins.Australis} {
		t.Run(family, func(t *testing.T) {
			bindings := NewBindings()
			status := fluidui.NewProperty("")
			Bind(bindings, "t.status", status)
			card := `{"id": "c", "type": "card", "props": {"title": "` + longText + `", "description": "` + longText + `", "padding": "12px"}, "style": {"width": "200px"}, "children": [
			  {"id": "t", "type": "text", "props": {"text": "` + longText + `"}},
			  {"id": "live", "type": "text", "props": {"text": ""}, "bindings": {"text": {"source": "t.status", "mode": "oneWay"}}},
			  {"id": "after", "type": "text", "props": {"text": "after"}}]}`
			h := mountFamily(t, family, bindings, card)
			id := viewdoc.WidgetID
			text := h.bounds(id("t"))
			if text.H < 20*4 {
				t.Fatalf("long text is %v tall", text.H)
			}
			if text.W > 176 {
				t.Fatalf("text is wider than the card allows: %v", text.W)
			}
			for _, part := range []string{"::title", "::description"} {
				if got := h.bounds(id("c") + part); got.H < 20*3 {
					t.Errorf("%s is %v tall", part, got.H)
				}
			}
			after := h.bounds(id("after"))
			if blank := h.bounds(id("live")); blank.H != 20 {
				t.Fatalf("blank text must keep its line: %v", blank.H)
			}
			status.Set(longText)
			h.settle()
			if grown := h.bounds(id("live")); grown.H < 20*4 {
				t.Fatalf("live text is %v tall", grown.H)
			}
			if moved := h.bounds(id("after")); moved.Y <= after.Y {
				t.Fatal("what follows live text did not move")
			}
		})
	}
}

func TestShortTextHugsAndALineBreakCounts(t *testing.T) {
	h := mountNodes(t, NewBindings(),
		`{"id": "row", "type": "row", "props": {"gap": "8px"}, "children": [
		  {"id": "short", "type": "text", "props": {"text": "Hi"}},
		  {"id": "button", "type": "button", "props": {"label": "Go"}}]}`,
		`{"id": "lines", "type": "text", "props": {"text": "one\ntwo\nthree"}}`)
	id := viewdoc.WidgetID
	if short, button := h.bounds(id("short")), h.bounds(id("button")); short.W > 40 || button.X > 60 {
		t.Fatalf("short text took the row: %v, button %v", short, button)
	}
	if got := h.bounds(id("lines")); got.H != 60 {
		t.Fatalf("three lines are %v tall", got.H)
	}
}

func TestLongTextInARowLeavesRoomForWhatFollows(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "row", "type": "row", "style": {"width": "300px"}, "children": [
	  {"id": "words", "type": "text", "props": {"text": "`+longText+`"}},
	  {"id": "go", "type": "button", "props": {"label": "Go"}}]}`)
	id := viewdoc.WidgetID
	row, button, words := h.bounds(id("row")), h.bounds(id("go")), h.bounds(id("words"))
	if button.X+button.W > row.X+row.W+.5 {
		t.Fatalf("the button left the row: %v in %v", button, row)
	}
	if words.H < 21*3 {
		t.Fatalf("narrowed text is %v tall", words.H)
	}
}

func TestGridAlignMovesCellsAndRowsStillFillTheGrid(t *testing.T) {
	h := mountNodes(t, NewBindings(), `{"id": "g", "type": "grid", "props": {"columns": 2, "align": "start"}, "style": {"width": "400px"}, "children": [
	  {"id": "tall", "type": "card", "props": {"padding": "8px"}, "children": [{"id": "x", "type": "text", "props": {"text": "`+longText+`"}}]},
	  {"id": "low", "type": "card", "props": {"padding": "8px"}, "children": [{"id": "y", "type": "text", "props": {"text": "y"}}]}]}`)
	id := viewdoc.WidgetID
	tall, low := h.bounds(id("tall")), h.bounds(id("low"))
	if tall.W < 150 || low.W < 150 {
		t.Fatalf("cells collapsed: %v %v", tall, low)
	}
	if low.H >= tall.H {
		t.Fatalf("start must not stretch the short cell: %v %v", tall, low)
	}
}

func TestAlertGrowsWithItsMessage(t *testing.T) {
	h := mountNodes(t, NewBindings(),
		`{"id": "short", "type": "alert", "props": {"title": "T", "message": "M"}}`,
		`{"id": "long", "type": "alert", "props": {"title": "T", "message": "`+strings.Repeat(longText+" ", 3)+`"}, "style": {"width": "300px"}}`)
	if got := h.bounds(viewdoc.WidgetID("short")); got.H != 80 {
		t.Fatalf("a one-line alert changed height: %v", got.H)
	}
	if got := h.bounds(viewdoc.WidgetID("long")); got.H < 200 {
		t.Fatalf("a long alert is %v tall", got.H)
	}
}

func TestBadgeVariantsLookRight(t *testing.T) {
	for variant, want := range map[string]struct {
		look fluidui.Variant
		tone fluidui.Tone
	}{
		"neutral":   {fluidui.Secondary, fluidui.ToneNone},
		"secondary": {fluidui.Secondary, fluidui.ToneNone},
		"accent":    {fluidui.Default, fluidui.ToneNone},
		"success":   {fluidui.Default, fluidui.ToneSuccess},
		"warning":   {fluidui.Default, fluidui.ToneWarning},
		"danger":    {fluidui.Destructive, fluidui.ToneNone},
		"outline":   {fluidui.Outline, fluidui.ToneNone},
	} {
		h := mountNodes(t, NewBindings(), `{"id": "b", "type": "badge", "props": {"variant": "`+variant+`"}}`)
		if w := h.widget(viewdoc.WidgetID("b")); w.Variant != want.look || w.Tone != want.tone {
			t.Errorf("%s: variant %v tone %v", variant, w.Variant, w.Tone)
		}
	}
}

func TestBoundTextShowsItsDefaultWhileEmpty(t *testing.T) {
	bindings := NewBindings()
	value, label := fluidui.NewProperty(""), fluidui.NewProperty("")
	Bind(bindings, "t.value", value)
	Bind(bindings, "t.label", label)
	if err := bindings.RegisterComponent("stat-tile", []byte(`{"version": 1,
	  "props": [{"name": "value", "default": "--"}, {"name": "action", "default": "Open"}],
	  "root": {"id": "box", "type": "column", "children": [
	    {"id": "shown", "type": "text", "props": {"text": "{value}"}},
	    {"id": "act", "type": "button", "props": {"label": "{action}"}}]}}`)); err != nil {
		t.Fatal(err)
	}
	h := mountNodes(t, bindings,
		`{"id": "t", "type": "stat-tile", "bindings": {"value": {"source": "t.value", "mode": "oneWay"}, "action": {"source": "t.label", "mode": "oneWay"}}}`,
		`{"id": "status", "type": "text", "props": {"text": ""}, "bindings": {"text": {"source": "t.value", "mode": "oneWay"}}}`,
		`{"id": "field", "type": "input", "props": {"value": "start"}, "bindings": {"value": {"source": "t.value", "mode": "twoWay"}}}`)
	text := func(node string) string { return h.view.control(node).Text }
	if got := text("t/shown"); got != "--" {
		t.Fatalf("after a restart the tile shows %q", got)
	}
	if got := text("t/act"); got != "Open" {
		t.Fatalf("button shows %q", got)
	}
	if got := text("status"); got != "" {
		t.Fatalf("a blank default must stay blank: %q", got)
	}
	value.Set("42")
	h.settle()
	if got := text("t/shown"); got != "42" {
		t.Fatalf("tile shows %q", got)
	}
	value.Set("")
	h.settle()
	if got := text("t/shown"); got != "--" {
		t.Fatalf("emptied tile shows %q", got)
	}
	if got := h.view.control("t/shown").Text; got != "--" {
		t.Fatalf("painted text is %q", got)
	}
	if got := text("field"); got != "" {
		t.Fatalf("a user's cleared field must stay clear: %q", got)
	}
}

// mountFamily is mountNodes under a chosen skin, with the skin's real text sizes.
func mountFamily(t *testing.T, family string, bindings *Bindings, nodes ...string) *harness {
	t.Helper()
	source := strings.Replace(wrap(nodes...), `"family": "borealis"`, `"family": "`+family+`"`, 1)
	h := &harness{t: t}
	view, err := load(t, source, bindings)
	if err != nil {
		t.Fatal(err)
	}
	native, err := view.mount()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(view.dispose)
	h.view, h.native = view, native
	layOut(t, native)
	return h
}
