package constructor

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
)

func flatWidth(text string) float64 { return float64(len(text)) * 6 }

var wiringWindow = fluidui.Rect{W: 400, H: 600}

func wiringSources(boxes map[string]fluidui.Rect) map[string]wireSource {
	sources := map[string]wireSource{}
	for id, box := range boxes {
		sources[id] = wireSource{box: box}
	}
	return sources
}

func event(component, name, action string) wireLink {
	return wireLink{component: component, entry: name, kind: wireExec, target: action}
}

func boundTo(component, name, property string) wireLink {
	return wireLink{component: component, entry: name, kind: wireBoth, target: property, value: viewdoc.KindString}
}

func TestWiresToOneActionShareANode(t *testing.T) {
	sources := wiringSources(map[string]fluidui.Rect{"a": {X: 20, Y: 20, W: 80, H: 30}, "b": {X: 20, Y: 80, W: 80, H: 30}, "c": {X: 20, Y: 140, W: 80, H: 30}})
	l := layoutWiring(wiringWindow, sources, []wireLink{event("a", "click", "notes.save"), event("b", "click", "notes.save"), event("c", "click", "notes.other")}, flatWidth, flatWidth)
	if len(l.nodes) != 2 || len(l.wires) != 3 {
		t.Fatalf("%d nodes, %d wires", len(l.nodes), len(l.wires))
	}
	if i := slices.IndexFunc(l.nodes, func(n wireNode) bool { return n.name == "notes.save" }); i < 0 || len(l.nodes[i].wires) != 2 {
		t.Fatalf("not shared: %+v", l.nodes)
	}
}

func TestAnActionAndAPropertyOfOneNameStayApart(t *testing.T) {
	sources := wiringSources(map[string]fluidui.Rect{"a": {Y: 20, W: 80, H: 30}})
	l := layoutWiring(wiringWindow, sources, []wireLink{event("a", "click", "notes.x"), boundTo("a", "value", "notes.x")}, flatWidth, flatWidth)
	if len(l.nodes) != 2 {
		t.Fatalf("%d nodes", len(l.nodes))
	}
}

func TestEntriesGoingTheSameWayAreOneLineNamingBoth(t *testing.T) {
	sources := wiringSources(map[string]fluidui.Rect{"a": {Y: 20, W: 80, H: 30}})
	l := layoutWiring(wiringWindow, sources, []wireLink{event("a", "change", "notes.save"), event("a", "click", "notes.save")}, flatWidth, flatWidth)
	if len(l.wires) != 1 || l.wires[0].text != "OnChange, OnClick" {
		t.Fatalf("%+v", l.wires)
	}
}

func TestNodesFormOneColumnBesideTheWindowInOrderWithNoOverlap(t *testing.T) {
	boxes := map[string]fluidui.Rect{}
	var links []wireLink
	for i := range 12 {
		id := fmt.Sprintf("c%d", i)
		boxes[id] = fluidui.Rect{X: 20, Y: float64(i) * 44, W: 200, H: 36}
		links = append(links, event(id, "click", fmt.Sprintf("notes.a%d", 11-i)))
	}
	l := layoutWiring(wiringWindow, wiringSources(boxes), links, flatWidth, flatWidth)
	for i, node := range l.nodes {
		if node.box.X != l.nodes[0].box.X || node.box.X <= wiringWindow.W {
			t.Fatalf("node %d at %+v", i, node.box)
		}
		if i > 0 && node.box.Y < l.nodes[i-1].box.Y+wireNodeH+wireNodeGap-1e-9 {
			t.Fatalf("nodes %d and %d overlap", i-1, i)
		}
	}
	if crossings := l.crossings(); crossings != 0 {
		t.Fatalf("%d crossings where none are needed", crossings)
	}
}

func TestOrderingUncrossesWhatARandomOrderCrosses(t *testing.T) {
	random := rand.New(rand.NewSource(3))
	for round := range 40 {
		boxes := map[string]fluidui.Rect{}
		var links []wireLink
		for i := range 24 {
			id := fmt.Sprintf("c%d", i)
			boxes[id] = fluidui.Rect{X: 20, Y: float64(i) * 40, W: 200, H: 32}
			links = append(links, event(id, "click", fmt.Sprintf("notes.a%d", random.Intn(9))))
		}
		l := layoutWiring(fluidui.Rect{W: 400, H: 1000}, wiringSources(boxes), links, flatWidth, flatWidth)
		ordered := l.crossings()
		// The same wires with the column shuffled.
		tops := make([]float64, len(l.nodes))
		for i := range l.nodes {
			tops[i] = l.nodes[i].box.Y
		}
		worst := 0
		for range 8 {
			random.Shuffle(len(tops), func(a, b int) { tops[a], tops[b] = tops[b], tops[a] })
			for i := range l.nodes {
				l.nodes[i].box.Y = tops[i]
			}
			worst = max(worst, l.crossings())
		}
		if ordered > worst {
			t.Fatalf("round %d: %d crossings ordered, %d shuffled", round, ordered, worst)
		}
	}
}

