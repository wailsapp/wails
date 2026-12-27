package fluidui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// AccessibilityRoles lists every role constant but presentation, once, so an
// adapter's test over it covers every role a UI can publish.
func TestAccessibilityRolesListsEveryRole(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "accessibility.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var declared []AccessibilityRole
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			if ident, ok := value.Type.(*ast.Ident); !ok || ident.Name != "AccessibilityRole" {
				continue
			}
			for _, v := range value.Values {
				role, err := strconv.Unquote(v.(*ast.BasicLit).Value)
				if err != nil {
					t.Fatal(err)
				}
				if AccessibilityRole(role) != AccessibilityPresentation {
					declared = append(declared, AccessibilityRole(role))
				}
			}
		}
	}
	listed := AccessibilityRoles()
	seen := map[AccessibilityRole]bool{}
	for _, role := range listed {
		if seen[role] {
			t.Fatalf("%q is listed twice", role)
		}
		seen[role] = true
	}
	slices.Sort(declared)
	slices.Sort(listed)
	if !reflect.DeepEqual(declared, listed) {
		t.Fatalf("declared %q\nlisted   %q", declared, listed)
	}
}

// ownedBy says whether n is the widget id's node or one it publishes for its
// parts, such as an open menu's rows.
func ownedBy(n AccessibilityNode, id string) bool {
	return n.WidgetID == id || strings.HasPrefix(n.WidgetID, id+"::a11y:")
}

func rolesByWidget(ui *UI) map[string]AccessibilityNode {
	nodes := map[string]AccessibilityNode{}
	for _, n := range ui.AccessibilityTree() {
		if _, ok := nodes[n.WidgetID]; !ok {
			nodes[n.WidgetID] = n
		}
	}
	return nodes
}

// A typography heading is a heading at its level, named by its words; other
// typography is text. Neither was in the tree before.
func TestTypographyPublishesHeadings(t *testing.T) {
	ui := NewUI()
	if err := ui.AddTree(
		idNewTypography("h1", "Invoices", TypographyProps{Style: Heading1}),
		idNewTypography("h2", "Overdue", TypographyProps{Style: Heading2}),
		idNewTypography("h3", "This week", TypographyProps{Style: Heading3}),
		idNewTypography("h4", "Today", TypographyProps{Style: Heading4}),
		idNewTypography("body", "Three are late.", TypographyProps{}),
		idNewTypography("muted", "Updated now", TypographyProps{Style: MutedText}),
	); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 400}); err != nil {
		t.Fatal(err)
	}
	nodes := rolesByWidget(ui)
	for level, want := range []struct{ id, name string }{{"h1", "Invoices"}, {"h2", "Overdue"}, {"h3", "This week"}, {"h4", "Today"}} {
		n := nodes[want.id]
		if n.Role != AccessibilityHeading || n.Name != want.name || n.Level != level+1 {
			t.Fatalf("%s: %+v", want.id, n)
		}
	}
	for id, name := range map[string]string{"body": "Three are late.", "muted": "Updated now"} {
		if n := nodes[id]; n.Role != AccessibilityText || n.Name != name || n.Level != 0 {
			t.Fatalf("%s: %+v", id, n)
		}
	}
}

// AccessibilityOptions.Level sets a heading's level, kept within 1 to 6, and
// means nothing for another role.
func TestHeadingLevelFromOptions(t *testing.T) {
	ui := NewUI()
	for _, w := range []*Widget{
		{ID: "deep", Kind: TextKind, Text: "Deep", Accessibility: &AccessibilityOptions{Role: AccessibilityHeading, Level: 9}},
		{ID: "shallow", Kind: TextKind, Text: "Shallow", Accessibility: &AccessibilityOptions{Role: AccessibilityHeading, Level: -2}},
		{ID: "unset", Kind: TextKind, Text: "Unset", Accessibility: &AccessibilityOptions{Role: AccessibilityHeading}},
		{ID: "plain", Kind: TextKind, Text: "Plain", Accessibility: &AccessibilityOptions{Level: 3}},
	} {
		addWidget(t, ui, w)
	}
	nodes := rolesByWidget(ui)
	for id, want := range map[string]struct {
		role  AccessibilityRole
		level int
	}{"deep": {AccessibilityHeading, 6}, "shallow": {AccessibilityHeading, 1}, "unset": {AccessibilityHeading, 0}, "plain": {AccessibilityText, 0}} {
		if n := nodes[id]; n.Role != want.role || n.Level != want.level {
			t.Fatalf("%s: %+v", id, n)
		}
	}
}

