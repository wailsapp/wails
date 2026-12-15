//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

type invocationBridge struct {
	countedBridge
	order     []string
	completed []fluidui.AccessibilityInvocation
	cursor    uint64
	source    uint64
	failure   error
}

func (b *invocationBridge) PublishInvocations(events []fluidui.AccessibilityInvocation) error {
	if b.failure != nil {
		return b.failure
	}
	for _, event := range events {
		b.order = append(b.order, "complete")
		b.completed = append(b.completed, event)
		b.cursor = event.Sequence
	}
	return nil
}
func (b *invocationBridge) AccessibilityInvocationCursor() (uint64, uint64) {
	return b.source, b.cursor
}
func (b *invocationBridge) BindAccessibilityInvocations(source, sequence uint64) error {
	b.source, b.cursor = source, sequence
	return nil
}
func (b *invocationBridge) Publish(nodes []fluidui.AccessibilityNode) error {
	b.order = append(b.order, "snapshot")
	return b.countedBridge.Publish(nodes)
}
func TestAccessibilityInvocationsBeforeReplacementAndOnIdle(t *testing.T) {
	model := fluidui.NewUI()
	button := &fluidui.Widget{ID: "run", Kind: fluidui.ButtonKind}
	if err := model.Add(button); err != nil {
		t.Fatal(err)
	}
	id := model.AccessibilityTree()[0].ID
	bridge := &invocationBridge{}
	game := &snapshotGame{reusable: true}
	host := &accessibleGame{Game: game, provider: model, bridge: bridge, dispatch: func(f func()) { f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	// Stateless completion must reach the sink even when no tree is rebuilt.
	if !model.PerformAccessibilityAction(id, fluidui.AccessibilityActivate) {
		t.Fatal("invoke rejected")
	}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 1 || bridge.publications != 1 {
		t.Fatal("idle invocation missed or rebuilt snapshot")
	}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 1 {
		t.Fatal("idle invocation duplicated")
	}
	button.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			_ = model.Remove(button.ID)
		}
	}
	if !model.PerformAccessibilityAction(id, fluidui.AccessibilityActivate) {
		t.Fatal("remove rejected")
	}
	game.Invalidate()
	bridge.failure = errors.New("native failure")
	if err := host.Update(); !errors.Is(err, bridge.failure) {
		t.Fatal("completion failure lost")
	}
	if bridge.publications != 1 {
		t.Fatal("replacement retired source despite completion failure")
	}
	bridge.failure = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.order) != 4 || bridge.order[2] != "complete" || bridge.order[3] != "snapshot" || bridge.completed[1].ID != id {
		t.Fatalf("removed source ordering: %v", bridge.order)
	}
}

type invocationUpdateGame struct {
	snapshotGame
	update func()
}

func (g *invocationUpdateGame) Update() error {
	if g.update != nil {
		g.update()
	}
	return nil
}
func TestAccessibilityInvocationProviderSwapDuringUpdate(t *testing.T) {
	old, next := fluidui.NewUI(), fluidui.NewUI()
	button := &fluidui.Widget{ID: "old", Kind: fluidui.ButtonKind}
	if err := old.Add(button); err != nil {
		t.Fatal(err)
	}
	if err := next.Add(&fluidui.Widget{ID: "new", Kind: fluidui.ButtonKind}); err != nil {
		t.Fatal(err)
	}
	oldID, newID := old.AccessibilityTree()[0].ID, next.AccessibilityTree()[0].ID
	old.Announce("Before attachment")
	next.Announce("Replacement ready")
	bridge := &invocationBridge{}
	game := &invocationUpdateGame{snapshotGame: snapshotGame{reusable: true}}
	host := &accessibleGame{Game: game, provider: old, bridge: bridge, dispatch: func(f func()) { f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	button.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			_ = old.Remove(button.ID)
			host.provider = next
		}
	}
	game.update = func() { old.PerformAccessibilityAction(oldID, fluidui.AccessibilityActivate); game.update = nil }
	bridge.failure = errors.New("old producer publication failed")
	if err := host.Update(); !errors.Is(err, bridge.failure) {
		t.Fatal("old completion failure lost", err)
	}
	bridge.failure = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.announcements) != 2 || bridge.announcements[0].Text != "Before attachment" || bridge.announcements[1].Text != "Replacement ready" {
		t.Fatal("source binding suppressed announcements", bridge.announcements)
	}
	if bridge.publications != 2 || len(bridge.completed) != 1 || bridge.completed[0].ID != oldID || bridge.order[len(bridge.order)-2] != "complete" {
		t.Fatal("entry producer completion lost", bridge.completed, bridge.order)
	}
	game.update = func() { next.PerformAccessibilityAction(newID, fluidui.AccessibilityActivate); game.update = nil }
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 2 || bridge.completed[1].ID != newID || bridge.completed[1].Sequence != 1 {
		t.Fatal("new producer inherited old cursor", bridge.completed)
	}
}

