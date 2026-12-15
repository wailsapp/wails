package workspaces

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestPanelBesideAnotherSharesItsTabs(t *testing.T) {
	app := fluidui.NewUI()
	w, err := New(app, "workspace", []Panel{{ID: "canvas", Title: "Canvas", Side: Center}, {ID: "log", Title: "Log", Side: Bottom}, {ID: "trace", Title: "Trace", Side: Bottom, Beside: "log"}})
	if err != nil {
		t.Fatal(err)
	}
	check := func() {
		t.Helper()
		state := w.Snapshot()
		if group := findPanel(&state, "trace"); group == nil || !slices.Equal(group.Tabs, []string{"log", "trace"}) {
			t.Fatalf("group %+v", group)
		}
	}
	check()
	if !w.Showing("log") || w.Showing("trace") {
		t.Fatal("the first tab should show")
	}
	if err := w.Activate("trace"); err != nil {
		t.Fatal(err)
	}
	if w.Showing("log") || !w.Showing("trace") {
		t.Fatal("Activate did not change what shows")
	}
	if err := w.SetAvailable("trace", false); err != nil {
		t.Fatal(err)
	}
	if w.Showing("trace") {
		t.Fatal("a withdrawn panel cannot show")
	}
	if err := w.Reset(); err != nil {
		t.Fatal(err)
	}
	check()
}
