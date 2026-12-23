package atspi

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func testNodes() []fluidui.AccessibilityNode {
	return []fluidui.AccessibilityNode{
		{ID: 1, WidgetID: "group", Role: fluidui.AccessibilityGroup, Name: "Settings", Bounds: fluidui.Rect{X: 10, Y: 20, W: 200, H: 100}, VisibleBounds: fluidui.Rect{X: 10, Y: 20, W: 200, H: 100}},
		{ID: 2, Parent: 1, WidgetID: "enable", Role: fluidui.AccessibilityCheckbox, Name: "Enabled", Bounds: fluidui.Rect{X: 30, Y: 40, W: 80, H: 20}, VisibleBounds: fluidui.Rect{X: 30, Y: 40, W: 40, H: 20}, Checked: fluidui.AccessibilityFalse, Actions: fluidui.AccessibilityFocus | fluidui.AccessibilityActivate},
		{ID: 3, Parent: 1, WidgetID: "volume", Role: fluidui.AccessibilitySlider, Name: "Volume", Bounds: fluidui.Rect{X: 30, Y: 80, W: 80, H: 20}, VisibleBounds: fluidui.Rect{X: 30, Y: 80, W: 80, H: 20}, Range: &fluidui.AccessibilityRange{Min: 0, Max: 100, Value: 50}, Actions: fluidui.AccessibilityFocus | fluidui.AccessibilityIncrement | fluidui.AccessibilityDecrement},
	}
}

func testAdapter(t *testing.T, nodes []fluidui.AccessibilityNode) *Adapter {
	t.Helper()
	options := Options{Name: "Test", Locale: "en_US.UTF-8", Geometry: Geometry{X: 100, Y: 200, Width: 400, Height: 300, Scale: 2, ScreenCoordinates: true}}
	entries, order, err := buildSnapshot(nodes, options)
	if err != nil {
		t.Fatal(err)
	}
	return &Adapter{bus: ":1.42", options: options, entries: entries, order: order, pending: make(chan request, 128), desktop: nullReference}
}

func TestSnapshotDetachedAndHierarchy(t *testing.T) {
	nodes := testNodes()
	a := testAdapter(t, nodes)
	nodes[2].Range.Value = 99
	nodes[1].Name = "Modified"
	if a.entries[nodePath(3)].node.Range.Value != 50 || a.entries[nodePath(2)].node.Name != "Enabled" {
		t.Fatal("snapshot aliases caller storage")
	}
	children, err := (&accessible{a, nodePath(1)}).GetChildren()
	if err != nil || !reflect.DeepEqual(children, []reference{a.ref(nodePath(2)), a.ref(nodePath(3))}) {
		t.Fatalf("children = %#v, %v", children, err)
	}
	parent, err := (&properties{a, nodePath(2)}).Get(accessibleInterface, "Parent")
	if err != nil || parent.Value() != a.ref(nodePath(1)) {
		t.Fatalf("parent = %v, %v", parent, err)
	}
	role, _ := (&accessible{a, nodePath(2)}).GetRole()
	if role != 7 {
		t.Fatalf("checkbox role = %d", role)
	}
	if _, err := (&accessible{a, nodePath(1)}).GetChildAtIndex(-1); err == nil {
		t.Fatal("negative child index accepted")
	}
}

func TestRejectInvalidSnapshots(t *testing.T) {
	for name, mutate := range map[string]func([]fluidui.AccessibilityNode){
		"zero ID":          func(n []fluidui.AccessibilityNode) { n[0].ID = 0 },
		"duplicate ID":     func(n []fluidui.AccessibilityNode) { n[1].ID = 1 },
		"forward parent":   func(n []fluidui.AccessibilityNode) { n[0].Parent = 3 },
		"unsupported role": func(n []fluidui.AccessibilityNode) { n[0].Role = "unknown" },
		"nonfinite bounds": func(n []fluidui.AccessibilityNode) { n[1].Bounds.X = math.NaN() },
		"negative bounds":  func(n []fluidui.AccessibilityNode) { n[1].VisibleBounds.W = -1 },
		"invalid range":    func(n []fluidui.AccessibilityNode) { n[2].Range.Value = 200 },
	} {
		t.Run(name, func(t *testing.T) {
			n := testNodes()
			mutate(n)
			if _, _, err := buildSnapshot(n, Options{}); err == nil {
				t.Fatal("invalid snapshot accepted")
			}
		})
	}
}

