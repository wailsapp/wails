package fluidui

import (
	"strings"
	"testing"
)

func TestAccessibilityTextEditingSelectionAndProtection(t *testing.T) {
	app := NewUI()
	w := &Widget{ID: "edit", Kind: InputKind, Text: "A😀éZ", Bounds: Rect{0, 0, 200, 32}}
	addWidget(t, app, w)
	n := accessibleNode(t, app, w.ID)
	if n.Role != AccessibilityTextField || n.Name != "" || n.Text == nil || n.Text.Value != w.Text || len(n.Text.Boxes) != 6 {
		t.Fatalf("text snapshot: %#v", n)
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetSelection, Start: 1, End: 4}) {
		t.Fatal("selection rejected")
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilityReplaceText, Start: 1, End: 4, Text: "xy"}) || w.Text != "AxyZ" {
		t.Fatal("rune replacement failed", w.Text)
	}
	for _, r := range []AccessibilityRequest{{ID: n.ID, Action: AccessibilitySetSelection, Start: -1, End: 2}, {ID: n.ID, Action: AccessibilityReplaceText, Start: 3, End: 1}, {ID: n.ID, Action: AccessibilitySetText, Text: string([]byte{255})}} {
		if app.PerformAccessibilityRequest(r) {
			t.Fatal("invalid request accepted")
		}
	}
	w.Password = true
	w.Text = "secret"
	n = accessibleNode(t, app, w.ID)
	if n.Text.Value != "" || len(n.Text.Boxes) != 0 || n.Text.Anchor != 0 || n.Text.Caret != 0 || n.Actions&(AccessibilitySetSelection|AccessibilityReplaceText) != 0 {
		t.Fatal("password leaked", n.Text)
	}
	if !app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetText, Text: "new secret"}) || w.Text != "new secret" {
		t.Fatal("password write refused")
	}
	w.Hidden = true
	if app.PerformAccessibilityRequest(AccessibilityRequest{ID: n.ID, Action: AccessibilitySetText, Text: "bad"}) {
		t.Fatal("hidden edit accepted")
	}
}
func TestAccessibilityVirtualTreeMenuAndCalendar(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{0, 0, 400, 400}
	list, err := app.AddVirtualList(VirtualListOptions{ID: "list", Bounds: Rect{0, 0, 300, 100}, Count: 100000, Paint: func(*Renderer, int, Rect, VirtualRowState) {}, AccessibleLabel: func(int) string { return "Named row" }})
	if err != nil {
		t.Fatal(err)
	}
	nodes := app.AccessibilityTree()
	if len(nodes) > 20 {
		t.Fatal("virtual list expanded all rows", len(nodes))
	}
	var first, next AccessibilityNode
	if nodes[0].SetSize != 100000 {
		t.Fatalf("virtual container lost logical count: %d", nodes[0].SetSize)
	}
	for _, n := range nodes {
		if strings.HasSuffix(n.WidgetID, ":row:0") {
			first = n
		}
		if n.Name == "Next items" {
			next = n
		}
	}
	if first.ID == 0 || first.SetSize != 100000 || first.Name != "Named row" || next.ID == 0 {
		t.Fatal("missing virtual semantics")
	}
	if !app.PerformAccessibilityAction(first.ID, AccessibilityActivate) || list.Selected() != 0 {
		t.Fatal("row activation failed")
	}
	if !app.PerformAccessibilityAction(next.ID, AccessibilityActivate) || list.root.ScrollY == 0 {
		t.Fatal("page navigation failed")
	}
	list.SetCount(5)
	if got := app.AccessibilityTree()[0].SetSize; got != 5 {
		t.Fatalf("changed logical count = %d", got)
	}
	list.SetCount(0)
	if got := app.AccessibilityTree()[0].SetSize; got != 0 {
		t.Fatalf("empty logical count = %d", got)
	}
	if app.PerformAccessibilityAction(first.ID, AccessibilityActivate) {
		t.Fatal("removed row activated")
	}
	menu := &Widget{ID: "menu", Kind: SelectKind, Bounds: Rect{0, 150, 180, 32}, Options: []SelectOption{{Value: "a", Label: "Alpha"}, {Value: "b", Label: "Beta"}}}
	addWidget(t, app, menu)
	if err := app.OpenSelect("menu"); err != nil {
		t.Fatal(err)
	}
	var beta AccessibilityNode
	for _, n := range app.AccessibilityTree() {
		if n.Name == "Beta" {
			beta = n
		}
	}
	if beta.ID == 0 || !app.PerformAccessibilityAction(beta.ID, AccessibilityActivate) || menu.Choice != "b" {
		t.Fatal("popup option not selected")
	}
	if app.PerformAccessibilityAction(beta.ID, AccessibilityActivate) {
		t.Fatal("closed popup option revived")
	}
}
func TestAccessibilityAnnouncementAndDeepClone(t *testing.T) {
	app := NewUI()
	app.Announce("Ready")
	app.AnnounceAccessibility("Ready", true)
	events := app.AccessibilityAnnouncements(0)
	if len(events) != 2 || events[0].Sequence == events[1].Sequence || !events[1].Assertive {
		t.Fatal(events)
	}
	events[0].Text = "mutated"
	if app.AccessibilityAnnouncements(0)[0].Text != "Ready" {
		t.Fatal("announcement aliases")
	}
	n := AccessibilityNode{Text: &AccessibilityTextSnapshot{Value: "abc", Runs: []AccessibilityTextRun{{Start: 0, End: 3, Attributes: map[string]string{"weight": "700"}}}}}
	clone := n.Clone()
	clone.Text.Runs[0].Attributes["weight"] = "100"
	if n.Text.Runs[0].Attributes["weight"] != "700" {
		t.Fatal("style aliases")
	}
}

