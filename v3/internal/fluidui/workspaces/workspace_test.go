package workspaces

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func fixture(t *testing.T) (*fluidui.UI, *Workspace, *fluidui.Widget) {
	t.Helper()
	app := fluidui.NewUI()
	app.ReducedMotion = true
	if err := app.Layout(fluidui.Rect{W: 1300, H: 800}); err != nil {
		t.Fatal(err)
	}
	w, err := New(app, "workspace", []Panel{{ID: "library", Title: "Library", Side: Left}, {ID: "canvas", Title: "Canvas", Side: Center}, {ID: "properties", Title: "Properties", Side: Right}})
	if err != nil {
		t.Fatal(err)
	}
	input := &fluidui.Widget{ID: "library-search", Parent: w.ContentID("library"), Kind: fluidui.InputKind, Text: "retained", Bounds: fluidui.Rect{X: 8, Y: 8, W: 160, H: 32}}
	if err := app.Add(input); err != nil {
		t.Fatal(err)
	}
	if err := w.Layout(fluidui.Rect{X: 40, Y: 60, W: 1200, H: 700}); err != nil {
		t.Fatal(err)
	}
	return app, w, input
}

func near(a, b float64) bool { return math.Abs(a-b) < 1 }

func content(t *testing.T, w *Workspace, id string) fluidui.Rect {
	t.Helper()
	b, ok := w.ContentBounds(id)
	if !ok {
		t.Fatalf("no content bounds for %s", id)
	}
	return b
}

// frame is a panel's whole group, header included.
func frame(t *testing.T, w *Workspace, id string) fluidui.Rect {
	t.Helper()
	g, err := w.dock.Geometry(w.bounds)
	if err != nil {
		t.Fatal(err)
	}
	s := w.Snapshot()
	return g.Nodes[findPanel(&s, id).ID]
}

func TestContentKeepsItsIdentityWhereverThePanelGoes(t *testing.T) {
	app, w, input := fixture(t)
	if err := app.Focus(input.ID); err != nil {
		t.Fatal(err)
	}
	host, _ := app.Lookup(w.ContentID("library"))
	steps := []func() error{
		func() error { return w.Dock("library", "canvas", Center) },
		func() error { return w.Activate("canvas") },
		func() error { return w.Dock("library", "canvas", Bottom) },
		func() error { return w.Float("library", fluidui.Rect{X: 40, Y: 40, W: 300, H: 240}) },
		func() error { return w.SetVisible("library", false) },
		func() error { return w.SetVisible("library", true) },
		func() error { return w.Reset() },
	}
	for i, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if got, ok := app.Lookup(input.ID); !ok || got != input || got.Parent != host.ID {
			t.Fatalf("step %d replaced the content", i)
		}
		if live, _ := app.Lookup(w.ContentID("library")); live != host {
			t.Fatalf("step %d replaced the content host", i)
		}
	}
	if input.Text != "retained" {
		t.Fatal("content lost its state")
	}
}

func TestContentBoundsMatchWhatIsLaidOut(t *testing.T) {
	app, w, _ := fixture(t)
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	want := content(t, w, "canvas")
	got, _ := app.Bounds(w.ContentID("canvas"))
	if !near(got.X, want.X) || !near(got.Y, want.Y) || !near(got.W, want.W) || !near(got.H, want.H) {
		t.Fatalf("laid out at %+v, reported %+v", got, want)
	}
	if want.X < 40 || want.Y < 60 {
		t.Fatalf("workspace offset not applied: %+v", want)
	}
}

func TestSavedSplitSizesSurvive(t *testing.T) {
	_, w, _ := fixture(t)
	s := w.Snapshot()
	s.Root = &LayoutNode{ID: "row", Children: []*LayoutNode{
		{ID: "a", Tabs: []string{"library"}, Active: "library"},
		{ID: "b", Tabs: []string{"canvas"}, Active: "canvas"},
		{ID: "c", Tabs: []string{"properties"}, Active: "properties"},
	}, Sizes: []float64{1, 2, 3}}
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	a, b, c := frame(t, w, "library"), frame(t, w, "canvas"), frame(t, w, "properties")
	if math.Abs(b.W/a.W-2) > .05 || math.Abs(c.W/a.W-3) > .05 {
		t.Fatalf("a three-part split lost its shares: %.0f %.0f %.0f", a.W, b.W, c.W)
	}
}

