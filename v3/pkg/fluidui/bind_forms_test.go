package fluidui

import (
	"slices"
	"strings"
	"testing"
)

// laidOut gives a UI a real measurer and viewport, so pointer input lands.
func laidOut(t *testing.T, view *UI) {
	t.Helper()
	renderer, err := newTestRenderer(800, 600, 1, NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { renderer.Close() })
	view.MeasureWidget = renderer.MeasureWidget
	view.Viewport = Rect{W: 800, H: 600}
	settleLayout(t, view)
}

func settleLayout(t *testing.T, view *UI) {
	t.Helper()
	view.Flush()
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
}

// click presses a widget through ordinary hit testing.
func clickWidget(t *testing.T, view *UI, id string) {
	t.Helper()
	settleLayout(t, view)
	for _, w := range view.Inspect() {
		if w.ID == id {
			x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
			view.PointerDown(x, y)
			view.PointerUp(x, y)
			return
		}
	}
	t.Fatalf("no widget %q", id)
}

func accordion(id string) Element {
	return idNewAccordion(id, AccordionProps{Collapsible: true, Items: []AccordionItem{
		{Value: "one", Title: "One", Children: []Element{idText(id+"-one", "first")}},
		{Value: "two", Title: "Two", Children: []Element{idText(id+"-two", "second")}},
	}})
}

func TestAnAccordionHoldsItsOpenSections(t *testing.T) {
	open := NewProperty("")
	view := mountTree(t, accordion("a").BindValue(open))
	laidOut(t, view)
	clickWidget(t, view, "a::one::trigger")
	if open.Get() != "one" {
		t.Fatalf("a click wrote %q", open.Get())
	}
	open.Set("two")
	settleLayout(t, view)
	if widget(t, view, "a::one::trigger").Checked || !widget(t, view, "a::two::trigger").Checked {
		t.Fatal("the value did not reach the sections")
	}
	if !widget(t, view, "a::one::content").Hidden || widget(t, view, "a::two::content").Hidden {
		t.Fatal("the sections' content did not follow")
	}
}

func TestAnAccordionOpens(t *testing.T) {
	open := NewProperty(false)
	view := mountTree(t, accordion("a").BindOpen(open))
	laidOut(t, view)
	open.Set(true)
	settleLayout(t, view)
	if !widget(t, view, "a::one::trigger").Checked || widget(t, view, "a::two::trigger").Checked {
		t.Fatal("true should open the first section")
	}
	clickWidget(t, view, "a::one::trigger")
	if open.Get() {
		t.Fatal("closing the last section did not reach the property")
	}
	clickWidget(t, view, "a::two::trigger")
	if !open.Get() {
		t.Fatal("opening any section did not reach the property")
	}
	open.Set(false)
	settleLayout(t, view)
	if widget(t, view, "a::two::trigger").Checked {
		t.Fatal("false should close every section")
	}
}

func TestAnAccordionDisablesItsHeadersOnly(t *testing.T) {
	enabled := NewProperty(true)
	view := mountTree(t, accordion("a").BindEnabled(enabled))
	enabled.Set(false)
	view.Flush()
	if !widget(t, view, "a::one::trigger").Disabled || widget(t, view, "a").Disabled {
		t.Fatal("the headers should go, and the root stay")
	}
}

func TestAPaginationHoldsItsPage(t *testing.T) {
	page := NewProperty("1")
	view := mountTree(t, idNewPagination("p", PaginationProps{Pages: 5}).BindValue(page))
	laidOut(t, view)
	clickWidget(t, view, "p::3")
	if page.Get() != "3" {
		t.Fatalf("a click wrote %q", page.Get())
	}
	page.Set("5")
	view.Flush()
	if !widget(t, view, "p::5").Checked || widget(t, view, "p::3").Checked {
		t.Fatal("the value did not reach the pages")
	}
}

