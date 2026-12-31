package fluidui

import (
	"slices"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// A Card, Row or Column given OnClick or Do is used as a button is: by pointer,
// keyboard and screen reader, and is named by the text inside it.
func TestPressableContainer(t *testing.T) {
	clicks := make(chan struct{}, 8) // Do runs its action on another goroutine
	click := func() { clicks <- struct{}{} }
	title := func() Element { return Text("Backups").ID("title") }
	for name, element := range map[string]Element{
		"Card": Card(title(), Text("Every night").ID("sub")).ID("card").OnClick(click),
		"Row":  FlexRow(title(), Text("Every night").ID("sub")).ID("card").OnClick(click),
		"Do":   FlexColumn(title(), Text("Every night").ID("sub")).ID("card").Do(func() error { click(); return nil }),
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(element); err != nil {
				t.Fatal(err)
			}
			ui.byID["card"].Bounds = Rect{0, 0, 200, 80}
			ui.byID["title"].Bounds = Rect{10, 10, 100, 20}
			used := func(how string) {
				t.Helper()
				select {
				case <-clicks:
				case <-time.After(5 * time.Second):
					t.Fatalf("%s did not click", how)
				}
			}

			// A press on the text inside is a press on the container.
			ui.PointerMove(20, 20)
			if got := ui.Cursor(); got != CursorPointer {
				t.Fatalf("cursor %v", got)
			}
			ui.PointerDown(20, 20)
			ui.PointerUp(20, 20)
			used("a press")

			ui.Blur()
			ui.KeyDown(KeyTab, false)
			if ui.Focused() != "card" {
				t.Fatalf("Tab focused %q", ui.Focused())
			}
			ui.KeyDown(KeyEnter, false)
			used("Enter")
			ui.KeyDown(KeySpace, false)
			used("Space")

			n := accessibleNode(t, ui, "card")
			if n.Role != AccessibilityButton || n.Name != "Backups Every night" {
				t.Fatalf("role %q, name %q", n.Role, n.Name)
			}
			if n.Actions&(AccessibilityActivate|AccessibilityFocus) != AccessibilityActivate|AccessibilityFocus {
				t.Fatalf("actions %v", n.Actions)
			}
			if !ui.PerformAccessibilityAction(n.ID, AccessibilityActivate) {
				t.Fatal("activation refused")
			}
			used("activation")

			ui.byID["card"].Disabled = true
			ui.PointerDown(20, 20)
			ui.PointerUp(20, 20)
			time.Sleep(50 * time.Millisecond)
			if len(clicks) != 0 {
				t.Fatal("a disabled container was clicked")
			}
		})
	}
}

// A control inside a pressable container keeps its own clicks, and the container
// stays a group so that a screen reader still reaches the control.
func TestPressableContainerWithControls(t *testing.T) {
	var card, button int
	ui := NewUI()
	err := ui.AddTree(Card(
		Text("Backups").ID("title"),
		Button("Delete").ID("delete").OnClick(func() { button++ }),
	).ID("card").OnClick(func() { card++ }))
	if err != nil {
		t.Fatal(err)
	}
	ui.byID["card"].Bounds = Rect{0, 0, 200, 80}
	ui.byID["delete"].Bounds = Rect{10, 40, 80, 30}
	ui.PointerDown(20, 50)
	ui.PointerUp(20, 50)
	if button != 1 || card != 0 {
		t.Fatalf("button %d, card %d", button, card)
	}
	n := accessibleNode(t, ui, "card")
	if n.Role != AccessibilityGroup || n.Name != "Backups" || n.Actions&AccessibilityActivate == 0 {
		t.Fatalf("role %q, name %q, actions %v", n.Role, n.Name, n.Actions)
	}
}

