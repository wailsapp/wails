package fluidui

import "testing"

func TestCursorControlSemanticsAndDisabledState(t *testing.T) {
	for _, test := range []struct {
		name string
		kind Kind
		want Cursor
	}{
		{"button", ButtonKind, CursorPointer},
		{"text", InputKind, CursorText},
		{"textarea", TextareaKind, CursorText},
		{"tab", TabKind, CursorPointer},
	} {
		t.Run(test.name, func(t *testing.T) {
			u := NewUI()
			w := &Widget{ID: "control", Kind: test.kind, Group: "group", Choice: "one", Bounds: Rect{10, 10, 100, 40}}
			addWidget(t, u, w)
			u.PointerMove(20, 20)
			if got := u.Cursor(); got != test.want {
				t.Fatalf("cursor %v, want %v", got, test.want)
			}
			w.Disabled = true
			if got := u.Cursor(); got != CursorDefault {
				t.Fatalf("disabled cursor %v", got)
			}
		})
	}
}

func TestCursorDragAndTextCapture(t *testing.T) {
	u, _ := dragFixture(t)
	u.PointerMove(10, 10)
	if u.Cursor() != CursorGrab {
		t.Fatal("drag handle lacks grab cursor")
	}
	u.PointerDown(10, 10)
	u.PointerMove(120, 20)
	if u.Cursor() != CursorGrabbing {
		t.Fatal("drag lost grabbing cursor outside source")
	}
	state, _ := u.DragState()
	if state.StartX != 10 || state.StartY != 10 || state.X != 120 {
		t.Fatalf("drag lost original press: %+v", state)
	}
	u.CancelPointer()
	u.PointerMove(400, 400)
	if u.Cursor() != CursorDefault {
		t.Fatal("cancel retained grabbing cursor")
	}
	addWidget(t, u, &Widget{ID: "input", Kind: InputKind, Text: "select me", Bounds: Rect{200, 0, 100, 40}})
	u.PointerDown(210, 20)
	u.PointerMove(450, 20)
	if u.Cursor() != CursorText {
		t.Fatal("text selection lost caret cursor outside field")
	}
}

func TestCursorOverrideClipAndTextareaResize(t *testing.T) {
	u := NewUI()
	custom := CursorCrosshair
	addWidget(t, u, &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 120, 60}, ContentHeight: 200})
	addWidget(t, u, &Widget{ID: "custom", Parent: "scroll", Kind: CustomKind, Bounds: Rect{0, 100, 100, 30}, CursorOverride: &custom})
	u.PointerMove(20, 110)
	if u.Cursor() != CursorDefault {
		t.Fatal("clipped custom widget claimed the cursor")
	}
	u.byID["scroll"].ScrollY = 90
	u.PointerMove(20, 20)
	if u.Cursor() != CursorCrosshair {
		t.Fatal("visible custom widget lost override")
	}
	addWidget(t, u, &Widget{ID: "textarea", Kind: TextareaKind, AllowResize: true, Bounds: Rect{200, 0, 100, 80}})
	u.PointerMove(296, 76)
	if u.Cursor() != CursorNWSEResize {
		t.Fatal("textarea grip lacks resize cursor")
	}
	u.PointerDown(296, 76)
	u.PointerMove(400, 120)
	if u.Cursor() != CursorNWSEResize {
		t.Fatal("textarea resize lost capture cursor")
	}
}
