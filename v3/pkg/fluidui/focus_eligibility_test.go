package fluidui

import (
	"fmt"
	"math"
	"testing"
)

// Keep the independent restrictions as an oracle for the combined walk. This
// also exercises the still-separate visibility, disabled and splitter queries.
func checkFocusEligibility(t *testing.T, app *UI) {
	t.Helper()
	for _, w := range append([]*Widget{nil, {Parent: "missing"}}, app.widgets...) {
		want := !app.inert(w) && app.visible(w) && app.enabled(w) && app.resizableAvailable(w)
		if modal := app.topModal(); want && modal != nil {
			want = app.descendant(w, modal.ID)
		}
		if got := app.focusAvailable(w); got != want {
			t.Fatalf("widget %+v: focus eligibility=%t, independent restrictions=%t", w, got, want)
		}
	}
}

func TestFocusEligibilityReadsCurrentAncestors(t *testing.T) {
	app := NewUI()
	var ancestors []*Widget
	parent := ""
	for i := range 8 {
		w := &Widget{ID: fmt.Sprintf("level-%d", i), Parent: parent, Kind: FlexKind, Bounds: Rect{W: 100, H: 100}}
		addWidget(t, app, w)
		ancestors = append(ancestors, w)
		parent = w.ID
	}
	leaf := &Widget{ID: "leaf", Parent: parent, Kind: ButtonKind, Bounds: Rect{W: 30, H: 30}}
	addWidget(t, app, leaf)
	checkFocusEligibility(t, app) // Warm all ancestry lookups before raw mutations.
	restrictions := []func(*Widget){
		func(w *Widget) { w.Hidden = true },
		func(w *Widget) { w.Disabled = true },
		func(w *Widget) { w.Inert = true },
		func(w *Widget) { w.Loading = &LoadingOptions{Active: true} },
		func(w *Widget) { w.Transform = &Transform{RotationY: math.Pi, Perspective: 400, BackfaceHidden: true} },
	}
	for _, ancestor := range ancestors {
		for _, restrict := range restrictions {
			before := *ancestor
			restrict(ancestor)
			checkFocusEligibility(t, app)
			if app.focusAvailable(leaf) {
				t.Fatal("restricted ancestor left its descendant available")
			}
			*ancestor = before
			checkFocusEligibility(t, app)
		}
	}
	for _, parent := range []string{"missing", leaf.ID, "", ancestors[0].ID} {
		leaf.Parent = parent
		checkFocusEligibility(t, app)
	}
	if err := app.Replace(ancestors[0].ID, &Widget{Kind: FlexKind, Disabled: true}); err != nil {
		t.Fatal(err)
	}
	checkFocusEligibility(t, app)
}

func TestFocusEligibilityLabelsPanelsAndModal(t *testing.T) {
	app, split := resizableFixture(t, nil, 2)
	label := &Widget{ID: "label", Kind: LabelKind, labelFor: "a-input"}
	addWidget(t, app, label)
	checkFocusEligibility(t, app)
	split.Resizable.sizes["a"] = 0
	checkFocusEligibility(t, app) // Handles remain available while panel content does not.
	app.byID["a"].Disabled = true
	checkFocusEligibility(t, app) // Labels also read their target's enabled ancestry.
	for _, target := range []string{"label", "missing", "b-input"} {
		label.labelFor = target
		checkFocusEligibility(t, app)
	}
	addWidget(t, app, &Widget{ID: "modal", Kind: DialogKind, HideClose: true, Bounds: Rect{W: 300, H: 200}})
	addWidget(t, app, &Widget{ID: "inside", Parent: "modal", Kind: ButtonKind})
	if err := app.OpenOverlay("modal"); err != nil {
		t.Fatal(err)
	}
	checkFocusEligibility(t, app)
	app.byID["modal"].Hidden = true
	checkFocusEligibility(t, app)

	tabs, root := tabsFixture(t, nil)
	checkFocusEligibility(t, tabs)
	if err := tabs.SetTabsValue(root.ID, "b"); err != nil {
		t.Fatal(err)
	}
	checkFocusEligibility(t, tabs)
}

func TestFocusEligibilityPreservesProjectionCallbackBoundary(t *testing.T) {
	app := NewUI()
	parent := &Widget{ID: "projected", Kind: FlexKind, Inert: true,
		Transform: &Transform{RotationY: .2, Perspective: 400}}
	leaf := &Widget{ID: "leaf", Parent: parent.ID, Kind: ButtonKind}
	addWidget(t, app, parent)
	addWidget(t, app, leaf)
	calls := 0
	parent.PresentationBounds = func() Rect {
		calls++
		parent.Inert = true
		return Rect{W: 100, H: 100}
	}
	if app.focusAvailable(leaf) || calls != 0 {
		t.Fatal("inert subtree evaluated its presentation callback")
	}
	parent.Inert = false
	if !app.focusAvailable(leaf) || calls == 0 {
		t.Fatal("query changed the original inert-before-projection evaluation order")
	}
	before := calls
	if app.focusAvailable(leaf) || calls != before {
		t.Fatal("next query ignored the callback's current inert state")
	}
}

func TestAccessibilityBoundsObserveRepeatedPresentationReads(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "button", Kind: ButtonKind}
	addWidget(t, app, w)
	calls := 0
	w.PresentationBounds = func() Rect {
		calls++
		return Rect{X: float64(10 * calls), W: 30, H: 20}
	}
	node := accessibleNode(t, app, w.ID)
	if calls != 2 || node.Bounds != (Rect{X: 10, W: 30, H: 20}) || node.VisibleBounds != (Rect{X: 20, W: 30, H: 20}) {
		t.Fatalf("current presentation reads lost: calls=%d bounds=%+v visible=%+v", calls, node.Bounds, node.VisibleBounds)
	}
}

func TestFocusEligibilityRechecksDisabledAfterProjection(t *testing.T) {
	ui := NewUI()
	parent := &Widget{ID: "projected", Kind: FlexKind, Transform: &Transform{RotationY: .2, Perspective: 400}}
	leaf := &Widget{ID: "leaf", Parent: parent.ID, Kind: ButtonKind, Disabled: true}
	addWidget(t, ui, parent)
	addWidget(t, ui, leaf)
	parent.PresentationBounds = func() Rect {
		// A presentation callback can change fields already passed on the walk up.
		leaf.Disabled = false
		return Rect{W: 100, H: 100}
	}
	if !ui.focusAvailable(leaf) || leaf.Disabled {
		t.Fatal("stale disabled state from before projection")
	}
	leaf.Inert = true
	leaf.Disabled = true
	if ui.focusAvailable(leaf) || !leaf.Disabled {
		t.Fatal("the inert check must precede projection")
	}
}
