package fluidui

import "testing"

// The hex field is named "Hex colour" for assistive technology. Its tooltip
// says so too, but a tooltip is never an accessible name, so without its
// own label the field was announced by the value it holds.
func TestColorPickerHexFieldHasAnAccessibleName(t *testing.T) {
	app, _, _ := colorPickerFixture(t, false)
	for _, n := range app.AccessibilityTree() {
		if n.WidgetID == "color:hex" {
			if n.Name != "Hex colour" {
				t.Fatalf("hex field is named %q", n.Name)
			}
			return
		}
	}
	t.Fatal("no accessibility node for the hex field")
}
