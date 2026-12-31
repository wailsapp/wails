package stage

import (
	"errors"
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/binding"
	"github.com/wailsapp/wails/v3/internal/fluidui/reactive"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type testAccessibilityAdapter struct {
	nodes  []fluidui.AccessibilityNode
	target fluidui.AccessibilityID
	err    error
}

func (a *testAccessibilityAdapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.nodes = nodes
	return a.err
}
func (a *testAccessibilityAdapter) DrainActions(p fluidui.AccessibilityProvider) int {
	if a.target != 0 {
		id := a.target
		a.target = 0
		if p.PerformAccessibilityAction(id, fluidui.AccessibilityActivate) {
			return 1
		}
	}
	return 0
}

func TestAccessibilityActionPublishesSettledBindingAndLayout(t *testing.T) {
	scope := reactive.New()
	defer scope.Dispose()
	count := reactive.NewSignal(scope, 0)
	view := fluidui.NewUI()
	button := fluidui.NewButton("Increment", fluidui.ButtonProps{OnClick: func() { count.Set(count.Peek() + 1) }}).ID("increment")
	label := fluidui.NewText("0", fluidui.TextProps{}).ID("count")
	if err := view.AddTree(button, label); err != nil {
		t.Fatal(err)
	}
	adapter := &testAccessibilityAdapter{}
	g := &Stage{UI: view, Reactive: scope, Accessibility: adapter, Width: 320, Height: 200, frameState: frameState{frameValid: true}}
	if _, err := binding.Text(scope, view, "count", g.Invalidate, func() string { return fmt.Sprint(count.Get()) }); err != nil {
		t.Fatal(err)
	}
	if err := g.settleUpdate(); err != nil {
		t.Fatal(err)
	}
	for _, node := range adapter.nodes {
		if node.WidgetID == "increment" {
			adapter.target = node.ID
		}
	}
	if adapter.target == 0 {
		t.Fatal("no native action target")
	}
	g.drainAccessibility()
	if err := g.settleUpdate(); err != nil {
		t.Fatal(err)
	}
	if count.Peek() != 1 || g.frameValid || !g.layoutReady {
		t.Fatal("action did not invalidate and settle layout")
	}
	for _, node := range adapter.nodes {
		if node.WidgetID == "count" {
			if node.Name != "1" {
				t.Fatalf("stale semantics: %+v", node)
			}
			return
		}
	}
	t.Fatal("missing label semantics")
}

func TestAccessibilityPublicationErrorReachesHost(t *testing.T) {
	failure := errors.New("adapter closed")
	g := &Stage{UI: fluidui.NewUI(), Accessibility: &testAccessibilityAdapter{err: failure}, Width: 320, Height: 200}
	if err := g.settleUpdate(); !errors.Is(err, failure) {
		t.Fatalf("lost adapter error: %v", err)
	}
}