func TestSideColumnsKeepTheirWidthAsTheWindowChanges(t *testing.T) {
	_, w, _ := fixture(t)
	before := content(t, w, "library").W
	right := content(t, w, "properties").W
	middle := content(t, w, "canvas").W
	if err := w.Layout(fluidui.Rect{X: 40, Y: 60, W: 1000, H: 700}); err != nil {
		t.Fatal(err)
	}
	if !near(content(t, w, "library").W, before) || !near(content(t, w, "properties").W, right) {
		t.Fatal("a side column changed width with the window")
	}
	if got := content(t, w, "canvas").W; !near(got, middle-200) {
		t.Fatalf("the middle did not give way: %.0f from %.0f", got, middle)
	}
}

func TestMiddleKeepsItsRoomInANarrowWindow(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.Layout(fluidui.Rect{W: 640, H: 480}); err != nil {
		t.Fatal(err)
	}
	if got := content(t, w, "canvas").W; got < 200 {
		t.Fatalf("the canvas was squeezed out: %.0f", got)
	}
}

func TestSavedFromTheOldDockLoads(t *testing.T) {
	_, w, _ := fixture(t)
	saved := `{"panels":[{"id":"library","side":"left","visible":true},{"id":"canvas","side":"center","visible":true},{"id":"properties","side":"right","visible":false}],
		"widths":{"left":300,"right":260},"shares":{"library":1,"canvas":1,"properties":1},
		"root":{"id":"columns","children":[
			{"id":"left-stack","vertical":true,"children":[{"id":"group:library","tabs":["library"],"active":"library"}],"sizes":[1]},
			{"id":"center-stack","vertical":true,"children":[{"id":"group:canvas","tabs":["canvas"],"active":"canvas"}],"sizes":[1]},
			{"id":"right-stack","vertical":true,"children":[{"id":"group:properties","tabs":["properties"],"active":"properties"}],"sizes":[1]}],"sizes":[300,640,260]}}`
	var s State
	if err := json.Unmarshal([]byte(saved), &s); err != nil {
		t.Fatal(err)
	}
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	if got := frame(t, w, "library").W; !near(got, 300) {
		t.Fatalf("the saved column width did not load: %.0f", got)
	}
	if w.Showing("properties") {
		t.Fatal("a hidden panel came back")
	}
	if err := w.SetVisible("properties", true); err != nil {
		t.Fatal(err)
	}
	if !w.Showing("properties") || content(t, w, "properties").X < content(t, w, "canvas").X {
		t.Fatal("the hidden panel lost its place")
	}
}

func TestSnapshotsBeforeTreesAreMigrated(t *testing.T) {
	_, w, _ := fixture(t)
	s := w.Snapshot()
	s.Root = nil
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	if w.Snapshot().Root == nil || !w.Showing("canvas") {
		t.Fatal("no tree was built")
	}
}

func TestSnapshotRoundTrips(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.Float("properties", fluidui.Rect{X: 100, Y: 80, W: 300, H: 200}); err != nil {
		t.Fatal(err)
	}
	if err := w.dock.Pin("canvas", fluidui.DockActionFloat); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(w.Snapshot())
	if err != nil {
		t.Fatal(err)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}
	_, again, _ := fixture(t)
	if err := again.Restore(s); err != nil {
		t.Fatal(err)
	}
	if !again.dock.Floating("properties") {
		t.Fatal("the float did not come back")
	}
	if !slices.Equal(again.dock.Pins("canvas"), []string{fluidui.DockActionFloat}) {
		t.Fatalf("pins did not come back: %v", again.dock.Pins("canvas"))
	}
	b := again.Snapshot().Floating[0].Bounds
	if !near(b.X, 100) || !near(b.W, 300) {
		t.Fatalf("the float moved: %+v", b)
	}
}

