package fluidui

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

func dialogFixture() Element {
	body := idFlexColumn("body",
		idInput("name").WithBounds(Rect{H: 36}),
		idInput("email").WithBounds(Rect{H: 36})).Gap(12)
	foot := idFlexRow("footer",
		idButton("cancel", "Cancel").CloseTarget("dialog").Width(Px(80)).Height(Px(36)),
		idButton("save", "Save").CloseTarget("dialog").Width(Px(96)).Height(Px(36)))
	return idDialog("dialog", body, foot).Title("Edit profile").Description("Update your details.").ContentID("body").FooterID("footer")
}

func TestDialogPlacementMatchesBrowserFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/dialog-placement.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                 string
		Viewport, Size, Want Rect
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(dialogFixture().WithBounds(tc.Size)); err != nil {
				t.Fatal(err)
			}
			ui.Viewport = tc.Viewport
			if err := ui.OpenOverlay("dialog"); err != nil {
				t.Fatal(err)
			}
			if got, _ := ui.Bounds("dialog"); got != tc.Want {
				t.Fatalf("dialog=%+v want=%+v", got, tc.Want)
			}
			// The content scrolls in dialog::scroll, which reaches past it by its gutters.
			// A window too short for the content leaves it 64px, scrolling.
			scroll, _ := ui.Bounds("dialog::scroll")
			slot := Rect{scroll.X + dialogScrollGutterX, scroll.Y + dialogScrollGutterY, scroll.W - 2*dialogScrollGutterX, scroll.H - 2*dialogScrollGutterY}
			body, _ := ui.Bounds("body")
			footer, _ := ui.Bounds("footer")
			if slot.X != tc.Want.X+25 || slot.Y != tc.Want.Y+87 || slot.W != tc.Want.W-50 || slot.Y+slot.H+16 != footer.Y {
				t.Fatalf("incorrect content slots: slot=%+v footer=%+v", slot, footer)
			}
			if body.X != slot.X || body.Y != slot.Y || body.W != slot.W || body.H != max(84, slot.H) {
				t.Fatalf("content does not fill its slot: body=%+v slot=%+v", body, slot)
			}
			if limit := ui.scrollLimits(ui.byID["dialog::scroll"]).Y; (tc.Name == "short-viewport") != (limit > 0) {
				t.Fatalf("scroll limit %v", limit)
			}
			cancel, _ := ui.Bounds("cancel")
			save, _ := ui.Bounds("save")
			if tc.Viewport.W < 640 {
				if cancel.Y != save.Y+44 || footer.H != 80 {
					t.Fatalf("narrow footer order: cancel=%+v save=%+v", cancel, save)
				}
			} else if save.X != cancel.X+88 || footer.H != 36 {
				t.Fatalf("wide footer order: cancel=%+v save=%+v", cancel, save)
			}
			close, _ := ui.Bounds("dialog::close")
			if close.X != tc.Want.X+tc.Want.W-33 || close.Y != tc.Want.Y+17 {
				t.Fatalf("close=%+v", close)
			}
		})
	}
}

func TestDialogResizeEscapesAncestorScrollAndKeepsFocus(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "page", Kind: ScrollAreaKind, Bounds: Rect{60, 70, 300, 200}, ContentHeight: 1200})
	dialog := dialogFixture()
	dialog.Widget.Parent = "page"
	if err := ui.AddTree(idButton("trigger", "Open").Trigger("dialog").WithBounds(Rect{W: 80, H: 36}), dialog); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{20, 30, 800, 600}); err != nil {
		t.Fatal(err)
	}
	_ = ui.ScrollTo("page", 0, 300)
	_ = ui.Focus("trigger")
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if ui.Focused() != "name" {
		t.Fatalf("initial focus=%s", ui.Focused())
	}
	ui.TextInput("Lea")
	for _, view := range []Rect{{20, 30, 800, 600}, {15, 25, 420, 450}, {20, 30, 800, 600}} {
		if err := ui.Layout(view); err != nil {
			t.Fatal(err)
		}
		b, _ := ui.Bounds("dialog")
		if b.X+b.W/2 != view.X+view.W/2 || b.Y+b.H/2 != view.Y+view.H/2 {
			t.Fatalf("dialog inherited ancestor scroll/position: %+v", b)
		}
		field, _ := ui.Bounds("name")
		if field.X != b.X+25 || field.Y != b.Y+87 || ui.hit(field.X+5, field.Y+5).ID != "name" {
			t.Fatalf("field bounds/hit test disagrees with portal: %+v", field)
		}
		if ui.Focused() != "name" || ui.byID["page"].ScrollY != 300 || ui.byID["name"].Text != "Lea" {
			t.Fatal("resize changed focus, text or page scroll")
		}
	}
	ui.KeyDown(KeyEscape, false)
	if ui.byID["dialog"].Open || ui.Focused() != "trigger" {
		t.Fatal("Escape did not close and restore focus")
	}
}