// A container with no click of its own, even one with an event handler, is still
// only a group that presses pass through.
func TestPlainContainerIsNotPressable(t *testing.T) {
	handled := FlexRow(Text("Backups")).ID("card")
	handled.Widget.OnEvent = func(Event) {}
	for name, element := range map[string]Element{
		"plain":   Card(Text("Backups")).ID("card"),
		"handler": handled,
		"nil":     Card(Text("Backups")).ID("card").OnClick(nil),
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(element); err != nil {
				t.Fatal(err)
			}
			ui.byID["card"].Bounds = Rect{0, 0, 200, 80}
			ui.PointerMove(150, 60)
			if got := ui.Cursor(); got != CursorDefault {
				t.Fatalf("cursor %v", got)
			}
			ui.KeyDown(KeyTab, false)
			if ui.Focused() != "" {
				t.Fatalf("Tab focused %q", ui.Focused())
			}
			if n := accessibleNode(t, ui, "card"); n.Role != AccessibilityGroup || n.Actions != 0 {
				t.Fatalf("role %q, actions %v", n.Role, n.Actions)
			}
		})
	}
}

// Do on a container is for a press on the container. A control inside it named as
// one of its parts, id::part, keeps its click to itself.
func TestPressableContainerDoIgnoresItsPartsClicks(t *testing.T) {
	ran := make(chan string, 4)
	note := func(name string) func() error { return func() error { ran <- name; return nil } }
	ui := NewUI()
	err := ui.AddTree(Card(Button("Delete").ID("card::delete").Do(note("delete"))).ID("card").Do(note("card")))
	if err != nil {
		t.Fatal(err)
	}
	next := func() string {
		t.Helper()
		select {
		case name := <-ran:
			return name
		case <-time.After(5 * time.Second):
			t.Fatal("no action ran")
			return ""
		}
	}
	// Actions run in the order they were queued, so the last one marks the end
	// of whatever the two clicks queued.
	ui.Dispatch(Event{ID: "card::delete", Type: Click})
	ui.Dispatch(Event{ID: "card", Type: Click})
	ui.Enqueue(Action{Run: note("end")})
	if got := []string{next(), next(), next()}; !slices.Equal(got, []string{"delete", "card", "end"}) {
		t.Fatalf("ran %v, want delete, card, end", got)
	}
}

// Do on a group acts on what is chosen in it. It does not make the group itself
// something to press: it would be a Tab stop on which Enter and Space do nothing.
func TestGroupWithDoIsNotPressable(t *testing.T) {
	for name, element := range map[string]Element{
		"radio":      NewRadioGroup(RadioGroupProps{Options: []Choice{{Value: "a", Text: "A"}}}).ID("group"),
		"toggle":     NewToggleGroup(ToggleGroupProps{Options: []Choice{{Value: "a", Text: "A"}}}).ID("group"),
		"breadcrumb": NewBreadcrumb(BreadcrumbProps{Items: []BreadcrumbItem{{Value: "a", Text: "A"}}}).ID("group"),
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(element.Do(func() error { return nil })); err != nil {
				t.Fatal(err)
			}
			if ui.byID["group"].pressable() {
				t.Fatal("the group is pressable")
			}
			ui.KeyDown(KeyTab, false)
			if ui.Focused() == "group" {
				t.Fatal("Tab stopped on the group")
			}
		})
	}
}

// A role the application chose is kept, even with controls inside.
func TestPressableContainerKeepsItsGivenRole(t *testing.T) {
	ui := NewUI()
	card := Card(Button("Delete").ID("delete")).ID("card").OnClick(func() {})
	card.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityButton}
	if err := ui.AddTree(card); err != nil {
		t.Fatal(err)
	}
	if n := accessibleNode(t, ui, "card"); n.Role != AccessibilityButton {
		t.Fatalf("role %q", n.Role)
	}
}

