package view

import (
	"fmt"
	"testing"
	"testing/fstest"
)

const designedView = `{"version": 1, "requires": ["wails.native-views/1"], "name": "a",
 "windows": [{"id": "w", "title": "a", "width": 720, "height": 480, "root":
  {"id": "page", "type": "page", "props": {"padding": "32px"}, "children": [%s]}}]}`

// A design in a much larger window, such as full screen, sits in the middle of it, and
// a design with something in it that grows takes the room as it did.
func TestALargerWindowCentresADesignThatDoesNotGrow(t *testing.T) {
	for _, test := range []struct {
		name, child string
		left        float64
	}{
		{"nothing grows", `{"id": "title", "type": "heading", "props": {"text": "Hello"}}`, 340},
		{"something grows", `{"id": "title", "type": "heading", "props": {"text": "Hello"}, "style": {"flex-grow": "1"}}`, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := fstest.MapFS{"a.view.json": {Data: fmt.Appendf(nil, designedView, test.child)}}
			view, err := LoadView(files, "a.view.json", NewBindings())
			if err != nil {
				t.Fatal(err)
			}
			native, err := view.mount()
			if err != nil {
				t.Fatal(err)
			}
			if err := native.Layout(1400, 900); err != nil {
				t.Fatal(err)
			}
			root, _ := native.UI.Lookup(view.rootID)
			if root.Flex.Padding.Left != test.left {
				t.Fatalf("left padding %v, want %v", root.Flex.Padding.Left, test.left)
			}
			if err := native.Layout(720, 480); err != nil {
				t.Fatal(err)
			}
			if root.Flex.Padding.Left != 0 {
				t.Fatalf("the design's own width has padding %v", root.Flex.Padding.Left)
			}
		})
	}
}