func TestLanesOfAComponentSpreadAndStayOnIt(t *testing.T) {
	box := fluidui.Rect{X: 10, Y: 100, W: 80, H: 40}
	sources := wiringSources(map[string]fluidui.Rect{"a": box})
	l := layoutWiring(wiringWindow, sources, []wireLink{event("a", "click", "notes.save"), boundTo("a", "label", "notes.title")}, flatWidth, flatWidth)
	first, second := l.wires[0].lane, l.wires[1].lane
	if first == second || min(first, second) < box.Y || max(first, second) > box.Y+box.H {
		t.Fatalf("lanes %v and %v on %+v", first, second, box)
	}
}

func TestPackColumnKeepsThePitchAndSettlesAroundTheMiddle(t *testing.T) {
	got := packColumn([]float64{100, 100, 100}, 10)
	if !slices.Equal(got, []float64{90, 100, 110}) {
		t.Fatalf("%v", got)
	}
	if got := packColumn([]float64{0, 100}, 10); !slices.Equal(got, []float64{0, 100}) {
		t.Fatalf("what has room moved: %v", got)
	}
}

func TestAWireStartsOnItsComponentAndEndsOnItsNode(t *testing.T) {
	box := fluidui.Rect{X: 30, Y: 100, W: 100, H: 30}
	l := layoutWiring(wiringWindow, wiringSources(map[string]fluidui.Rect{"a": box}), []wireLink{event("a", "click", "notes.save")}, flatWidth, flatWidth)
	w := l.wires[0]
	if w.points[0].X != box.X+box.W {
		t.Fatalf("starts at %+v", w.points[0])
	}
	if w.points[1].X != wiringWindow.W {
		t.Fatalf("does not leave by the window's edge: %+v", w.points[1])
	}
	if last, pin := w.points[len(w.points)-1], l.nodes[0].pin(); last != pin {
		t.Fatalf("ends at %+v, not %+v", last, pin)
	}
}

func TestHittingTheGraphOnlyWorksBesideTheWindow(t *testing.T) {
	box := fluidui.Rect{X: 30, Y: 100, W: 100, H: 30}
	l := layoutWiring(wiringWindow, wiringSources(map[string]fluidui.Rect{"a": box}), []wireLink{event("a", "click", "notes.save")}, flatWidth, flatWidth)
	lane := l.wires[0].lane
	if hit := l.hit(200, lane, 6, 7); hit != noWiringHit {
		t.Fatalf("a line inside the window took the pointer: %+v", hit)
	}
	if hit := l.hit(wiringWindow.W+3, lane, 6, 7); hit != noWiringHit {
		t.Fatalf("the window's edge is the resize handle's, not %+v", hit)
	}
	node := l.nodes[0].box
	if hit := l.hit(node.X+node.W/2, node.Y+node.H/2, 6, 7); hit != (wiringHit{0, -1}) {
		t.Fatalf("node: %+v", hit)
	}
	mid := l.wires[0].points[len(l.wires[0].points)/2]
	if hit := l.hit(mid.X, mid.Y+3, 6, 7); hit != (wiringHit{-1, 0}) {
		t.Fatalf("wire: %+v", hit)
	}
	if hit := l.hit(mid.X, mid.Y+40, 6, 7); hit != noWiringHit {
		t.Fatalf("empty space took the pointer: %+v", hit)
	}
}

func TestDensityDropsLabelsThenFadesLines(t *testing.T) {
	near := wiringDetailFor(1, 6)
	if near.labels != 1 || near.names != namesFull || near.inside <= .3 {
		t.Fatalf("a roomy graph at full size: %+v", near)
	}
	crowded := wiringDetailFor(1, 60)
	if crowded.labels != 0 || crowded.line >= near.line/2 || crowded.inside != 0 {
		t.Fatalf("a crowded graph: %+v", crowded)
	}
	if far := wiringDetailFor(.32, 6); far.labels != 0 || far.names != namesShort {
		t.Fatalf("far out: %+v", far)
	}
	if out := wiringDetailFor(.2, 6); out.names != namesNone {
		t.Fatalf("right out: %+v", out)
	}
	last := wiringDetailFor(1.2, 6)
	for zoom := 1.2; zoom > .2; zoom -= .02 {
		d := wiringDetailFor(zoom, 6)
		if d.labels > last.labels || d.line > last.line {
			t.Fatalf("detail rose as the canvas zoomed out at %v", zoom)
		}
		last = d
	}
}

