package stage

import (
	"errors"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

type announcementAdapter struct {
	countedAccessibilityAdapter
	cursor fluidui.AccessibilityAnnouncementCursor
	order  []string
	fail   bool
}

func (a *announcementAdapter) Publish(nodes []fluidui.AccessibilityNode) error {
	a.order = append(a.order, "snapshot")
	return a.countedAccessibilityAdapter.Publish(nodes)
}
func (a *announcementAdapter) PublishAnnouncements(items []fluidui.AccessibilityAnnouncement) error {
	if a.fail {
		return errors.New("delivery failed")
	}
	for _, n := range items {
		if !a.cursor.Contains(n) {
			a.cursor.Acknowledge(n)
			a.notices = append(a.notices, n)
			a.order = append(a.order, n.Text)
		}
	}
	return nil
}
func TestAnnouncementProducerSwapPreservesFinalNoticeAndHistory(t *testing.T) {
	first, next := fluidui.NewUI(), fluidui.NewUI()
	for range 9 {
		first.Announce("Old history")
	}
	next.Announce("New ready")
	adapter := &announcementAdapter{}
	game := &Stage{UI: first, Accessibility: adapter, OnDemand: true}
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	if len(adapter.notices) != 9 {
		t.Fatal("pre-attachment notices lost")
	}
	first.Announce("Old final")
	game.UI = next
	adapter.fail = true
	if err := game.publishAccessibility(); err == nil {
		t.Fatal("native delivery failure ignored")
	}
	if game.accessibilityPublication.view != first {
		t.Fatal("old producer retired before final notice delivery")
	}
	adapter.fail = false
	adapter.order = nil
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(adapter.order, []string{"Old final", "snapshot", "New ready"}) {
		t.Fatal(adapter.order)
	}
	first.Announce("Returned")
	game.UI = first
	adapter.order = nil
	if err := game.publishAccessibility(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(adapter.order, []string{"snapshot", "Returned"}) {
		t.Fatal("history replayed", adapter.order)
	}
	game.Close()
}