func TestABreadcrumbHoldsWhereYouAre(t *testing.T) {
	place := NewProperty("docs")
	view := mountTree(t, idNewBreadcrumb("b", BreadcrumbProps{Items: []BreadcrumbItem{
		{Value: "home", Text: "Home"}, {Value: "docs", Text: "Docs", Current: true}}}).BindValue(place))
	laidOut(t, view)
	clickWidget(t, view, "b::home")
	if place.Get() != "home" {
		t.Fatalf("a click wrote %q", place.Get())
	}
	view.Flush()
	if !widget(t, view, "b::home").Checked || widget(t, view, "b::docs").Checked {
		t.Fatal("the current item did not move")
	}
}

func TestATimePickerHoldsATime(t *testing.T) {
	at := NewProperty("09:30:00")
	view := mountTree(t, idNewTimePicker("t", TimePickerProps{}).BindValue(at))
	if got, err := view.TimePickerValue("t"); err != nil || got != (TimeOfDay{Hour: 9, Minute: 30}) {
		t.Fatalf("%v %v", got, err)
	}
	if err := view.StepTimePicker("t", 1); err != nil {
		t.Fatal(err)
	}
	if at.Get() != "09:31:00" {
		t.Fatalf("a step wrote %q", at.Get())
	}
	at.Set("not a time")
	var refused *ActionError
	view.OnActionError = func(failure *ActionError) bool { refused = failure; return true }
	view.Flush()
	if refused == nil {
		t.Fatal("a value that is not a time passed silently")
	}
}

func TestAMenuWritesWhatIsPicked(t *testing.T) {
	picked := NewProperty("")
	options := []SelectOption{{Value: "new", Label: "New"}}
	view := mountTree(t,
		idNewDropdownMenu("menu", "File", DropdownMenuProps{Options: options}).BindValue(picked),
		idNewContextMenu("context", ContextMenuProps{Options: options}).BindValue(picked))
	view.Dispatch(Event{Type: Click, ID: "menu"}) // opening it picks nothing
	if picked.Get() != "" {
		t.Fatalf("opening wrote %q", picked.Get())
	}
	view.Dispatch(Event{Type: Click, ID: "menu", Value: "new"})
	if picked.Get() != "new" {
		t.Fatalf("a pick wrote %q", picked.Get())
	}
	picked.Set("")
	view.Dispatch(Event{Type: Click, ID: "context", Value: "new"})
	if picked.Get() != "new" {
		t.Fatalf("a context pick wrote %q", picked.Get())
	}
}

func TestAColorPickerBinds(t *testing.T) {
	tint := NewProperty("")
	view := NewUI()
	t.Cleanup(view.Close)
	picker := NewColorPicker(ColorPickerOptions{})
	if _, err := picker.BindValue(tint); err == nil {
		t.Fatal("a picker with no widgets bound")
	}
	if err := view.AddWidgets(picker.Widgets(view, "tint", "")...); err != nil {
		t.Fatal(err)
	}
	unbind, err := picker.BindValue(tint)
	if err != nil {
		t.Fatal(err)
	}
	tint.Set("#112233")
	view.Flush()
	if got := FormatHexColor(picker.Color(), false); got != "#112233" {
		t.Fatalf("the picker shows %s", got)
	}
	want, _ := ParseHexColor("#445566")
	picker.change(want)
	if tint.Get() != "#445566" {
		t.Fatalf("a change wrote %q", tint.Get())
	}
	var refused *ActionError
	view.OnActionError = func(failure *ActionError) bool { refused = failure; return true }
	tint.Set("blue-ish")
	view.Flush()
	if refused == nil {
		t.Fatal("a value that is not a colour passed silently")
	}
	unbind()
	if len(tint.watchers) != 0 {
		t.Fatalf("%d watchers", len(tint.watchers))
	}
}

