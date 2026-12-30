//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSelectedRowsNotificationTargetsLiveContainer(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	list := objc.Send[objc.ID](objc.ID(objc.GetClass("NSObject")), sel("new"))
	defer objc.Send[struct{}](list, sel("release"))
	row := objc.Send[objc.ID](objc.ID(objc.GetClass("NSObject")), sel("new"))
	defer objc.Send[struct{}](row, sel("release"))
	adapter := nativeAdapter{order: []fluidui.AccessibilityID{1, 2, 3}, elements: map[fluidui.AccessibilityID]*element{
		1: {object: list, node: fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityList}},
		2: {object: row, node: fluidui.AccessibilityNode{ID: 2, Parent: 1, Role: fluidui.AccessibilityListItem}},
	}}
	original := postNotification
	defer func() { postNotification = original }()
	calls := 0
	postNotification = func(target, name objc.ID) {
		calls++
		if target != list || objc.Send[string](name, sel("UTF8String")) != "AXSelectedRowsChanged" {
			t.Fatal("selection notice did not target owning live list")
		}
	}
	adapter.postSelectedRows(map[fluidui.AccessibilityID]bool{1: true, 2: true, 3: true})
	if calls != 1 {
		t.Fatalf("notifications=%d want1", calls)
	}
	adapter.postSelectedRows(nil)
	if calls != 1 {
		t.Fatal("unchanged selection notified")
	}
}