func TestDialogConstrainedHeightPreservesBodyScrolling(t *testing.T) {
	ui := NewUI()
	body := idScrollArea("body").ContentSize(0, 1000)
	dialog := idDialog("dialog", body).Title("History").ContentID("body").Height(Percent(80))
	if err := ui.AddTree(dialog); err != nil {
		t.Fatal(err)
	}
	for _, height := range []float64{600, 400, 700} {
		if err := ui.Layout(Rect{W: 800, H: height}); err != nil {
			t.Fatal(err)
		}
		panel, _ := ui.Bounds("dialog")
		viewport, _ := ui.Bounds("body")
		// The scroll area reaches past its slot by the gutters.
		if panel.H != height*.8 || viewport.H != panel.H-84+2*dialogScrollGutterY || viewport.Y+viewport.H != panel.Y+panel.H-25+dialogScrollGutterY {
			t.Fatalf("scroll body failed to fit: panel=%+v body=%+v", panel, viewport)
		}
		if height == 600 {
			if err := ui.ScrollTo("body", 0, 250); err != nil {
				t.Fatal(err)
			}
		} else if ui.byID["body"].ScrollY != 250 {
			t.Fatal("resize reset scroll offset")
		}
	}
}

func TestDialogManualPlacementAndValidation(t *testing.T) {
	ui := NewUI()
	want := Rect{30, 40, 220, 140}
	manual := idDialog("manual").Manual().WithBounds(want)
	if err := ui.AddTree(manual); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	if got, _ := ui.Bounds("manual"); got != want {
		t.Fatalf("manual bounds changed: %+v", got)
	}
	for _, entry := range []Element{
		idDialog("bad").WithBounds(Rect{W: math.NaN()}),
		idDialog("bad").WithBounds(Rect{H: -1}),
		idDialog("bad").FooterID("bad"),
		idDialog("bad").ContentID("same").FooterID("same"),
	} {
		if err := ui.AddTree(entry); err == nil || ui.byID["bad"] != nil {
			t.Fatal("invalid dialog was registered")
		}
	}
}

func TestDialogDefaultCompositionAndWrappedHeader(t *testing.T) {
	ui := NewUI()
	ui.MeasureWidget = func(w *Widget) (float64, float64) {
		if w.Kind == TextKind {
			return float64(len(w.Text)) * 10, 20
		}
		return 100, 36
	}
	dialog := idDialog("dialog", idInput("first"), idInput("second"), idFlexRow("footer", idButton("done", "Done").CloseTarget("dialog"))).Title("Project settings").Description("One two three four five six seven eight nine ten.").FooterID("footer")
	if err := ui.AddTree(dialog); err != nil {
		t.Fatal(err)
	}
	var wideTop float64
	for _, width := range []float64{800, 320, 800} {
		if err := ui.Layout(Rect{W: width, H: 600}); err != nil {
			t.Fatal(err)
		}
		panel := ui.byID["dialog"]
		first, _ := ui.Bounds("first")
		second, _ := ui.Bounds("second")
		top := first.Y - panel.Bounds.Y
		if first.W != panel.Bounds.W-50 || first.H != 36 || second.Y != first.Y+52 {
			t.Fatalf("default children did not stack: first=%+v second=%+v", first, second)
		}
		if width == 800 {
			if wideTop != 0 && top != wideTop {
				t.Fatal("wide layout retained wrapped header height")
			}
			wideTop = top
		} else if top <= wideTop {
			t.Fatal("wrapped description overlapped the body")
		}
		footer, _ := ui.Bounds("footer")
		if footer.Y != second.Y+second.H+16 || ui.byID["footer"].Parent != "dialog" {
			t.Fatal("default wrapper swallowed or overlapped the footer")
		}
	}
}

func TestEnterPressesADialogsDefaultButton(t *testing.T) {
	ui := NewUI()
	cancels, saves, commits := 0, 0, 0
	body := idFlexColumn("body", idInput("name").OnCommit(func(string) { commits++ }).WithBounds(Rect{H: 36}), idTextarea("notes").WithBounds(Rect{H: 60}), idInput("other").WithBounds(Rect{H: 36})).Gap(12)
	foot := idFlexRow("footer",
		idButton("save", "Save").OnClick(func() { saves++ }).Width(Px(96)).Height(Px(36)),
		idButton("cancel", "Cancel").Variant(Outline).OnClick(func() { cancels++ }).Width(Px(80)).Height(Px(36)))
	if err := ui.AddTree(idDialog("dialog", body, foot).Title("Edit").ContentID("body").FooterID("footer")); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	press := func(id string) {
		t.Helper()
		if err := ui.Focus(id); err != nil {
			t.Fatal(err)
		}
		if err := ui.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
			t.Fatal(err)
		}
	}
	press("name")
	if saves != 1 || cancels != 0 || commits != 1 {
		t.Fatalf("Enter in a field: saved %d, cancelled %d, committed %d", saves, cancels, commits)
	}
	press("notes")
	if saves != 1 {
		t.Fatal("Enter in a text area is a new line")
	}
	press("cancel")
	if saves != 1 || cancels != 1 {
		t.Fatalf("Enter on a focused button presses that button: saved %d, cancelled %d", saves, cancels)
	}
	save, _ := ui.Lookup("save")
	save.Disabled = true
	press("other")
	if saves != 1 {
		t.Fatal("a disabled default was pressed")
	}
}

func TestEnterOutsideADialogPressesNothing(t *testing.T) {
	ui := NewUI()
	clicks := 0
	tree := idFlexColumn("root", idInput("field").WithBounds(Rect{H: 36}), idButton("go", "Go").OnClick(func() { clicks++ }))
	if err := ui.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("field"); err != nil {
		t.Fatal(err)
	}
	if err := ui.KeyDownWithModifiers(KeyEnter, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if clicks != 0 {
		t.Fatal("Enter pressed a button that is not a dialog's")
	}
}
