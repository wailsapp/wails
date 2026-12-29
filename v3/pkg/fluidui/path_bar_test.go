package fluidui

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

func breadcrumbFixture(t *testing.T) (*UI, *PathBar, Element, *[]string) {
	t.Helper()
	app := NewUI()
	picked := new([]string)
	trail := &PathBar{Items: []PathStep{{"html", "html"}, {"body", "body"}, {"div", "div#hero"}}, Active: "div", OnSelect: func(id string) { *picked = append(*picked, id) }}
	e := idNewPathBar("crumbs", trail).WithBounds(Rect{X: 10, Y: 12, W: 300, H: 24})
	if err := app.AddTree(e); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	return app, trail, e, picked
}

func TestPathBarKeyboardNavigationAndInvocation(t *testing.T) {
	app, trail, _, picked := breadcrumbFixture(t)
	app.KeyDown(KeyTab, false)
	if app.Focused() != "crumbs" {
		t.Fatal("trail is not a keyboard stop")
	}
	app.AccessibilityTree() // Publish stable child identities for invocation provenance.
	for _, key := range []Key{KeyLeft, KeyHome, KeyEnter, KeyEnd, KeySpace} {
		app.KeyDown(key, false)
	}
	if !slices.Equal(*picked, []string{"html", "div"}) || trail.Active != "div" {
		t.Fatalf("navigation activated unexpectedly or changed application selection: %v, active=%s", *picked, trail.Active)
	}
	if len(app.AccessibilityInvocations(0)) != 2 {
		t.Fatal("ordinary breadcrumb activations did not preserve child invocation provenance")
	}
	trail.Items = []PathStep{{"new", "New root"}}
	app.KeyDown(KeyEnter, false)
	if (*picked)[2] != "new" {
		t.Fatalf("keyboard retained a removed cursor: %v", *picked)
	}
	trail.Items = nil
	app.KeyDown(KeyEnd, false)
	app.KeyDown(KeyEnter, false)
	if len(*picked) != 3 {
		t.Fatal("empty trail invoked an item")
	}
}

func TestPathBarSemanticActionsReadCurrentItems(t *testing.T) {
	app, trail, e, picked := breadcrumbFixture(t)
	find := func(id string) AccessibilityNode {
		t.Helper()
		for _, node := range app.AccessibilityTree() {
			if node.WidgetID == "crumbs::a11y:step:"+id {
				return node
			}
		}
		t.Fatalf("missing semantic step %s", id)
		return AccessibilityNode{}
	}
	body := find("body")
	if body.Role != AccessibilityLink || body.Name != "body" || body.PositionInSet != 2 || body.SetSize != 3 ||
		body.Actions != AccessibilityFocus|AccessibilityActivate {
		t.Fatalf("incomplete step semantics: %+v", body)
	}
	if !app.PerformAccessibilityAction(body.ID, AccessibilityFocus) || !find("body").Focused {
		t.Fatal("native part focus did not reach the trail's keyboard cursor")
	}
	if !app.PerformAccessibilityAction(body.ID, AccessibilityActivate) || !slices.Equal(*picked, []string{"body"}) {
		t.Fatal("native activation did not invoke current item")
	}
	slices.Reverse(trail.Items)
	if find("body").ID != body.ID {
		t.Fatal("reordering replaced a stable step identity")
	}
	trail.Items = []PathStep{{"html", "Root"}}
	if app.PerformAccessibilityAction(body.ID, AccessibilityActivate) {
		t.Fatal("removed step accepted a queued native action")
	}
	e.Widget.Disabled = true
	root := find("html")
	if root.Actions != 0 || app.PerformAccessibilityAction(root.ID, AccessibilityActivate) {
		t.Fatal("disabled trail retained actions")
	}
	if err := app.Remove("crumbs"); err != nil {
		t.Fatal(err)
	}
	if app.PerformAccessibilityAction(root.ID, AccessibilityActivate) {
		t.Fatal("removed owner accepted an action")
	}
}

func TestReadOnlyPathBarSkipsKeyboardStop(t *testing.T) {
	app, trail, _, picked := breadcrumbFixture(t)
	trail.OnSelect = nil
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyTab, false)
	if app.Focused() == "crumbs" {
		t.Fatal("read-only trail retained an invisible keyboard stop")
	}
	for _, n := range app.AccessibilityTree() {
		if strings.Contains(n.WidgetID, "::a11y:") && n.Actions != 0 {
			t.Fatal("read-only step advertised an action")
		}
	}
	trail.OnSelect = func(id string) { *picked = append(*picked, id) }
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyTab, false)
	app.KeyDown(KeyHome, false)
	app.KeyDown(KeyEnter, false)
	if !slices.Equal(*picked, []string{"html"}) {
		t.Fatal("re-enabling callback did not restore keyboard interaction")
	}
}

func paintBreadcrumbFixture(t *testing.T, e Element, state ControlState) *actionContentGPU {
	t.Helper()
	return paintActionContent(t, NeutralDark(), e, state)
}

func TestPathBarPaintWrapperClippingAndStalePointerGeometry(t *testing.T) {
	app, trail, e, picked := breadcrumbFixture(t)
	e.Widget.Flex.Width = Px(100)
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	wrapped := 0
	paint := e.Widget.Paint
	e.Widget.Paint = func(r *Renderer, b Rect) { wrapped++; paint(r, b) }
	gpu := paintBreadcrumbFixture(t, e, ControlState{})
	if wrapped != 1 {
		t.Fatal("consumer's legacy Paint wrapper was bypassed")
	}
	for _, label := range gpu.labels {
		if label.clip != e.Widget.Bounds {
			t.Fatalf("trail text escaped allocated clip: %+v", label)
		}
	}
	// The same location must not select a new index after a live model reorder.
	slices.Reverse(trail.Items)
	app.PointerDown(30, 24)
	app.PointerUp(30, 24)
	trail.Items = nil
	app.PointerDown(30, 24)
	app.PointerUp(30, 24)
	if len(*picked) != 0 {
		t.Fatalf("stale painted geometry selected current data: %v", *picked)
	}
}

