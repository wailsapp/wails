package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"sync"
	"testing"
	"unsafe"
)

func testNode(id, parent fluidui.AccessibilityID) fluidui.AccessibilityNode {
	return fluidui.AccessibilityNode{ID: id, Parent: parent, Role: fluidui.AccessibilityButton, Name: "Play", Bounds: fluidui.Rect{W: 100, H: 100}, VisibleBounds: fluidui.Rect{W: 100, H: 100}, Actions: fluidui.AccessibilityFocus | fluidui.AccessibilityActivate}
}

func TestSnapshotDetachedAndTransactionalValidation(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 1)}
	nodes[1].Role = fluidui.AccessibilitySlider
	nodes[1].Range = &fluidui.AccessibilityRange{Min: 0, Max: 10, Value: 5}
	s, err := makeSnapshot(nodes)
	if err != nil {
		t.Fatal(err)
	}
	nodes[0].Name = "Reused slice"
	nodes[1].Range.Value = 9
	if s.node(1).Name != "Play" || s.node(2).Range.Value != 5 {
		t.Fatal("snapshot retained caller-owned storage")
	}
	cases := map[string][]fluidui.AccessibilityNode{
		"zero ID":            {testNode(0, 0)},
		"duplicate":          {testNode(1, 0), testNode(1, 0)},
		"parent after child": {testNode(2, 1), testNode(1, 0)},
		"cycle":              {testNode(1, 1)},
	}
	invalid := testNode(1, 0)
	invalid.Bounds.X = math.NaN()
	cases["invalid bounds"] = []fluidui.AccessibilityNode{invalid}
	invalid = testNode(1, 0)
	invalid.Checked = "mixed"
	cases["unsupported boolean"] = []fluidui.AccessibilityNode{invalid}
	invalid = testNode(1, 0)
	invalid.Range = &fluidui.AccessibilityRange{Min: 0, Max: 10, Value: 20}
	cases["invalid range"] = []fluidui.AccessibilityNode{invalid}
	for name, nodes := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := makeSnapshot(nodes); err == nil {
				t.Fatal("accepted invalid snapshot")
			}
		})
	}
}

func TestFragmentNavigationAndClippedHitTesting(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 1), testNode(3, 1), testNode(4, 0)}
	nodes[2].VisibleBounds = fluidui.Rect{X: 20, Y: 20, W: 10, H: 10}
	nodes[3].Offscreen = true
	s, err := makeSnapshot(nodes)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		id        fluidui.AccessibilityID
		direction uint32
		want      fluidui.AccessibilityID
		exists    bool
	}{
		{0, 3, 1, true}, {0, 4, 4, true}, {0, 0, 0, false}, {1, 0, 0, true}, {2, 0, 1, true},
		{1, 3, 2, true}, {1, 4, 3, true}, {2, 1, 3, true}, {3, 2, 2, true}, {3, 1, 0, false},
	} {
		if id, ok := s.navigate(c.id, c.direction); id != c.want || ok != c.exists {
			t.Errorf("navigate(%d,%d)=(%d,%v), want (%d,%v)", c.id, c.direction, id, ok, c.want, c.exists)
		}
	}
	if id, ok := s.hit(25, 25); !ok || id != 3 {
		t.Fatalf("hit clipped child = %d,%v", id, ok)
	}
	if id, ok := s.hit(35, 35); !ok || id != 2 {
		t.Fatalf("hit outside child clip = %d,%v", id, ok)
	}
	if _, ok := s.hit(100, 100); ok {
		t.Fatal("hit testing includes exclusive far edge")
	}
}

type testProvider struct {
	nodes    []fluidui.AccessibilityNode
	actions  []request
	accept   bool
	onAction func()
}

func (p *testProvider) AccessibilityTree() []fluidui.AccessibilityNode { return p.nodes }
func (p *testProvider) PerformAccessibilityAction(id fluidui.AccessibilityID, action fluidui.AccessibilityAction) bool {
	p.actions = append(p.actions, request{id: id, action: action})
	if p.onAction != nil {
		p.onAction()
	}
	for i := range p.nodes {
		if p.nodes[i].ID == id && p.nodes[i].Expanded != "" && action == fluidui.AccessibilityActivate {
			if p.nodes[i].Expanded == fluidui.AccessibilityFalse {
				p.nodes[i].Expanded = fluidui.AccessibilityTrue
			} else {
				p.nodes[i].Expanded = fluidui.AccessibilityFalse
			}
		}
	}
	return p.accept
}

