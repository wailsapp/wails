//go:build darwin || (android && cgo)

package wailsui

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// semanticsUI is a small form: a heading, a field, a button, a checkbox and a
// slider in a flex column.
func semanticsUI(t *testing.T) (*fluidui.UI, map[string]*fluidui.Widget) {
	t.Helper()
	app := fluidui.NewUI()
	widgets := map[string]*fluidui.Widget{
		"root":   {ID: "root", Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 400, H: 600}},
		"title":  {ID: "title", Parent: "root", Kind: fluidui.TextKind, Text: "Who are you?", Bounds: fluidui.Rect{X: 20, Y: 20, W: 300, H: 30}},
		"name":   {ID: "name", Parent: "root", Kind: fluidui.InputKind, Text: "Zoë 😀", Placeholder: "Your name", Bounds: fluidui.Rect{X: 20, Y: 60, W: 300, H: 32}},
		"greet":  {ID: "greet", Parent: "root", Kind: fluidui.ButtonKind, Text: "Greet", Bounds: fluidui.Rect{X: 20, Y: 100, W: 300, H: 32}},
		"agree":  {ID: "agree", Parent: "root", Kind: fluidui.CheckboxKind, Text: "Agree", Bounds: fluidui.Rect{X: 20, Y: 140, W: 300, H: 24}},
		"volume": {ID: "volume", Parent: "root", Kind: fluidui.SliderKind, Text: "Volume", Value: 30, Min: 0, Max: 100, Step: 10, Bounds: fluidui.Rect{X: 20, Y: 170, W: 300, H: 24}},
	}
	for _, id := range []string{"root", "title", "name", "greet", "agree", "volume"} {
		if err := app.Add(widgets[id]); err != nil {
			t.Fatal(err)
		}
	}
	return app, widgets
}

func decodeNode(t *testing.T, encoded string) map[string]any {
	t.Helper()
	var node map[string]any
	if err := json.Unmarshal([]byte(encoded), &node); err != nil {
		t.Fatalf("%v: %s", err, encoded)
	}
	return node
}

// byName finds a readable node by its name.
func byName(t *testing.T, m *mobileSemantics, name string) (int32, map[string]any) {
	t.Helper()
	for _, id := range m.Readable() {
		node := decodeNode(t, m.Node(id))
		if node["name"] == name {
			return id, node
		}
	}
	t.Fatalf("no readable node named %q in %s", name, m.Tree())
	return 0, nil
}

func TestMobileSemanticsPublishesWhatAReaderReads(t *testing.T) {
	app, _ := semanticsUI(t)
	var changes []bool
	m := newMobileSemantics(func(moved bool, _ int32) { changes = append(changes, moved) }, nil)
	if err := m.Publish(app.AccessibilityTree()); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 {
		t.Fatalf("changes=%v", changes)
	}

	_, title := byName(t, m, "Who are you?")
	if title["role"] != "text" || title["x"] != 20.0 || title["w"] != 300.0 || title["visible"] != true {
		t.Fatalf("title=%v", title)
	}
	greetID, greet := byName(t, m, "Greet")
	if greet["role"] != "button" || greet["clickable"] != true || !slices.Contains(toStrings(greet["actions"]), "activate") {
		t.Fatalf("greet=%v", greet)
	}
	_, agree := byName(t, m, "Agree")
	if agree["checked"] != "false" {
		t.Fatalf("agree=%v", agree)
	}
	_, volume := byName(t, m, "Volume")
	if volume["adjustable"] != true || volume["value"] == "" {
		t.Fatalf("volume=%v", volume)
	}

	// The field: editable, its value, the caret in UTF-16 units.
	var field map[string]any
	for _, id := range m.Readable() {
		if node := decodeNode(t, m.Node(id)); node["role"] == "text-field" {
			field = node
		}
	}
	if field == nil || field["editable"] != true || field["value"] != "Zoë 😀" || field["placeholder"] != "Your name" {
		t.Fatalf("field=%v", field)
	}

	// The flex column says nothing and is left out; a node's ID is stable.
	for _, id := range m.Readable() {
		if decodeNode(t, m.Node(id))["role"] == "group" {
			t.Fatal("an empty group is read")
		}
	}
	if err := m.Publish(app.AccessibilityTree()); err != nil {
		t.Fatal(err)
	}
	if id, _ := byName(t, m, "Greet"); id != greetID {
		t.Fatalf("Greet's ID changed from %d to %d", greetID, id)
	}
	if m.Node(9999) != "" {
		t.Fatal("a node that is not there")
	}
	var all []map[string]any
	if err := json.Unmarshal([]byte(m.Tree()), &all); err != nil || len(all) != len(m.Readable()) {
		t.Fatalf("tree: %v %d", err, len(all))
	}
}

func toStrings(v any) []string {
	var out []string
	for _, s := range v.([]any) {
		out = append(out, s.(string))
	}
	return out
}