// A menu bar is a menu bar whose titles are menu bar items, each of which
// says it opens a menu and whether that menu is open, however the bar was
// made.
func TestMenubarPublishesAMenuBar(t *testing.T) {
	options := MenubarOptions{Menus: []MenubarMenu{
		{ID: "file", Label: "File", Items: []SelectOption{{Value: "open", Label: "Open"}}},
		{ID: "edit", Label: "Edit", Items: []SelectOption{{Value: "copy", Label: "Copy"}}},
	}}
	check := func(t *testing.T, ui *UI, id string) {
		t.Helper()
		if err := ui.Layout(Rect{W: 600, H: 400}); err != nil {
			t.Fatal(err)
		}
		bar := accessibleNode(t, ui, id)
		if bar.Role != AccessibilityMenuBar {
			t.Fatalf("the bar: %+v", bar)
		}
		for _, title := range []struct{ id, name string }{{id + "::file", "File"}, {id + "::edit", "Edit"}} {
			n := accessibleNode(t, ui, title.id)
			if n.Role != AccessibilityMenuBarItem || n.Name != title.name || n.Parent != bar.ID || n.Popup != AccessibilityMenu || n.Expanded != AccessibilityFalse {
				t.Fatalf("%s: %+v", title.id, n)
			}
		}
		if err := ui.OpenMenu(id + "::file"); err != nil {
			t.Fatal(err)
		}
		if n := accessibleNode(t, ui, id+"::file"); n.Expanded != AccessibilityTrue {
			t.Fatalf("an open title: %+v", n)
		}
		roles := map[AccessibilityRole]bool{}
		for _, n := range ui.AccessibilityTree() {
			if ownedBy(n, id+"::file") && n.WidgetID != id+"::file" {
				roles[n.Role] = true
			}
		}
		if !roles[AccessibilityMenu] || !roles[AccessibilityMenuItem] || roles[AccessibilityListBox] {
			t.Fatalf("a title's menu published %v", roles)
		}
	}
	t.Run("AddMenubar", func(t *testing.T) {
		ui := NewUI()
		added := options
		added.ID = "bar"
		if _, err := ui.AddMenubar(added); err != nil {
			t.Fatal(err)
		}
		check(t, ui, "bar")
	})
	t.Run("NewMenubar", func(t *testing.T) {
		ui := NewUI()
		if err := ui.AddTree(NewMenubar(options).ID("bar")); err != nil {
			t.Fatal(err)
		}
		check(t, ui, "bar")
	})
	t.Run("AdoptMenubar", func(t *testing.T) {
		ui := NewUI()
		label := "Application"
		root := &Widget{ID: "bar", Accessibility: &AccessibilityOptions{Label: &label}}
		if _, children, err := AdoptMenubar(uihost.Key{}, root, options); err != nil {
			t.Fatal(err)
		} else if err := ui.Add(root); err != nil {
			t.Fatal(err)
		} else {
			for _, child := range children {
				if err := ui.Add(child); err != nil {
					t.Fatal(err)
				}
			}
		}
		check(t, ui, "bar")
		if bar := accessibleNode(t, ui, "bar"); bar.Name != label {
			t.Fatalf("an adopted bar lost its label: %+v", bar)
		}
	})
}

// listBoxNodes is the open list box and its rows.
func listBoxNodes(ui *UI) (box AccessibilityNode, rows []AccessibilityNode, byName map[string]AccessibilityNode) {
	byName = map[string]AccessibilityNode{}
	for _, n := range ui.AccessibilityTree() {
		switch {
		case n.Role == AccessibilityListBox:
			box = n
		case box.ID != 0 && n.Parent == box.ID:
			rows = append(rows, n)
			byName[n.Name] = n
		}
	}
	return box, rows, byName
}

