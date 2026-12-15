package fluidui_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func tableOptions() fluidui.DataTableOptions {
	return fluidui.DataTableOptions{Columns: []fluidui.DataTableColumn{{ID: "name"}}, Rows: []fluidui.DataTableRow{{ID: "a", Cells: map[string]string{"name": "Ada"}}}}
}

func TestIntoReachesTheController(t *testing.T) {
	var view *fluidui.TextView
	element := fluidui.NewTextView("doc", fluidui.TextViewOptions{Text: "one"}).Into(&view)
	if view == nil || view.Text() != "one" {
		t.Fatal("Into should set the controller at construction", view)
	}
	if err := view.SetText("two"); err == nil || !strings.Contains(err.Error(), "no longer registered") {
		t.Fatal("before it is registered a controller reports so:", err)
	}
	app := fluidui.NewUI()
	if err := app.AddTree(element); err != nil {
		t.Fatal(err)
	}
	if err := view.SetText("two"); err != nil || view.Text() != "two" {
		t.Fatal(err, view.Text())
	}
	root, ok := app.Lookup("doc")
	if !ok || root != element.Widget {
		t.Fatal("the element's widget is the registered widget")
	}
}

func TestIntoRejectsTheWrongController(t *testing.T) {
	for name, use := range map[string]func(){
		"wrong type": func() {
			var table *fluidui.Table
			fluidui.NewTextView("doc", fluidui.TextViewOptions{}).Into(&table)
		},
		"no controller": func() {
			var view *fluidui.TextView
			fluidui.Button("save", "Save").Into(&view)
		},
		"not a pointer": func() { fluidui.NewTextView("doc", fluidui.TextViewOptions{}).Into(fluidui.TextView{}) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected a panic")
				}
			}()
			use()
		})
	}
}

func TestAConstructorFailureComesFromAddTree(t *testing.T) {
	var grid *fluidui.VirtualGrid
	element := fluidui.NewVirtualGrid("cards", fluidui.VirtualGridOptions{}).Into(&grid)
	if grid != nil || element.Err() == nil {
		t.Fatal("a failed constructor leaves the target nil", grid, element.Err())
	}
	app := fluidui.NewUI()
	err := app.AddTree(fluidui.FlexColumn("root", fluidui.Text("label", "Cards"), element))
	if err == nil || !strings.Contains(err.Error(), "card painter") {
		t.Fatal(err)
	}
	if len(app.Inspect()) != 0 {
		t.Fatal("a failed tree registers nothing", app.Inspect())
	}
}

func TestAWidgetFinishingLateTakesItsTreeWithIt(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.Text("taken", "Already here")); err != nil {
		t.Fatal(err)
	}
	scroller := fluidui.NewMessageScroller("chat", fluidui.MessageScrollerOptions{Messages: []fluidui.Element{fluidui.Text("taken", "A repeated ID")}})
	err := app.AddTree(fluidui.FlexColumn("root", fluidui.Text("label", "Chat"), scroller))
	if err == nil {
		t.Fatal("a repeated message ID should fail")
	}
	if got := app.Inspect(); len(got) != 1 || got[0].ID != "taken" {
		t.Fatal("the failed tree should be gone", got)
	}
}

func TestAFailedAddLeavesItsParent(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexColumn("page", fluidui.Text("taken", "Already here"))); err != nil {
		t.Fatal(err)
	}
	_, err := app.AddMessageScroller(fluidui.MessageScrollerOptions{ID: "chat", Parent: "page", Messages: []fluidui.Element{fluidui.Text("taken", "A repeated ID")}})
	if err == nil {
		t.Fatal("a repeated message ID should fail")
	}
	if got := app.Inspect(); len(got) != 2 {
		t.Fatal("only the scroller should be gone", got)
	}
}