func TestPathBarKeyboardRevealsClippedStepAndDisabledPaint(t *testing.T) {
	app, trail, e, _ := breadcrumbFixture(t)
	e.Widget.Flex.Width = Px(100)
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	paintBreadcrumbFixture(t, e, ControlState{})
	if trail.left <= 0 {
		t.Fatal("narrow trail did not keep its last step in view")
	}
	app.FocusWidget("crumbs")
	app.KeyDown(KeyHome, false)
	paintBreadcrumbFixture(t, e, ControlState{State: State{Focused: true}})
	if trail.left != 0 {
		t.Fatal("Home did not reveal the first step")
	}
	gpu := paintBreadcrumbFixture(t, e, ControlState{State: State{Disabled: true}})
	for _, label := range gpu.labels {
		if label.opacity != .45 {
			t.Fatalf("disabled label opacity=%g", label.opacity)
		}
	}
}

func TestPathBarClickAndRejectedPressHaveNoRootInvocation(t *testing.T) {
	app, trail, e, picked := breadcrumbFixture(t)
	rootClicks := 0
	onEvent := e.Widget.OnEvent
	e.Widget.OnEvent = func(event Event) {
		onEvent(event)
		if event.Type == Click {
			rootClicks++
		}
	}
	paintBreadcrumbFixture(t, e, ControlState{})
	app.AccessibilityTree()
	app.PointerDown(18, 24)
	app.PointerUp(18, 24)
	if !slices.Equal(*picked, []string{"html"}) || len(app.AccessibilityInvocations(0)) != 1 || rootClicks != 0 {
		t.Fatalf("one click produced extra commands: picked=%v journal=%v rootClicks=%d", *picked, app.AccessibilityInvocations(0), rootClicks)
	}
	e.Widget.Flex.Width = Px(100)
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	app.PointerDown(18, 24) // Allocation changed, but painted hit rectangles did not.
	app.PointerUp(18, 24)
	trail.Items = nil
	if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
		t.Fatal(err)
	}
	app.KeyDown(KeyEnter, false) // A previously focused empty trail consumes this.
	if len(*picked) != 1 || len(app.AccessibilityInvocations(0)) != 1 || rootClicks != 0 {
		t.Fatalf("rejected input leaked a command: picked=%v journal=%v rootClicks=%d", *picked, app.AccessibilityInvocations(0), rootClicks)
	}
}

func TestPathBarFocusCallbackCannotLeaveAStaleNativeTarget(t *testing.T) {
	for _, mutate := range []func(*PathBar, *Widget){
		func(b *PathBar, _ *Widget) { b.OnSelect = nil },
		func(_ *PathBar, w *Widget) { w.Disabled = true },
		func(_ *PathBar, w *Widget) { w.Hidden = true },
		func(b *PathBar, _ *Widget) { b.Items = nil },
	} {
		app, trail, e, _ := breadcrumbFixture(t)
		var target AccessibilityID
		for _, n := range app.AccessibilityTree() {
			if n.Name == "body" {
				target = n.ID
			}
		}
		onEvent := e.Widget.OnEvent
		e.Widget.OnEvent = func(event Event) {
			onEvent(event)
			if event.Type == Focus {
				mutate(trail, e.Widget)
			}
		}
		if target == 0 || app.PerformAccessibilityAction(target, AccessibilityFocus) {
			t.Fatal("focus callback left an unavailable or removed step accepted")
		}
	}
}

func TestPathBarInputWrappersSurviveRepeatedLayout(t *testing.T) {
	app, _, e, picked := breadcrumbFixture(t)
	keyCalls, pointerCalls := 0, 0
	key, pointer := e.Widget.OnKey, e.Widget.OnPointer
	e.Widget.OnKey = func(k Key, m Modifiers) bool { keyCalls++; return key(k, m) }
	e.Widget.OnPointer = func(p PointerEvent) bool { pointerCalls++; return pointer(p) }
	for range 2 {
		if err := app.Layout(Rect{W: 400, H: 100}); err != nil {
			t.Fatal(err)
		}
	}
	paintBreadcrumbFixture(t, e, ControlState{})
	app.FocusWidget("crumbs")
	app.KeyDown(KeyHome, false)
	app.KeyDown(KeyEnter, false)
	app.PointerDown(18, 24)
	app.PointerUp(18, 24)
	if keyCalls != 2 || pointerCalls != 2 || len(*picked) != 2 {
		t.Fatalf("wrappers lost across layout: key=%d pointer=%d picked=%v", keyCalls, pointerCalls, *picked)
	}
}

func TestPathBarItemsClearedBetweenPaintAndClick(t *testing.T) {
	app, trail, e, picked := breadcrumbFixture(t)
	gpu := &actionContentGPU{opacity: 1}
	r, err := NewGPURenderer(uihost.Key{}, 400, 100, 1, NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	e.Widget.Paint(r, e.Widget.Bounds) // The public legacy hook is intentional.
	trail.Items = nil
	app.PointerDown(18, 24)
	app.PointerUp(18, 24)
	if len(*picked) != 0 {
		t.Fatal("removed painted item was activated")
	}
}