func TestPinsRefuseWithAReason(t *testing.T) {
	click := wirePin{component: "a", name: "click", exec: true}
	change := wirePin{component: "a", name: "change", exec: true}
	checked := wirePin{component: "b", name: "checked", value: viewdoc.KindBool}
	action := wirePin{name: "notes.save", exec: true}
	view := wirePin{name: "open:settings", exec: true, view: true}
	title := wirePin{name: "notes.title", value: viewdoc.KindString}
	flag := wirePin{name: "notes.flag", value: viewdoc.KindBool}
	for _, test := range []struct {
		a, b wirePin
		want string
	}{
		{click, action, ""}, {action, click, ""}, {checked, flag, ""}, {flag, checked, ""}, {click, view, ""},
		{click, title, "OnClick runs an action, and notes.title is state"},
		{checked, action, "checked holds a value, and notes.save is an action"},
		{checked, title, "checked needs a bool, and notes.title is text"},
		{change, view, "Only OnClick can open a view, not OnChange"},
		{click, checked, "Both ends are components"},
		{action, flag, "Both ends are in Go"},
	} {
		got := pinsRefuse(test.a, test.b)
		if test.want == "" && got != "" || test.want != "" && !strings.HasPrefix(got, test.want) {
			t.Errorf("%s and %s: %q", test.a.name, test.b.name, got)
		}
	}
}

func TestPinsGoBesideAComponentAndStayOnTheCanvas(t *testing.T) {
	window, shows := fluidui.Rect{W: 600, H: 500}, fluidui.Rect{W: 900, H: 700}
	box := fluidui.Rect{X: 120, Y: 100, W: 100, H: 30}
	mark, bridge := placeTray(box, window, shows, nil, 18)
	if mark.X != 234 || mark.Y != 106 || bridge.X != 220 || bridge.W != 14 {
		t.Fatalf("%+v %+v", mark, bridge)
	}
	// What is beside it, or over and under it, sends the mark to the next place.
	right, left := fluidui.Rect{X: 228, Y: 100, W: 100, H: 30}, fluidui.Rect{X: 20, Y: 100, W: 92, H: 30}
	if mark, _ = placeTray(box, window, shows, []fluidui.Rect{right}, 18); mark.X+mark.W > box.X {
		t.Fatalf("on the control to the right: %+v", mark)
	}
	if mark, _ = placeTray(box, window, shows, []fluidui.Rect{right, left}, 18); mark.Y < box.Y+box.H {
		t.Fatalf("on a control beside it: %+v", mark)
	}
	under, over := fluidui.Rect{X: 20, Y: 138, W: 400, H: 30}, fluidui.Rect{X: 20, Y: 62, W: 400, H: 30}
	for _, others := range [][]fluidui.Rect{{right}, {right, left}, {right, left, under}, {right, left, under, over}} {
		mark, bridge = placeTray(box, window, shows, others, 18)
		for _, other := range others {
			if overlaps(mark, other) || overlaps(bridge, other) {
				t.Fatalf("%+v or %+v is on %+v", mark, bridge, other)
			}
		}
	}
	// With nowhere else it is over the component's own end.
	if mark.X+mark.W > box.X+box.W || mark.X < box.X || bridge != (fluidui.Rect{}) {
		t.Fatalf("%+v, %+v", mark, bridge)
	}
	// A control as wide as its window has it there too: the window's edges are for resizing it.
	wide := fluidui.Rect{X: 16, Y: 100, W: 568, H: 30}
	if mark, _ = placeTray(wide, window, shows, []fluidui.Rect{under, over}, 18); mark.X+mark.W > wide.X+wide.W || mark.X < wide.X+wide.W/2 || mark.Y != 106 {
		t.Fatalf("a full width control: %+v", mark)
	}
	// One shorter than the mark, between others, has a mark no taller than it is.
	short := fluidui.Rect{X: 16, Y: 100, W: 568, H: 11}
	if mark, _ = placeTray(short, window, shows, []fluidui.Rect{{X: 16, Y: 80, W: 568, H: 14}, {X: 16, Y: 117, W: 568, H: 14}}, 18); mark.Y < short.Y || mark.H > short.H {
		t.Fatalf("a short control: %+v", mark)
	}
	if mark, _ = placeTray(fluidui.Rect{X: 120, Y: -50, W: 100, H: 30}, window, shows, nil, 18); mark.Y < 4 {
		t.Fatalf("off the top: %+v", mark)
	}
	// Open, the pins go away from the component and stay on the canvas.
	if card := openTray(fluidui.Rect{X: 82, Y: 106, W: 18, H: 18}, box, shows, 90, 82); card.X+card.W != 100 || card.Y != 74 {
		t.Fatalf("%+v", card)
	}
	if card := openTray(fluidui.Rect{X: 234, Y: 6, W: 18, H: 18}, box, shows, 90, 82); card.X != 234 || card.Y != 4 {
		t.Fatalf("%+v", card)
	}
}

// A button dropped on a page was found to have its mark under it, because its place beside
// it was taken for being outside the room, by a rounding error in comparing the two.
func TestAMarkBesideAControlIsNotSentUnderItByRounding(t *testing.T) {
	box := fluidui.Rect{X: 337.8848076819261, Y: 498.79599303135876, W: 72.30261324041805, H: 30.505923344947746}
	window := fluidui.Rect{X: 307.37888433697833, Y: 291.927700348432, W: 533.8536585365854, H: 387.0439024390243}
	shows := fluidui.Rect{X: 259, Y: 100, W: 874, H: 771}
	if mark, _ := placeTray(box, window, shows, nil, 18); mark.X <= box.X+box.W || mark.Y >= box.Y+box.H {
		t.Fatalf("the mark is not beside the control: %+v of %+v", mark, box)
	}
}

