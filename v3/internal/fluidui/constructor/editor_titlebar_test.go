package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A window without a frame has its menu behind a button at the navbar's start and its
// controls at its end, with the navbar's own buttons clear of both, and the bar moves it.
func TestAFramelessNavbarHasTheMenuAndTheWindowsControls(t *testing.T) {
	e := editorFixture(t)
	var asked []WindowControl
	e.OnWindowControl = func(c WindowControl) { asked = append(asked, c) }
	e.SetTopBar(TopBar{Height: 48, Drag: true, Menu: true, Controls: true})
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})

	menu, logo := editorBounds(t, e, appMenuButton), editorBounds(t, e, navLogo)
	if menu.X > 16 || logo.X < menu.X+menu.W {
		t.Fatalf("menu %v, logo %v: the menu is first", menu, logo)
	}
	closing := editorBounds(t, e, winClose)
	if closing.X+closing.W != 1440 {
		t.Fatalf("close is at %v, not the end", closing)
	}
	if more := editorBounds(t, e, "editor:more"); more.X+more.W > editorBounds(t, e, winMinimise).X {
		t.Fatalf("the navbar's menu %v runs under the window's controls", more)
	}
	if !e.widgets[topBarStrip].WindowDrag {
		t.Fatal("the bar does not move the window")
	}
	for _, id := range []string{winMinimise, winMaximise, winClose} {
		editorClick(t, e, id)
	}
	if len(asked) != 3 || asked[0] != WindowMinimise || asked[1] != WindowMaximise || asked[2] != WindowClose {
		t.Fatalf("the controls asked %v", asked)
	}
	var file *fluidui.SelectOption
	for i, option := range e.widgets[appMenuButton].Options {
		if option.Label == "File" {
			file = &e.widgets[appMenuButton].Options[i]
		}
	}
	if file == nil || len(file.Children) == 0 {
		t.Fatalf("the menu has no File: %+v", e.widgets[appMenuButton].Options)
	}
	e.widgets[appMenuButton].OnEvent(fluidui.Event{Type: fluidui.Click, Value: "settings"})
	e.Tick()
	if _, open := e.UI.Lookup(settingsDialog); !open {
		t.Fatal("Settings… from the menu did not open settings")
	}
	// A dialog open is no reason the window cannot be minimised.
	asked = nil
	editorClick(t, e, winMinimise)
	if len(asked) != 1 || asked[0] != WindowMinimise {
		t.Fatalf("with a dialog open, minimise asked %v", asked)
	}
}

// A framed window has neither: its desktop draws them.
func TestAFramedNavbarHasNeither(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	for _, id := range []string{appMenuButton, winMinimise, winMaximise, winClose} {
		if !e.widgets[id].Hidden {
			t.Fatalf("%s shows in a framed window", id)
		}
	}
}

// The menu says what each command can do now, without the window being laid out again:
// Undo is there to pick as soon as there is something to undo.
func TestTheMenusCommandsFollowTheEditor(t *testing.T) {
	e := editorFixture(t)
	e.SetTopBar(TopBar{Height: 48, Menu: true, Controls: true})
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	undo := func() fluidui.SelectOption {
		for _, menu := range e.widgets[appMenuButton].Options {
			for _, item := range menu.Children {
				if item.Value == "undo" {
					return item
				}
			}
		}
		t.Fatal("the menu has no Undo")
		return fluidui.SelectOption{}
	}
	if !undo().Disabled {
		t.Fatal("Undo is offered with nothing to undo")
	}
	if _, err := e.Document.Add(e.Document.CurrentWindow().Root.ID, -1, "button"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if undo().Disabled {
		t.Fatal("Undo is still greyed after an edit")
	}
}
