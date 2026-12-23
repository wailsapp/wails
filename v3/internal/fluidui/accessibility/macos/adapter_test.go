package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"reflect"
	"sync"
	"testing"
)

type recorder struct {
	calls  []request
	accept bool
	during func()
}

func (r *recorder) AccessibilityTree() []fluidui.AccessibilityNode { return nil }
func (r *recorder) PerformAccessibilityAction(id fluidui.AccessibilityID, action fluidui.AccessibilityAction) bool {
	r.calls = append(r.calls, request{id: id, action: action})
	if r.during != nil {
		r.during()
	}
	return r.accept
}

func TestBoundedActionsAndReentrancy(t *testing.T) {
	a := &Adapter{pending: make(chan request, 2)}
	if !a.enqueue(1, fluidui.AccessibilityActivate) || !a.enqueue(2, fluidui.AccessibilityFocus) || a.enqueue(3, fluidui.AccessibilityActivate) {
		t.Fatal("bounded queue contract")
	}
	r := &recorder{accept: true, during: func() { a.enqueue(9, fluidui.AccessibilityActivate) }}
	if a.DrainActions(r) != 2 || len(a.pending) != 2 {
		t.Fatal("drain consumed newly enqueued work")
	}
	if !reflect.DeepEqual(r.calls, []request{{id: 1, action: fluidui.AccessibilityActivate}, {id: 2, action: fluidui.AccessibilityFocus}}) {
		t.Fatal("queue order changed")
	}
	a.closed.Store(true)
	if a.enqueue(3, fluidui.AccessibilityActivate) || a.DrainActions(r) != 0 || len(r.calls) != 2 {
		t.Fatal("closed adapter dispatched work")
	}
}

func TestConcurrentCallbacks(t *testing.T) {
	a := &Adapter{pending: make(chan request, 128)}
	var workers sync.WaitGroup
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := 0; j < 100; j++ {
				a.enqueue(1, fluidui.AccessibilityActivate)
			}
		}()
	}
	workers.Wait()
	r := &recorder{accept: false}
	if a.DrainActions(r) != 0 || len(r.calls) != 128 {
		t.Fatal("queue lost capacity or accepted rejected actions")
	}
}

func TestSnapshotValidation(t *testing.T) {
	base := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityButton, Bounds: fluidui.Rect{W: 20, H: 20}}
	cases := []struct {
		name  string
		nodes []fluidui.AccessibilityNode
	}{
		{"zero ID", []fluidui.AccessibilityNode{{Role: fluidui.AccessibilityButton}}},
		{"duplicate", []fluidui.AccessibilityNode{base, base}},
		{"missing parent", []fluidui.AccessibilityNode{{ID: 2, Parent: 3, Role: fluidui.AccessibilityButton}}},
		{"self parent", []fluidui.AccessibilityNode{{ID: 2, Parent: 2, Role: fluidui.AccessibilityButton}}},
		{"unsupported", []fluidui.AccessibilityNode{{ID: 2, Role: "unknown"}}},
		{"nan bounds", []fluidui.AccessibilityNode{{ID: 2, Role: fluidui.AccessibilityButton, Bounds: fluidui.Rect{X: math.NaN()}}}},
		{"negative size", []fluidui.AccessibilityNode{{ID: 2, Role: fluidui.AccessibilityButton, Bounds: fluidui.Rect{W: -1}}}},
		{"nan visible bounds", []fluidui.AccessibilityNode{{ID: 2, Role: fluidui.AccessibilityButton, VisibleBounds: fluidui.Rect{X: math.NaN()}}}},
		{"negative visible size", []fluidui.AccessibilityNode{{ID: 2, Role: fluidui.AccessibilityButton, VisibleBounds: fluidui.Rect{H: -1}}}},
		{"nan range", []fluidui.AccessibilityNode{{ID: 2, Role: fluidui.AccessibilitySlider, Range: &fluidui.AccessibilityRange{Max: 1, Value: math.NaN()}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if validateSnapshot(tc.nodes) == nil {
				t.Fatal("invalid snapshot accepted")
			}
		})
	}
	if err := validateSnapshot([]fluidui.AccessibilityNode{base, {ID: 2, Parent: 1, Role: fluidui.AccessibilityText}}); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyChangedNotifications(t *testing.T) {
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilitySlider, Range: &fluidui.AccessibilityRange{Max: 100, Value: 50}}
	after := before
	r := *before.Range
	after.Range = &r
	if len(notificationNames(before, after)) != 0 {
		t.Fatal("identical snapshot announced")
	}
	after.Range.Value = 55
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXValueChanged"}) {
		t.Fatalf("value notices: %v", got)
	}
	after = before
	after.VisibleBounds = fluidui.Rect{W: 10, H: 10}
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXLayoutChanged"}) {
		t.Fatalf("clip change notices: %v", got)
	}
	after = before
	after.Focused = true
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXFocusedUIElementChanged"}) {
		t.Fatalf("focus notices: %v", got)
	}
	after = before
	after.Busy = true
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXValueChanged"}) {
		t.Fatalf("busy notices: %v", got)
	}
}

func TestFormattedValueNotifications(t *testing.T) {
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilitySlider, Range: &fluidui.AccessibilityRange{Max: 100, Value: 50}, ValueText: "50 percent"}
	for _, value := range []string{"50 Prozent", "", "50 percent"} {
		after := before
		after.ValueText = value
		got := notificationNames(before, after)
		if value == before.ValueText {
			if len(got) != 0 {
				t.Fatalf("unchanged text announced: %v", got)
			}
		} else if !reflect.DeepEqual(got, []string{"AXValueChanged"}) {
			t.Fatalf("text-only value notices: %v", got)
		}
	}
}

func TestDisclosureNotifications(t *testing.T) {
	before := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityButton, Expanded: fluidui.AccessibilityFalse}
	after := before
	if nativeRole(before) != "AXDisclosureTriangle" || len(notificationNames(before, after)) != 0 {
		t.Fatal("initial disclosure mapping")
	}
	after.Expanded = fluidui.AccessibilityTrue
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXValueChanged"}) {
		t.Fatalf("expansion notices: %v", got)
	}
	after.Expanded = ""
	if nativeRole(after) != "AXButton" {
		t.Fatal("ordinary role not restored")
	}
	if got := notificationNames(before, after); !reflect.DeepEqual(got, []string{"AXLayoutChanged", "AXValueChanged"}) {
		t.Fatalf("removed disclosure notices: %v", got)
	}
}

func TestMenuCheckRolesRetainNativeMenuSemantics(t *testing.T) {
	for _, role := range []fluidui.AccessibilityRole{fluidui.AccessibilityMenuItemCheckbox, fluidui.AccessibilityMenuItemRadio} {
		if got := nativeRole(fluidui.AccessibilityNode{Role: role}); got != "AXMenuItem" {
			t.Fatalf("%s maps to %q", role, got)
		}
	}
}