func wiringEditor(t *testing.T) (*Editor, *fakeCode, string) {
	t.Helper()
	e, code, view := quickFixture(t)
	settleWiring(t, e)
	if e.wiring.layout == nil || len(e.wiring.layout.nodes) != 2 {
		t.Fatalf("no graph: %+v", e.wiring.layout)
	}
	return e, code, view
}

func settleWiring(t *testing.T, e *Editor) {
	t.Helper()
	for range 3 {
		e.Tick()
		if err := e.UI.Layout(e.bounds); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
}

func TestTheGraphIsOnAndFitsTheCanvas(t *testing.T) {
	e, _, _ := wiringEditor(t)
	if !editorInfo(e, wiringToggle).Checked {
		t.Fatal("the toggle does not say it is on")
	}
	view := editorBounds(t, e, canvasScroll)
	origin := editorBounds(t, e, e.canvasRoot)
	node := e.wiring.layout.nodes[0].box
	if right := origin.X + (node.X+node.W)*e.zoom; right > view.X+view.W {
		t.Fatalf("the nodes run off a fitted canvas: %v of %+v", right, view)
	}
}

func TestTheGraphFollowsTheDesignNotTheCanvas(t *testing.T) {
	e, _, _ := wiringEditor(t)
	layout := e.wiring.layout
	e.canvas.SetViewport(flow.Viewport{X: 80, Y: 30, Zoom: .5})
	settleWiring(t, e)
	if e.wiring.layout != layout {
		t.Fatal("a pan and a zoom laid the graph out again")
	}
	if err := e.Document.SetWindowSize(e.Document.WindowID, "Resize", 700, 500); err != nil {
		t.Skip(err)
	}
	settleWiring(t, e)
	if e.wiring.layout == layout || e.wiring.layout.window.W < 700 {
		t.Fatalf("a resized window kept its graph: %+v", e.wiring.layout.window)
	}
}

func TestPreviewHasNoGraph(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.Preview = true
	e.sceneDirty, e.geometryDirty = true, true
	settleWiring(t, e)
	if e.wiring.layout != nil || !editorInfo(e, wiringLines).Hidden || editorInfo(e, wiringToggle).Hidden == false {
		t.Fatalf("Preview shows the graph: %+v", editorInfo(e, wiringLines))
	}
	if _, ok := e.UI.Bounds(wiringPins); ok {
		t.Fatal("Preview has pins")
	}
}

func TestTheGraphIsNeverInTheDesign(t *testing.T) {
	e, _, view := wiringEditor(t)
	for id := range e.canvasNodes {
		if strings.Contains(id, "wiring") {
			t.Fatalf("%s is in the design's tree", id)
		}
	}
	e.Document.Select("wired", false)
	settleWiring(t, e)
	data, err := json.Marshal(e.Document.Project)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "wiring") || view == "" {
		t.Fatal("the design mentions the graph")
	}
}

func TestOffCostsNothing(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.setWiring(false)
	settleWiring(t, e)
	if e.wiring.layout != nil || !editorInfo(e, wiringLines).Hidden {
		t.Fatal("off left the graph up")
	}
	if _, ok := e.UI.Bounds(wiringPins); ok {
		t.Fatal("off left the pins mounted")
	}
	if allocs := testing.AllocsPerRun(50, e.syncWiring); allocs != 0 {
		t.Fatalf("off allocates %v a frame", allocs)
	}
}

func TestTheToggleIsRememberedForEachProject(t *testing.T) {
	e, _, view := wiringEditor(t)
	file := filepath.Join(t.TempDir(), "stages.json")
	e.stagesFile = file
	editorClick(t, e, wiringToggle)
	settleWiring(t, e)
	if e.wiringOn() || e.wiring.layout != nil {
		t.Fatal("the toggle did not turn it off")
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var record stageRecord
	if err := json.Unmarshal(data, &record); err != nil || !record.WiringOff[filepath.Dir(view)] {
		t.Fatalf("%v: %s", err, data)
	}
	other, _, _ := quickFixture(t)
	other.restoreStages(file)
	if other.wiringOn() == false && other.frameKey() != filepath.Dir(view) {
		t.Fatal("another project took this one's setting")
	}
	other.SetPath(view)
	if other.wiringOn() {
		t.Fatal("the setting did not come back")
	}
	editorClick(t, e, wiringToggle)
	settleWiring(t, e)
	if !e.wiringOn() || e.wiring.layout == nil {
		t.Fatal("the toggle did not turn it back on")
	}
}

func TestClickingANodeOpensItsCode(t *testing.T) {
	e, code, _ := wiringEditor(t)
	i := slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.kind == goAction })
	e.wiringClick(wiringHit{i, -1}, fluidui.Modifiers{})
	if e.code.panel == nil || e.code.panel.name != "notes.publish" {
		t.Fatalf("no code panel: %+v, %v, %s", e.code.panel, code.calls, e.Status)
	}
}