func TestFloatSavedBeforeLayoutIsPlacedInTheRealArea(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.Layout(fluidui.Rect{W: 1300, H: 800}); err != nil {
		t.Fatal(err)
	}
	w, err := New(app, "workspace", []Panel{{ID: "a", Side: Left}, {ID: "b", Side: Center}})
	if err != nil {
		t.Fatal(err)
	}
	s := w.Snapshot()
	s.Root = &LayoutNode{ID: "only", Tabs: []string{"b"}, Active: "b"}
	s.Floating = []FloatingGroup{{Root: &LayoutNode{ID: "f", Tabs: []string{"a"}, Active: "a"}, Bounds: fluidui.Rect{X: 900, Y: 400, W: 200, H: 200}}}
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	if err := w.Layout(fluidui.Rect{W: 1200, H: 700}); err != nil {
		t.Fatal(err)
	}
	if b := frame(t, w, "a"); !near(b.X, 904) {
		t.Fatalf("the float did not take its place: %+v", b)
	}
}

func TestNestedFloatFromOlderSnapshotLoadsAsTabs(t *testing.T) {
	_, w, _ := fixture(t)
	s := w.Snapshot()
	s.Root = &LayoutNode{ID: "only", Tabs: []string{"canvas"}, Active: "canvas"}
	s.Floating = []FloatingGroup{{Bounds: fluidui.Rect{X: 40, Y: 40, W: 400, H: 300}, Root: &LayoutNode{ID: "nest", Children: []*LayoutNode{
		{ID: "x", Tabs: []string{"library"}, Active: "library"}, {ID: "y", Tabs: []string{"properties"}, Active: "properties"}}, Sizes: []float64{1, 1}}}}
	if err := w.Restore(s); err != nil {
		t.Fatal(err)
	}
	if !w.dock.Floating("library") || !w.dock.Floating("properties") {
		t.Fatal("a nested float was lost")
	}
}

func TestInvalidRestoreChangesNothing(t *testing.T) {
	_, w, _ := fixture(t)
	before := w.Snapshot()
	bad := w.Snapshot()
	bad.Root.Children[0].Children = nil
	bad.Root.Children[0].Tabs = nil
	if err := w.Restore(bad); err == nil {
		t.Fatal("an invalid tree was accepted")
	}
	if !reflect.DeepEqual(before, w.Snapshot()) {
		t.Fatal("a rejected restore changed the state")
	}
}

func TestHiddenPanelReturnsToItsPlace(t *testing.T) {
	_, w, _ := fixture(t)
	left := content(t, w, "library")
	if err := w.SetVisible("library", false); err != nil {
		t.Fatal(err)
	}
	if w.Showing("library") {
		t.Fatal("still showing")
	}
	if err := w.SetVisible("library", true); err != nil {
		t.Fatal(err)
	}
	if got := content(t, w, "library"); !near(got.X, left.X) || !near(got.W, left.W) {
		t.Fatalf("came back at %+v, not %+v", got, left)
	}
}

func TestWithdrawnPanelsAreNotOfferedAndNotSaved(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.SetAvailable("library", false); err != nil {
		t.Fatal(err)
	}
	if w.Showing("library") {
		t.Fatal("a withdrawn panel shows")
	}
	layout := w.dock.Layout()
	if len(layout.Hidden) != 1 || !layout.Hidden[0].Unlisted {
		t.Fatalf("withdrawn panel is on offer: %+v", layout.Hidden)
	}
	if s := w.Snapshot(); !s.Panels[0].Visible {
		t.Fatal("withdrawing was saved as the person's choice")
	}
	if err := w.SetAvailable("library", true); err != nil {
		t.Fatal(err)
	}
	if !w.Showing("library") {
		t.Fatal("did not return")
	}
}