func TestQueuedActionsRevalidateAndDisclosureIsIdempotent(t *testing.T) {
	node := testNode(42, 0)
	node.Expanded = fluidui.AccessibilityFalse
	s, _ := makeSnapshot([]fluidui.AccessibilityNode{node})
	a := &Adapter{snapshot: s}
	for range 2 {
		if !a.enqueue(request{id: 42, action: fluidui.AccessibilityActivate, expanded: fluidui.AccessibilityTrue}) {
			t.Fatal("expand enqueue failed")
		}
	}
	p := &testProvider{nodes: []fluidui.AccessibilityNode{node}, accept: true}
	if count := a.DrainActions(p); count != 1 || p.nodes[0].Expanded != fluidui.AccessibilityTrue {
		t.Fatalf("repeated Expand toggled control: count=%d state=%s", count, p.nodes[0].Expanded)
	}
	if a.enqueue(request{id: 999, action: fluidui.AccessibilityActivate}) {
		t.Fatal("accepted missing ID")
	}
	if a.enqueue(request{id: 42, action: fluidui.AccessibilityIncrement}) {
		t.Fatal("accepted unsupported action")
	}
	if !a.enqueue(request{id: 42, action: fluidui.AccessibilityFocus}) {
		t.Fatal("focus enqueue failed")
	}
	p.accept = false
	if a.DrainActions(p) != 0 {
		t.Fatal("reported provider-rejected action as accepted")
	}
}

func TestQueueBoundedAndDrainExcludesNewRequests(t *testing.T) {
	s, _ := makeSnapshot([]fluidui.AccessibilityNode{testNode(1, 0)})
	a := &Adapter{snapshot: s}
	r := request{id: 1, action: fluidui.AccessibilityActivate}
	for range 128 {
		if !a.enqueue(r) {
			t.Fatal("queue filled early")
		}
	}
	if a.enqueue(r) {
		t.Fatal("queue is unbounded")
	}
	p := &testProvider{accept: true, onAction: func() { a.mu.Lock(); a.enqueue(r); a.mu.Unlock() }}
	if count := a.DrainActions(p); count != 128 || len(a.pending) != 128 {
		t.Fatalf("drain crossed its entry boundary: %d/%d", count, len(a.pending))
	}
	a.closed = true
	if a.enqueue(r) || a.DrainActions(p) != 0 || len(a.pending) != 0 {
		t.Fatal("closed adapter retained or delivered actions")
	}
}

func TestFocusedSkipsUnavailableNodes(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 0), testNode(3, 0)}
	for i := range nodes {
		nodes[i].Focused = true
	}
	nodes[0].Disabled = true
	nodes[1].Actions = 0
	s, _ := makeSnapshot(nodes)
	if id, ok := s.focused(); !ok || id != 3 {
		t.Fatalf("focused=%d,%v", id, ok)
	}
}

func TestHiddenWidgetCanReappearWithoutRevivingQueuedActions(t *testing.T) {
	app := fluidui.NewUI()
	button := &fluidui.Widget{ID: "play", Kind: fluidui.ButtonKind, Text: "Play"}
	if err := app.Add(button); err != nil {
		t.Fatal(err)
	}
	nodes := app.AccessibilityTree()
	id := nodes[0].ID
	s, _ := makeSnapshot(nodes)
	a := &Adapter{snapshot: s}
	if !a.enqueue(request{id: id, action: fluidui.AccessibilityActivate}) {
		t.Fatal("enqueue failed")
	}
	button.Hidden = true
	hidden, err := makeSnapshot(app.AccessibilityTree())
	if err != nil {
		t.Fatal(err)
	}
	a.replaceSnapshot(hidden)
	button.Hidden = false
	shown, err := makeSnapshot(app.AccessibilityTree())
	if err != nil {
		t.Fatal(err)
	}
	if shown.order[0].ID != id {
		t.Fatal("test requires shared semantic identity after hide/show")
	}
	a.replaceSnapshot(shown)
	if count := a.DrainActions(app); count != 0 {
		t.Fatal("hiding then showing revived a pending action")
	}
	if !a.enqueue(request{id: id, action: fluidui.AccessibilityActivate}) || a.DrainActions(app) != 1 {
		t.Fatal("reappearing widget rejected a new action")
	}
}