func TestClickingAStateNodeGoesToItsBinding(t *testing.T) {
	e, _, _ := wiringEditor(t)
	i := slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.kind == goState })
	e.wiringClick(wiringHit{i, -1}, fluidui.Modifiers{})
	if e.Document.Selected != "wired" || e.inspectorTab != "Properties" {
		t.Fatalf("selected %q on %q", e.Document.Selected, e.inspectorTab)
	}
	e.Tick()
	if editorInfo(e, "inspector:binding:label").ID == "" {
		t.Fatal("the Inspector has no such row")
	}
	if !editorInfo(e, "inspector:binding:label").Focused {
		t.Fatal("the Inspector is not on the binding")
	}
}

func TestClickingALineSelectsItsComponent(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.wiringClick(wiringHit{-1, 0}, fluidui.Modifiers{})
	if e.Document.Selected != "wired" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
}

func TestAltClickingALineRemovesItAndUndoBringsItBack(t *testing.T) {
	e, _, _ := wiringEditor(t)
	i := slices.IndexFunc(e.wiring.layout.wires, func(w wireRoute) bool { return w.kind() == wireExec })
	e.wiringClick(wiringHit{-1, i}, fluidui.Modifiers{Alt: true})
	events, _ := e.Document.Node("wired").Events()
	if len(events) != 0 {
		t.Fatalf("still wired: %v", events)
	}
	settleWiring(t, e)
	if len(e.wiring.layout.wires) != 1 {
		t.Fatalf("%d wires", len(e.wiring.layout.wires))
	}
	e.Document.Undo()
	settleWiring(t, e)
	events, _ = e.Document.Node("wired").Events()
	if events["click"] != "notes.publish" || len(e.wiring.layout.wires) != 2 {
		t.Fatalf("undo: %v", events)
	}
}

func TestJoiningPinsIsTheInspectorsEdit(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.Document.Select("wired", false)
	e.inspectorDirty = true
	settleWiring(t, e)
	pins := e.componentPins("save")
	click := pins[slices.IndexFunc(pins, func(p wirePin) bool { return p.name == "click" })]
	e.joinPins(click, wirePin{name: "notes.publish", exec: true})
	settleWiring(t, e)
	events, _ := e.Document.Node("save").Events()
	if events["click"] != "notes.publish" {
		t.Fatalf("%v, %s", events, e.Status)
	}
	if w, ok := e.UI.Lookup("inspector:event:click"); !ok || w.Choice != "notes.publish" {
		t.Fatalf("the Inspector does not show it: %v", ok)
	}
	shared := slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.name == "notes.publish" })
	if shared < 0 || len(e.wiring.layout.nodes[shared].wires) != 2 {
		t.Fatalf("the graph did not follow: %+v", e.wiring.layout.nodes)
	}
	// And the other way: the Inspector's edit reaches the graph.
	if err := e.Document.SetEvent("save", "click", ""); err != nil {
		t.Fatal(err)
	}
	settleWiring(t, e)
	if len(e.wiring.layout.nodes[slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.name == "notes.publish" })].wires) != 1 {
		t.Fatal("the graph kept what the Inspector removed")
	}
	e.Document.Undo()
	e.Document.Undo()
	events, _ = e.Document.Node("save").Events()
	if len(events) != 0 {
		t.Fatalf("undo left %v", events)
	}
}

func TestABindingFromAPinDefaultsAsTheInspectorDoes(t *testing.T) {
	e, _, _ := wiringEditor(t)
	pins := e.componentPins("name")
	value := pins[slices.IndexFunc(pins, func(p wirePin) bool { return p.name == "value" })]
	e.joinPins(wirePin{name: "notes.caption", value: viewdoc.KindString}, value)
	bindings, _ := e.Document.Node("name").Bindings()
	if bindings["value"] != (viewdoc.Binding{Source: "notes.caption", Mode: viewdoc.BindingTwoWay}) {
		t.Fatalf("%+v, %s", bindings, e.Status)
	}
}

func TestARefusedWireChangesNothing(t *testing.T) {
	e, _, _ := wiringEditor(t)
	revision := e.Document.Revision
	pins := e.componentPins("save")
	click := pins[slices.IndexFunc(pins, func(p wirePin) bool { return p.name == "click" })]
	e.joinPins(click, wirePin{name: "notes.caption", value: viewdoc.KindString})
	if e.Document.Revision != revision || !strings.Contains(e.Status, "runs an action") {
		t.Fatalf("revision %d, %q", e.Document.Revision, e.Status)
	}
}

