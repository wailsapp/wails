package fluidui

import (
	"math"
	"testing"
)

func separatorNode(t *testing.T, app *UI, index int) AccessibilityNode {
	t.Helper()
	for _, node := range app.AccessibilityTree() {
		if node.WidgetID == resizableHandleID(app.byID["split"], index) {
			return node
		}
	}
	t.Fatalf("missing separator %d", index)
	return AccessibilityNode{}
}

func TestResizableSemanticActionsMatchKeyboardAndEvents(t *testing.T) {
	for _, vertical := range []bool{false, true} {
		app, w := resizableFixture(t, &ResizableOptions{Vertical: vertical, KeyboardStep: 10}, 2)
		node := separatorNode(t, app, 0)
		if node.Role != AccessibilitySeparator || node.Name != "Resize panels 1" || node.Range == nil || *node.Range != (AccessibilityRange{Min: 0, Max: 100, Value: 50}) {
			t.Fatalf("incomplete separator: %+v", node)
		}
		if node.Actions != AccessibilityFocus|AccessibilityIncrement|AccessibilityDecrement|AccessibilitySetValue {
			t.Fatalf("separator actions: %v", node.Actions)
		}
		var changes, commits int
		app.OnEvent = func(event Event) {
			if event.ID == w.ID {
				switch event.Type {
				case Change:
					changes++
				case Commit:
					commits++
				}
			}
		}
		if !app.PerformAccessibilityAction(node.ID, AccessibilityFocus) || !app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) {
			t.Fatal("separator focus/increment rejected")
		}
		checkPanelShares(t, app, w, 60, 40)
		if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: node.ID, Action: AccessibilitySetValue, Value: 75}) {
			t.Fatal("separator SetValue rejected")
		}
		checkPanelShares(t, app, w, 75, 25)
		if !app.PerformAccessibilityAction(node.ID, AccessibilityDecrement) {
			t.Fatal("separator decrement rejected")
		}
		checkPanelShares(t, app, w, 65, 35)
		if changes != 3 || commits != 3 || app.Focused() != node.WidgetID || node.Range.Value != 50 {
			t.Fatalf("events=%d/%d focus=%s detached range=%v", changes, commits, app.Focused(), node.Range)
		}
		if fresh := separatorNode(t, app, 0); fresh.ID != node.ID || fresh.Range.Value != 65 {
			t.Fatal("value update lost identity or reported stale range")
		}
	}
}

func TestResizableSemanticBoundsAndCollapse(t *testing.T) {
	app, w := resizableFixture(t, &ResizableOptions{Panels: map[string]ResizablePanelOptions{
		"a": {Size: 30, MinSize: 10, MaxSize: 70, Collapsible: true}, "b": {Size: 30, MinSize: 20}, "c": {Size: 40, MinSize: 20},
	}}, 3)
	node := separatorNode(t, app, 1)
	if *node.Range != (AccessibilityRange{Min: 20, Max: 80, Value: 60}) {
		t.Fatalf("cumulative separator range ignores outer-panel constraints: %+v", node.Range)
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: node.ID, Action: AccessibilitySetValue, Value: 80}) {
		t.Fatal("feasible position rejected")
	}
	checkPanelShares(t, app, w, 30, 50, 20)
	for _, value := range []float64{-1, 81, math.NaN(), math.Inf(1)} {
		if app.PerformAccessibilityRequest(AccessibilityRequest{ID: node.ID, Action: AccessibilitySetValue, Value: value}) {
			t.Fatalf("invalid position %v accepted", value)
		}
	}
	first := separatorNode(t, app, 0)
	if first.Expanded != AccessibilityTrue || first.Actions&AccessibilityActivate == 0 {
		t.Fatal("collapsible separator is not operable")
	}
	if !app.FocusWidget("a-input") {
		t.Fatal("could not focus editor before collapse")
	}
	if !app.PerformAccessibilityAction(first.ID, AccessibilityCollapse) || separatorNode(t, app, 0).Expanded != AccessibilityFalse || app.Focused() != first.WidgetID {
		t.Fatal("collapse did not report current state")
	}
	if !app.PerformAccessibilityAction(first.ID, AccessibilityActivate) || separatorNode(t, app, 0).Expanded != AccessibilityTrue {
		t.Fatal("activation did not restore collapsed panel")
	}
}

