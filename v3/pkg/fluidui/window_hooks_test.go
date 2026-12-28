package fluidui_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

func TestAWindowHandleMovesTheWindowAndLeavesItsControlsAlone(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexRow(fluidui.Text("Notes").ID("title"), fluidui.FlexRow(fluidui.Button("Close").ID("close")).ID("group")).ID("bar").Height(fluidui.Px(48)).Gap(12).WindowDrag(),
			fluidui.Text("Under the bar").ID("body"),
		).ID("root")
	})
	at := func(id string) (float64, float64) {
		t.Helper()
		bounds, ok := view.Bounds(id)
		if !ok {
			t.Fatal("no widget ", id)
		}
		return bounds.X + bounds.W/2, bounds.Y + bounds.H/2
	}
	drags := func(id string) bool { x, y := at(id); return view.WindowDragAt(uihost.Key{}, x, y) }
	if !drags("title") {
		t.Fatal("text in a handle is the handle")
	}
	if drags("close") {
		t.Fatal("a control inside a handle must still be a control")
	}
	if drags("body") {
		t.Fatal("what is outside the handle must not move the window")
	}
	x, y := at("close")
	if !view.WindowDragDenied(uihost.Key{}, x, y) {
		t.Fatal("the control should say so")
	}
}

func TestAPageWithNoHandleMovesNothing(t *testing.T) {
	view := sized(t, skins.Borealis, func() fluidui.Element { return fluidui.FlexColumn(fluidui.Text("Text").ID("body")).ID("root") })
	if view.WindowDragAt(uihost.Key{}, 10, 10) {
		t.Fatal("nothing asked to move the window")
	}
}

func TestADropGoesToTheNearestTargetUnderIt(t *testing.T) {
	// A drop runs in the action queue, on a goroutine of its own.
	var lock sync.Mutex
	var outer, inner []string
	view := sized(t, skins.Borealis, func() fluidui.Element {
		return fluidui.FlexColumn(
			fluidui.FlexColumn(
				fluidui.FlexRow(fluidui.Text("Drop here").ID("label")).ID("inner").OnFileDrop(func(paths []string) error {
					lock.Lock()
					defer lock.Unlock()
					inner = paths
					return nil
				}),
				fluidui.Text("Beside it").ID("other"),
			).ID("outer").OnFileDrop(func(paths []string) error {
				lock.Lock()
				defer lock.Unlock()
				outer = paths
				return nil
			}),
			fluidui.Text("Not a target").ID("nothing"),
		).ID("root")
	})
	drop := func(id string) string {
		t.Helper()
		bounds, ok := view.Bounds(id)
		if !ok {
			t.Fatal("no widget ", id)
		}
		return view.FilesDroppedAt(uihost.Key{}, bounds.X+1, bounds.Y+1, []string{"/tmp/a"})
	}
	if got := drop("label"); got != "inner" {
		t.Fatal(got)
	}
	if got := drop("other"); got != "outer" {
		t.Fatal(got)
	}
	if got := drop("nothing"); got != "nothing" {
		t.Fatalf("a drop on an element with no handler reports %q", got)
	}
	arrived := func() bool {
		lock.Lock()
		defer lock.Unlock()
		return slices.Equal(inner, []string{"/tmp/a"}) && slices.Equal(outer, []string{"/tmp/a"})
	}
	for !arrived() {
		view.Flush()
	}
}

func TestAControlOverADragHandleStaysAControl(t *testing.T) {
	app := fluidui.NewUI()
	for _, w := range []*fluidui.Widget{
		{ID: "bar", Kind: fluidui.CustomKind, WindowDrag: true, Bounds: fluidui.Rect{W: 400, H: 50}},
		{ID: "button", Kind: fluidui.ButtonKind, Text: "Run", Bounds: fluidui.Rect{X: 300, Y: 8, W: 80, H: 34}},
		{ID: "below", Kind: fluidui.ButtonKind, Text: "Under", Bounds: fluidui.Rect{X: 10, Y: 100, W: 80, H: 34}},
	} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if !app.WindowDragAt(uihost.Key{}, 100, 20) {
		t.Fatal("the empty part of the bar does not drag")
	}
	if app.WindowDragAt(uihost.Key{}, 320, 20) {
		t.Fatal("a press on the button would drag the window")
	}
	if app.WindowDragAt(uihost.Key{}, 20, 110) {
		t.Fatal("something off the bar drags the window")
	}
}