func TestGeometryAndHitTesting(t *testing.T) {
	a := testAdapter(t, testNodes())
	c := &component{a, nodePath(2)}
	for coord, want := range map[uint32]rectangle{0: {160, 280, 160, 40}, 1: {60, 80, 160, 40}, 2: {40, 40, 160, 40}} {
		got, err := c.GetExtents(coord)
		if err != nil || got != want {
			t.Fatalf("coords %d = %v, %v; want %v", coord, got, err, want)
		}
	}
	inside, err := c.Contains(210, 290, 0)
	if err != nil || !inside {
		t.Fatalf("visible region = %v, %v", inside, err)
	}
	inside, err = c.Contains(260, 290, 0)
	if err != nil || inside {
		t.Fatalf("clipped region = %v, %v", inside, err)
	}
	for coord, point := range map[uint32][2]int32{0: {170, 290}, 1: {70, 90}, 2: {70, 90}} {
		got, err := (&component{a, nodePath(1)}).GetAccessibleAtPoint(point[0], point[1], coord)
		if err != nil || got != a.ref(nodePath(2)) {
			t.Fatalf("hit %d = %v, %v", coord, got, err)
		}
	}
	a.options.Geometry.ScreenCoordinates = false
	if _, err := c.GetExtents(0); err == nil || !strings.HasSuffix(err.Name, "NotSupported") {
		t.Fatalf("unavailable global coordinates: %v", err)
	}
	if _, err := c.GetExtents(1); err != nil {
		t.Fatalf("window coordinates should remain available: %v", err)
	}
	if _, err := c.GetExtents(99); err == nil {
		t.Fatal("invalid coordinate system accepted")
	}
}

type testProvider struct{ calls []request }

func (*testProvider) AccessibilityTree() []fluidui.AccessibilityNode { return nil }
func (p *testProvider) PerformAccessibilityAction(id fluidui.AccessibilityID, action fluidui.AccessibilityAction) bool {
	p.calls = append(p.calls, request{id: id, action: action})
	return true
}

func TestActionsAreQueuedAndRevalidated(t *testing.T) {
	a := testAdapter(t, testNodes())
	provider := &testProvider{}
	button := &actionObject{a, nodePath(2)}
	if queued, err := button.DoAction(0); err != nil || !queued {
		t.Fatalf("queue action: %v, %v", queued, err)
	}
	if len(provider.calls) != 0 {
		t.Fatal("D-Bus callback called provider directly")
	}
	if count := a.DrainActions(provider); count != 1 || len(provider.calls) != 1 || provider.calls[0].action != fluidui.AccessibilityActivate {
		t.Fatalf("drain = %d, %v", count, provider.calls)
	}
	button.DoAction(0)
	e := a.entries[nodePath(2)]
	e.node.Disabled = true
	a.entries[nodePath(2)] = e
	if count := a.DrainActions(provider); count != 0 {
		t.Fatal("disabled node accepted queued action")
	}
	if queued, _ := button.DoAction(0); queued {
		t.Fatal("disabled node queued action")
	}
	e.node.Disabled = false
	a.entries[nodePath(2)] = e
	button.DoAction(0)
	delete(a.entries, nodePath(2))
	if count := a.DrainActions(provider); count != 0 {
		t.Fatal("removed node accepted queued action")
	}
	if _, err := button.DoAction(0); err == nil {
		t.Fatal("stale object accepted action")
	}
	if _, err := (&properties{a, nodePath(2)}).Get(accessibleInterface, "Name"); err == nil {
		t.Fatal("stale object remained readable")
	}
}

func TestRangeAndUnsupportedOperations(t *testing.T) {
	a := testAdapter(t, testNodes())
	p := &properties{a, nodePath(3)}
	value, err := p.Get(valueInterface, "CurrentValue")
	if err != nil || value.Value() != float64(50) {
		t.Fatalf("current value = %v, %v", value, err)
	}
	if err := p.Set(valueInterface, "CurrentValue", dbus.MakeVariant(float64(60))); err == nil || !strings.HasSuffix(err.Name, "NotSupported") {
		t.Fatalf("unsupported setter reported success: %v", err)
	}
	if ok, err := (&component{a, nodePath(3)}).ScrollTo(6); err == nil || ok {
		t.Fatalf("unsupported scroll reported success: %v, %v", ok, err)
	}
	if ok, err := (&component{a, nodePath(3)}).GrabFocus(); err != nil || !ok {
		t.Fatalf("focus queue = %v, %v", ok, err)
	}
	var wanted = uint32(1<<8 | 1<<11 | 1<<24 | 1<<25 | 1<<30)
	state, _ := (&accessible{a, nodePath(3)}).GetState()
	if state[0] != wanted {
		t.Fatalf("slider states = %08x, want %08x", state[0], wanted)
	}
}

