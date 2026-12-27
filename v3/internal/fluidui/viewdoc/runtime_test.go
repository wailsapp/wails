package viewdoc

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uitest"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestRuntimeSupportIsDeclaredForTheWholeCatalogue(t *testing.T) {
	for _, spec := range Components() {
		if got := RuntimeSupported(spec.Type); got != spec.Runtime {
			t.Errorf("%s: RuntimeSupported = %v, spec = %v", spec.Type, got, spec.Runtime)
		}
		if spec.Runtime != (RuntimeProblem(spec.Type) == "") {
			t.Errorf("%s: runtime %v with problem %q", spec.Type, spec.Runtime, RuntimeProblem(spec.Type))
		}
	}
	for name := range runtimeUnsupported {
		if _, known := Component(name); !known {
			t.Errorf("%s is listed but is not in the catalogue", name)
		}
	}
	if RuntimeSupported("not-a-component") {
		t.Error("an unknown component is supported")
	}
}

// Library defaults must not place a refused component in a view.
func TestRuntimeComponentsOnlyContainRuntimeComponents(t *testing.T) {
	for _, spec := range Components() {
		if !spec.Runtime {
			continue
		}
		node, err := NewNode(spec.Type, "n")
		if err != nil {
			t.Fatal(err)
		}
		node.Walk(func(child *Node) bool {
			if !RuntimeSupported(child.Type) {
				t.Errorf("%s brings refused child %s", spec.Type, child.Type)
			}
			return true
		})
	}
}

func TestPageWindowKeepsFivePagesWithinRange(t *testing.T) {
	for _, test := range []struct {
		pages, current int
		want           []int
	}{
		{3, 2, []int{1, 2, 3}},
		{10, 1, []int{1, 2, 3, 4, 5}},
		{10, 6, []int{4, 5, 6, 7, 8}},
		{10, 10, []int{6, 7, 8, 9, 10}},
		{1, 1, []int{1}},
	} {
		if got := pageWindow(test.pages, test.current); !slices.Equal(got, test.want) {
			t.Errorf("pageWindow(%d, %d) = %v", test.pages, test.current, got)
		}
	}
}

func TestLinkTargetAcceptsOnlyWebAddresses(t *testing.T) {
	for href, want := range map[string]string{
		"https://wails.io":    "https://wails.io",
		"http://a.b/c":        "http://a.b/c",
		"mailto:a@b.c":        "mailto:a@b.c",
		"file:///etc/passwd":  "",
		"javascript:alert(1)": "",
		"/usr/bin/calc":       "",
		"":                    "",
	} {
		if got := LinkTarget(&Node{Type: "link", Props: map[string]any{"href": href}}); got != want {
			t.Errorf("%q gave %q", href, got)
		}
	}
}

func compileWithUI(t *testing.T, window *Window) *fluidui.UI {
	t.Helper()
	view := fluidui.NewUI()
	widgets, _, err := BuildWidgetsWithOptions(window, "", RenderOptions{UI: view})
	if err != nil {
		t.Fatal(err)
	}
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	return view
}

func TestWindowBarsStayOutsideTheScrollingPage(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Props: map[string]any{"scroll": true}, Children: []*Node{
		{ID: "body", Type: "text"}, {ID: "status", Type: "statusbar"}, {ID: "bar", Type: "titlebar"},
	}}
	view := compileWithUI(t, &Window{Width: 400, Height: 300, Root: root})
	var order []string
	for _, info := range view.Inspect() {
		if info.Parent == WidgetID("page") {
			order = append(order, info.ID)
		}
	}
	want := []string{WidgetID("bar"), WidgetID("page") + "::viewport", WidgetID("status")}
	if !slices.Equal(order, want) {
		t.Fatalf("page children = %v", order)
	}
}