func TestDraggingFromAPinOnTheCanvasMakesAWire(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.Document.Select("wired", false)
	e.revealed = "save"
	settleWiring(t, e)
	tray := openPins(t, e)
	row := tray.rows[slices.IndexFunc(tray.rows, func(r pinRow) bool { return r.pin.name == "click" })]
	node := e.wiring.layout.nodes[slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.name == "notes.publish" })]
	origin := editorBounds(t, e, e.canvasRoot)
	x, y := origin.X+(node.box.X+node.box.W/2)*e.zoom, origin.Y+(node.box.Y+node.box.H/2)*e.zoom
	e.UI.PointerMove(row.x, row.y)
	settleWiring(t, e)
	e.UI.PointerDown(row.x, row.y)
	e.UI.PointerMove(row.x+20, row.y+4)
	e.UI.PointerMove(x, y)
	if e.wiring.drag == nil || e.wiring.drag.target == nil {
		t.Fatalf("no wire on the pointer: %+v", e.wiring.drag)
	}
	if tray := e.shownTray(); tray == nil || tray.id != "save" {
		t.Fatal("the wire left the pins it came from behind")
	}
	e.UI.PointerUp(x, y)
	events, _ := e.Document.Node("save").Events()
	if events["click"] != "notes.publish" {
		t.Fatalf("%v, %s", events, e.Status)
	}
}

func TestDroppingAWireOnEmptySpaceOffersTheList(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.wiring.drag = &wireDrag{from: wirePin{component: "save", name: "click", exec: true}}
	view := editorBounds(t, e, canvasScroll)
	drag := e.wiring.drag
	drag.x, drag.y = view.X+6, view.Y+view.H-6
	e.wiring.drag = nil
	e.dropWire(drag)
	e.Tick()
	if e.code.quick == nil || e.code.quick.nodeID != "save" || e.code.quick.target != "click" || !e.code.quick.event {
		t.Fatalf("no list: %+v, %s", e.code.quick, e.Status)
	}
}

func TestEscapeDropsAWire(t *testing.T) {
	e, _, _ := wiringEditor(t)
	revision := e.Document.Revision
	e.wiring.drag = &wireDrag{from: wirePin{component: "save", name: "click", exec: true}}
	if !e.key(fluidui.KeyEscape, fluidui.Modifiers{}) || e.wiring.drag != nil || e.Document.Revision != revision {
		t.Fatal("the wire stayed")
	}
}

func TestALockedComponentRefusesAWire(t *testing.T) {
	e, _, _ := wiringEditor(t)
	if err := e.Document.Update("save", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	pins := e.componentPins("save")
	click := pins[slices.IndexFunc(pins, func(p wirePin) bool { return p.name == "click" })]
	if got := e.pinRefused(click, wirePin{name: "notes.publish", exec: true}); !strings.Contains(got, "locked") {
		t.Fatalf("%q", got)
	}
}

func TestAMissingNameIsMarkedOnItsNode(t *testing.T) {
	e, _, _ := wiringEditor(t)
	if err := e.Document.SetEvent("save", "click", "notes.gone"); err != nil {
		t.Fatal(err)
	}
	settleWiring(t, e)
	i := slices.IndexFunc(e.wiring.layout.nodes, func(n wireNode) bool { return n.name == "notes.gone" })
	if i < 0 || e.wiring.layout.nodes[i].problem == "" {
		t.Fatalf("%+v", e.wiring.layout.nodes)
	}
	e.wiringClick(wiringHit{i, -1}, fluidui.Modifiers{})
	if e.code.panel != nil || e.Document.Selected != "save" {
		t.Fatalf("a missing action opened code, or selected %q", e.Document.Selected)
	}
}

// openPins puts the pointer on the mark beside what has its pins out, which opens them.
func openPins(t *testing.T, e *Editor) *pinTray {
	t.Helper()
	mark := e.shownTray()
	if mark == nil || mark.open || len(mark.rows) != 0 || mark.card.W > pinMark {
		t.Fatalf("no mark for the pins: %+v", mark)
	}
	x, y := mark.card.X+mark.card.W/2, mark.card.Y+mark.card.H/2
	e.UI.PointerMove(x, y)
	settleWiring(t, e)
	if e.wiring.markOn != mark.id {
		t.Fatal("the mark does not light up under the pointer")
	}
	e.tickWiring(time.Now().Add(10 * wiringRest))
	if resting := e.shownTray(); resting == nil || resting.open {
		t.Fatal("the pins came out without a click")
	}
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	settleWiring(t, e)
	tray := e.shownTray()
	if tray == nil || !tray.open || len(tray.rows) == 0 || !tray.card.Contains(mark.card.X+mark.card.W/2, mark.card.Y+mark.card.H/2) {
		t.Fatalf("a click on the mark did not bring the pins out: %+v", tray)
	}
	return tray
}

func TestPinsAreAMarkUntilThePointerIsOnThem(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.Document.Select("wired", false)
	settleWiring(t, e)
	tray := openPins(t, e)
	away := editorBounds(t, e, canvasScroll)
	e.UI.PointerMove(away.X+6, away.Y+away.H-6)
	settleWiring(t, e)
	shut := e.shownTray()
	if shut == nil || shut.open || !overlaps(shut.card, tray.card) {
		t.Fatalf("the pins stayed out once the pointer left: %+v", shut)
	}
	// A press on the mark has them out at once.
	x, y := shut.card.X+shut.card.W/2, shut.card.Y+shut.card.H/2
	e.UI.PointerMove(x, y)
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	if pressed := e.shownTray(); pressed == nil || !pressed.open || e.Document.Selected != "save" || e.inspectorFocus != "" {
		t.Fatalf("a press on the mark: %+v, with %q selected", pressed, e.Document.Selected)
	}
	// A wire on its way to a component has them out, to aim at.
	e.wiring.drag = &wireDrag{from: wirePin{name: "notes.publish", exec: true}, tray: "save"}
	if tray := e.shownTray(); tray == nil || !tray.open {
		t.Fatal("no pins under a wire")
	}
}

// The pins' mark is beside a component, and what is beside a component is often another.
func TestPinsCoverNoOtherComponentAndTakeNoPressFromOne(t *testing.T) {
	e, _, _ := wiringEditor(t)
	var ids []string
	e.Document.CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		if n.ID != e.Document.CurrentWindow().Root.ID {
			ids = append(ids, n.ID)
		}
		return true
	})
	checked := 0
	for _, zoom := range []float64{.5, 1} {
		view := e.canvas.Viewport()
		view.Zoom = zoom
		e.canvas.SetViewport(view)
		for _, id := range ids {
			e.Document.Select(id, false)
			settleWiring(t, e)
			tray := e.shownTray()
			if tray == nil {
				continue
			}
			if tray.open || tray.card.W > pinMark || tray.card.H > pinMark {
				t.Fatalf("%s at %v: the pins are out: %+v", id, zoom, tray)
			}
			for _, other := range e.trayNeighbours(id) {
				if overlaps(tray.card, other) || overlaps(tray.bridge, other) {
					t.Fatalf("%s at %v: %+v with %+v is on another component at %+v", id, zoom, tray.card, tray.bridge, other)
				}
			}
			for _, other := range ids {
				node := e.Document.Node(other)
				hit, shown := e.UI.Bounds("design-hit:" + other)
				if other == id || len(node.Children) > 0 || !shown || hit.W < 2 || hit.H < 2 {
					continue
				}
				x, y := hit.X+hit.W/2, hit.Y+hit.H/2
				if at := hoverAt(e, x, y); at == wiringPins {
					t.Fatalf("%s at %v: its pins have the pointer on %s", id, zoom, other)
				}
				e.UI.PointerDown(x, y)
				e.UI.PointerUp(x, y)
				settleWiring(t, e)
				if e.Document.Selected != other {
					t.Fatalf("%s at %v: a press on %s selected %q", id, zoom, other, e.Document.Selected)
				}
				checked++
				e.Document.Select(id, false)
				settleWiring(t, e)
			}
		}
	}
	if checked == 0 {
		t.Fatal("nothing was pressed")
	}
}