// SetAvailability is SetAvailable for every panel at once, with one layout.
func TestSetAvailabilityLaysOutOnce(t *testing.T) {
	_, w, _ := fixture(t)
	layouts := 0
	w.OnLayout = func() { layouts++ }
	ids := w.Snapshot().Panels
	keep := ids[0].ID
	if err := w.SetAvailability([]string{keep}); err != nil {
		t.Fatal(err)
	}
	if layouts != 1 {
		t.Fatalf("%d layouts", layouts)
	}
	for _, p := range ids {
		if w.Showing(p.ID) != (p.ID == keep) {
			t.Fatalf("%s showing: %v", p.ID, w.Showing(p.ID))
		}
	}
	if err := w.SetAvailability([]string{keep}); err != nil || layouts != 1 {
		t.Fatalf("nothing changed, but %d layouts (%v)", layouts, err)
	}
	if err := w.SetAvailability([]string{"nothing"}); err == nil {
		t.Fatal("an unknown panel was accepted")
	}
}

// Stages restore with no transition and then withdraw what they do not show, all
// inside one frame, so nothing in between is ever seen.
func TestStageSwitchLandsInOneFrame(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.Layout(fluidui.Rect{W: 1300, H: 800}); err != nil {
		t.Fatal(err)
	}
	w, err := New(app, "workspace", []Panel{{ID: "lib", Side: Left}, {ID: "canvas", Side: Center}, {ID: "code", Side: Bottom}})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Layout(fluidui.Rect{W: 1200, H: 700}); err != nil {
		t.Fatal(err)
	}
	stage := func(shown ...string) {
		t.Helper()
		timing := w.Transition
		w.Transition = fluidui.Transition{}
		defer func() { w.Transition = timing }()
		if err := w.Restore(w.Snapshot()); err != nil {
			t.Fatal(err)
		}
		for _, id := range []string{"lib", "canvas", "code"} {
			if err := w.SetAvailable(id, slices.Contains(shown, id)); err != nil {
				t.Fatal(err)
			}
		}
		if err := app.Layout(app.Viewport); err != nil {
			t.Fatal(err)
		}
		for _, id := range shown {
			if !w.Showing(id) {
				t.Fatalf("%s is not showing", id)
			}
		}
		if w.dock.AnimationDuration != 0 {
			t.Fatal("a stage change animated")
		}
	}
	stage("code")
	if b := content(t, w, "code"); b.W < 1100 {
		t.Fatalf("the only panel does not fill the stage: %+v", b)
	}
	host, _ := app.Bounds(w.ContentID("code"))
	if !near(host.W, content(t, w, "code").W) {
		t.Fatalf("laid out at %+v on the first frame", host)
	}
	stage("lib", "canvas")
	stage("code")
}

func TestDragInTheDockReachesTheSnapshot(t *testing.T) {
	app, w, _ := fixture(t)
	var changes int
	w.OnChange = func(State) { changes++ }
	if err := w.SetVisible("properties", false); err != nil {
		t.Fatal(err)
	}
	changes = 0
	tab := w.dock.PanelTabID("library")
	b, ok := app.Bounds(tab)
	if !ok {
		t.Fatal("no tab")
	}
	target := content(t, w, "canvas")
	x, y := target.X+target.W-10, target.Y+target.H/2
	app.PointerMove(b.X+10, b.Y+10)
	app.PointerDown(b.X+10, b.Y+10)
	app.PointerMove(b.X+30, b.Y+30)
	app.PointerMove(x, y)
	app.PointerUp(x, y)
	if changes == 0 {
		t.Fatal("OnChange did not hear of the move")
	}
	s := w.Snapshot()
	if findPanel(&s, "properties") == nil || !slices.ContainsFunc(s.Panels, func(p PanelState) bool { return p.ID == "properties" && !p.Visible }) {
		t.Fatal("a hidden panel fell out of the state")
	}
	if group := findPanel(&s, "canvas"); slices.Contains(group.Tabs, "library") {
		t.Fatal("an edge drop joined the tabs")
	}
	if err := w.validateState(s); err != nil {
		t.Fatal(err)
	}
}

func TestClosingInTheDockIsAChoiceTheStateKeeps(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.dock.Close("library"); err != nil {
		t.Fatal(err)
	}
	s := w.Snapshot()
	if s.Panels[0].Visible || w.Showing("library") {
		t.Fatal("the close was not kept")
	}
	if err := w.dock.Reopen("library"); err != nil {
		t.Fatal(err)
	}
	if !w.Showing("library") {
		t.Fatal("the reopen was not kept")
	}
}