func TestStatefulElementsMountInsideOtherElements(t *testing.T) {
	var table *fluidui.DataTable
	var chat *fluidui.MessageScroller
	var tags *fluidui.TagInput
	tree := fluidui.Card("card",
		fluidui.Tabs("tabs").
			Tab("one", "One", fluidui.NewDataTable("orders", tableOptions()).Into(&table)).
			Tab("two", "Two", fluidui.NewMessageScroller("chat", fluidui.MessageScrollerOptions{Messages: []fluidui.Element{fluidui.Text("hello", "Hello")}}).Into(&chat)),
		fluidui.Dialog("dialog", fluidui.NewTagInput("tags", fluidui.TagInputOptions{Tags: []string{"go"}}).Into(&tags)).Title("Tags"),
	)
	app := fluidui.NewUI()
	if err := app.AddTree(tree); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"orders::filter", "orders::viewport", "chat::viewport", "hello", "tags::input"} {
		if _, ok := app.Lookup(id); !ok {
			t.Error("not mounted:", id)
		}
	}
	table.SetFilter("zzz")
	if table.State().FilteredRows != 0 {
		t.Fatal(table.State())
	}
	if err := chat.Append(fluidui.Text("again", "Again")); err != nil {
		t.Fatal(err)
	}
	if len(tags.Tags()) != 1 {
		t.Fatal(tags.Tags())
	}
}

func TestModifiersApplyToTheRealWidget(t *testing.T) {
	var sidebar *fluidui.Sidebar
	element := fluidui.NewSidebar("nav", fluidui.SidebarOptions{Items: []fluidui.SidebarItem{{Value: "inbox"}}, CollapsedWidth: 40}).Width(fluidui.Px(300)).WithTooltip("Navigation").Into(&sidebar)
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexRow("root", element).Size(1000, 600)); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 1000, H: 600}); err != nil {
		t.Fatal(err)
	}
	root, _ := app.Lookup("nav")
	if root.Bounds.W != 300 || root.Tooltip != "Navigation" {
		t.Fatal("modifiers lost", root.Bounds, root.Tooltip)
	}
	if err := sidebar.SetCollapsed(true); err != nil {
		t.Fatal(err)
	}
	if err := sidebar.SetCollapsed(false); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 1000, H: 600}); err != nil {
		t.Fatal(err)
	}
	if root.Bounds.W != 300 {
		t.Fatal("expanding again lost the width set by a modifier", root.Bounds)
	}
}

func TestAToasterInATreeTakesNoSpace(t *testing.T) {
	var toaster *fluidui.Toaster
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexColumn("root", fluidui.Button("top", "Top").Height(fluidui.Px(40)), fluidui.NewToaster("toasts", fluidui.ToasterOptions{}).Into(&toaster)).Size(800, 600)); err != nil {
		t.Fatal(err)
	}
	if _, err := toaster.Add(fluidui.ToastOptions{Title: "Saved"}); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	box, _ := app.Lookup("toasts")
	if box.Bounds.X+box.Bounds.W < 700 || box.Bounds.Y < 400 {
		t.Fatal("the default position is the bottom right corner", box.Bounds)
	}
	top, _ := app.Lookup("top")
	if top.Bounds.Y != 0 {
		t.Fatal(top.Bounds)
	}
}

// The Add methods and the constructors are one path, so they mount the same tree.
func TestAddAndElementFormsMountTheSameWidgets(t *testing.T) {
	ids := func(app *fluidui.UI) (result []string) {
		for _, w := range app.Inspect() {
			result = append(result, w.ID)
		}
		return result
	}
	options := tableOptions()
	options.ID = "orders"
	added := fluidui.NewUI()
	if _, err := added.AddDataTable(options); err != nil {
		t.Fatal(err)
	}
	built := fluidui.NewUI()
	if err := built.AddTree(fluidui.NewDataTable("orders", tableOptions())); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(added), ids(built)) {
		t.Fatalf("the two forms differ:\n%v\n%v", ids(added), ids(built))
	}
}