func TestNativeAggregateTemporaryAlignment(t *testing.T) {
	for _, size := range []int{1, 8, 16, 24, 32, 64} {
		backing, pointer := alignedMemory(size)
		if uintptr(pointer)&15 != 0 {
			t.Fatal("aggregate temporary is not 16-byte aligned")
		}
		bytes := unsafe.Slice((*byte)(pointer), size)
		for i := range bytes {
			bytes[i] = 0xa5
		}
		start := uintptr(pointer) - uintptr(unsafe.Pointer(&backing[0]))
		if start+uintptr(size) > uintptr(len(backing)) {
			t.Fatal("aligned temporary extends past backing storage")
		}
	}
}

func TestConcurrentPublicationAndNativeQueue(t *testing.T) {
	s, _ := makeSnapshot([]fluidui.AccessibilityNode{testNode(1, 0)})
	a := &Adapter{snapshot: s}
	var workers sync.WaitGroup
	workers.Add(2)
	go func() {
		defer workers.Done()
		for range 300 {
			a.mu.Lock()
			a.enqueue(request{id: 1, action: fluidui.AccessibilityActivate})
			a.mu.Unlock()
		}
	}()
	go func() {
		defer workers.Done()
		for range 100 {
			a.mu.Lock()
			a.replaceSnapshot(emptySnapshot())
			a.replaceSnapshot(s)
			a.mu.Unlock()
		}
	}()
	p := &testProvider{accept: true}
	for range 100 {
		a.DrainActions(p)
	}
	workers.Wait()
	a.DrainActions(p)
}

func TestSnapshotReuseChecksTreeAndCopiesValues(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 1), testNode(3, 1)}
	s, err := makeSnapshot(nodes)
	if err != nil {
		t.Fatal(err)
	}
	nodes[1].Role = fluidui.AccessibilitySlider
	nodes[1].Range = &fluidui.AccessibilityRange{Max: 10, Value: 4}
	next, err := buildSnapshot(nodes, s)
	if err != nil || next != s {
		t.Fatalf("unchanged tree was not reused: %v", err)
	}
	nodes[1].Range.Value = 8
	if next.node(2).Range.Value != 4 || len(next.children[1]) != 2 {
		t.Fatal("reused tree retained caller data or duplicated children")
	}
	nodes[2].Parent = 2
	reparented, err := buildSnapshot(nodes, next)
	if err != nil || len(reparented.children[1]) != 1 || len(reparented.children[2]) != 1 || reparented.children[2][0] != 3 {
		t.Fatalf("incorrect children after reparent: %v", err)
	}
	nodes[2].Parent = 1
	nodes[1], nodes[2] = nodes[2], nodes[1]
	reordered, err := buildSnapshot(nodes, next)
	if err != nil || reordered.children[1][0] != 3 {
		t.Fatalf("incorrect sibling order: %v", err)
	}
	nodes[2].ID = 3
	if _, err := buildSnapshot(nodes, reordered); err == nil {
		t.Fatal("accepted duplicate ID")
	}
}

func TestSnapshotReusesStorageAcrossVirtualRows(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{testNode(1, 0), testNode(2, 1), testNode(3, 1)}
	s, err := makeSnapshot(nodes)
	if err != nil {
		t.Fatal(err)
	}
	first := &s.order[0]
	nodes[1], nodes[2] = testNode(4, 1), testNode(5, 4)
	s, err = buildSnapshot(nodes, s)
	if err != nil {
		t.Fatal(err)
	}
	if first != &s.order[0] || s.node(2).ID != 0 || s.node(5).Parent != 4 || len(s.children[1]) != 1 {
		t.Fatal("storage was replaced or retained a stale relationship")
	}
	if _, ok := s.index[3]; ok {
		t.Fatal("retained a removed row")
	}
	if _, err := buildSnapshot([]fluidui.AccessibilityNode{testNode(6, 4)}, s); err == nil {
		t.Fatal("accepted a parent from the previous snapshot")
	}
}
