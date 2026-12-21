package fluidui

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func accessibleCommandFixture(t *testing.T, height float64) (*UI, *Widget, *[]CommandSelection) {
	t.Helper()
	var commits []CommandSelection
	command := idNewCommand("commands", CommandProps{Options: CommandOptions{
		Groups: []CommandGroup{{ID: "files", Heading: "Files"}, {ID: "settings", Heading: "Settings", SeparatorBefore: true}},
		Items:  []CommandItem{{ID: "open", Text: "Open", Group: "files", Shortcut: "Ctrl+O"}, {ID: "save", Text: "Save", Group: "files"}, {ID: "disabled", Text: "Unavailable", Group: "files", Disabled: true}, {ID: "preferences", Text: "Preferences", Group: "settings"}, {ID: "profile", Text: "Profile", Group: "settings"}},
	}, OnSelect: func(selection CommandSelection) { commits = append(commits, selection) }}).Width(Px(220)).Height(Px(height))
	app := NewUI()
	r, err := newTestRenderer(300, 360, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	app.MeasureWidget = r.MeasureWidget
	if err := app.AddTree(idFlexColumn("host", command, idButton("after", "After"))); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, app, 300, 360)
	return app, command.Widget, &commits
}

func commandResult(t *testing.T, app *UI, id string) AccessibilityNode {
	t.Helper()
	return accessibleNode(t, app, "commands::a11y:"+commandAccessibilityKey(id))
}

func TestCommandAccessibilityOrderStateAndEditing(t *testing.T) {
	app, w, commits := accessibleCommandFixture(t, 300)
	tree := app.AccessibilityTree()
	var order []string
	for _, n := range tree {
		order = append(order, n.WidgetID)
	}
	want := []string{"host", "commands", "commands::input", "commands::a11y:results", "commands::a11y:heading:files", "commands::a11y:item:open", "commands::a11y:item:save", "commands::a11y:item:disabled", "commands::a11y:heading:settings", "commands::a11y:item:preferences", "commands::a11y:item:profile", "after"}
	if !slices.Equal(order, want) {
		t.Fatalf("search/result reading order: %v", order)
	}
	list := accessibleNode(t, app, "commands::a11y:results")
	open, disabled := commandResult(t, app, "open"), commandResult(t, app, "disabled")
	if list.Role != AccessibilityList || !list.SelectionRequired || open.Parent != list.ID || open.Role != AccessibilityListItem || open.Name != "Open" || open.Description != "Ctrl+O" || open.Selected != AccessibilityTrue || open.PositionInSet != 1 || open.SetSize != 5 || open.Focused {
		t.Fatalf("list/result semantics: %+v %+v", list, open)
	}
	if !disabled.Disabled || disabled.Actions != 0 || disabled.Selected != AccessibilityFalse {
		t.Fatal("disabled result became actionable")
	}
	if !app.PerformAccessibilityAction(open.ID, AccessibilityFocus) || app.Focused() != "commands::input" {
		t.Fatal("result focus did not retain real input")
	}
	app.TextInput("prof")
	input := accessibleNode(t, app, "commands::input")
	profile := commandResult(t, app, "profile")
	if input.Text == nil || input.Text.Value != "prof" || !input.Focused || profile.Focused || profile.Selected != AccessibilityTrue || len(*commits) != 0 {
		t.Fatal("result navigation forked native editing/focus")
	}
	if app.PerformAccessibilityAction(open.ID, AccessibilityActivate) {
		t.Fatal("filtered result accepted queued action")
	}
	app.KeyDown(KeyEnter, false)
	if len(*commits) != 1 || (*commits)[0].ID != "profile" || (*commits)[0].Query != "prof" || w.Command.Query != "prof" {
		t.Fatal("edited command did not commit ordinary selection")
	}
}

