package fluidui

import "testing"

func TestApplicationShortcutCanConsumeOrKeepTextEditing(t *testing.T) {
	app := NewUI()
	input := &Widget{ID: "input", Kind: InputKind, Bounds: Rect{0, 0, 200, 36}, Text: "ab"}
	addWidget(t, app, input)
	app.setFocus(input, true)
	input.cursor, input.selectionAnchor = 2, 2
	saved := 0
	app.OnKey = func(key Key, mods Modifiers) bool {
		if key == KeyS && (mods.Meta || mods.Control) {
			saved++
			return true
		}
		return false
	}
	app.KeyDownWithModifiers(KeyS, Modifiers{Meta: true})
	app.KeyDownWithModifiers(KeyS, Modifiers{Control: true})
	app.KeyDown(KeyBackspace, false)
	if saved != 2 || input.Text != "a" {
		t.Fatalf("shortcut or default editing failed: saved=%d text=%q", saved, input.Text)
	}
}

func TestApplicationShortcutsYieldToMenusAndDrags(t *testing.T) {
	app := NewUI()
	menu := &Widget{ID: "menu", Kind: ContextMenuKind, Bounds: Rect{0, 0, 160, 40}, Options: []SelectOption{{Value: "one", Label: "One"}}}
	source := &Widget{ID: "source", Kind: ButtonKind, Bounds: Rect{0, 60, 100, 32}, Draggable: true}
	addWidget(t, app, menu)
	addWidget(t, app, source)
	layoutAt(t, app, 400, 300)
	calls := 0
	app.OnKey = func(Key, Modifiers) bool { calls++; return true }
	if err := app.OpenContextMenu(menu.ID, 30, 30); err != nil {
		t.Fatal(err)
	}
	app.KeyDownWithModifiers(KeyZ, Modifiers{Meta: true})
	app.KeyDown(KeyEscape, false)
	if calls != 0 || app.selectMenu != nil {
		t.Fatal("shortcut stole menu handling")
	}
	app.PointerDown(30, 70)
	app.PointerMove(80, 100)
	app.KeyDown(KeyDelete, false)
	app.KeyDown(KeyEscape, false)
	if calls != 0 {
		t.Fatal("shortcut ran during pointer drag")
	}
	if _, active := app.DragState(); active {
		t.Fatal("shortcut stole drag cancellation")
	}
	app.setFocus(source, true)
	app.KeyDown(KeySpace, false)
	app.KeyDown(KeyDelete, false)
	app.KeyDown(KeyEscape, false)
	if calls != 0 {
		t.Fatal("shortcut ran during keyboard drag")
	}
	app.KeyDownWithModifiers(KeyD, Modifiers{Control: true})
	if calls != 1 {
		t.Fatal("shortcut did not resume after drag ended")
	}
}
