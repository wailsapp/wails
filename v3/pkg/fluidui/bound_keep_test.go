//go:build !production

package fluidui_test

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A property bound to a control with no ID is named after the control's place, so the
// same tree in the next build finds it again: the starter keeps what was typed.
func TestABoundPropertyWithNoIDComesBackAfterARebuild(t *testing.T) {
	next, said := fluidui.RebuildForTest(t)
	t.Cleanup(viewtrace.Use(viewtrace.NewSession(1000)))
	build := func() *fluidui.Property[string] {
		t.Helper()
		name := fluidui.NewProperty("")
		view := fluidui.NewUI()
		if err := view.AddTree(fluidui.FlexColumn(
			fluidui.Text("Who are you?"),
			fluidui.Input().BindValue(name),
			fluidui.Button("Greet"),
		)); err != nil {
			t.Fatal(err)
		}
		return name
	}
	next()
	first := build()
	first.Set("Ada")
	next()
	if got := build().Get(); got != "Ada" {
		t.Fatalf("the field's property came back as %q; told %q", got, said())
	}
	if strings.Contains(said(), "@@") {
		t.Fatalf("a placeholder was used as a name: %q", said())
	}
}