func TestCommandAccessibilityIdentityAndOrdinaryInvocationParity(t *testing.T) {
	for _, input := range []string{"pointer", "keyboard", "native"} {
		t.Run(input, func(t *testing.T) {
			app, w, commits := accessibleCommandFixture(t, 300)
			save := commandResult(t, app, "save")
			switch input {
			case "pointer":
				x, y := commandItemPoint(t, app, w, "save")
				app.PointerDown(x, y)
				app.PointerUp(x, y)
			case "keyboard":
				app.FocusWidget("commands::input")
				app.KeyDown(KeyDown, false)
				app.KeyDown(KeyEnter, false)
			case "native":
				app.FocusWidget("after")
				if !app.PerformAccessibilityAction(save.ID, AccessibilityActivate) || app.Focused() != "after" {
					t.Fatal("native action rejected or stole focus")
				}
			}
			journal := app.AccessibilityInvocations(0)
			if len(*commits) != 1 || (*commits)[0].ID != "save" || len(journal) != 1 || journal[0].ID != save.ID || commandResult(t, app, "save").Selected != AccessibilityTrue {
				t.Fatalf("invocation parity: commits=%v journal=%v", *commits, journal)
			}
			w.Command.Items[0], w.Command.Items[1] = w.Command.Items[1], w.Command.Items[0]
			if commandResult(t, app, "save").ID != save.ID {
				t.Fatal("reordered logical item changed identity")
			}
		})
	}
}

func TestCommandAccessibilityBoundedPagingAndClipping(t *testing.T) {
	app, w, commits := accessibleCommandFixture(t, 132)
	w.Command.Items = nil
	w.Command.Groups = nil
	for i := range 1000 {
		w.Command.Items = append(w.Command.Items, CommandItem{ID: fmt.Sprint(i), Text: fmt.Sprintf("Action %d", i)})
	}
	tree := app.AccessibilityTree()
	if len(tree) > 14 {
		t.Fatalf("unbounded semantic results: %d", len(tree))
	}
	first := commandResult(t, app, "0")
	if !app.PerformAccessibilityAction(accessibleNode(t, app, "commands::a11y:next").ID, AccessibilityActivate) || w.Command.scrollY <= 0 || len(*commits) != 0 {
		t.Fatal("next range failed or committed an action")
	}
	list := accessibleNode(t, app, "commands::a11y:results")
	for _, n := range app.AccessibilityTree() {
		if n.Role == AccessibilityListItem && n.VisibleBounds.H > 0 && (n.VisibleBounds.Y < list.VisibleBounds.Y || n.VisibleBounds.Y+n.VisibleBounds.H > list.VisibleBounds.Y+list.VisibleBounds.H) {
			t.Fatalf("scrolled row escaped result viewport: %+v", n)
		}
	}
	if app.PerformAccessibilityAction(first.ID, AccessibilityActivate) {
		t.Fatal("unpublished old range accepted action")
	}
	if !app.PerformAccessibilityAction(accessibleNode(t, app, "commands::a11y:previous").ID, AccessibilityScrollIntoView) {
		t.Fatal("previous range reveal rejected")
	}
	if w.Command.Selected != "0" || len(*commits) != 0 {
		t.Fatal("paging changed selection or executed a command")
	}
	// Local painted geometry must use the same transform as the owner.
	w.Transform = &Transform{X: 20, Y: 30, ScaleX: .8, ScaleY: .8}
	n := commandResult(t, app, "0")
	want, _ := app.PartBounds(w.ID, Rect{Y: commandInputHeight - w.Command.scrollY, W: w.Bounds.W, H: 32})
	if n.Bounds != want {
		t.Fatalf("semantic part transform: got=%v want=%v", n.Bounds, want)
	}
}