func TestMobileSemanticsHitTesting(t *testing.T) {
	app, _ := semanticsUI(t)
	m := newMobileSemantics(nil, nil)
	m.Publish(app.AccessibilityTree())
	greetID, _ := byName(t, m, "Greet")
	if got := m.At(100, 110); got != greetID {
		t.Fatalf("At(Greet)=%d want %d", got, greetID)
	}
	if got := m.At(390, 590); got != 0 {
		t.Fatalf("At(empty)=%d", got)
	}
}

func TestMobileSemanticsRequests(t *testing.T) {
	app, widgets := semanticsUI(t)
	clicked := 0
	widgets["greet"].OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			clicked++
		}
	}
	m := newMobileSemantics(nil, nil)
	wakes := 0
	m.SetWake(func() { wakes++ })
	m.Publish(app.AccessibilityTree())

	greetID, _ := byName(t, m, "Greet")
	if !m.Request(greetID, "activate", "", 0, 0, 0) || wakes != 1 {
		t.Fatalf("activate refused, wakes=%d", wakes)
	}
	if n := m.DrainActions(app); n != 1 || clicked != 1 {
		t.Fatalf("drained=%d clicked=%d", n, clicked)
	}

	// A field takes focus when activated, and text.
	var fieldID int32
	for _, id := range m.Readable() {
		if decodeNode(t, m.Node(id))["role"] == "text-field" {
			fieldID = id
		}
	}
	if !m.Request(fieldID, "activate", "", 0, 0, 0) || !m.Request(fieldID, "setText", "Bob", 0, 0, 0) {
		t.Fatal("field requests refused")
	}
	m.DrainActions(app)
	if app.Focused() != "name" || widgets["name"].Text != "Bob" {
		t.Fatalf("focused=%q text=%q", app.Focused(), widgets["name"].Text)
	}
	m.Publish(app.AccessibilityTree())
	if !m.Request(fieldID, "setSelection", "", 1, 2, 0) {
		t.Fatal("selection refused")
	}
	m.DrainActions(app)

	// A slider moves a step forward and back.
	volumeID, _ := byName(t, m, "Volume")
	m.Request(volumeID, "scrollForward", "", 0, 0, 0)
	m.DrainActions(app)
	if widgets["volume"].Value != 40 {
		t.Fatalf("volume=%v", widgets["volume"].Value)
	}
	m.Request(volumeID, "scrollBackward", "", 0, 0, 0)
	m.Request(volumeID, "decrement", "", 0, 0, 0)
	m.DrainActions(app)
	if widgets["volume"].Value != 20 {
		t.Fatalf("volume=%v", widgets["volume"].Value)
	}
	if !m.Request(volumeID, "setValue", "", 0, 0, 70) {
		t.Fatal("setValue refused")
	}
	m.DrainActions(app)
	if widgets["volume"].Value != 70 {
		t.Fatalf("volume=%v", widgets["volume"].Value)
	}

	// What a node cannot do, a node that is gone, and a disabled node are refused.
	titleID, _ := byName(t, m, "Who are you?")
	if m.Request(titleID, "activate", "", 0, 0, 0) || m.Request(titleID, "scrollForward", "", 0, 0, 0) || m.Request(9999, "activate", "", 0, 0, 0) || m.Request(greetID, "bogus", "", 0, 0, 0) {
		t.Fatal("a request a node cannot take was taken")
	}
	widgets["greet"].Disabled = true
	m.Publish(app.AccessibilityTree())
	if m.Request(greetID, "activate", "", 0, 0, 0) {
		t.Fatal("a disabled node took a request")
	}

	// A request queued for a node that is gone by the update is dropped.
	widgets["greet"].Disabled = false
	m.Publish(app.AccessibilityTree())
	m.Request(greetID, "activate", "", 0, 0, 0)
	if err := app.Remove("greet"); err != nil {
		t.Fatal(err)
	}
	m.Publish(app.AccessibilityTree())
	if n := m.DrainActions(app); n != 0 || clicked != 1 {
		t.Fatalf("a removed node was clicked: drained=%d clicked=%d", n, clicked)
	}
}

func TestMobileSemanticsFocusAndAnnouncements(t *testing.T) {
	app, _ := semanticsUI(t)
	var moves []int32
	var spoken []string
	m := newMobileSemantics(func(moved bool, focused int32) {
		if moved {
			moves = append(moves, focused)
		}
	}, func(text string, assertive bool) {
		spoken = append(spoken, text+map[bool]string{true: "!", false: ""}[assertive])
	})
	m.Publish(app.AccessibilityTree())
	if err := app.Focus("greet"); err != nil {
		t.Fatal(err)
	}
	m.Publish(app.AccessibilityTree())
	m.Publish(app.AccessibilityTree())
	greetID, greet := byName(t, m, "Greet")
	if len(moves) != 1 || moves[0] != greetID || greet["focused"] != true {
		t.Fatalf("moves=%v greet=%v", moves, greet)
	}
	m.PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Text: "Saved"}, {Text: ""}, {Text: "Failed", Assertive: true}})
	if strings.Join(spoken, ",") != "Saved,Failed!" {
		t.Fatalf("spoken=%v", spoken)
	}
	newMobileSemantics(nil, nil).PublishAnnouncements([]fluidui.AccessibilityAnnouncement{{Text: "x"}})
}