// A pressable container is named by what it shows, so content that is closed or
// switched away is neither read nor counted as a control.
func TestPressableContainerSkipsContentNotShown(t *testing.T) {
	setup := func(t *testing.T, children ...*Widget) *UI {
		ui := NewUI()
		if err := ui.AddTree(Card(Text("Backups").ID("title")).ID("card").OnClick(func() {})); err != nil {
			t.Fatal(err)
		}
		for _, w := range children {
			addWidget(t, ui, w)
		}
		return ui
	}
	check := func(t *testing.T, ui *UI, role AccessibilityRole, name string) {
		t.Helper()
		if n := accessibleNode(t, ui, "card"); n.Role != role || n.Name != name {
			t.Fatalf("role %q, name %q, want %q named %q", n.Role, n.Name, role, name)
		}
	}
	collapsible := func(t *testing.T, child *Widget) *UI {
		return setup(t,
			&Widget{ID: "more", Parent: "card", Kind: CollapsibleKind},
			&Widget{ID: "body", Parent: "more", Kind: CollapsibleContentKind},
			child)
	}

	t.Run("collapsible text", func(t *testing.T) {
		ui := collapsible(t, &Widget{ID: "when", Parent: "body", Kind: TextKind, Text: "Every night"})
		check(t, ui, AccessibilityButton, "Backups")
		if err := ui.SetCollapsibleOpen("more", true); err != nil {
			t.Fatal(err)
		}
		check(t, ui, AccessibilityButton, "Backups Every night")
	})
	t.Run("collapsible control", func(t *testing.T) {
		ui := collapsible(t, &Widget{ID: "delete", Parent: "body", Kind: ButtonKind, Text: "Delete"})
		check(t, ui, AccessibilityButton, "Backups")
		if err := ui.SetCollapsibleOpen("more", true); err != nil {
			t.Fatal(err)
		}
		check(t, ui, AccessibilityGroup, "Backups")
	})
	t.Run("closed dialog", func(t *testing.T) {
		ui := setup(t, &Widget{ID: "confirm", Parent: "card", Kind: DialogKind, Text: "Delete backups?"})
		check(t, ui, AccessibilityButton, "Backups")
	})
}

// Text or a picture that only watches the pointer, or moves under it, is still
// part of what a card shows: it names the card and is not a control inside it.
func TestPressableContainerReadsContentThatWatchesThePointer(t *testing.T) {
	watch := func(PointerEvent) bool { return false }
	hover := &MotionSpec{WhileHover: animations.NewProps().WithOpacity(0.5)}
	for name, test := range map[string]struct {
		child *Widget
		role  AccessibilityRole
		name  string
	}{
		"text with a pointer handler": {&Widget{Kind: TextKind, Text: "Every night", OnPointer: watch}, AccessibilityButton, "Backups Every night"},
		"text with a hover motion":    {&Widget{Kind: TextKind, Text: "Every night", Motion: hover}, AccessibilityButton, "Backups Every night"},
		"badge with a hover motion":   {&Widget{Kind: BadgeKind, Text: "New", Motion: hover}, AccessibilityButton, "Backups New"},
		"icon with a hover motion":    {&Widget{Kind: IconKind, Motion: hover}, AccessibilityButton, "Backups"},
		"text that takes keys":        {&Widget{Kind: TextKind, Text: "Every night", OnKey: func(Key, Modifiers) bool { return true }}, AccessibilityGroup, "Backups"},
		"text given a control's role": {&Widget{Kind: TextKind, Text: "Every night", OnPointer: watch, Accessibility: &AccessibilityOptions{Role: AccessibilityLink}}, AccessibilityGroup, "Backups"},
		"custom area":                 {&Widget{Kind: CustomKind, OnPointer: watch}, AccessibilityGroup, "Backups"},
	} {
		t.Run(name, func(t *testing.T) {
			ui := NewUI()
			if err := ui.AddTree(Card(Text("Backups").ID("title")).ID("card").OnClick(func() {})); err != nil {
				t.Fatal(err)
			}
			test.child.ID, test.child.Parent = "child", "card"
			addWidget(t, ui, test.child)
			if n := accessibleNode(t, ui, "card"); n.Role != test.role || n.Name != test.name {
				t.Fatalf("role %q, name %q, want %q named %q", n.Role, n.Name, test.role, test.name)
			}
		})
	}
}
