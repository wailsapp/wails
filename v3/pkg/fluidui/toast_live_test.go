package fluidui

import "testing"

// liveSaid is what the snapshots since after queued for a screen reader.
func liveSaid(ui *UI, after uint64) []AccessibilityAnnouncement {
	ui.AccessibilityTree()
	return ui.AccessibilityAnnouncements(after)
}

func lastSequence(ui *UI) uint64 {
	all := ui.AccessibilityAnnouncements(0)
	if len(all) == 0 {
		return 0
	}
	return all[len(all)-1].Sequence
}

// TestToastsAreLiveRegions: a toast is a live region, polite or, when
// Destructive or asked, assertive. Its title and description are queued as
// one announcement when it appears and when Update changes them, never its
// buttons, and nothing is said again while they stay the same.
func TestToastsAreLiveRegions(t *testing.T) {
	ui, _, _ := drawerTestUI(t)
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	ui.AccessibilityTree()
	start := lastSequence(ui)
	id, err := toaster.Add(ToastOptions{ID: "refused", Title: "Couldn't approve", Description: "Someone in that team is off then.", Persistent: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if n := accessibleNode(t, ui, id); n.Live != AccessibilityLivePolite {
		t.Fatalf("toast node: %+v", n)
	}
	said := liveSaid(ui, start)
	if len(said) != 1 || said[0].Text != "Couldn't approve. Someone in that team is off then." || said[0].Assertive {
		t.Fatalf("announcements = %+v", said)
	}
	start = said[0].Sequence
	if again := liveSaid(ui, start); len(again) != 0 {
		t.Fatalf("an unchanged toast was announced again: %+v", again)
	}
	if err := toaster.Update(id, ToastOptions{Title: "Couldn't reject", Description: "Only a Pending request can change.", Persistent: true, Live: AccessibilityLiveAssertive}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	said = liveSaid(ui, start)
	if len(said) != 1 || said[0].Text != "Couldn't reject. Only a Pending request can change." || !said[0].Assertive {
		t.Fatalf("after Update: %+v", said)
	}
	if n := accessibleNode(t, ui, id); n.Role != AccessibilityAlert {
		t.Fatalf("an assertive toast is an alert: %+v", n)
	}
	if err := toaster.Dismiss(id); err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(ToastOptions{ID: "failed", Title: "Export failed", Variant: Destructive, Persistent: true}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if n := accessibleNode(t, ui, "failed"); n.Role != AccessibilityAlert || n.Live != AccessibilityLiveAssertive {
		t.Fatalf("a destructive toast is an alert: %+v", n)
	}
}

// TestLiveOptionOnAnyWidget: AccessibilityOptions.Live makes any widget a
// live region, and a region inside another speaks through it.
func TestLiveOptionOnAnyWidget(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 400, H: 300}
	count := &Widget{ID: "count", Kind: TextKind, Text: "3 rows", Bounds: Rect{10, 10, 200, 20}, Accessibility: &AccessibilityOptions{Live: AccessibilityLivePolite}}
	if err := ui.Add(count); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if n := accessibleNode(t, ui, "count"); n.Role != AccessibilityText || n.Live != AccessibilityLivePolite {
		t.Fatalf("live text: %+v", n)
	}
	start := lastSequence(ui)
	count.Text = "4 rows"
	if said := liveSaid(ui, start); len(said) != 1 || said[0].Text != "4 rows." || said[0].Assertive {
		t.Fatalf("announcements = %+v", said)
	}
	outer := AccessibilityNode{ID: 1, Role: AccessibilityGroup, Live: AccessibilityLivePolite}
	inner := AccessibilityNode{ID: 2, Parent: 1, Role: AccessibilityAlert, Live: AccessibilityLiveAssertive, Name: "Low stock"}
	if said := accessibilityLiveChanges(nil, accessibilityLiveRegions([]AccessibilityNode{outer, inner})); len(said) != 1 || said[0].ID != 1 || said[0].Text != "Low stock." {
		t.Fatalf("nested: %+v", said)
	}
}