func TestPinsAreOnlyOutWhereTheyAreWanted(t *testing.T) {
	e, _, _ := wiringEditor(t)
	if tray := e.shownTray(); tray != nil {
		t.Fatalf("the page has pins out: %+v", tray.id)
	}
	e.Document.Select("wired", false)
	if tray := e.shownTray(); tray == nil || tray.id != "save" {
		t.Fatal("the selection has none")
	}
	e.Preview = true
	e.sceneDirty = true
	settleWiring(t, e)
	if e.shownTray() != nil {
		t.Fatal("pins in Preview")
	}
}

func TestSelectingThePageQuietensNothing(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.Document.Select(e.Document.CurrentWindow().Root.ID, false)
	if _, _, focused := e.wiringFocus(); focused {
		t.Fatal("the page dims the graph, and it is what is selected when a project opens")
	}
	e.Document.Select("wired", false)
	wires, _, focused := e.wiringFocus()
	if !focused || !slices.Contains(wires, true) {
		t.Fatal("a component's wires are not in focus")
	}
}

func TestPassingOverAComponentQuietensNothing(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.wiring.restOn = "wired"
	wires, _, focused := e.wiringFocus()
	if focused || !slices.Contains(wires, true) {
		t.Fatalf("focused %v, wires %v", focused, wires)
	}
}

func TestACanvasRebuildLetsGoOfAWire(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.wiring.drag = &wireDrag{from: wirePin{component: "save", name: "click", exec: true}}
	e.sceneDirty = true
	settleWiring(t, e)
	if e.wiring.drag != nil {
		t.Fatal("the wire outlived the pins it came from")
	}
}

func TestPinsComeOutOnceThePointerRests(t *testing.T) {
	e, _, _ := wiringEditor(t)
	box := editorBounds(t, e, "design-hit:name")
	e.UI.PointerMove(box.X+box.W/2, box.Y+box.H/2)
	start := time.Now()
	e.tickWiring(start)
	if e.wiring.restOn != "name" || e.wiring.tray != "" {
		t.Fatalf("rest %q, tray %q", e.wiring.restOn, e.wiring.tray)
	}
	if _, resting := e.wiringWait(start); !resting {
		t.Fatal("nothing will wake to bring them out")
	}
	if !e.tickWiring(start.Add(wiringRest)) || e.wiring.tray != "name" {
		t.Fatalf("tray %q", e.wiring.tray)
	}
	if tray := e.shownTray(); tray == nil || tray.id != "name" {
		t.Fatal("no pins after resting")
	}
}