func TestCommandAccessibilityRejectsQueuedModelAndOwnerChanges(t *testing.T) {
	for _, state := range []string{"item-disabled", "removed-item", "duplicate-id", "query", "disabled", "hidden", "loading", "inert", "semantic-hidden", "presentation", "owner-replaced", "modal"} {
		t.Run(state, func(t *testing.T) {
			app, w, commits := accessibleCommandFixture(t, 300)
			n := commandResult(t, app, "save")
			switch state {
			case "item-disabled":
				w.Command.Items[1].Disabled = true
			case "removed-item":
				w.Command.Items = slices.Delete(w.Command.Items, 1, 2)
			case "duplicate-id":
				w.Command.Items = append(w.Command.Items, w.Command.Items[1])
			case "query":
				w.Command.Query = "profile"
			case "disabled":
				app.byID["host"].Disabled = true
			case "hidden":
				app.byID["host"].Hidden = true
			case "loading":
				app.byID["host"].Loading = &LoadingOptions{Active: true}
			case "inert":
				app.byID["host"].Inert = true
			case "semantic-hidden":
				w.Accessibility = &AccessibilityOptions{Hidden: true}
			case "presentation":
				w.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
			case "owner-replaced":
				replacement := idNewCommand(w.ID, CommandProps{Options: *w.Command}).Widget
				replacement.Parent = w.Parent
				if err := app.Replace(w.ID, replacement); err != nil {
					t.Fatal(err)
				}
			case "modal":
				addWidget(t, app, &Widget{ID: "modal", Kind: DialogKind, HideClose: true, Bounds: Rect{W: 100, H: 100}})
				if err := app.OpenOverlay("modal"); err != nil {
					t.Fatal(err)
				}
			}
			for _, action := range []AccessibilityAction{AccessibilityFocus, AccessibilitySelect, AccessibilityActivate, AccessibilityScrollIntoView} {
				if app.PerformAccessibilityAction(n.ID, action) {
					t.Fatalf("queued %v accepted", action)
				}
			}
			if len(*commits) != 0 || len(app.AccessibilityInvocations(0)) != 0 {
				t.Fatal("rejected action committed/completed")
			}
		})
	}
}

func TestCommandAccessibilityRevalidatesFocusAndSelectionCallbacks(t *testing.T) {
	for _, event := range []EventType{Focus, Change} {
		app, w, commits := accessibleCommandFixture(t, 300)
		n := commandResult(t, app, "save")
		if event == Focus {
			app.byID["commands::input"].OnEvent = func(e Event) {
				if e.Type == Focus {
					w.Command.Items[1].Disabled = true
				}
			}
			if app.PerformAccessibilityAction(n.ID, AccessibilityFocus) {
				t.Fatal("focus callback invalidated result but action continued")
			}
		} else {
			callback := w.OnEvent
			w.OnEvent = func(e Event) {
				callback(e)
				if e.Type == Change {
					w.Command.Query = "profile"
				}
			}
			if app.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
				t.Fatal("selection callback filtered target but action committed")
			}
		}
		if len(*commits) != 0 || len(app.AccessibilityInvocations(0)) != 0 {
			t.Fatal("reentrant invalidation completed an action")
		}
	}
}

func TestCommandAccessibilityFocusHonorsGeneratedInputPolicy(t *testing.T) {
	for _, state := range []string{"hidden", "disabled", "semantic-hidden", "presentation", "tab-stop", "focus-redirect", "selection-redirect"} {
		t.Run(state, func(t *testing.T) {
			app, w, commits := accessibleCommandFixture(t, 300)
			n := commandResult(t, app, "save")
			input := app.byID["commands::input"]
			switch state {
			case "hidden":
				input.Hidden = true
			case "disabled":
				input.Disabled = true
			case "semantic-hidden":
				input.Accessibility = &AccessibilityOptions{Hidden: true}
			case "presentation":
				input.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
			case "tab-stop":
				input.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return false }}
			case "focus-redirect":
				input.OnEvent = func(e Event) {
					if e.Type == Focus {
						app.FocusWidget("after")
					}
				}
			case "selection-redirect":
				callback := w.OnEvent
				w.OnEvent = func(e Event) {
					callback(e)
					if e.Type == Change {
						app.FocusWidget("after")
					}
				}
			}
			if app.PerformAccessibilityAction(n.ID, AccessibilityFocus) || len(*commits) != 0 || len(app.AccessibilityInvocations(0)) != 0 {
				t.Fatal("unavailable/redirected input accepted result focus")
			}
		})
	}
}

