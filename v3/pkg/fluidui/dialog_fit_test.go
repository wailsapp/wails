package fluidui

import (
	"fmt"
	"math"
	"testing"
)

// fitDialog is a dialog of fields measured by a real renderer, with a footer of buttons.
func fitDialog(t *testing.T, fields int, view Rect, more ...func(Element) Element) *UI {
	t.Helper()
	ui := NewUI()
	r, err := newTestRenderer(int(view.W), int(view.H), 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	ui.MeasureWidget = r.MeasureWidget
	var children []Element
	for i := range fields {
		children = append(children, idField(fmt.Sprint("field", i), idInput(fmt.Sprint("input", i))).Label("Name"))
	}
	children = append(children, idFlexRow("footer", idButton("cancel", "Cancel").Variant(Outline).CloseTarget("dialog"), idButton("save", "Save")))
	dialog := idDialog("dialog", children...).Title("Edit").Description("Change the details.")
	for _, f := range more {
		dialog = f(dialog)
	}
	if err := ui.AddTree(idButton("trigger", "Open").Trigger("dialog"), dialog); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("trigger"); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	return ui
}

func bounds(t *testing.T, ui *UI, id string) Rect {
	t.Helper()
	b, ok := ui.Bounds(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	return b
}

func TestADialogIsAsTallAsItsContent(t *testing.T) {
	view := Rect{W: 800, H: 600}
	for _, fields := range []int{1, 3} {
		ui := fitDialog(t, fields, view)
		panel, footer, last := bounds(t, ui, "dialog"), bounds(t, ui, "footer"), bounds(t, ui, fmt.Sprint("field", fields-1))
		// 24px padding and a 1px border below the footer, 16px between the content and it.
		if panel.Y+panel.H != footer.Y+footer.H+25 || footer.Y != last.Y+last.H+16 {
			t.Fatalf("%d fields: panel=%+v last=%+v footer=%+v", fields, panel, last, footer)
		}
		if panel.Y+panel.H/2 != view.H/2 {
			t.Fatalf("not centred: %+v", panel)
		}
		if limit := ui.scrollLimits(ui.byID["dialog::scroll"]).Y; limit != 0 {
			t.Fatalf("content that fits scrolls by %v", limit)
		}
		if ui.Focused() != "input0" {
			t.Fatalf("first focus went to %q", ui.Focused())
		}
	}
	short, tall := fitDialog(t, 1, view), fitDialog(t, 3, view)
	if grown := bounds(t, tall, "dialog").H - bounds(t, short, "dialog").H; grown != 2*(bounds(t, tall, "field0").H+16) {
		t.Fatalf("two more fields grew it by %v", grown)
	}
}

func TestATallDialogStopsAtTheWindowAndItsContentScrolls(t *testing.T) {
	view := Rect{W: 800, H: 600}
	ui := fitDialog(t, 20, view)
	panel, footer := bounds(t, ui, "dialog"), bounds(t, ui, "footer")
	if panel.Y != dialogMargin || panel.H != view.H-2*dialogMargin {
		t.Fatalf("panel=%+v, want the window less %vpx margins", panel, dialogMargin)
	}
	if footer.Y+footer.H+25 != panel.Y+panel.H {
		t.Fatalf("footer left the bottom: %+v", footer)
	}
	scroll := ui.byID["dialog::scroll"]
	limit := ui.scrollLimits(scroll).Y
	if limit <= 0 {
		t.Fatal("content taller than the window does not scroll")
	}
	first := bounds(t, ui, "field0")
	if err := ui.ScrollTo(scroll.ID, 0, limit); err != nil {
		t.Fatal(err)
	}
	if bounds(t, ui, "dialog") != panel || bounds(t, ui, "footer") != footer {
		t.Fatal("scrolling moved the panel or the footer")
	}
	last, area := bounds(t, ui, "field19"), ui.scrollViewport(scroll)
	if bounds(t, ui, "field0").Y >= first.Y || last.Y+last.H > area.Y+area.H {
		t.Fatalf("the end of the content cannot be reached: last=%+v area=%+v", last, area)
	}
	// The header stays above the content, and the title keeps its place.
	if area.Y < panel.Y+24+18 {
		t.Fatalf("content area %+v runs under the title", area)
	}

	// The content area is no stop of its own: focus goes from field to field, and
	// the content follows it.
	_ = ui.ScrollTo(scroll.ID, 0, 0)
	if ui.Focused() != "input0" {
		t.Fatalf("first focus went to %q", ui.Focused())
	}
	for range 19 {
		ui.KeyDown(KeyTab, false)
	}
	if ui.Focused() != "input19" {
		t.Fatalf("Tab reached %q", ui.Focused())
	}
	if field := bounds(t, ui, "input19"); field.Y+field.H > area.Y+area.H || scroll.ScrollY == 0 {
		t.Fatalf("focus went out of sight: %+v in %+v", field, area)
	}

	// The modal is whole for assistive technology, and Escape still closes it.
	modal := false
	for _, node := range ui.AccessibilityTree() {
		if node.WidgetID == "dialog" && node.Modal {
			modal = true
		}
		if node.WidgetID == "trigger" {
			t.Fatal("content behind the modal is exposed")
		}
	}
	if !modal {
		t.Fatal("no modal dialog in the accessibility tree")
	}
	ui.KeyDown(KeyEscape, false)
	if ui.byID["dialog"].Open || ui.Focused() != "trigger" {
		t.Fatal("Escape did not close the dialog and return focus")
	}
}

func TestATinyWindowLeavesTheContentSomeRoom(t *testing.T) {
	ui := fitDialog(t, 5, Rect{W: 800, H: 120})
	area := ui.scrollViewport(ui.byID["dialog::scroll"])
	if area.H != dialogMinContent+2*dialogScrollGutterY {
		t.Fatalf("content area %+v", area)
	}
}

func TestAnExplicitDialogSizeWins(t *testing.T) {
	view := Rect{W: 800, H: 600}
	for name, tc := range map[string]struct {
		fields int
		size   func(Element) Element
		want   float64
	}{
		"height on a short dialog":   {1, func(e Element) Element { return e.Height(Px(400)) }, 400},
		"height on a tall dialog":    {20, func(e Element) Element { return e.Height(Px(300)) }, 300},
		"taller than the window":     {1, func(e Element) Element { return e.Height(Px(700)) }, 700},
		"bounds":                     {1, func(e Element) Element { return e.WithBounds(Rect{W: 300, H: 360}) }, 360},
		"a maximum below content":    {20, func(e Element) Element { return e.MaxHeight(Px(320)) }, 320},
		"a minimum above content":    {1, func(e Element) Element { return e.MinHeight(Px(450)) }, 450},
		"a percentage of the window": {20, func(e Element) Element { return e.Height(Percent(50)) }, 300},
	} {
		t.Run(name, func(t *testing.T) {
			ui := fitDialog(t, tc.fields, view, tc.size)
			panel, footer := bounds(t, ui, "dialog"), bounds(t, ui, "footer")
			if panel.H != tc.want || panel.Y+panel.H/2 != view.H/2 {
				t.Fatalf("panel=%+v, want height %v", panel, tc.want)
			}
			if footer.Y+footer.H+25 != panel.Y+panel.H {
				t.Fatalf("footer=%+v left the bottom of %+v", footer, panel)
			}
		})
	}
	ui := fitDialog(t, 1, view, func(e Element) Element { return e.Width(Px(420)) })
	if panel := bounds(t, ui, "dialog"); panel.W != 420 {
		t.Fatalf("explicit width lost: %+v", panel)
	}
}

func TestADialogEasesToItsNewHeightAboutItsCentre(t *testing.T) {
	view := Rect{W: 800, H: 600}
	ui := fitDialog(t, 2, view)
	ui.Motion = DefaultMotion()
	// A message under the first field, as validation shows.
	message := idText("message", "A task needs a title")
	message.Widget.Parent = "dialog::content"
	if err := ui.AddTree(message); err != nil {
		t.Fatal(err)
	}
	text := ui.byID["message"]
	text.Hidden = true
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 1
	ui.StepEffects()
	before := ui.worldBounds(ui.byID["dialog"])
	footerGap := before.Y + before.H - ui.worldBounds(ui.byID["footer"]).Y

	text.Hidden = false
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	target := ui.byID["dialog"].Bounds
	if target.H <= before.H || target.Y+target.H/2 != before.Y+before.H/2 {
		t.Fatalf("target %+v from %+v", target, before)
	}
	if got := ui.worldBounds(ui.byID["dialog"]); got != before {
		t.Fatalf("the dialog jumped to %+v", got)
	}
	previous := before.H
	for _, at := range []float64{1.05, 1.1, 1.15} {
		ui.AnimationTime = at
		ui.StepEffects()
		now := ui.worldBounds(ui.byID["dialog"])
		if now.H <= previous || now.H >= target.H {
			t.Fatalf("at %v the height is %v, from %v to %v", at, now.H, previous, target.H)
		}
		if math.Abs(now.Y+now.H/2-view.H/2) > 1e-9 {
			t.Fatalf("at %v the centre moved: %+v", at, now)
		}
		if gap := now.Y + now.H - ui.worldBounds(ui.byID["footer"]).Y; math.Abs(gap-footerGap) > 1e-9 {
			t.Fatalf("at %v the footer moved off the bottom: %v, was %v", at, gap, footerGap)
		}
		previous = now.H
	}
	ui.AnimationTime = 2
	ui.StepEffects()
	if got := ui.worldBounds(ui.byID["dialog"]); got != target {
		t.Fatalf("settled at %+v, want %+v", got, target)
	}

	// Reduced motion puts it straight there.
	ui.ReducedMotion = true
	text.Hidden = true
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 2.05
	ui.StepEffects()
	if got := ui.worldBounds(ui.byID["dialog"]); got != ui.byID["dialog"].Bounds || got.H != before.H {
		t.Fatalf("reduced motion eased: %+v", got)
	}
	ui.ReducedMotion = false

	// One that opens on new content is put where it goes, with no easing from where
	// it was last shown.
	if err := ui.CloseOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 3
	ui.StepEffects()
	text.Hidden = false
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(view); err != nil {
		t.Fatal(err)
	}
	ui.AnimationTime = 3.05
	ui.StepEffects()
	if got := ui.worldBounds(ui.byID["dialog"]); got.H != target.H {
		t.Fatalf("an opening dialog eased from its old height: %+v", got)
	}
}

// Content that reaches past the content area is the panel's to clip, with ClipContent,
// while there is nothing to scroll. Once the content scrolls, the area clips it.
func TestADialogsContentAreaClipsOnlyWhenItScrolls(t *testing.T) {
	for _, tall := range []bool{false, true} {
		ui := NewUI()
		children := []Element{idButton("bleed", "Go").Size(300, 40).NoShrink().Margin(0, 0, 0, -20)}
		if tall {
			children = append(children, idFlexColumn("filler").Size(10, 900).NoShrink())
		}
		if err := ui.AddTree(idDialog("dialog", children...).Title("T")); err != nil {
			t.Fatal(err)
		}
		if err := ui.OpenOverlay("dialog"); err != nil {
			t.Fatal(err)
		}
		if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
			t.Fatal(err)
		}
		bleed, area := bounds(t, ui, "bleed"), ui.scrollViewport(ui.byID["dialog::scroll"])
		x, y := bleed.X+2, bleed.Y+bleed.H/2
		if area.Contains(x, y) {
			t.Fatalf("the child %+v does not reach past %+v", bleed, area)
		}
		if hit := ui.hit(x, y); (hit == ui.byID["bleed"]) == tall {
			t.Fatalf("tall %v: past the content area the pointer hits %q", tall, hit.ID)
		}
	}
}
