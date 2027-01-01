package fluidui

import "testing"

// A splitter's handle IDs are reserved, whichever of the two is added first.
func TestResizableHandleIDsAreReserved(t *testing.T) {
	add := func(ui *UI, id, parent string, kind Kind) error {
		return ui.Add(&Widget{ID: id, Parent: parent, Kind: kind, Bounds: Rect{W: 100, H: 100}})
	}

	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "split", Kind: ResizableKind, Bounds: Rect{W: 600, H: 300}})
	// An ID that holds the infix twice is still the splitter's.
	for _, id := range []string{"split::handle:0", "split::handle:x", "split::handle::handle:1"} {
		if err := add(ui, id, "", LabelKind); err == nil {
			t.Errorf("%q was accepted beside the splitter", id)
		}
	}

	// A splitter whose own ID holds the infix keeps its handles too.
	addWidget(t, ui, &Widget{ID: "a::handle:b", Kind: ResizableKind, Bounds: Rect{W: 600, H: 300}})
	if err := add(ui, "a::handle:b::handle:0", "", LabelKind); err == nil {
		t.Error("a nested handle ID was accepted")
	}

	// Without a splitter of that name the ID is the app's to use.
	addWidget(t, ui, &Widget{ID: "plain", Kind: LabelKind})
	for _, id := range []string{"plain::handle:0", "other::handle:0", "split::handles"} {
		if err := add(ui, id, "", LabelKind); err != nil {
			t.Errorf("%q: %v", id, err)
		}
	}

	// A splitter cannot take over IDs already in use as its handles.
	if err := add(ui, "other", "", ResizableKind); err == nil {
		t.Error("a splitter was added over an existing handle ID")
	}
}