// A flat select's open list is a list box of options under the select, with
// its labels as text and its separators as separators. The committed choice
// is selected and the keyboard's row focused.
func TestSelectListPublishesAListBox(t *testing.T) {
	ui, w := filterSelectFixture(t)
	w.FilterMenu, w.Choice = false, "columns"
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	box, rows, byName := listBoxNodes(ui)
	trigger := accessibleNode(t, ui, w.ID)
	if box.ID == 0 || box.Parent != trigger.ID || trigger.Role != AccessibilityComboBox || trigger.Expanded != AccessibilityTrue {
		t.Fatalf("box %+v trigger %+v", box, trigger)
	}
	roles := map[AccessibilityRole]int{}
	for _, r := range rows {
		roles[r.Role]++
	}
	if roles[AccessibilityOption] != 7 || roles[AccessibilityText] != 1 || roles[AccessibilitySeparator] != 1 || len(rows) != 9 {
		t.Fatalf("rows %v", roles)
	}
	if byName["Fields"].Role != AccessibilityText || byName["Columns"].Selected != AccessibilityTrue || byName["Bind"].Selected != AccessibilityFalse {
		t.Fatalf("rows %+v", byName)
	}
	if byName["Number formats"].Role != AccessibilityOption || !byName["Number formats"].Disabled {
		t.Fatalf("a disabled option: %+v", byName["Number formats"])
	}
	if got := focusedNodes(ui); !reflect.DeepEqual(got, []string{"Columns"}) {
		t.Fatalf("focused %v", got)
	}
	if !ui.PerformAccessibilityAction(byName["Rules"].ID, AccessibilityActivate) || w.Choice != "rules" {
		t.Fatalf("Activate chose %q", w.Choice)
	}
}

// focusedNodes are the names of the nodes with accessible focus.
func focusedNodes(ui *UI) []string {
	var focused []string
	for _, n := range ui.AccessibilityTree() {
		if n.Focused {
			focused = append(focused, n.Name)
		}
	}
	return focused
}

// Deferred from the menu filter's port: a filtering list box publishes only
// the filter line and the matches, and the first match has focus.
func TestFilterMenuAccessibilityFollowsTheFilter(t *testing.T) {
	ui, w := filterSelectFixture(t)
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.TextInput("ru")
	_, rows, byName := listBoxNodes(ui)
	var names []string
	for _, r := range rows {
		names = append(names, r.Name)
	}
	if !reflect.DeepEqual(names, []string{"Filter: ru", "Rules"}) {
		t.Fatalf("published rows %q", names)
	}
	if !byName["Rules"].Focused || byName["Rules"].Role != AccessibilityOption {
		t.Fatalf("the first match: %+v", byName["Rules"])
	}
	if byName["Filter: ru"].Role != AccessibilityText {
		t.Fatalf("the filter line is published as %v", byName["Filter: ru"].Role)
	}
	if got := focusedNodes(ui); !reflect.DeepEqual(got, []string{"Rules"}) {
		t.Fatalf("focused %v", got)
	}
}

// Deferred from the nested select's port: screen readers hear a nested
// select's list as a menu of radio items, the committed choice the one that
// is on, and a submenu's row as a menu item that is expanded while its
// submenu is open. Activate on a submenu's row chooses it. A flat select
// stays a list box of options.
func TestNestedSelectPublishesAMenu(t *testing.T) {
	ui, w, _ := nestedSelectFixture(t, false)
	w.Choice = "invoice.customer.name"
	if err := ui.OpenSelect(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.openSubmenu(0, 3, true)
	nodes := map[string]AccessibilityNode{}
	var menus []AccessibilityNode
	for _, n := range ui.AccessibilityTree() {
		if !ownedBy(n, w.ID) {
			continue
		}
		if n.Role == AccessibilityMenu {
			menus = append(menus, n)
		}
		nodes[string(n.Role)+":"+n.Name] = n
	}
	trigger := accessibleNode(t, ui, w.ID)
	parent := nodes["menu-item:invoice ▸ customer"]
	name, issued := nodes["menu-item-radio:name · text"], nodes["menu-item-radio:invoice ▸ issued · date"]
	if trigger.Role != AccessibilityComboBox || trigger.Expanded != AccessibilityTrue || len(menus) != 2 || parent.Expanded != AccessibilityTrue || parent.Parent != menus[0].ID || name.Parent != menus[1].ID {
		t.Fatalf("the menu tree: trigger %+v menus %+v parent %+v name %+v", trigger, menus, parent, name)
	}
	if name.Checked != AccessibilityTrue || issued.Checked != AccessibilityFalse {
		t.Fatalf("checked: name %v, issued %v", name.Checked, issued.Checked)
	}
	for key := range nodes {
		if strings.HasPrefix(key, "list-box:") || strings.HasPrefix(key, "option:") {
			t.Fatalf("a nested select published %q", key)
		}
	}
	if !ui.PerformAccessibilityAction(nodes["menu-item-radio:region · text"].ID, AccessibilityActivate) || w.Choice != "invoice.customer.region" {
		t.Fatalf("Activate chose %q", w.Choice)
	}

	flat := &Widget{ID: "flat", Kind: SelectKind, Bounds: Rect{20, 100, 200, 36}, Options: []SelectOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}}
	addWidget(t, ui, flat)
	if err := ui.OpenSelect(flat.ID); err != nil {
		t.Fatal(err)
	}
	roles := map[AccessibilityRole]bool{}
	for _, n := range ui.AccessibilityTree() {
		if ownedBy(n, flat.ID) {
			roles[n.Role] = true
		}
	}
	if !roles[AccessibilityListBox] || !roles[AccessibilityOption] || roles[AccessibilityMenu] {
		t.Fatalf("a flat select published %v", roles)
	}
}

