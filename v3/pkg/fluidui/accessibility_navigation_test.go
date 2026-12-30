package fluidui

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Use the public constructors: their retained leaves, callbacks and keyboard
// policies are the contract, rather than a hand-built role-switch fixture.
func navigationFixture(t *testing.T, kind Kind, multiple bool) (*UI, *Widget, *[]string) {
	t.Helper()
	var calls []string
	var root Element
	switch kind {
	case BreadcrumbKind:
		root = idNewBreadcrumb("nav", BreadcrumbProps{Items: []BreadcrumbItem{{Value: "a", Text: "Home"}, {Value: "b", Text: "Workspace"}, {Value: "c", Text: "Current", Current: true}}, OnNavigate: func(value string) { calls = append(calls, value) }})
	case PaginationKind:
		root = idNewPagination("nav", PaginationProps{Pages: 3, Page: 1, OnChange: func(value int) { calls = append(calls, strconv.Itoa(value)) }})
	case ToggleGroupKind:
		root = idNewToggleGroup("nav", ToggleGroupProps{Options: []Choice{{Value: "a", Text: "Bold"}, {Value: "b", Text: "Italic"}, {Value: "c", Text: "Underline", Disabled: true}}, Values: []string{"a"}, Multiple: multiple, OnChange: func(value []string) { calls = append(calls, strings.Join(value, ",")) }})
	}
	ui := NewUI()
	r, err := newTestRenderer(360, 160, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	ui.MeasureWidget = r.MeasureWidget
	if err := ui.AddTree(idFlexColumn("container", root, idButton("after", "After"))); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 360, 160)
	return ui, root.Widget, &calls
}

func navigationTarget(kind Kind) string {
	if kind == PaginationKind {
		return "nav::2"
	}
	return "nav::b"
}

func TestAccessibilityNavigationConstructors(t *testing.T) {
	for _, kind := range []Kind{BreadcrumbKind, PaginationKind, ToggleGroupKind} {
		t.Run(string(kind), func(t *testing.T) {
			ui, _, calls := navigationFixture(t, kind, false)
			target := navigationTarget(kind)
			n := accessibleNode(t, ui, target)
			wantRole, wantName := AccessibilityLink, "Workspace"
			if kind == PaginationKind {
				wantName = "2"
			}
			if kind == ToggleGroupKind {
				wantRole, wantName = AccessibilityButton, "Italic"
			}
			if n.Role != wantRole || n.Name != wantName || n.Actions&AccessibilityActivate == 0 {
				t.Fatalf("missing constructor semantics: %+v", n)
			}
			if !ui.FocusWidget("after") || !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) || ui.Focused() != "after" {
				t.Fatal("activation rejected or stole focus")
			}
			after := accessibleNode(t, ui, target)
			if after.ID != n.ID || len(*calls) != 1 || len(ui.AccessibilityInvocations(0)) != 1 {
				t.Fatalf("callback/identity/completion mismatch: %+v calls=%v", after, *calls)
			}
			if kind == ToggleGroupKind {
				if n.Pressed != AccessibilityFalse || after.Pressed != AccessibilityTrue || after.Selected != "" || !slices.Equal(ui.ToggleValues("nav"), []string{"b"}) {
					t.Fatalf("toggle group pressed state: %+v", after)
				}
			} else if n.Selected != AccessibilityFalse || after.Selected != accessibilityBoolean(kind == PaginationKind) || n.Actions&AccessibilitySelect == 0 {
				t.Fatalf("navigation current/selected state: before=%+v after=%+v", n, after)
			}
		})
	}
}

func TestAccessibilityNavigationMatchesOrdinaryInput(t *testing.T) {
	for _, kind := range []Kind{BreadcrumbKind, PaginationKind, ToggleGroupKind} {
		for _, input := range []string{"pointer", "keyboard", "accessibility"} {
			t.Run(string(kind)+"/"+input, func(t *testing.T) {
				ui, _, calls := navigationFixture(t, kind, true)
				target := navigationTarget(kind)
				n := accessibleNode(t, ui, target)
				var events []EventType
				w := ui.byID[target]
				callback := w.OnEvent
				w.OnEvent = func(e Event) { events = append(events, e.Type); callback(e) }
				switch input {
				case "pointer":
					x, y := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
					ui.PointerDown(x, y)
					ui.PointerUp(x, y)
				case "keyboard":
					ui.FocusWidget("after")
					ui.KeyDown(KeyTab, false)
					if kind == ToggleGroupKind {
						ui.KeyDown(KeyRight, false)
					} else {
						ui.KeyDown(KeyTab, false)
					}
					if ui.Focused() != target {
						t.Fatalf("keyboard focus=%s want=%s", ui.Focused(), target)
					}
					ui.KeyDown(KeySpace, false)
				case "accessibility":
					if !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
						t.Fatal("activation rejected")
					}
				}
				// Focus events are specific to ordinary input, not activation.
				events = slices.DeleteFunc(events, func(e EventType) bool { return e == Focus || e == Blur })
				want := []EventType{Click}
				if kind != BreadcrumbKind {
					want = []EventType{Change, Click}
				}
				if !reflect.DeepEqual(events, want) || len(*calls) != 1 || len(ui.AccessibilityInvocations(0)) != 1 {
					t.Fatalf("ordinary event parity: events=%v calls=%v journal=%v", events, *calls, ui.AccessibilityInvocations(0))
				}
			})
		}
	}
}

