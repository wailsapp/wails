//go:build windows && amd64

package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestNativeInvocationSourcesAndRetiredIdentity(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	button := testNode(1, 0)
	toggle := testNode(2, 0)
	toggle.Checked = fluidui.AccessibilityFalse
	disclosure := testNode(3, 0)
	disclosure.Expanded = fluidui.AccessibilityFalse
	if err := a.Publish([]fluidui.AccessibilityNode{button, toggle, disclosure}); err != nil {
		t.Fatal(err)
	}
	events := []fluidui.AccessibilityInvocation{{Sequence: 1, ID: 1}, {Sequence: 1, ID: 1}, {Sequence: 2, ID: 2}, {Sequence: 3, ID: 3}, {Sequence: 4, ID: 999}}
	sources, err := a.invocationSources(events)
	if err != nil {
		t.Fatal(err)
	}
	if len(sources) != 4 || sources[0].element == nil {
		t.Fatalf("sources %#v", sources)
	}
	for _, s := range sources[1:] {
		if s.element != nil {
			t.Fatal("toggle/disclosure/stale source exposed Invoke completion")
		}
	}
	old := sources[0].element
	defer old.release()
	if invocationCursor(a) != 0 {
		t.Fatal("source capture prematurely acknowledged delivery")
	}
	if err := a.Publish(nil); err != nil {
		t.Fatal(err)
	}
	if lookup(old.address(simpleInterface)) != old {
		t.Fatal("retained event source freed during replacement")
	}
	if hr := callCOM(old.address(invokeInterface), 3); hr != uiaUnavailable {
		t.Fatalf("retired event source accepted action: %#x", hr)
	}
	if err := a.PublishInvocations(events); err != nil {
		t.Fatal(err)
	}
	if invocationCursor(a) != 4 {
		t.Fatal("unavailable source cursor not advanced")
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := a.PublishInvocations(events); err != ErrClosed {
		t.Fatalf("closed publication: %v", err)
	}
}

func TestNativeInvocationFallbackAndJournalDoNotDuplicate(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	node := testNode(7, 0)
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	address := a.native.elements[7].address(invokeInterface)
	if hr := callCOM(address, 3); hr != sOK {
		t.Fatalf("queue %#x", hr)
	}
	opaque := &testProvider{accept: true}
	if a.DrainActions(opaque) != 1 || len(a.completed) != 1 {
		t.Fatal("opaque accepted action not pending")
	}
	sources, err := a.invocationSources(nil)
	if err != nil || len(sources) != 1 || sources[0].element == nil {
		t.Fatal("opaque source missing", err)
	}
	// Failed native delivery returns only opaque completions to the fallback
	// queue; journaled completions remain in their provider until acknowledged.
	a.retryInvocations(sources)
	sources[0].element.release()
	if len(a.completed) != 1 {
		t.Fatal("retry lost opaque completion")
	}
	if err := a.PublishInvocations(nil); err != nil {
		t.Fatal(err)
	}
	if len(a.completed) != 0 {
		t.Fatal("opaque completion duplicated")
	}
	app := fluidui.NewUI()
	if err := app.Add(&fluidui.Widget{ID: "button", Kind: fluidui.ButtonKind}); err != nil {
		t.Fatal(err)
	}
	nodes := app.AccessibilityTree()
	if err := a.Publish(nodes); err != nil {
		t.Fatal(err)
	}
	var publication fluidui.AccessibilityInvocationPublication
	if err := publication.Begin(app, a); err != nil {
		t.Fatal(err)
	}
	if hr := callCOM(a.native.elements[nodes[0].ID].address(invokeInterface), 3); hr != sOK {
		t.Fatalf("queue %#x", hr)
	}
	if a.DrainActions(app) != 1 || len(a.completed) != 0 {
		t.Fatal("journaled activation duplicated in fallback")
	}
	if err := fluidui.PublishAccessibilityInvocations(app, a); err != nil {
		t.Fatal(err)
	}
	if invocationCursor(a) != 1 {
		t.Fatal("journal delivery not acknowledged")
	}
	if err := fluidui.PublishAccessibilityInvocations(app, a); err != nil {
		t.Fatal(err)
	}
	if invocationCursor(a) != 1 {
		t.Fatal("cursor duplicated")
	}
}

func invocationCursor(a *Adapter) uint64 {
	_, sequence := a.AccessibilityInvocationCursor()
	return sequence
}