func TestQueuedActionDoesNotCrossVisibilityGeneration(t *testing.T) {
	a := testAdapter(t, testNodes())
	button := &actionObject{a, nodePath(2)}
	if queued, err := button.DoAction(0); err != nil || !queued {
		t.Fatalf("queue: %v, %v", queued, err)
	}
	// The same retained widget was absent from one snapshot and then returned.
	current := a.entries[nodePath(2)]
	current.presence++
	a.entries[nodePath(2)] = current
	provider := &testProvider{}
	if count := a.DrainActions(provider); count != 0 {
		t.Fatalf("action from before absence reached reappeared widget: %d", count)
	}
	if queued, err := button.DoAction(0); err != nil || !queued {
		t.Fatalf("queue current visibility: %v, %v", queued, err)
	}
	if count := a.DrainActions(provider); count != 1 {
		t.Fatalf("current action rejected: %d", count)
	}
}

func TestWireSignatures(t *testing.T) {
	for _, test := range []struct {
		value     any
		signature string
	}{
		{reference{}, "(so)"}, {[]cacheItem{}, "a((so)(so)(so)iiassusau)"},
		{[]relation{}, "a(ua(so))"}, {[]actionInfo{}, "a(sss)"}, {rectangle{}, "(iiii)"},
	} {
		if got := dbus.SignatureOf(test.value).String(); got != test.signature {
			t.Errorf("signature = %s, want %s", got, test.signature)
		}
	}
	a := testAdapter(t, testNodes())
	data, err := (&introspection{a, nodePath(3)}).Introspect()
	if err != nil || !strings.Contains(data, `name="org.a11y.atspi.Value"`) || strings.Contains(data, `name="org.a11y.atspi.Text"`) {
		t.Fatalf("truthful interfaces missing: %s, %v", data, err)
	}
}

func TestCollectionAttributesDescribeLogicalSet(t *testing.T) {
	a := testAdapter(t, []fluidui.AccessibilityNode{
		{ID: 1, Role: fluidui.AccessibilityList, SetSize: 10000},
		{ID: 2, Parent: 1, Role: fluidui.AccessibilityListItem, SetSize: 10000, PositionInSet: 9000},
		{ID: 3, Parent: 1, Role: fluidui.AccessibilityListItem, PositionInSet: 3},
	})
	for id, want := range map[fluidui.AccessibilityID]map[string]string{
		1: {"setsize": "10000"},
		2: {"setsize": "10000", "posinset": "9000"},
		3: {"posinset": "3"},
	} {
		got, err := (&accessible{a, nodePath(id)}).GetAttributes()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("node %d attributes %v, %v; want %v", id, got, err, want)
		}
	}
}

func TestMenuCheckNativeRoles(t *testing.T) {
	for role, want := range map[fluidui.AccessibilityRole]uint32{fluidui.AccessibilityMenuItemCheckbox: 8, fluidui.AccessibilityMenuItemRadio: 45} {
		a := testAdapter(t, []fluidui.AccessibilityNode{{ID: 1, Role: role, Checked: fluidui.AccessibilityFalse}})
		got, err := (&accessible{a, nodePath(1)}).GetRole()
		if err != nil || got != want {
			t.Fatalf("%s role=%d err=%v", role, got, err)
		}
	}
}

func TestSnapshotsDoNotShareStorage(t *testing.T) {
	nodes := testNodes()
	nodes[1].Text = &fluidui.AccessibilityTextSnapshot{Value: "Enabled"}
	first, second := testAdapter(t, nodes), testAdapter(t, nodes)
	group := nodePath(1)
	checkbox := nodePath(2)
	slider := nodePath(3)
	second.entries[group].children[0] = nodePath(99)
	second.entries[checkbox].node.Text.Value = "Changed"
	second.entries[slider].node.Range.Value = 99
	window := second.entries[windowPath]
	window.active = true
	second.entries[windowPath] = window
	if got := first.entries[group].children[0]; got != checkbox {
		t.Fatalf("children shared across snapshots: %s", got)
	}
	if got := first.entries[checkbox].node.Text.Value; got != "Enabled" {
		t.Fatalf("text shared across snapshots: %q", got)
	}
	if got := first.entries[slider].node.Range.Value; got != 50 {
		t.Fatalf("range shared across snapshots: %v", got)
	}
	if first.entries[windowPath].active {
		t.Fatal("window state shared across snapshots")
	}
}