func TestMobileSemanticsNodesFromScratch(t *testing.T) {
	m := newMobileSemantics(nil, nil)
	text := &fluidui.AccessibilityTextSnapshot{Value: "secret", Protected: true}
	nodes := []fluidui.AccessibilityNode{
		{ID: 1, Role: fluidui.AccessibilityButton, Name: "", Actions: fluidui.AccessibilityActivate, Bounds: fluidui.Rect{W: 10, H: 10}, VisibleBounds: fluidui.Rect{W: 10, H: 10}, Pressed: fluidui.AccessibilityTrue},
		{ID: 2, Parent: 1, Role: fluidui.AccessibilityText, Name: "Inner label", Bounds: fluidui.Rect{W: 10, H: 10}},
		{ID: 3, Parent: 77, Role: fluidui.AccessibilityTextField, Name: "Password", Actions: fluidui.AccessibilityFocus | fluidui.AccessibilitySetText, Text: text},
		{ID: 4, Role: fluidui.AccessibilityPresentation, Name: "decor"},
		{ID: 5, Role: fluidui.AccessibilityGroup, Name: "Results", Actions: fluidui.AccessibilityScrollBy, Scroll: &fluidui.AccessibilityScroll{MaxY: 500, ViewWidth: 300, ViewHeight: 200}, Offscreen: true},
		{ID: 6, Role: fluidui.AccessibilityGroup, Actions: fluidui.AccessibilityScrollBy, Scroll: &fluidui.AccessibilityScroll{MaxX: 500, ViewWidth: 300, ViewHeight: 200}},
		{ID: 7, Role: fluidui.AccessibilitySlider, Name: "Level", Range: &fluidui.AccessibilityRange{Max: 10, Value: 3}, ValueText: "3 of 10", Actions: fluidui.AccessibilitySetValue},
	}
	m.Publish(nodes)
	// The button takes its inner text as its name, and is pressed.
	button := decodeNode(t, m.Node(m.ids[1]))
	if button["name"] != "Inner label" || button["checked"] != "true" {
		t.Fatalf("button=%v", button)
	}
	if m.Node(m.ids[2]) != "" || m.Node(m.ids[4]) != "" {
		t.Fatal("absorbed or presentational nodes are read")
	}
	// A node whose parent is not in the tree is read at the top; a password's value is not.
	password := decodeNode(t, m.Node(m.ids[3]))
	if password["password"] != true || password["value"] != nil || password["editable"] != true {
		t.Fatalf("password=%v", password)
	}
	results := decodeNode(t, m.Node(m.ids[5]))
	if results["scrollable"] != true || results["visible"] != false {
		t.Fatalf("results=%v", results)
	}
	level := decodeNode(t, m.Node(m.ids[7]))
	if level["value"] != "3 of 10" || level["adjustable"] != true {
		t.Fatalf("level=%v", level)
	}

	// Scrolling pages down a vertical scroller and across a horizontal one.
	for _, tc := range []struct {
		id     fluidui.AccessibilityID
		action string
		x, y   float64
	}{{5, "scrollForward", 0, 160}, {5, "scrollBackward", 0, -160}, {6, "scrollForward", 240, 0}} {
		r, ok := m.nodes[m.ids[tc.id]].request(tc.action, "", 0, 0, 0)
		if !ok || r.Action != fluidui.AccessibilityScrollBy || r.X != tc.x || r.Y != tc.y {
			t.Fatalf("%d %s: %+v %v", tc.id, tc.action, r, ok)
		}
	}
	if _, ok := m.nodes[m.ids[7]].request("scrollForward", "", 0, 0, 0); ok {
		t.Fatal("a slider without steps scrolled")
	}
	if _, ok := m.nodes[m.ids[3]].request("activate", "", 0, 0, 0); !ok {
		t.Fatal("a field did not take focus on activation")
	}
	if _, ok := m.nodes[m.ids[7]].request("activate", "", 0, 0, 0); ok {
		t.Fatal("a slider was activated")
	}
}

func TestUTF16Offsets(t *testing.T) {
	for _, tc := range []struct {
		value        string
		runes, units int
	}{{"abc", 2, 2}, {"a😀b", 2, 3}, {"a😀b", 3, 4}, {"", 0, 0}, {"ab", 5, 2}} {
		if got := utf16Offset(tc.value, tc.runes); got != tc.units {
			t.Fatalf("utf16Offset(%q, %d)=%d want %d", tc.value, tc.runes, got, tc.units)
		}
		if got := runeOffset(tc.value, tc.units); got != min(tc.runes, len([]rune(tc.value))) {
			t.Fatalf("runeOffset(%q, %d)=%d", tc.value, tc.units, got)
		}
	}
}
