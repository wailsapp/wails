package fluidui

import (
	"reflect"
	"testing"
)

func TestGroupSelectionAndRovingFocus(t *testing.T) {
	for _, kind := range []Kind{RadioKind, TabKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui := NewUI()
			members := []*Widget{
				{ID: "first", Kind: kind, Group: "plan", Choice: "personal", Checked: true},
				{ID: "disabled", Kind: kind, Group: "plan", Disabled: true},
				{ID: "hidden", Kind: kind, Group: "plan", Hidden: true},
				{ID: "last", Kind: kind, Group: "plan", Choice: "team"},
			}
			for _, w := range members {
				addWidget(t, ui, w)
			}
			addWidget(t, ui, &Widget{ID: "after", Kind: ButtonKind})
			var changes []Event
			ui.OnEvent = func(e Event) {
				if e.Type != Change {
					return
				}
				value, ok := ui.GroupValue("plan")
				if !ok || value != e.Value || members[0].Checked == members[3].Checked {
					t.Fatal("callback saw stale or ambiguous group selection")
				}
				changes = append(changes, e)
			}
			ui.KeyDown(KeyTab, false)
			if kind == TabKind {
				ui.KeyDown(KeyDown, false)
				if ui.focused != "first" || !members[0].Checked {
					t.Fatal("vertical arrow moved horizontal tabs")
				}
			}
			ui.KeyDown(KeyRight, false)
			if ui.focused != "last" {
				t.Fatalf("arrow focused %q", ui.focused)
			}
			ui.KeyDown(KeySpace, false)
			want := []Event{{Type: Change, ID: "last", Group: "plan", Value: "team"}}
			if !reflect.DeepEqual(changes, want) {
				t.Fatalf("selection emitted %#v", changes)
			}
			ui.KeyDown(KeyTab, false)
			if ui.focused != "after" {
				t.Fatal("Tab did not leave the group")
			}
			ui.KeyDown(KeyTab, true)
			if ui.focused != "last" {
				t.Fatal("Shift+Tab did not return to the selected member")
			}
			ui.KeyDown(KeyRight, false)
			if ui.focused != "first" || !members[0].Checked {
				t.Fatal("group navigation did not wrap")
			}
			ui.KeyDown(KeyEnd, false)
			ui.KeyDown(KeyHome, false)
			if ui.focused != "first" || !members[0].Checked {
				t.Fatal("Home/End did not select the boundary members")
			}
		})
	}
}

func TestAccordionModes(t *testing.T) {
	for _, mode := range []struct{ multiple, collapsible bool }{{false, false}, {false, true}, {true, true}} {
		ui := NewUI()
		a := &Widget{ID: "a", Kind: AccordionKind, Group: "faq", Multiple: mode.multiple, Collapsible: mode.collapsible, Checked: true}
		b := &Widget{ID: "b", Kind: AccordionKind, Group: "faq", Multiple: mode.multiple, Collapsible: mode.collapsible}
		addWidget(t, ui, a)
		addWidget(t, ui, b)
		ui.KeyDown(KeyTab, false)
		ui.KeyDown(KeyDown, false)
		if !a.Checked || b.Checked || ui.focused != "b" {
			t.Fatal("accordion arrow navigation changed expansion")
		}
		var changes []bool
		b.OnEvent = func(e Event) {
			if e.Type == Change {
				changes = append(changes, e.Value.(bool))
				if a.Checked != mode.multiple || !b.Checked && !mode.collapsible {
					t.Fatal("accordion callback saw inconsistent expansion")
				}
			}
		}
		ui.KeyDown(KeyEnter, false)
		if !b.Checked || a.Checked != mode.multiple {
			t.Fatal("accordion mode ignored")
		}
		wantValues := []string{"b"}
		if mode.multiple {
			wantValues = []string{"a", "b"}
		}
		if !reflect.DeepEqual(ui.AccordionValues("faq"), wantValues) {
			t.Fatal("Go could not read the complete expansion state")
		}
		ui.KeyDown(KeySpace, false)
		want := []bool{true}
		if mode.collapsible {
			want = append(want, false)
		}
		if !reflect.DeepEqual(changes, want) {
			t.Fatalf("accordion changes=%v want=%v", changes, want)
		}
	}
}

func TestInvalidGroups(t *testing.T) {
	for _, w := range []*Widget{
		{ID: "b", Kind: RadioKind},
		{ID: "b", Kind: RadioKind, Group: "g", Choice: "a"},
		{ID: "b", Kind: RadioKind, Group: "g", Checked: true},
		{ID: "b", Kind: TabKind, Group: "g"},
		{ID: "b", Kind: RadioKind, Group: "g", Multiple: true},
	} {
		ui := NewUI()
		addWidget(t, ui, &Widget{ID: "a", Kind: RadioKind, Group: "g", Checked: true})
		if err := ui.Add(w); err == nil {
			t.Fatalf("invalid widget accepted: %#v", w)
		}
	}
}

func TestTextareaUnicodeAndLineEndings(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "message", Kind: TextareaKind, Text: "界"}
	addWidget(t, ui, w)
	var changes []string
	w.OnEvent = func(e Event) {
		if e.Type == Commit {
			t.Fatal("textarea Enter committed instead of inserting a newline")
		}
		if e.Type == Change {
			if e.Value != w.Text {
				t.Fatal("text callback saw stale value")
			}
			changes = append(changes, e.Value.(string))
		}
	}
	ui.KeyDown(KeyTab, false)
	ui.TextInput("\r\n🦊\rnext")
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeyBackspace, false)
	if w.Text != "界\n🦊\nnext" || len(changes) != 3 {
		t.Fatalf("text=%q changes=%v", w.Text, changes)
	}
	w.Hidden = true
	ui.TextInput("invisible")
	ui.KeyDown(KeyEnter, false)
	if len(changes) != 3 {
		t.Fatal("hidden text field received input")
	}
}

func TestTextareaResizeCapture(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "notes", Kind: TextareaKind, AllowResize: true, Bounds: Rect{10, 10, 200, 100}}
	addWidget(t, ui, w)
	var heights []float64
	w.OnEvent = func(e Event) {
		if e.Type == Resize {
			if e.Value != w.Bounds {
				t.Fatal("resize callback saw stale bounds")
			}
			heights = append(heights, w.Bounds.H)
		}
		if e.Type == Click || e.Type == Change {
			t.Fatal("resizing emitted a click or text change")
		}
	}
	ui.PointerDown(205, 105)
	ui.PointerMove(500, 145)
	ui.PointerUp(500, 50)
	if !reflect.DeepEqual(heights, []float64{140, 64}) || w.Bounds.W != 200 {
		t.Fatalf("vertical resize produced %v, bounds=%+v", heights, w.Bounds)
	}
	ui.PointerDown(205, 69)
	ui.CancelPointer()
	ui.PointerMove(205, 200)
	if w.Bounds.H != 64 {
		t.Fatal("cancelled capture resized textarea")
	}
}

func TestTextareaLineNavigation(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "notes", Kind: TextareaKind, Text: "A界BC\nx\n😀1234"}
	addWidget(t, ui, w)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyDown, false)
	ui.TextInput("!")
	if w.Text != "A界BC\nx\n😀1234!" {
		t.Fatalf("vertical movement lost the column across a short line: %q", w.Text)
	}
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyHome, false)
	ui.TextInput("Go")
	ui.KeyDown(KeyEnd, false)
	ui.TextInput("!")
	if w.Text != "A界BC\nGox!\n😀1234!" {
		t.Fatalf("Home/End did not stay within the line: %q", w.Text)
	}
}