func TestATreeViewHoldsItsSelection(t *testing.T) {
	var tree *TreeView
	selected := NewProperty("a")
	view := mountTree(t, idNewTreeView("tree", TreeViewOptions{Nodes: []TreeNode{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}}}).Into(&tree).BindValue(selected))
	if tree.State().Selected != "a" {
		t.Fatalf("the first value did not show: %q", tree.State().Selected)
	}
	tree.choose("b")
	if selected.Get() != "b" {
		t.Fatalf("a choice wrote %q", selected.Get())
	}
	selected.Set("a")
	view.Flush()
	if tree.State().Selected != "a" {
		t.Fatalf("the tree shows %q", tree.State().Selected)
	}
}

func TestASidebarHoldsWhereYouAre(t *testing.T) {
	var sidebar *Sidebar
	active := NewProperty("one")
	view := mountTree(t, idNewSidebar("nav", SidebarOptions{Items: []SidebarItem{{Value: "one", Text: "One"}, {Value: "two", Text: "Two"}}}).Into(&sidebar).BindValue(active))
	if sidebar.State().Active != "one" {
		t.Fatalf("the first value did not show: %q", sidebar.State().Active)
	}
	sidebar.navigate("two")
	if active.Get() != "two" {
		t.Fatalf("navigating wrote %q", active.Get())
	}
	active.Set("one")
	view.Flush()
	if sidebar.State().Active != "one" {
		t.Fatalf("the sidebar shows %q", sidebar.State().Active)
	}
}

func TestATagInputEditsItsItems(t *testing.T) {
	var tags *TagInput
	held := NewProperty([]string{"a"})
	view := mountTree(t, idNewTagInput("tags", TagInputOptions{}).Into(&tags).BindItems(held))
	if !slices.Equal(tags.Tags(), []string{"a"}) {
		t.Fatalf("the first value did not show: %v", tags.Tags())
	}
	if err := tags.AddTag("b"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(held.Get(), []string{"a", "b"}) {
		t.Fatalf("adding wrote %v", held.Get())
	}
	held.Set([]string{"c"})
	view.Flush()
	if !slices.Equal(tags.Tags(), []string{"c"}) {
		t.Fatalf("the input shows %v", tags.Tags())
	}
}

func TestViewsOfTextShowIt(t *testing.T) {
	var plain *TextView
	var rich *MarkdownView
	text := NewProperty("first")
	view := mountTree(t, idNewTextView("plain", TextViewOptions{}).Into(&plain).BindText(text), idNewMarkdownView("rich", MarkdownViewOptions{}).Into(&rich).BindText(text))
	text.Set("second")
	view.Flush()
	if plain.Text() != "second" || rich.Text() != "second" {
		t.Fatalf("%q %q", plain.Text(), rich.Text())
	}
}

func TestADrawerOpens(t *testing.T) {
	open := NewProperty(false)
	var drawer *Drawer
	view := mountTree(t, idNewDrawer("drawer", DrawerOptions{Title: "Hello"}).Into(&drawer).BindOpen(open))
	laidOut(t, view)
	open.Set(true)
	view.Flush()
	if !widget(t, view, "drawer").Open {
		t.Fatal("the drawer did not open")
	}
	if err := drawer.Close(); err != nil {
		t.Fatal(err)
	}
	if open.Get() {
		t.Fatal("closing did not reach the property")
	}
}

func TestActionsReachTheNewForms(t *testing.T) {
	ran := make(chan string, 2)
	note := func(name string) func() error {
		return func() error { ran <- name; return nil }
	}
	view := mountTree(t,
		idNewTimePicker("time", TimePickerProps{}).Do(note("time")),
		idNewBreadcrumb("crumbs", BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}}}).Do(note("crumbs")))
	view.Dispatch(Event{Type: Change, ID: "time", Value: TimeOfDay{Hour: 1}})
	view.Dispatch(Event{Type: Click, ID: "crumbs::home"})
	if first, second := receive(t, ran), receive(t, ran); first != "time" || second != "crumbs" {
		t.Fatalf("%s then %s", first, second)
	}
}

