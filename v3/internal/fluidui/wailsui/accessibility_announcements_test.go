//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server && !gpuview)

package wailsui

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

type announcementBridge struct {
	countedBridge
	cursor fluidui.AccessibilityAnnouncementCursor
	order  []string
	fail   bool
}

func (a *announcementBridge) Publish(nodes []fluidui.AccessibilityNode) error {
	a.order = append(a.order, "snapshot")
	return a.countedBridge.Publish(nodes)
}
func (a *announcementBridge) PublishAnnouncements(items []fluidui.AccessibilityAnnouncement) error {
	if a.fail {
		return errors.New("delivery failed")
	}
	for _, n := range items {
		if !a.cursor.Contains(n) {
			a.cursor.Acknowledge(n)
			a.order = append(a.order, n.Text)
		}
	}
	return nil
}
func TestAnnouncementsFlushEntryProducerBeforeSnapshotReplacement(t *testing.T) {
	first, next := fluidui.NewUI(), fluidui.NewUI()
	for range 9 {
		first.Announce("Old history")
	}
	next.Announce("New ready")
	bridge := &announcementBridge{}
	game := &invocationUpdateGame{snapshotGame: snapshotGame{reusable: true}}
	host := &accessibleGame{Game: game, provider: first, bridge: bridge, dispatch: func(f func()) { f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if len(bridge.order) != 10 {
		t.Fatal("preattachment messages lost", bridge.order)
	}
	game.update = func() { first.Announce("Old final"); host.provider = next; game.update = nil }
	bridge.fail = true
	if err := host.Update(); err == nil {
		t.Fatal("delivery failure ignored")
	}
	if host.publishedProvider != first {
		t.Fatal("old producer retired early")
	}
	bridge.fail = false
	bridge.order = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bridge.order, []string{"Old final", "snapshot", "New ready"}) {
		t.Fatal(bridge.order)
	}
	first.Announce("Returned")
	host.provider = first
	bridge.order = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bridge.order, []string{"snapshot", "Returned"}) {
		t.Fatal("history replayed", bridge.order)
	}
	if err := host.closeAccessibility(func() error { return nil }); err != nil || host.publishedProvider != nil {
		t.Fatal("closed host retained producer")
	}
}

// Providers are UI-owned even when the dispatcher switches to a native actor.
type confinedAnnouncementProvider struct {
	*fluidui.UI
	native *bool
	t      *testing.T
}

func (p *confinedAnnouncementProvider) AccessibilityAnnouncementSourceID() uint64 {
	if *p.native {
		p.t.Fatal("source identity read during native dispatch")
	}
	return p.UI.AccessibilityAnnouncementSourceID()
}
func (p *confinedAnnouncementProvider) AccessibilityAnnouncements(after uint64) []fluidui.AccessibilityAnnouncement {
	if *p.native {
		p.t.Fatal("announcement journal read during native dispatch")
	}
	return p.UI.AccessibilityAnnouncements(after)
}
func TestAnnouncementReplacementReadsOnlyBeforeNativeDispatch(t *testing.T) {
	native := false
	first := &confinedAnnouncementProvider{UI: fluidui.NewUI(), native: &native, t: t}
	next := &confinedAnnouncementProvider{UI: fluidui.NewUI(), native: &native, t: t}
	first.Announce("Initial")
	bridge := &announcementBridge{}
	game := &snapshotGame{reusable: true}
	host := &accessibleGame{Game: game, provider: first, bridge: bridge, dispatch: func(f func()) { native = true; defer func() { native = false }(); f() }}
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	first.Announce("Final")
	next.Announce("Ready")
	host.provider = next
	bridge.order = nil
	if err := host.Update(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(bridge.order, []string{"Final", "snapshot", "Ready"}) {
		t.Fatal(bridge.order)
	}
}
