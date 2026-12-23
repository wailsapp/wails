package fluidui

import (
	"fmt"
	"slices"
	"testing"
)

func accessibleInputGroupFixture(t *testing.T, theme Theme, width float64) (*UI, *Widget, *int) {
	t.Helper()
	calls := 0
	button := idNewInputGroupButton("send", "Send", InputGroupButtonProps{ButtonProps: ButtonProps{OnClick: func() { calls++ }}})
	group := idNewInputGroup("compose", idInput("editor").Value("Retained draft"),
		idNewInputGroupAddon("tools", InputGroupAddonOptions{Align: InputGroupInlineEnd}, button)).Width(Px(width)).Height(Px(36))
	app := NewUI()
	r, err := newTestRenderer(int(width), 120, 1, theme)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.MeasureWidget = r.MeasureWidget
	if err := app.AddTree(idFlexColumn("root", group, idButton("after", "After"))); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, app, width, 120)
	return app, group.Widget, &calls
}

func TestAccessibilityInputGroupButtonOrdinaryInputParity(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, width := range []float64{320, 174} {
			for _, input := range []string{"pointer", "keyboard", "accessibility"} {
				t.Run(fmt.Sprintf("dark=%t/width=%.0f", dark, width)+"/"+input, func(t *testing.T) {
					theme := NeutralLight()
					if dark {
						theme = NeutralDark()
					}
					app, _, calls := accessibleInputGroupFixture(t, theme, width)
					n := accessibleNode(t, app, "send")
					if n.Role != AccessibilityButton || n.Name != "Send" || n.Actions != AccessibilityFocus|AccessibilityActivate || n.Checked != "" || n.Pressed != "" {
						t.Fatalf("button alias semantics: %+v", n)
					}
					if n.VisibleBounds.W <= 0 || n.VisibleBounds.H <= 0 || n.Bounds.X < 0 || n.Bounds.X+n.Bounds.W > width {
						t.Fatalf("button escaped narrow layout: %+v", n)
					}
					var clicks []EventType
					app.OnEvent = func(e Event) {
						if e.ID == "send" && e.Type == Click {
							clicks = append(clicks, e.Type)
						}
					}
					if !app.FocusWidget("editor") {
						t.Fatal("editor focus rejected")
					}
					switch input {
					case "pointer":
						x, y := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
						app.PointerDown(x, y)
						app.PointerUp(x, y)
					case "keyboard":
						app.KeyDown(KeyTab, false)
						if app.Focused() != "send" {
							t.Fatal("Tab skipped input-group button")
						}
						app.KeyDown(KeyEnter, false)
					case "accessibility":
						if !app.PerformAccessibilityAction(n.ID, AccessibilityActivate) || app.Focused() != "editor" {
							t.Fatal("native activation rejected or stole editing focus")
						}
					}
					journal := app.AccessibilityInvocations(0)
					if *calls != 1 || !slices.Equal(clicks, []EventType{Click}) || len(journal) != 1 || journal[0].ID != n.ID || app.byID["editor"].Text != "Retained draft" {
						t.Fatalf("input parity: callbacks=%d clicks=%v journal=%v", *calls, clicks, journal)
					}
				})
			}
		}
	}
}

func TestAccessibilityInputGroupButtonOverridesAndLiveState(t *testing.T) {
	app, group, calls := accessibleInputGroupFixture(t, NeutralLight(), 320)
	w := app.byID["send"]
	label := "Submit draft"
	w.Accessibility = &AccessibilityOptions{Role: AccessibilityLink, Label: &label, Description: "Sends the retained draft"}
	n := accessibleNode(t, app, "send")
	if n.Role != AccessibilityLink || n.Name != label || n.Description != "Sends the retained draft" || !app.PerformAccessibilityAction(n.ID, AccessibilityFocus) || app.Focused() != "send" {
		t.Fatalf("caller metadata or explicit focus lost: %+v", n)
	}
	group.Disabled = true
	if disabled := accessibleNode(t, app, "send"); !disabled.Disabled || disabled.Actions != 0 || app.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
		t.Fatal("disabled group hid or activated its button")
	}
	group.Disabled = false
	if !app.PerformAccessibilityAction(n.ID, AccessibilityActivate) || *calls != 1 {
		t.Fatal("live enabled state failed to restore action")
	}
	label = ""
	if accessibleNode(t, app, "send").Name != "" || n.Name != "Submit draft" {
		t.Fatal("empty override ignored or snapshot aliased label")
	}
}

func TestAccessibilityInputGroupButtonRejectsQueuedActions(t *testing.T) {
	for _, state := range []string{"disabled", "ancestor-disabled", "loading", "ancestor-loading", "hidden", "ancestor-hidden", "inert", "semantic-hidden", "presentation", "removed", "replaced", "reinserted", "modal"} {
		t.Run(state, func(t *testing.T) {
			app, group, calls := accessibleInputGroupFixture(t, NeutralLight(), 320)
			w := app.byID["send"]
			n := accessibleNode(t, app, w.ID)
			switch state {
			case "disabled":
				w.Disabled = true
			case "ancestor-disabled":
				group.Disabled = true
			case "loading":
				w.Loading = &LoadingOptions{Active: true}
			case "ancestor-loading":
				group.Loading = &LoadingOptions{Active: true}
			case "hidden":
				w.Hidden = true
			case "ancestor-hidden":
				group.Hidden = true
			case "inert":
				group.Inert = true
			case "semantic-hidden":
				group.Accessibility = &AccessibilityOptions{Hidden: true}
			case "presentation":
				w.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
			case "removed", "reinserted":
				if err := app.Remove(w.ID); err != nil {
					t.Fatal(err)
				}
				if state == "reinserted" {
					addWidget(t, app, w)
				}
			case "replaced":
				replacement := idNewInputGroupButton(w.ID, "Send", InputGroupButtonProps{}).Widget
				replacement.Parent = w.Parent
				if err := app.Replace(w.ID, replacement); err != nil {
					t.Fatal(err)
				}
			case "modal":
				if err := app.AddTree(idNewDialog("dialog", DialogProps{HideClose: true}, idButton("inside", "Inside")).WithBounds(Rect{W: 100, H: 80})); err != nil {
					t.Fatal(err)
				}
				if err := app.OpenOverlay("dialog"); err != nil {
					t.Fatal(err)
				}
			}
			for _, action := range []AccessibilityAction{AccessibilityFocus, AccessibilityActivate} {
				if app.PerformAccessibilityAction(n.ID, action) {
					t.Fatalf("queued %v accepted", action)
				}
			}
			if *calls != 0 || len(app.AccessibilityInvocations(0)) != 0 {
				t.Fatal("rejected action invoked callback or completed")
			}
		})
	}
}

func TestAccessibilityInputGroupButtonSelfRemovalCompletesOnce(t *testing.T) {
	app, _, calls := accessibleInputGroupFixture(t, NeutralLight(), 320)
	w := app.byID["send"]
	callback := w.OnEvent
	w.OnEvent = func(e Event) {
		callback(e)
		if e.Type == Click {
			if err := app.Remove(w.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	n := accessibleNode(t, app, w.ID)
	if !app.PerformAccessibilityAction(n.ID, AccessibilityActivate) || *calls != 1 {
		t.Fatal("self-removing button action failed")
	}
	journal := app.AccessibilityInvocations(0)
	if len(journal) != 1 || journal[0].ID != n.ID || app.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
		t.Fatal("removed action lost provenance or stale target revived")
	}
}