func TestCommandAccessibilityCallerProvidersAndOrdinaryWithoutSubscriber(t *testing.T) {
	app, w, commits := accessibleCommandFixture(t, 300)
	label := "Actions"
	w.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label, Description: "Workspace actions", Children: &snapshotCapacityChildren{name: "Caller part"}}
	tree := app.AccessibilityTree()
	var names []string
	for _, n := range tree {
		names = append(names, n.WidgetID)
	}
	if !slices.Equal(names, []string{"host", "commands", "commands::a11y:part", "commands::input", "after"}) || tree[1].Name != label || tree[1].Description != "Workspace actions" {
		t.Fatalf("caller provider ordering/metadata changed: %v", names)
	}
	w.Accessibility = &AccessibilityOptions{Hidden: true}
	app.FocusWidget("commands::input")
	app.KeyDown(KeyEnter, false)
	if len(*commits) != 1 || len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("semantic hiding disabled ordinary input or forged a completion")
	}
	app, _, commits = accessibleCommandFixture(t, 300)
	app.FocusWidget("commands::input")
	app.KeyDown(KeyEnter, false)
	if len(*commits) != 1 || len(app.AccessibilityInvocations(0)) != 0 {
		t.Fatal("unpublished command failed or forged native identity")
	}
}

func TestCommandAccessibilitySnapshotDetachedEmptyAndCompletionAfterRemoval(t *testing.T) {
	app, w, commits := accessibleCommandFixture(t, 300)
	n := commandResult(t, app, "save")
	saved := app.AccessibilityTree()
	copy := slices.Clone(saved)
	callback := w.OnEvent
	w.OnEvent = func(e Event) {
		callback(e)
		if e.Type == Commit {
			if err := app.Remove(w.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !app.PerformAccessibilityAction(n.ID, AccessibilityActivate) || len(*commits) != 1 || len(app.AccessibilityInvocations(0)) != 1 || !reflect.DeepEqual(saved, copy) {
		t.Fatal("self-removal lost completed identity or mutated snapshot")
	}
	app, w, _ = accessibleCommandFixture(t, 300)
	w.Command.Query = "no matches"
	if empty := accessibleNode(t, app, "commands::a11y:empty"); empty.Name != w.Command.EmptyText || empty.Actions != 0 {
		t.Fatal("empty result state absent")
	}
	for _, n := range app.AccessibilityTree() {
		if strings.Contains(n.WidgetID, "::a11y:item:") {
			t.Fatal("empty result retained old items")
		}
	}
}

type commandClippedChildren struct{}

func (commandClippedChildren) AccessibilityChildren() []AccessibilityChild {
	return []AccessibilityChild{{Key: "part", Node: AccessibilityNode{Role: AccessibilityText, Name: "Painted", Bounds: Rect{W: 100, H: 100}, VisibleBounds: Rect{X: 5, Y: 5, W: 20, H: 20}}}}
}
func (commandClippedChildren) PerformAccessibilityChildRequest(string, AccessibilityRequest) bool {
	return false
}

func TestAccessibilityChildrenProviderOrderAndNarrowClip(t *testing.T) {
	app := NewUI()
	owner := idFlexColumn("custom", idText("retained", "Retained child")).Width(Px(200)).Height(Px(100))
	owner.Widget.Accessibility = &AccessibilityOptions{Children: commandClippedChildren{}}
	if err := app.AddTree(owner); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, app, 200, 100)
	tree := app.AccessibilityTree()
	if len(tree) != 3 || tree[0].WidgetID != "custom" || tree[1].WidgetID != "custom::a11y:part" || tree[2].WidgetID != "retained" || tree[1].VisibleBounds != (Rect{X: 5, Y: 5, W: 20, H: 20}) {
		t.Fatalf("ordinary provider order/clip changed: %+v", tree)
	}
}