func TestZoomStepsOutALevelAtATime(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.Zoom("canvas"); err != nil {
		t.Fatal(err)
	}
	if b := content(t, w, "canvas"); b.W < 1100 {
		t.Fatalf("zoom did not take the workspace: %+v", b)
	}
	if !w.HandleKey(fluidui.KeyEscape, fluidui.Modifiers{}) {
		t.Fatal("Escape did not step out")
	}
	if len(w.Snapshot().ZoomPath) != 0 || w.HandleKey(fluidui.KeyEscape, fluidui.Modifiers{}) {
		t.Fatal("zoom did not end")
	}
}

func TestBareDrawsNoHeader(t *testing.T) {
	_, w, _ := fixture(t)
	framed := content(t, w, "canvas")
	if err := w.SetBare(true); err != nil {
		t.Fatal(err)
	}
	if bare := content(t, w, "canvas"); bare.H <= framed.H {
		t.Fatalf("bare content did not take the header's room: %+v from %+v", bare, framed)
	}
}

func TestNewRejectsBadPanelsAndLeavesWidgetsAlone(t *testing.T) {
	app := fluidui.NewUI()
	if _, err := New(app, "w", []Panel{{ID: "a", Side: Left}}); err == nil {
		t.Fatal("no center panel accepted")
	}
	if _, err := New(app, "w", []Panel{{ID: "a", Side: Center}, {ID: "a", Side: Left}}); err == nil {
		t.Fatal("repeated panel accepted")
	}
	if err := app.Add(&fluidui.Widget{ID: "w", Kind: fluidui.ButtonKind}); err != nil {
		t.Fatal(err)
	}
	if _, err := New(app, "w", []Panel{{ID: "a", Side: Center}}); err == nil {
		t.Fatal("a taken ID was accepted")
	}
	if b, ok := app.Lookup("w"); !ok || b.Kind != fluidui.ButtonKind {
		t.Fatal("an existing widget was disturbed")
	}
}

func TestLayoutRejectsBadBounds(t *testing.T) {
	_, w, _ := fixture(t)
	for _, b := range []fluidui.Rect{{W: 0, H: 100}, {W: math.NaN(), H: 100}} {
		if err := w.Layout(b); err == nil {
			t.Fatalf("accepted %+v", b)
		}
	}
}

// A floated Inspector restored while the area was small, as on the Start screen or in a
// small window, came back about 1080 pixels wide over the page: the dock kept the
// fraction of the small area and grew it with the window.
func TestAFloatKeepsItsSizeWhateverAreaItWasRestoredIn(t *testing.T) {
	_, w, _ := fixture(t)
	if err := w.Float("properties", fluidui.Rect{X: 300, Y: 80, W: 560, H: 400}); err != nil {
		t.Fatal(err)
	}
	saved := w.Snapshot()
	if err := w.Layout(fluidui.Rect{W: 600, H: 400}); err != nil {
		t.Fatal(err)
	}
	if err := w.Restore(saved); err != nil {
		t.Fatal(err)
	}
	if b := frame(t, w, "properties"); b.W > 600*floatShare+1 {
		t.Fatalf("in a small area the float is %+v", b)
	}
	if err := w.Layout(fluidui.Rect{X: 40, Y: 60, W: 1200, H: 700}); err != nil {
		t.Fatal(err)
	}
	if b := frame(t, w, "properties"); !near(b.W, 560) || !near(b.H, 400) {
		t.Fatalf("back in a large area the float is %+v", b)
	}
	// And one saved too big for any sensible panel is given a share of the area.
	saved.Floating[0].Bounds.W = 1150
	if err := w.Restore(saved); err != nil {
		t.Fatal(err)
	}
	if b := frame(t, w, "properties"); b.W > w.bounds.W*floatShare+1 {
		t.Fatalf("a float saved 1150 wide is %+v", b)
	}
}
