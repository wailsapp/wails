//go:build windows && amd64

package windows

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
	"unsafe"
)

func TestNativeCollectionMetadataChanges(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	node := fluidui.AccessibilityNode{ID: 21, Role: fluidui.AccessibilityListItem, SetSize: 10000, PositionInSet: 1, Level: 1}
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	before, err := makeSnapshot([]fluidui.AccessibilityNode{node})
	if err != nil {
		t.Fatal(err)
	}
	node.SetSize, node.PositionInSet, node.Level = 20000, 2, 2
	after, err := makeSnapshot([]fluidui.AccessibilityNode{node})
	if err != nil {
		t.Fatal(err)
	}
	events := a.native.changes(before, after)
	properties := map[uint32]int{}
	for _, event := range events {
		properties[event.property]++
		event.element.release()
	}
	for _, id := range []uint32{30152, 30153, 30154} {
		if properties[id] != 1 {
			t.Fatalf("property %d event count %d", id, properties[id])
		}
	}
	if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[uint32]int32{30152: 2, 30153: 20000, 30154: 2} {
		var value variant
		if hr := callCOM(a.native.elements[node.ID].address(simpleInterface), 5, uintptr(id), uintptr(unsafe.Pointer(&value))); hr != sOK || value.kind != 3 || int32(value.data[0]) != want {
			t.Fatalf("property %d: hr=%x value=%+v", id, hr, value)
		}
	}
	if events := a.native.changes(after, after); len(events) != 0 {
		for _, event := range events {
			event.element.release()
		}
		t.Fatalf("unchanged metadata emitted %d events", len(events))
	}
}

func TestNativeMenuCheckRoles(t *testing.T) {
	a, _ := nativeTestAdapter(t)
	for _, role := range []fluidui.AccessibilityRole{fluidui.AccessibilityMenuItemCheckbox, fluidui.AccessibilityMenuItemRadio} {
		node := fluidui.AccessibilityNode{ID: 25, Role: role, Checked: fluidui.AccessibilityTrue, Actions: fluidui.AccessibilityActivate}
		if err := a.Publish([]fluidui.AccessibilityNode{node}); err != nil {
			t.Fatal(err)
		}
		for id, want := range map[uint32]int32{30003: 50011, 30086: 1} {
			var value variant
			if hr := callCOM(a.native.elements[node.ID].address(simpleInterface), 5, uintptr(id), uintptr(unsafe.Pointer(&value))); hr != sOK || value.kind != 3 || int32(value.data[0]) != want {
				t.Fatalf("%s property %d: hr=%x value=%+v", role, id, hr, value)
			}
		}
	}
}
