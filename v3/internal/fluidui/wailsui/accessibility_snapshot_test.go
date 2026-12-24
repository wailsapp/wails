//go:build (windows && !server) || (darwin && !ios) || (linux && (cgo || purego || fluidui) && !gtk3 && !android && !server)

package wailsui

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

type snapshotGame struct {
	gpu.Game
	version  uint64
	reusable bool
}

func (*snapshotGame) Update() error { return nil }
func (g *snapshotGame) Invalidate() { g.version++ }
func (g *snapshotGame) AccessibilitySnapshotVersion(fluidui.AccessibilityProvider) (uint64, bool) {
	return g.version, g.reusable
}

type countedProvider struct {
	*fluidui.UI
	captures int
}

func (p *countedProvider) AccessibilityTree() []fluidui.AccessibilityNode {
	p.captures++
	return p.UI.AccessibilityTree()
}

type countedBridge struct {
	publications, geometry, actions int
	announcements                   []fluidui.AccessibilityAnnouncement
	err, errorGeometry              error
}

func (b *countedBridge) DrainActions(fluidui.AccessibilityProvider) int {
	n := b.actions
	b.actions = 0
	return n
}
func (b *countedBridge) Publish([]fluidui.AccessibilityNode) error { b.publications++; return b.err }
func (b *countedBridge) RefreshGeometry() error                    { b.geometry++; return b.errorGeometry }
func (b *countedBridge) PublishAnnouncements(notices []fluidui.AccessibilityAnnouncement) error {
	b.announcements = append(b.announcements, notices...)
	return nil
}

func TestAccessibilityIdleSnapshotsRetainGeometryActionsAndAnnouncements(t *testing.T) {
	provider := &countedProvider{UI: fluidui.NewUI()}
	bridge := &countedBridge{}
	game := &snapshotGame{reusable: true}
	dispatches := 0
	host := &accessibleGame{Game: game, provider: provider, bridge: bridge, dispatch: func(f func()) { dispatches++; f() }}
	update := func() {
		t.Helper()
		if err := host.Update(); err != nil {
			t.Fatal(err)
		}
	}
	update()
	for range 4 {
		update()
	}
	if provider.captures != 1 || bridge.publications != 1 || bridge.geometry != 4 || dispatches != 5 {
		t.Fatalf("idle captures=%d publishes=%d geometry=%d dispatches=%d", provider.captures, bridge.publications, bridge.geometry, dispatches)
	}
	provider.Announce("Saved")
	update()
	update()
	if len(bridge.announcements) != 1 || bridge.announcements[0].Text != "Saved" || provider.captures != 1 {
		t.Fatal("idle announcement missed, repeated, or rebuilt tree")
	}
	bridge.actions = 1
	update()
	if provider.captures != 2 || bridge.publications != 2 {
		t.Fatal("native action failed to invalidate snapshot")
	}
	// A new revision must retry after a failed native publication.
	game.Invalidate()
	bridge.err = errors.New("publication failed")
	if err := host.Update(); !errors.Is(err, bridge.err) {
		t.Fatal("lost publication error")
	}
	bridge.err = nil
	update()
	if provider.captures != 4 || bridge.publications != 4 {
		t.Fatal("failed snapshot was incorrectly acknowledged")
	}
	game.reusable = false
	update()
	update()
	if provider.captures != 6 {
		t.Fatal("continuous provider incorrectly reused")
	}
	game.reusable = true
	bridge.errorGeometry = errors.New("geometry failed")
	if err := host.Update(); !errors.Is(err, bridge.errorGeometry) {
		t.Fatal("lost native geometry error")
	}
}

func TestAccessibilitySnapshotContractSurvivesHostWrappers(t *testing.T) {
	game := &snapshotGame{version: 9, reusable: true}
	wrappers := &webviewGame{Game: &accessibleGame{Game: game}}
	if version, ok := wrappers.AccessibilitySnapshotVersion(fluidui.NewUI()); !ok || version != 9 {
		t.Fatal("host dropped semantic version contract")
	}
	wrappers.Invalidate()
	if game.version != 10 {
		t.Fatal("host dropped invalidation after native action")
	}
	if _, ok := accessibilitySnapshotVersion(presentationGame{}, fluidui.NewUI()); ok {
		t.Fatal("plain game incorrectly opted in")
	}
}

func TestHostReusesClearedAccessibilityStorage(t *testing.T) {
	ui := fluidui.NewUI()
	if err := ui.Add(&fluidui.Widget{ID: "button", Kind: fluidui.ButtonKind, Text: "Open", Bounds: fluidui.Rect{W: 80, H: 30}}); err != nil {
		t.Fatal(err)
	}
	first := ui.AccessibilityTree()
	bridge := &countedBridge{}
	h := &accessibleGame{Game: &snapshotGame{}, provider: ui, bridge: bridge, dispatch: func(f func()) { f() }}
	if err := h.Update(); err != nil {
		t.Fatal(err)
	}
	if cap(h.snapshot) == 0 || len(first) != 1 {
		t.Fatal("missing snapshot")
	}
	item := &h.snapshot[:1][0]
	if item.ID != 0 || item.Name != "" {
		t.Fatal("retained node after publication")
	}
	bridge.err = errors.New("publish failed")
	if err := h.Update(); err != bridge.err {
		t.Fatal(err)
	}
	if cap(h.snapshot) == 0 || item != &h.snapshot[:1][0] || item.ID != 0 || item.Name != "" {
		t.Fatal("did not reuse and clear storage on error")
	}
	if first[0].ID == 0 || first[0].Name != "Open" {
		t.Fatal("changed a caller's snapshot")
	}
}