// A dropdown's menu stays a menu, its rows menu items.
func TestDropdownMenuStaysAMenu(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "more", Kind: DropdownKind, Text: "More", Bounds: Rect{W: 100, H: 30}, Options: []SelectOption{
		{Value: "run", Label: "Run"}, {Value: "wrap", Label: "Wrap", Kind: MenuCheckbox, Checked: true}, {Value: "dark", Label: "Dark", Kind: MenuRadio},
	}})
	if err := ui.OpenMenu("more"); err != nil {
		t.Fatal(err)
	}
	if more := accessibleNode(t, ui, "more"); more.Role != AccessibilityButton || more.Popup != AccessibilityMenu || more.Expanded != AccessibilityTrue {
		t.Fatalf("the dropdown: %+v", more)
	}
	roles := map[string]AccessibilityRole{}
	for _, n := range ui.AccessibilityTree() {
		if n.WidgetID != "more" {
			roles[n.Name] = n.Role
		}
	}
	want := map[string]AccessibilityRole{"More": AccessibilityMenu, "Run": AccessibilityMenuItem, "Wrap": AccessibilityMenuItemCheckbox, "Dark": AccessibilityMenuItemRadio}
	for name, role := range want {
		if roles[name] != role {
			t.Fatalf("%s is %q, want %q (all %v)", name, roles[name], role, roles)
		}
	}
	for _, role := range roles {
		if role == AccessibilityListBox || role == AccessibilityOption {
			t.Fatalf("a dropdown published %v", roles)
		}
	}
}

// A polite toast is a status, an assertive one an alert, and a status is a
// polite live region whatever published it.
func TestToastsAreStatusesOrAlerts(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 800, H: 600}
	toaster, err := ui.AddToaster(ToasterOptions{ID: "toaster"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(ToastOptions{ID: "saved", Title: "Saved", Persistent: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(ToastOptions{ID: "failed", Title: "Export failed", Variant: Destructive, Persistent: true}); err != nil {
		t.Fatal(err)
	}
	addWidget(t, ui, &Widget{ID: "progress", Kind: TextKind, Text: "3 of 9", Accessibility: &AccessibilityOptions{Role: AccessibilityStatus}})
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]struct {
		role AccessibilityRole
		live AccessibilityLive
	}{"saved": {AccessibilityStatus, AccessibilityLivePolite}, "failed": {AccessibilityAlert, AccessibilityLiveAssertive}, "progress": {AccessibilityStatus, AccessibilityLivePolite}} {
		if n := accessibleNode(t, ui, id); n.Role != want.role || n.Live != want.live {
			t.Fatalf("%s: %+v", id, n)
		}
	}
}

// A toast's announcement says its title and description once each, though
// its title and description are text inside it too; other repeated text is
// said each time.
func TestLiveRegionSaysEachSentenceOnce(t *testing.T) {
	regions := accessibilityLiveRegions([]AccessibilityNode{
		{ID: 1, Role: AccessibilityStatus, Live: AccessibilityLivePolite, Name: "Saved", Description: "Your changes are safe"},
		{ID: 2, Parent: 1, Role: AccessibilityText, Name: "Saved"},
		{ID: 3, Parent: 1, Role: AccessibilityText, Name: "Your changes are safe"},
		{ID: 4, Parent: 1, Role: AccessibilityHeading, Name: "Next"},
	})
	if len(regions) != 1 || regions[0].words != "Saved. Your changes are safe. Next." {
		t.Fatalf("regions %+v", regions)
	}
	// Text inside that repeats other text inside is still said each time.
	regions = accessibilityLiveRegions([]AccessibilityNode{
		{ID: 1, Role: AccessibilityStatus, Live: AccessibilityLivePolite},
		{ID: 2, Parent: 1, Role: AccessibilityText, Name: "Connecting"},
		{ID: 3, Parent: 1, Role: AccessibilityText, Name: "Failed"},
		{ID: 4, Parent: 1, Role: AccessibilityText, Name: "Connecting"},
	})
	if len(regions) != 1 || regions[0].words != "Connecting. Failed. Connecting." {
		t.Fatalf("regions %+v", regions)
	}
}
