package gallery

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
)

// Edit focuses a field, which makes its frame visible. Drawing that frame used
// to call a nil painter and end the application.
func TestInlineRecordDrawsWhileEditing(t *testing.T) {
	d, err := New(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	r, err := testrender.New(1200, 900, 1, Theme(true))
	if err != nil {
		t.Skip(err)
	}
	defer r.Close()
	d.UI.Draw(r)
	studyActivate(t, d, "dynamic-editor-edit")
	if d.UI.Focused() != "dynamic-editor-name" {
		t.Fatalf("focused %q after Edit", d.UI.Focused())
	}
	d.UI.Draw(r)
}