func TestAComponentInAnotherTabKeepsItsWire(t *testing.T) {
	e, _, _ := wiringEditor(t)
	tabs, err := e.Document.Add("page", -1, "tabs")
	if err != nil {
		t.Fatal(err)
	}
	holder := e.Document.Node(tabs)
	if holder == nil || len(holder.Children) < 2 {
		t.Fatalf("no tabs: %+v", holder)
	}
	button, err := e.Document.Add(holder.Children[1].ID, -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.SetEvent(button, "click", "notes.publish"); err != nil {
		t.Fatal(err)
	}
	e.Document.Select("page", false)
	settleWiring(t, e)
	find := func() *wireRoute {
		for i := range e.wiring.layout.wires {
			if e.wiring.layout.wires[i].component() == button {
				return &e.wiring.layout.wires[i]
			}
		}
		t.Fatal("the wire went with the tab")
		return nil
	}
	if !find().hidden {
		t.Fatal("a component in another tab is drawn as if it showed")
	}
	if !strings.Contains(e.hiddenBy(button), holder.ID) {
		t.Fatalf("held by %q", e.hiddenBy(button))
	}
	e.Document.Select(button, false)
	settleWiring(t, e)
	if find().hidden {
		t.Fatal("showing its tab did not bring the wire back to it")
	}
}

// What the status line said about a step goes with the step.
func TestUndoTakesTheStatusLineWithIt(t *testing.T) {
	e := editorFixture(t)
	root := e.Document.CurrentWindow().Root.ID
	if _, err := e.Document.Add(root, -1, "button"); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	e.Status = "OnClick runs preferences.save"
	editorClick(t, e, "editor:undo")
	if strings.Contains(e.Status, "runs") || !strings.HasPrefix(e.Status, "Undid") {
		t.Fatalf("toolbar: %q", e.Status)
	}
	e.Status = "stale"
	editorClick(t, e, "editor:redo")
	if !strings.HasPrefix(e.Status, "Redid") {
		t.Fatalf("toolbar redo: %q", e.Status)
	}
	e.Status = "stale"
	if !e.documentShortcut(fluidui.KeyZ, false) || !strings.HasPrefix(e.Status, "Undid") {
		t.Fatalf("keyboard: %q", e.Status)
	}
}

// TestAWireLeavesFromTheMiddleOfItsControl: a field with a label is the label and its
// control, and its wire leaves level with the middle of the control, as every other
// control's does, from the field's edge past a label beside the control.
func TestAWireLeavesFromTheMiddleOfItsControl(t *testing.T) {
	e := editorWith(t,
		&viewdoc.Node{ID: "name", Type: "input", Props: map[string]any{"label": "Display name"}},
		&viewdoc.Node{ID: "news", Type: "checkbox", Props: map[string]any{"label": "Email me product updates"}})
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.refresh()
	e.Tick()
	page, _ := e.UI.Bounds(e.canvasRoot)
	zoom := e.canvas.Viewport().Zoom
	for _, id := range []string{"name", "news"} {
		outer := editorBounds(t, e, viewdoc.WidgetID(id))
		control := editorBounds(t, e, viewdoc.WidgetID(id)+"::control")
		source, ok := e.wireSourceOf(id, page, fluidui.Rect{}, zoom)
		if !ok {
			t.Fatalf("%s has no source", id)
		}
		middle := page.Y + (source.box.Y+source.box.H/2)*zoom
		if want := control.Y + control.H/2; math.Abs(middle-want) > .5 {
			t.Errorf("%s: the wire leaves at %.1f, the control's middle is %.1f", id, middle, want)
		}
		if right, want := page.X+(source.box.X+source.box.W)*zoom, outer.X+outer.W; math.Abs(right-want) > .5 {
			t.Errorf("%s: the wire leaves from %.1f, the field ends at %.1f", id, right, want)
		}
	}
}

// A component's pins have a mark beside it, joined to it by a bridge that the pointer
// can cross. The bridge starts where the component ends, which is the middle of its east
// handle, so the handle was half under it, and a press on its middle went to the pins.
func TestThePinsBridgeLeavesTheResizeHandlesToTheirDrag(t *testing.T) {
	e, _, _ := wiringEditor(t)
	// The test's fonts give a button no width of its own.
	if err := e.Document.Update("wired", "Size", func(n *viewdoc.Node) { n.Style = map[string]string{"width": "90px", "height": "32px"} }); err != nil {
		t.Fatal(err)
	}
	e.Document.Select("wired", false)
	settleWiring(t, e)
	if tray := e.shownTray(); tray == nil || tray.bridge.W <= 0 {
		t.Fatalf("the test needs a mark with a bridge: %+v", tray)
	}
	handle := editorBounds(t, e, "design-resize:e")
	x, y := handle.X+handle.W/2, handle.Y+handle.H/2
	e.UI.PointerMove(x, y)
	e.UI.PointerDown(x, y)
	defer e.UI.PointerUp(x, y)
	if !e.resizing() {
		t.Fatal("a press on the middle of the east handle did not take hold of it")
	}
}