// Anything a kind cannot do still fails AddTree, says what, and registers nothing.
func TestWhatCannotBindSaysSo(t *testing.T) {
	text, on, number, list := NewProperty(""), NewProperty(false), NewProperty(0.0), NewProperty([]string{})
	crumbs := func(id string) Element {
		return idNewBreadcrumb(id, BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}}})
	}
	for name, test := range map[string]struct {
		element Element
		want    string
	}{
		"text has no value":             {idText("x", "").BindValue(text), "text cannot bind value"},
		"a slider holds no text":        {idSlider("x").BindValue(text), "slider cannot bind value"},
		"an input holds no number":      {idInput("x").BindNumber(number), "input cannot bind number"},
		"a button is not checked":       {idButton("x", "").BindChecked(on), "button cannot bind checked"},
		"plain flex holds nothing":      {idFlexColumn("x").BindValue(text), "flex cannot bind value"},
		"a group nested is not its own": {idFlexColumn("x", crumbs("inner")).BindValue(text), "flex cannot bind value"},
		"pagination does not open":      {idNewPagination("x", PaginationProps{Pages: 2}).BindOpen(on), "flex cannot bind open"},
		"a radio group does not open":   {idNewRadioGroup("x", RadioGroupProps{Options: []Choice{{Value: "a", Text: "A"}}}).BindOpen(on), "flex cannot bind open"},
		"a breadcrumb is not a number":  {crumbs("x").BindNumber(number), "flex cannot bind number"},
		"text has no items":             {idText("x", "").BindItems(list), "text cannot bind items"},
		"a text view has no value":      {idNewTextView("x", TextViewOptions{}).BindValue(text), "cannot bind value"},
		"a tag input has no value":      {idNewTagInput("x", TagInputOptions{}).BindValue(text), "cannot bind value"},
		"a tree has no text":            {idNewTreeView("x", TreeViewOptions{}).BindText(text), "cannot bind text"},
		"an accordion of nothing":       {idNewAccordion("x", AccordionProps{}).BindOpen(on), "flex cannot bind open"},
	} {
		t.Run(name, func(t *testing.T) {
			view := NewUI()
			err := view.AddTree(test.element)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("got %v, want %q", err, test.want)
			}
			if _, ok := view.Lookup("x"); ok {
				t.Fatal("a tree that cannot bind was registered")
			}
		})
	}
}

func TestABindFailureFromTheLiveFormSaysSo(t *testing.T) {
	view := mountTree(t, idText("label", ""))
	if _, err := Bind(view, "label", Ref[bool](NewProperty(false)), Target[bool]{Name: "open"}); err == nil || !strings.Contains(err.Error(), "cannot bind open") {
		t.Fatalf("got %v", err)
	}
	if _, err := Bind(view, "label", Ref[int](NewProperty(0)), Target[int]{Name: "value"}); err == nil {
		t.Fatal("a target the toolkit does not have was accepted without Apply")
	}
	if _, err := Bind(view, "label", Ref[float64](NewProperty(0.0)), Target[float64]{Name: "value"}); err == nil || !strings.Contains(err.Error(), "cannot bind number") {
		t.Fatalf("got %v", err)
	}
}

func TestBoundCommandIgnoresWhatIsTypedInItsSearch(t *testing.T) {
	picked := NewProperty("")
	view := NewUI()
	var failures []error
	view.OnActionError = func(failure *ActionError) bool {
		failures = append(failures, failure)
		return true
	}
	if err := view.AddTree(idNewCommand("list", CommandProps{Options: CommandOptions{Items: []CommandItem{{ID: "one", Text: "One"}}}}).BindValue(picked)); err != nil {
		t.Fatal(err)
	}
	view.Dispatch(Event{ID: "list::input", Type: Change, Value: "on"})
	view.Flush()
	if got := picked.Get(); got != "" {
		t.Fatalf("typing chose %q", got)
	}
	view.Dispatch(Event{ID: "list", Type: Commit, Value: CommandSelection{ID: "one"}})
	view.Flush()
	if got := picked.Get(); got != "one" {
		t.Fatalf("picked = %q", got)
	}
	if len(failures) != 0 {
		t.Fatal(failures)
	}
}
