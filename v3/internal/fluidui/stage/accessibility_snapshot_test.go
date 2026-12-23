package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

type countedAccessibilityAdapter struct {
	nodes              []fluidui.AccessibilityNode
	captures, geometry int
	notices            []fluidui.AccessibilityAnnouncement
}

func (a *countedAccessibilityAdapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.captures++
	a.nodes = nodes
	return nil
}
func (*countedAccessibilityAdapter) DrainActions(fluidui.AccessibilityProvider) int { return 0 }
func (a *countedAccessibilityAdapter) RefreshGeometry() error                       { a.geometry++; return nil }
func (a *countedAccessibilityAdapter) PublishAnnouncements(n []fluidui.AccessibilityAnnouncement) error {
	a.notices = append(a.notices, n...)
	return nil
}

func TestAccessibilityOnDemandPublicationAndAdapterReplacement(t *testing.T) {
	view := fluidui.NewUI()
	adapter := &countedAccessibilityAdapter{}
	g := &Stage{UI: view, Accessibility: adapter, Width: 320, Height: 200, OnDemand: true, frameState: frameState{frameValid: true}}
	update := func() {
		t.Helper()
		if err := g.settleUpdate(); err != nil {
			t.Fatal(err)
		}
	}
	update()
	update()
	if adapter.captures != 1 || adapter.geometry != 1 {
		t.Fatal("idle tree rebuilt or geometry skipped")
	}
	view.Announce("Ready")
	update()
	update()
	if adapter.captures != 1 || len(adapter.notices) != 1 {
		t.Fatal("idle announcement handling")
	}
	replacement := &countedAccessibilityAdapter{}
	g.Accessibility = replacement
	update()
	if replacement.captures != 1 || len(replacement.notices) != 1 {
		t.Fatal("new adapter missed initial snapshot or announcement")
	}
	g.Invalidate()
	update()
	if replacement.captures != 2 {
		t.Fatal("explicit semantic invalidation ignored")
	}
	g.frameValid = true
	update()
	if replacement.captures != 2 {
		t.Fatal("settled update rebuilt snapshot")
	}
	g.OnDemand = false
	update()
	update()
	if replacement.captures != 4 {
		t.Fatal("continuous game was cached")
	}
}

func TestAccessibilityReuseRequiresOwnUIAndExplicitContract(t *testing.T) {
	view := fluidui.NewUI()
	g := &Stage{UI: view}
	if _, ok := g.AccessibilitySnapshotVersion(view); ok {
		t.Fatal("continuous game opted in")
	}
	g.OnDemand = true
	if _, ok := g.AccessibilitySnapshotVersion(fluidui.NewUI()); ok {
		t.Fatal("unrelated provider was cached")
	}
	if _, ok := g.AccessibilitySnapshotVersion(view); !ok {
		t.Fatal("on-demand game did not opt in")
	}
	before, _ := g.AccessibilitySnapshotVersion(view)
	g.Invalidate()
	if err := g.settleUpdate(); err != nil {
		t.Fatal(err)
	}
	if after, _ := g.AccessibilitySnapshotVersion(view); after == before {
		t.Fatal("version did not reflect invalidation without attached adapter")
	}
}