func TestStartAlignmentGivesWayToTheParent(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Props: map[string]any{"scroll": false}, Children: []*Node{
		{ID: "centred", Type: "row", Children: []*Node{{ID: "a", Type: "button"}}},
		{ID: "stacked", Type: "column", Children: []*Node{{ID: "b", Type: "button"}}},
		{ID: "chosen", Type: "row", Children: []*Node{{ID: "c", Type: "button", Style: map[string]string{"align-self": "flex-start"}}}},
	}}
	view := compileWithUI(t, &Window{Width: 400, Height: 300, Root: root})
	for id, want := range map[string]fluidui.FlexAlign{"a": fluidui.AlignAuto, "b": fluidui.AlignStart, "c": fluidui.AlignStart} {
		widget, _ := view.Lookup(WidgetID(id))
		if widget.Flex.AlignSelf != want {
			t.Errorf("%s aligns %v", id, widget.Flex.AlignSelf)
		}
	}
}

func TestDialogIsAWindowCentredPanel(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Children: []*Node{{ID: "nest", Type: "column", Children: []*Node{
		{ID: "d", Type: "dialog", Props: map[string]any{"open": true, "closeButton": false}},
	}}}}
	view := compileWithUI(t, &Window{Width: 900, Height: 700, Root: root})
	view.Viewport = fluidui.Rect{W: 900, H: 700}
	if err := view.Layout(view.Viewport); err != nil {
		t.Fatal(err)
	}
	dialog, _ := view.Lookup(WidgetID("d"))
	if !dialog.HideClose {
		t.Fatal("closeButton was ignored")
	}
	bounds, _ := view.Bounds(dialog.ID)
	if centre := bounds.X + bounds.W/2; centre < 440 || centre > 460 {
		t.Fatalf("dialog is not centred in the window: %+v", bounds)
	}
}

func TestReadOnlyPropertyReachesTheControl(t *testing.T) {
	for _, typeName := range []string{"input", "search", "textarea"} {
		root := &Node{ID: "page", Type: "page", Children: []*Node{{ID: "n", Type: typeName, Props: map[string]any{"readonly": true}}}}
		view := compileWithUI(t, &Window{Width: 400, Height: 300, Root: root})
		if widget, _ := view.Lookup(WidgetID("n")); !widget.ReadOnly {
			t.Errorf("%s stayed editable", typeName)
		}
	}
}

func TestDisabledLabelledSelectDisablesItsControl(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Children: []*Node{{ID: "s", Type: "select", Props: map[string]any{"label": "Pick", "disabled": true}}}}
	view := compileWithUI(t, &Window{Width: 400, Height: 300, Root: root})
	if control, _ := view.Lookup(WidgetID("s") + "::control"); !control.Disabled {
		t.Fatal("the select control ignored disabled")
	}
}

func TestClockMeasuresItsWidestReading(t *testing.T) {
	root := &Node{ID: "page", Type: "page", Children: []*Node{{ID: "c", Type: "clock", Props: map[string]any{"showSeconds": true, "format": "12h"}}}}
	view := compileWithUI(t, &Window{Width: 400, Height: 300, Root: root})
	clock, _ := view.Lookup(WidgetID("c"))
	if clock.Text != "8:58:58 PM" {
		t.Fatalf("clock sized for %q", clock.Text)
	}
}

// pickedGroup is a toggle-group whose options are bound items, built into a UI with
// none of them yet, and the options it was built with.
func pickedGroup(t *testing.T, multiple bool) (*fluidui.UI, *Node, RenderOptions) {
	t.Helper()
	var group Node
	if err := json.Unmarshal([]byte(`{"id": "tags", "type": "toggle-group", "props": {"multiple": `+strconv.FormatBool(multiple)+`},
	  "bindings": {"items": {"source": "t.tags", "mode": "oneWay"}, "value": {"source": "t.picked", "mode": "twoWay"}}}`), &group); err != nil {
		t.Fatal(err)
	}
	if !ChoicesFromItems(&group) {
		t.Fatal("the group's options are not its items")
	}
	theme := fluidui.NeutralLight()
	ui := fluidui.NewUI()
	ui.MeasureWidget = measureFixed
	options := RenderOptions{Theme: &theme, UI: ui}
	widgets, _, err := BuildWidgetsWithOptions(&Window{ID: "main", Width: 600, Height: 400, Root: &Node{ID: "page", Type: "page", Children: []*Node{&group}}}, "", options)
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	return ui, &group, options
}

