package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"reflect"
	"testing"
)

func changesFor(before, after []fluidui.AccessibilityNode) (publicationChanges, bool) {
	old := make(map[fluidui.AccessibilityID]fluidui.AccessibilityNode)
	for _, node := range before {
		old[node.ID] = node
	}
	changes := publicationChanges{branches: make(map[fluidui.AccessibilityID]bool)}
	for i, node := range after {
		changes.add(old[node.ID], node, i >= len(before) || before[i].ID != node.ID)
	}
	hostChanged := len(before) != len(after)
	for _, node := range before {
		if _, present := changes.branches[node.ID]; !present {
			changes.remove(node)
			hostChanged = true
		}
	}
	return changes, hostChanged
}

func TestPublicationCoalescesBranchesAndRetainsUnchangedObjects(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{{ID: 1, Role: fluidui.AccessibilityGroup}, {ID: 2, Parent: 1, Role: fluidui.AccessibilityButton}, {ID: 3, Parent: 1, Role: fluidui.AccessibilityButton}, {ID: 4, Role: fluidui.AccessibilityGroup}}
	changes, host := changesFor(nil, nodes)
	if got := changes.layoutTargets(host); !reflect.DeepEqual(got, []fluidui.AccessibilityID{1, 4}) {
		t.Fatalf("new branches=%v", got)
	}
	changes, host = changesFor(nodes, nodes)
	if got := changes.layoutTargets(host); len(got) != 0 || len(changes.notices) != 0 {
		t.Fatalf("unchanged publication notified: %v %v", got, changes.notices)
	}
	for _, node := range nodes {
		if _, present := changes.branches[node.ID]; !present {
			t.Fatal("unchanged object would retire")
		}
	}
	changed := append([]fluidui.AccessibilityNode(nil), nodes...)
	changed[1].Bounds.W = 10
	changes, host = changesFor(nodes, changed)
	if got := changes.layoutTargets(host); !reflect.DeepEqual(got, []fluidui.AccessibilityID{2}) {
		t.Fatalf("independent child change=%v", got)
	}
	changes, host = changesFor(nodes, nil)
	if got := changes.layoutTargets(host); !reflect.DeepEqual(got, []fluidui.AccessibilityID{0}) {
		t.Fatalf("retired-only payload=%v", got)
	}
}

func TestPublicationPreservesFocusWithoutLosingNewModalContext(t *testing.T) {
	background := []fluidui.AccessibilityNode{{ID: 1, Role: fluidui.AccessibilityGroup}, {ID: 2, Parent: 1, Role: fluidui.AccessibilityButton, Focused: true, Actions: fluidui.AccessibilityFocus}}
	modal := []fluidui.AccessibilityNode{{ID: 3, Role: fluidui.AccessibilityDialog, Modal: true}, {ID: 4, Parent: 3, Role: fluidui.AccessibilityButton, Focused: true, Actions: fluidui.AccessibilityFocus}}
	for _, tc := range []struct {
		name          string
		before, after []fluidui.AccessibilityNode
		want          fluidui.AccessibilityID
	}{
		{"open", background, modal, 3}, {"dismiss", modal, background, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			changes, host := changesFor(tc.before, tc.after)
			if got := changes.layoutTargets(host); !reflect.DeepEqual(got, []fluidui.AccessibilityID{tc.want}) {
				t.Fatalf("targets=%v", got)
			}
		})
	}
	list := []fluidui.AccessibilityNode{{ID: 10, Role: fluidui.AccessibilityList}, {ID: 11, Parent: 10, Role: fluidui.AccessibilityListItem, Focused: true, Actions: fluidui.AccessibilityFocus}}
	next := []fluidui.AccessibilityNode{list[0], {ID: 12, Parent: 10, Role: fluidui.AccessibilityListItem}, {ID: 13, Parent: 10, Role: fluidui.AccessibilityListItem, Focused: true, Actions: fluidui.AccessibilityFocus}}
	changes, host := changesFor(list, next)
	if got := changes.layoutTargets(host); !reflect.DeepEqual(got, []fluidui.AccessibilityID{13}) {
		t.Fatalf("virtual navigation payload=%v", got)
	}
	next[2].Disabled = true
	changes, host = changesFor(list, next)
	if got := changes.layoutTargets(host); reflect.DeepEqual(got, []fluidui.AccessibilityID{13}) {
		t.Fatal("disabled node preferred for focus")
	}
}

func TestFocusOnlyChangeDoesNotInventLayoutNotification(t *testing.T) {
	before := []fluidui.AccessibilityNode{{ID: 1, Role: fluidui.AccessibilityButton, Actions: fluidui.AccessibilityFocus}}
	after := append([]fluidui.AccessibilityNode(nil), before...)
	after[0].Focused = true
	changes, host := changesFor(before, after)
	if got := changes.layoutTargets(host); len(got) != 0 {
		t.Fatalf("focus-only layout=%v", got)
	}
	if !reflect.DeepEqual(changes.notices, []elementNotice{{1, "AXFocusedUIElementChanged"}}) {
		t.Fatalf("focus notice=%v", changes.notices)
	}
}

func TestPublicationChoosesFirstEligibleKeyboardFocus(t *testing.T) {
	nodes := []fluidui.AccessibilityNode{
		{ID: 1, Role: fluidui.AccessibilityButton, Focused: true, Disabled: true, Actions: fluidui.AccessibilityFocus},
		{ID: 2, Role: fluidui.AccessibilityButton, Focused: true},
		{ID: 3, Role: fluidui.AccessibilityButton, Focused: true, Actions: fluidui.AccessibilityFocus},
		{ID: 4, Role: fluidui.AccessibilityButton, Focused: true, Actions: fluidui.AccessibilityFocus},
	}
	changes, _ := changesFor(nil, nodes)
	if changes.focused != 3 {
		t.Fatalf("native focus lost first eligible node: %d", changes.focused)
	}
}
