package fluidui

import "testing"

// TestToastDetailsFoldUnderADisclosure: a notification's Details stay folded
// under "Show details", a button assistive technology hears as collapsed or
// expanded, until it is pressed; without details neither shows, and Update
// can add or remove them.
func TestToastDetailsFoldUnderADisclosure(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	id, err := toaster.Add(ToastOptions{ID: "notice", Title: "Saved data updated", Description: "Some saved items were set aside.", Details: "books: 3 rows moved to books_rejected.", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	toggle := id + "::details:toggle"
	text := id + "::details:text"
	before, _ := ui.Bounds(id)
	if ui.visible(ui.byID[text]) {
		t.Fatal("the details show before they are asked for")
	}
	n := accessibleNode(t, ui, toggle)
	if n.Role != AccessibilityButton || n.Name != "Show details" || n.Expanded != AccessibilityFalse {
		t.Fatalf("toggle: %+v", n)
	}
	if err := ui.Focus(toggle); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if !ui.visible(ui.byID[text]) || ui.byID[text].Text != "books: 3 rows moved to books_rejected." {
		t.Fatal("pressing Show details did not show them")
	}
	n = accessibleNode(t, ui, toggle)
	if n.Name != "Hide details" || n.Expanded != AccessibilityTrue {
		t.Fatalf("open toggle: %+v", n)
	}
	if after, _ := ui.Bounds(id); after.H <= before.H {
		t.Fatalf("the notification did not grow: %v then %v", before, after)
	}
	if len(toaster.State()) != 1 {
		t.Fatal("showing the details dismissed the notification")
	}
	ui.KeyDown(KeyEnter, false)
	if ui.visible(ui.byID[text]) || accessibleNode(t, ui, toggle).Expanded != AccessibilityFalse {
		t.Fatal("Hide details did not fold them again")
	}

	if err := toaster.Update(id, ToastOptions{Title: "Saved", Persistent: true}); err != nil {
		t.Fatal(err)
	}
	if !ui.byID[toggle].Hidden || !ui.byID[id+"::details"].Hidden || ui.focused == toggle {
		t.Fatal("details stayed after an update without them")
	}
	plain, err := toaster.Add(ToastOptions{Title: "No details"})
	if err != nil {
		t.Fatal(err)
	}
	if !ui.byID[plain+"::details:toggle"].Hidden {
		t.Fatal("a notification without details offers them")
	}
	if err := toaster.Update(plain, ToastOptions{Title: "Now with details", Details: "More"}); err != nil {
		t.Fatal(err)
	}
	if ui.byID[plain+"::details:toggle"].Hidden || ui.byID[plain+"::details:text"].Text != "More" {
		t.Fatal("Update did not add details")
	}
}