func TestAccessibilityCloseDropsPendingInvocationProducer(t *testing.T) {
	model := fluidui.NewUI()
	bridge := &invocationBridge{}
	host := &accessibleGame{provider: model, bridge: bridge}
	if err := host.invocations.Begin(model, bridge); err != nil {
		t.Fatal(err)
	}
	host.provider = fluidui.NewUI()
	closed := false
	failure := errors.New("close failure")
	err := host.closeAccessibility(func() error { closed = true; return failure })
	if !closed || !errors.Is(err, failure) {
		t.Fatal("native close outcome lost")
	}
	if host.invocations != (fluidui.AccessibilityInvocationPublication{}) || len(bridge.completed) != 0 {
		t.Fatal("close retained pending producer or published events")
	}
}

type confinedInvocationProvider struct {
	*fluidui.UI
	native *bool
	t      *testing.T
}

func (p *confinedInvocationProvider) AccessibilityInvocationSourceID() uint64 {
	if *p.native {
		p.t.Fatal("invocation source identity read on native actor")
	}
	return p.UI.AccessibilityInvocationSourceID()
}
func (p *confinedInvocationProvider) AccessibilityInvocations(after uint64) []fluidui.AccessibilityInvocation {
	if *p.native {
		p.t.Fatal("invocation journal read on native actor")
	}
	return p.UI.AccessibilityInvocations(after)
}

type confinedInvocationBridge struct {
	invocationBridge
	native *bool
	t      *testing.T
}

func (b *confinedInvocationBridge) AccessibilityInvocationCursor() (uint64, uint64) {
	if !*b.native {
		b.t.Fatal("native cursor queried outside dispatcher")
	}
	return b.invocationBridge.AccessibilityInvocationCursor()
}
func (b *confinedInvocationBridge) BindAccessibilityInvocations(source, sequence uint64) error {
	if !*b.native {
		b.t.Fatal("native stream bound outside dispatcher")
	}
	return b.invocationBridge.BindAccessibilityInvocations(source, sequence)
}
func (b *confinedInvocationBridge) PublishInvocations(events []fluidui.AccessibilityInvocation) error {
	if !*b.native {
		b.t.Fatal("native invocation delivered outside dispatcher")
	}
	return b.invocationBridge.PublishInvocations(events)
}
func TestInvocationPublicationConfinesBothActorsAcrossRetryAndSwap(t *testing.T) {
	native := false
	first := &confinedInvocationProvider{UI: fluidui.NewUI(), native: &native, t: t}
	next := &confinedInvocationProvider{UI: fluidui.NewUI(), native: &native, t: t}
	button := &fluidui.Widget{ID: "first", Kind: fluidui.ButtonKind}
	other := &fluidui.Widget{ID: "next", Kind: fluidui.ButtonKind}
	if err := first.Add(button); err != nil {
		t.Fatal(err)
	}
	if err := next.Add(other); err != nil {
		t.Fatal(err)
	}
	id, nextID := first.AccessibilityTree()[0].ID, next.AccessibilityTree()[0].ID
	for range 9 {
		first.PerformAccessibilityAction(id, fluidui.AccessibilityActivate)
	}
	next.PerformAccessibilityAction(nextID, fluidui.AccessibilityActivate)
	bridge := &confinedInvocationBridge{native: &native, t: t}
	game := &invocationUpdateGame{snapshotGame: snapshotGame{reusable: true}}
	host := &accessibleGame{Game: game, provider: first, bridge: bridge, dispatch: func(f func()) { native = true; defer func() { native = false }(); f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 0 {
		t.Fatal("initial history replayed")
	}
	button.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			_ = first.Remove(button.ID)
			host.provider = next
		}
	}
	game.update = func() { first.PerformAccessibilityAction(id, fluidui.AccessibilityActivate); game.update = nil }
	bridge.failure = errors.New("native retry")
	if err := host.Update(); !errors.Is(err, bridge.failure) {
		t.Fatal("delivery error lost", err)
	}
	bridge.failure = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 1 || bridge.completed[0].ID != id || bridge.completed[0].Sequence != 10 {
		t.Fatal("old final invocation lost", bridge.completed)
	}
	game.update = func() { next.PerformAccessibilityAction(nextID, fluidui.AccessibilityActivate); game.update = nil }
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 2 || bridge.completed[1].ID != nextID || bridge.completed[1].Sequence != 2 {
		t.Fatal("new source invocation lost", bridge.completed)
	}
	host.provider = first
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.completed) != 2 {
		t.Fatal("returned history replayed")
	}
}

type unconsumedInvocationProvider struct {
	*fluidui.UI
	t *testing.T
}

func (p *unconsumedInvocationProvider) AccessibilityInvocations(uint64) []fluidui.AccessibilityInvocation {
	p.t.Fatal("unused invocation journal captured")
	return nil
}
func TestNonInvocationAdapterKeepsSingleNativeDispatch(t *testing.T) {
	provider := &unconsumedInvocationProvider{UI: fluidui.NewUI(), t: t}
	bridge := &countedBridge{}
	dispatches := 0
	host := &accessibleGame{Game: &snapshotGame{reusable: true}, provider: provider, bridge: bridge, dispatch: func(f func()) { dispatches++; f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if dispatches != 1 {
		t.Fatal("unused invocation stream added dispatches", dispatches)
	}
}