func TestAccessibilityNavigationRejectsQueuedUnavailableActions(t *testing.T) {
	for _, kind := range []Kind{BreadcrumbKind, PaginationKind, ToggleGroupKind} {
		for _, state := range []string{"disabled", "ancestor-disabled", "loading", "ancestor-loading", "hidden", "inert", "semantic-hidden", "presentation", "removed", "replaced", "reinserted"} {
			t.Run(string(kind)+"/"+state, func(t *testing.T) {
				ui, root, calls := navigationFixture(t, kind, false)
				w := ui.byID[navigationTarget(kind)]
				n := accessibleNode(t, ui, w.ID)
				switch state {
				case "disabled":
					w.Disabled = true
				case "ancestor-disabled":
					root.Disabled = true
				case "loading":
					w.Loading = &LoadingOptions{Active: true}
				case "ancestor-loading":
					root.Loading = &LoadingOptions{Active: true}
				case "hidden":
					root.Hidden = true
				case "inert":
					root.Inert = true
				case "semantic-hidden":
					root.Accessibility = &AccessibilityOptions{Hidden: true}
				case "presentation":
					w.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
				case "removed", "reinserted":
					if err := ui.Remove(w.ID); err != nil {
						t.Fatal(err)
					}
					if state == "reinserted" {
						addWidget(t, ui, w)
					}
				case "replaced":
					if err := ui.Replace(w.ID, &Widget{Kind: w.Kind, Text: w.Text, Group: w.Group, Choice: w.Choice}); err != nil {
						t.Fatal(err)
					}
				}
				for _, action := range []AccessibilityAction{AccessibilityActivate, AccessibilityFocus, AccessibilitySelect} {
					if ui.PerformAccessibilityAction(n.ID, action) {
						t.Fatalf("queued %v accepted", action)
					}
				}
				if len(*calls) != 0 || len(ui.AccessibilityInvocations(0)) != 0 {
					t.Fatal("rejected action emitted callback/completion")
				}
			})
		}
	}
}

func TestAccessibilityBreadcrumbCurrentAndMetadata(t *testing.T) {
	ui, _, calls := navigationFixture(t, BreadcrumbKind, false)
	current := accessibleNode(t, ui, "nav::c")
	if current.Role != AccessibilityLink || current.Selected != AccessibilityTrue || current.Actions != 0 || ui.FocusWidget("nav::c") {
		t.Fatalf("current breadcrumb not readable and inert: %+v", current)
	}
	w := ui.byID["nav::b"]
	label := "Open workspace"
	w.Accessibility = &AccessibilityOptions{Role: AccessibilityButton, Label: &label, Description: "Returns to the workspace"}
	n := accessibleNode(t, ui, w.ID)
	if n.Role != AccessibilityButton || n.Name != label || n.Description != "Returns to the workspace" {
		t.Fatalf("caller metadata lost: %+v", n)
	}
	if !ui.FocusWidget(w.ID) {
		t.Fatal("focus failed")
	}
	w.Checked = true                          // Public state changed while an older native action is queued.
	w.Accessibility.Role = AccessibilityRadio // This must not restore Select.
	if node := accessibleNode(t, ui, w.ID); node.Actions != 0 || node.Selected != AccessibilityTrue {
		t.Fatalf("role override reactivated current breadcrumb: %+v", node)
	}
	for _, action := range []AccessibilityAction{AccessibilityActivate, AccessibilitySelect, AccessibilityFocus} {
		if ui.PerformAccessibilityAction(n.ID, action) {
			t.Fatal("queued current-page action accepted")
		}
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeySpace, false)
	x, y := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
	ui.PointerDown(x, y)
	ui.PointerUp(x, y)
	if len(*calls) != 0 || len(ui.AccessibilityInvocations(0)) != 0 {
		t.Fatal("current page emitted navigation/completion")
	}
	w.Checked = false
	if !ui.PerformAccessibilityAction(n.ID, AccessibilitySelect) || !slices.Equal(*calls, []string{"b"}) {
		t.Fatal("live non-current state did not restore navigation")
	}
}

func TestAccessibilityPaginationSelectionAndToggleGroupRoving(t *testing.T) {
	ui, _, calls := navigationFixture(t, PaginationKind, false)
	n := accessibleNode(t, ui, "nav::2")
	if !ui.PerformAccessibilityAction(n.ID, AccessibilitySelect) || ui.byID["nav::1"].Checked || !ui.byID["nav::2"].Checked || !slices.Equal(*calls, []string{"2"}) {
		t.Fatal("page selection did not use ordinary exclusive selection")
	}
	for _, multiple := range []bool{false, true} {
		ui, _, calls = navigationFixture(t, ToggleGroupKind, multiple)
		if !ui.FocusWidget("nav::a") {
			t.Fatal("group entry rejected")
		}
		ui.KeyDown(KeyEnd, false)
		if ui.Focused() != "nav::b" || !slices.Equal(ui.ToggleValues("nav"), []string{"a"}) {
			t.Fatal("arrows selected or did not skip disabled option")
		}
		ui.KeyDown(KeySpace, false)
		want := []string{"b"}
		if multiple {
			want = []string{"a", "b"}
		}
		if !slices.Equal(ui.ToggleValues("nav"), want) {
			t.Fatal("keyboard selection disagreed with group mode")
		}
		n = accessibleNode(t, ui, "nav::b")
		if !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) || accessibleNode(t, ui, "nav::b").Pressed != AccessibilityFalse || len(*calls) != 2 {
			t.Fatal("native toggle could not unpress selected option")
		}
		if d := accessibleNode(t, ui, "nav::c"); !d.Disabled || d.Pressed != AccessibilityFalse || d.Actions != 0 {
			t.Fatalf("disabled group option state: %+v", d)
		}
		ui.KeyDown(KeyTab, false)
		if ui.Focused() != "after" {
			t.Fatal("group entered sequential order more than once")
		}
	}
}