func TestResizableQueuedBoundaryIdentityAndLiveAvailability(t *testing.T) {
	app, w := resizableFixture(t, nil, 3)
	old := separatorNode(t, app, 0)
	a := app.byID["a"]
	a.Hidden = true
	if app.PerformAccessibilityAction(old.ID, AccessibilityIncrement) {
		t.Fatal("queued action reinterpreted a boundary before layout")
	}
	layoutAt(t, app, 800, 500)
	fresh := separatorNode(t, app, 0)
	if fresh.ID == old.ID || app.PerformAccessibilityAction(old.ID, AccessibilityIncrement) {
		t.Fatal("new panel boundary reused old native identity")
	}
	for _, state := range []string{"disabled", "hidden", "inert", "loading"} {
		switch state {
		case "disabled":
			w.Disabled = true
		case "hidden":
			w.Hidden = true
		case "inert":
			w.Inert = true
		case "loading":
			w.Loading = &LoadingOptions{Active: true}
		}
		if app.PerformAccessibilityAction(fresh.ID, AccessibilityIncrement) {
			t.Fatalf("%s ancestor accepted resize", state)
		}
		w.Disabled, w.Hidden, w.Inert, w.Loading = false, false, false, nil
	}
	w.Resizable.KeyboardStep = math.NaN()
	if n := separatorNode(t, app, 0); n.Range != nil || n.Actions != 0 {
		t.Fatal("malformed live model retained adjustable semantics")
	}
}

func TestResizableSemanticChangeCallbackCannotCommitRemovedOwner(t *testing.T) {
	app, _ := resizableFixture(t, nil, 2)
	node := separatorNode(t, app, 0)
	commits := 0
	app.OnEvent = func(event Event) {
		if event.ID == "split" && event.Type == Change {
			if err := app.Remove("split"); err != nil {
				t.Fatal(err)
			}
		}
		if event.ID == "split" && event.Type == Commit {
			commits++
		}
	}
	if !app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) || commits != 0 {
		t.Fatal("completed resize committed a removed owner")
	}
	if app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) {
		t.Fatal("removed separator accepted another request")
	}
}

func TestResizableSemanticLabelsAndActiveDrag(t *testing.T) {
	app, w := resizableFixture(t, nil, 2)
	locale, err := NewLocale("en")
	if err != nil {
		t.Fatal(err)
	}
	app.SetLocale(locale.WithTranslations(map[string]string{"resize-panels": "Boundary %s"}))
	handle := app.byID[resizableHandleID(w, 0)]
	if separatorNode(t, app, 0).Name != "Boundary 1" {
		t.Fatal("separator ignored locale message")
	}
	label := ""
	handle.Accessibility = &AccessibilityOptions{Label: &label}
	if separatorNode(t, app, 0).Name != "" {
		t.Fatal("explicitly cleared label was overwritten")
	}
	handle.Accessibility = &AccessibilityOptions{LabelledBy: []string{"missing"}}
	if separatorNode(t, app, 0).Name != "Boundary 1" {
		t.Fatal("missing label reference suppressed the default")
	}
	addWidget(t, app, &Widget{ID: "label", Kind: TextKind, Text: "Editor width", Hidden: true})
	handle.Accessibility.LabelledBy = []string{"label"}
	if separatorNode(t, app, 0).Name != "Editor width" {
		t.Fatal("referenced label was overwritten")
	}
	box, _ := app.Bounds(handle.ID)
	app.PointerDown(box.X+box.W/2, box.Y+box.H/2)
	if app.resizableDrag == nil {
		t.Fatal("fixture did not start a pointer resize")
	}
	node := separatorNode(t, app, 0)
	if node.Actions&(AccessibilityIncrement|AccessibilityDecrement|AccessibilitySetValue) != 0 || app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) {
		t.Fatal("native resize competed with an active pointer drag")
	}
	app.CancelPointer()
	if !app.PerformAccessibilityAction(node.ID, AccessibilityIncrement) {
		t.Fatal("finishing pointer drag did not restore native actions")
	}
}

func TestResizableSemanticScrollRevealUsesGenericRequest(t *testing.T) {
	app := NewUI()
	split := idNewResizable("split", ResizableProps{}, idFlexColumn("a"), idFlexColumn("b")).WithBounds(Rect{Y: 400, W: 280, H: 120})
	scroll := idNewScrollArea("scroll", ScrollAreaProps{ContentHeight: 600}, split).WithBounds(Rect{W: 300, H: 160})
	if err := app.AddTree(scroll); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, app, 300, 160)
	node := separatorNode(t, app, 0)
	if !node.Offscreen || node.Actions&AccessibilityScrollIntoView == 0 {
		t.Fatalf("fixture does not expose offscreen separator reveal: %+v", node)
	}
	if !app.PerformAccessibilityAction(node.ID, AccessibilityScrollIntoView) || scroll.Widget.ScrollY <= 0 || separatorNode(t, app, 0).Offscreen {
		t.Fatal("specialised resize dispatch swallowed the generic scroll-reveal action")
	}
}
