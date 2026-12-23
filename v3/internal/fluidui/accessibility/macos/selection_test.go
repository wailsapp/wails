package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func TestLogicalRowCountNotificationWithoutRealizedChanges(t *testing.T) {
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityList, SetSize: 10000}
	after := before
	after.SetSize = 9999
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXRowCountChanged"}) {
		t.Fatalf("count-only change: %v", got)
	}
	before.RowCount = 10000
	after.RowCount = 10000
	if got := notificationNames(before, after); len(got) != 0 {
		t.Fatalf("unchanged published count: %v", got)
	}
	for _, role := range []fluidui.AccessibilityRole{fluidui.AccessibilityTable, fluidui.AccessibilityGrid, fluidui.AccessibilityTree} {
		before = fluidui.AccessibilityNode{ID: 1, Role: role, RowCount: 10}
		after = before
		after.RowCount = 9
		if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXRowCountChanged"}) {
			t.Fatalf("%s count: %v", role, got)
		}
	}
}

func TestRowSelectionInvalidatesOwningContainers(t *testing.T) {
	row := fluidui.AccessibilityNode{ID: 2, Parent: 1, Role: fluidui.AccessibilityListItem, Selected: fluidui.AccessibilityTrue}
	clear := row
	clear.Selected = fluidui.AccessibilityFalse
	moved := row
	moved.Parent = 3
	changedRole := row
	changedRole.Role = fluidui.AccessibilityGroup
	for _, tc := range []struct {
		name          string
		before, after fluidui.AccessibilityNode
		want          [2]fluidui.AccessibilityID
	}{
		{"select", clear, row, [2]fluidui.AccessibilityID{0, 1}},
		{"deselect", row, clear, [2]fluidui.AccessibilityID{1, 0}},
		{"unchanged", row, row, [2]fluidui.AccessibilityID{}},
		{"move selected", row, moved, [2]fluidui.AccessibilityID{1, 3}},
		{"remove selected", row, fluidui.AccessibilityNode{}, [2]fluidui.AccessibilityID{1, 0}},
		{"new selected", fluidui.AccessibilityNode{}, row, [2]fluidui.AccessibilityID{0, 1}},
		{"role removed", row, changedRole, [2]fluidui.AccessibilityID{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := rowSelectionParents(tc.before, tc.after); got != tc.want {
				t.Fatalf("parents=%v want%v", got, tc.want)
			}
		})
	}
	if got := notificationNames(clear, row); len(got) != 0 {
		t.Fatalf("row selection incorrectly notified the row itself: %v", got)
	}
	before := fluidui.AccessibilityNode{ID: 9, Role: fluidui.AccessibilityTab, Selected: fluidui.AccessibilityFalse}
	after := before
	after.Selected = fluidui.AccessibilityTrue
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXSelectedChildrenChanged"}) {
		t.Fatalf("non-row selection changed: %v", got)
	}
}