// checkedOptions are the values of a toggle-group's options that are on.
func checkedOptions(ui *fluidui.UI, n *Node) []string {
	var on []string
	for i := 0; ; i++ {
		option, ok := ui.Lookup(fmt.Sprintf("%s::option%d", WidgetID(n.ID), i))
		if !ok {
			return on
		}
		if option.Checked {
			on = append(on, option.Choice)
		}
	}
}

// TestAPickHeldBeforeItsOptionsIsNotLostByReadingIt: reading what a toggle-group of
// bound items holds before its options arrive gives the value set on it, and leaves
// it to show once they do.
func TestAPickHeldBeforeItsOptionsIsNotLostByReadingIt(t *testing.T) {
	ui, group, options := pickedGroup(t, true)
	SetChoice(ui, group, "a,b")
	if got := ChosenOf(ui, group); got != "a,b" {
		t.Errorf("with no options yet it holds %q, want a,b", got)
	}
	if err := SetItems(ui, group, []string{"a", "b", "c"}, options); err != nil {
		t.Fatal(err)
	}
	if got := checkedOptions(ui, group); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("once the options arrive %v are on, want a and b", got)
	}
}

// TestAUsersPickSurvivesTheItemsChanging: a toggle-group of bound items made again
// from its items keeps the options the user turned on, though nothing read them.
func TestAUsersPickSurvivesTheItemsChanging(t *testing.T) {
	ui, group, options := pickedGroup(t, true)
	if err := SetItems(ui, group, []string{"a", "b", "c"}, options); err != nil {
		t.Fatal(err)
	}
	input := uitest.App{Driver: uitest.Headless{UI: ui, Settle: func() error { return ui.Layout(fluidui.Rect{W: 600, H: 400}) }}}
	if err := input.Press(context.Background(), WidgetID("tags")+"::option1"); err != nil {
		t.Fatal(err)
	}
	if got := checkedOptions(ui, group); !slices.Equal(got, []string{"b"}) {
		t.Fatalf("pressing b turns on %v", got)
	}
	if err := SetItems(ui, group, []string{"a", "b", "c"}, options); err != nil {
		t.Fatal(err)
	}
	if got := checkedOptions(ui, group); !slices.Equal(got, []string{"b"}) {
		t.Errorf("after the items come again %v are on, want b", got)
	}
	// A value with no option of its own is kept beside the user's.
	SetChoice(ui, group, "b,z")
	if err := input.Press(context.Background(), WidgetID("tags")+"::option0"); err != nil {
		t.Fatal(err)
	}
	if err := SetItems(ui, group, []string{"a", "b", "c", "z"}, options); err != nil {
		t.Fatal(err)
	}
	if got := checkedOptions(ui, group); !slices.Equal(got, []string{"a", "b", "z"}) {
		t.Errorf("after z arrives %v are on, want a, b and z", got)
	}
}

// TestAUsersPickReplacesAPendingOneInASingleChoiceGroup: in a toggle-group of bound
// items that holds one choice, the option the user turns on is what it holds, in place
// of a value set before its option arrived.
func TestAUsersPickReplacesAPendingOneInASingleChoiceGroup(t *testing.T) {
	ui, group, options := pickedGroup(t, false)
	SetChoice(ui, group, "x")
	if err := SetItems(ui, group, []string{"a", "b"}, options); err != nil {
		t.Fatal(err)
	}
	if got := ChosenOf(ui, group); got != "x" {
		t.Errorf("before x arrives it holds %q, want x", got)
	}
	input := uitest.App{Driver: uitest.Headless{UI: ui, Settle: func() error { return ui.Layout(fluidui.Rect{W: 600, H: 400}) }}}
	if err := input.Press(context.Background(), WidgetID("tags")+"::option0"); err != nil {
		t.Fatal(err)
	}
	if got := ChosenOf(ui, group); got != "a" {
		t.Errorf("after pressing a it holds %q, want a", got)
	}
	if err := SetItems(ui, group, []string{"a", "b", "x"}, options); err != nil {
		t.Fatal(err)
	}
	if got := checkedOptions(ui, group); !slices.Equal(got, []string{"a"}) {
		t.Errorf("after x arrives %v are on, want a", got)
	}
}