func TestAccessibilityImmutableTextContent(t *testing.T) {
	runs := []AccessibilityTextRun{{Start: 0, End: 3, Attributes: map[string]string{"weight": "700"}}}
	content, err := NewAccessibilityTextContent("abc", runs)
	if err != nil {
		t.Fatal(err)
	}
	runs[0].Attributes["weight"] = "100"
	snapshot := AccessibilityTextSnapshot{Value: content.Value(), Content: content}
	clone := snapshot.Clone()
	if clone.Content != content || clone.Length() != 3 {
		t.Fatal("immutable payload was not shared")
	}
	for style := range clone.Styles() {
		attrs := style.Attributes()
		attrs["weight"] = "200"
		if style.Attribute("weight") != "700" {
			t.Fatal("immutable style exposed mutable map")
		}
	}
	clone.Protected = true
	clone = clone.Clone()
	if clone.Content != nil || clone.Value != "" || clone.Length() != 0 {
		t.Fatal("protected content leaked")
	}
}

func TestAccessibilityMenuCheckRoles(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 400}
	menu := &Widget{ID: "menu", Kind: DropdownKind, Bounds: Rect{W: 180, H: 32}, Options: []SelectOption{
		{Value: "check", Label: "Check item", Kind: MenuCheckbox},
		{Value: "radio", Label: "Radio item", Kind: MenuRadio},
	}}
	addWidget(t, app, menu)
	if err := app.OpenMenu("menu"); err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, node := range app.AccessibilityTree() {
		want, ok := map[string]AccessibilityRole{"Check item": AccessibilityMenuItemCheckbox, "Radio item": AccessibilityMenuItemRadio}[node.Name]
		if !ok {
			continue
		}
		found++
		if node.Role != want || node.Checked != AccessibilityFalse {
			t.Fatalf("menu role/state: %+v", node)
		}
		if !app.PerformAccessibilityAction(node.ID, AccessibilityActivate) {
			t.Fatal("menu action rejected")
		}
	}
	if found != 2 {
		t.Fatalf("menu check items=%d", found)
	}
}
