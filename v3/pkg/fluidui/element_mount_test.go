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
	element := fluidui.NewTextView(fluidui.TextViewOptions{Text: "one"}).ID("doc").Into(&view)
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
			fluidui.NewTextView(fluidui.TextViewOptions{}).ID("doc").Into(&table)
		},
		"no controller": func() {
			var view *fluidui.TextView
			fluidui.Button("Save").ID("save").Into(&view)
		},
		"not a pointer": func() { fluidui.NewTextView(fluidui.TextViewOptions{}).ID("doc").Into(fluidui.TextView{}) },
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
	element := fluidui.NewVirtualGrid(fluidui.VirtualGridOptions{}).ID("cards").Into(&grid)
	if grid != nil || element.Err() == nil {
		t.Fatal("a failed constructor leaves the target nil", grid, element.Err())
	}
	app := fluidui.NewUI()
	err := app.AddTree(fluidui.FlexColumn(fluidui.Text("Cards").ID("label"), element).ID("root"))
	if err == nil || !strings.Contains(err.Error(), "card painter") {
		t.Fatal(err)
	}
	if len(app.Inspect()) != 0 {
		t.Fatal("a failed tree registers nothing", app.Inspect())
	}
}

func TestAWidgetFinishingLateTakesItsTreeWithIt(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.Text("Already here").ID("taken")); err != nil {
		t.Fatal(err)
	}
	scroller := fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{Messages: []fluidui.Element{fluidui.Text("A repeated ID").ID("taken")}}).ID("chat")
	err := app.AddTree(fluidui.FlexColumn(fluidui.Text("Chat").ID("label"), scroller).ID("root"))
	if err == nil {
		t.Fatal("a repeated message ID should fail")
	}
	if got := app.Inspect(); len(got) != 1 || got[0].ID != "taken" {
		t.Fatal("the failed tree should be gone", got)
	}
}

func TestAFailedAddLeavesItsParent(t *testing.T) {
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexColumn(fluidui.Text("Already here").ID("taken")).ID("page")); err != nil {
		t.Fatal(err)
	}
	_, err := app.AddMessageScroller(fluidui.MessageScrollerOptions{ID: "chat", Parent: "page", Messages: []fluidui.Element{fluidui.Text("A repeated ID").ID("taken")}})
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
	tree := fluidui.Card(
		fluidui.Tabs().ID("tabs").
			Tab("one", "One", fluidui.NewDataTable(tableOptions()).ID("orders").Into(&table)).
			Tab("two", "Two", fluidui.NewMessageScroller(fluidui.MessageScrollerOptions{Messages: []fluidui.Element{fluidui.Text("Hello").ID("hello")}}).ID("chat").Into(&chat)),
		fluidui.Dialog(fluidui.NewTagInput(fluidui.TagInputOptions{Tags: []string{"go"}}).ID("tags").Into(&tags)).ID("dialog").Title("Tags"),
	).ID("card")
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
	if err := chat.Append(fluidui.Text("Again").ID("again")); err != nil {
		t.Fatal(err)
	}
	if len(tags.Tags()) != 1 {
		t.Fatal(tags.Tags())
	}
}

func TestModifiersApplyToTheRealWidget(t *testing.T) {
	var sidebar *fluidui.Sidebar
	element := fluidui.NewSidebar(fluidui.SidebarOptions{Items: []fluidui.SidebarItem{{Value: "inbox"}}, CollapsedWidth: 40}).ID("nav").Width(fluidui.Px(300)).WithTooltip("Navigation").Into(&sidebar)
	app := fluidui.NewUI()
	if err := app.AddTree(fluidui.FlexRow(element).ID("root").Size(1000, 600)); err != nil {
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
	if err := app.AddTree(fluidui.FlexColumn(fluidui.Button("Top").ID("top").Height(fluidui.Px(40)), fluidui.NewToaster(fluidui.ToasterOptions{}).ID("toasts").Into(&toaster)).ID("root").Size(800, 600)); err != nil {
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
	if err := built.AddTree(fluidui.NewDataTable(tableOptions()).ID("orders")); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ids(added), ids(built)) {
		t.Fatalf("the two forms differ:\n%v\n%v", ids(added), ids(built))
	}
}
