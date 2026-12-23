package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

type invocationAdapter struct {
	countedAccessibilityAdapter
	source, sequence uint64
	events           []fluidui.AccessibilityInvocation
	order            []string
}

func (a *invocationAdapter) AccessibilityInvocationCursor() (uint64, uint64) {
	return a.source, a.sequence
}
func (a *invocationAdapter) BindAccessibilityInvocations(source, sequence uint64) error {
	a.source, a.sequence = source, sequence
	return nil
}
func (a *invocationAdapter) PublishInvocations(events []fluidui.AccessibilityInvocation) error {
	for _, event := range events {
		a.events = append(a.events, event)
		a.order = append(a.order, "completion")
		a.sequence = event.Sequence
	}
	return nil
}
func (a *invocationAdapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.order = append(a.order, "snapshot")
	return a.countedAccessibilityAdapter.Publish(nodes)
}
func invocationUI(t *testing.T) (*fluidui.UI, *fluidui.Widget) {
	t.Helper()
	view := fluidui.NewUI()
	widget := &fluidui.Widget{ID: "run", Kind: fluidui.ButtonKind}
	if err := view.Add(widget); err != nil {
		t.Fatal(err)
	}
	return view, widget
}
func invocationID(view *fluidui.UI) fluidui.AccessibilityID { return view.AccessibilityTree()[0].ID }
func TestAccessibilityInvocationUIStreamSwaps(t *testing.T) {
	first, _ := invocationUI(t)
	second, _ := invocationUI(t)
	firstID, secondID := invocationID(first), invocationID(second)
	for range 9 {
		first.PerformAccessibilityAction(firstID, fluidui.AccessibilityActivate)
	}
	second.PerformAccessibilityAction(secondID, fluidui.AccessibilityActivate)
	adapter := &invocationAdapter{}
	game := &Stage{UI: first, Accessibility: adapter, OnDemand: true}
	publish := func() {
		t.Helper()
		if err := game.publishAccessibility(); err != nil {
			t.Fatal(err)
		}
	}
	begin := func() {
		t.Helper()
		if err := game.drainAccessibility(); err != nil {
			t.Fatal(err)
		}
	}
	begin()
	publish()
	if len(adapter.events) != 0 {
		t.Fatal("pre-attachment history replayed")
	}
	begin()
	first.PerformAccessibilityAction(firstID, fluidui.AccessibilityActivate)
	publish()
	game.UI = second
	begin()
	publish()
	begin()
	second.PerformAccessibilityAction(secondID, fluidui.AccessibilityActivate)
	publish()
	game.UI = first
	begin()
	publish()
	begin()
	first.PerformAccessibilityAction(firstID, fluidui.AccessibilityActivate)
	publish()
	if len(adapter.events) != 3 || adapter.events[0] != (fluidui.AccessibilityInvocation{Sequence: 10, ID: firstID}) || adapter.events[1] != (fluidui.AccessibilityInvocation{Sequence: 2, ID: secondID}) || adapter.events[2] != (fluidui.AccessibilityInvocation{Sequence: 11, ID: firstID}) {
		t.Fatalf("stream cursor leaked/replayed: %v", adapter.events)
	}
}
func TestAccessibilityInvocationKeepsEntryUIAcrossCallbackSwap(t *testing.T) {
	first, button := invocationUI(t)
	second, _ := invocationUI(t)
	id := invocationID(first)
	adapter := &invocationAdapter{}
	game := &Stage{UI: first, Accessibility: adapter, OnDemand: true}
	if err := game.drainAccessibility(); err != nil {
		t.Fatal(err)
	}
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	button.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			_ = first.Remove(button.ID)
			game.UI = second
			second.PerformAccessibilityAction(invocationID(second), fluidui.AccessibilityActivate)
		}
	}
	if err := game.drainAccessibility(); err != nil {
		t.Fatal(err)
	}
	if !first.PerformAccessibilityAction(id, fluidui.AccessibilityActivate) {
		t.Fatal("entry action rejected")
	}
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	if len(adapter.events) != 1 || adapter.events[0].ID != id || len(adapter.order) != 3 || adapter.order[1] != "completion" || adapter.order[2] != "snapshot" {
		t.Fatal("entry completion lost/reordered", adapter.events, adapter.order)
	}
	if adapter.nodes[0].ID == id {
		t.Fatal("new UI not published")
	}
	if err := game.drainAccessibility(); err != nil {
		t.Fatal(err)
	}
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	if len(adapter.events) != 1 {
		t.Fatal("unpublished new UI history replayed")
	}
}

func TestCloseDropsPendingInvocationProducer(t *testing.T) {
	view, _ := invocationUI(t)
	adapter := &invocationAdapter{}
	game := &Stage{UI: view, Accessibility: adapter}
	if err := game.drainAccessibility(); err != nil {
		t.Fatal(err)
	}
	view.PerformAccessibilityAction(invocationID(view), fluidui.AccessibilityActivate)
	game.UI = fluidui.NewUI()
	game.Close()
	if game.accessibilityPublication.invocations != (fluidui.AccessibilityInvocationPublication{}) || game.accessibilityPublication.view != nil {
		t.Fatal("closed game retained pending producer")
	}
	if len(adapter.events) != 0 {
		t.Fatal("close published an unfinished frame")
	}
}
