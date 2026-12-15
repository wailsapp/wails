package fluidui

import (
	"bytes"
	"testing"
)

// A controller can be called before its element is registered. Nothing it does
// may land in the UI that all unregistered controllers share.
func TestControllersBeforeRegistrationLeaveTheSharedUIEmpty(t *testing.T) {
	var (
		table      *DataTable
		plain      *Table
		diff       *DiffView
		drawer     *Drawer
		markdown   *MarkdownView
		messages   *MessageScroller
		pixels     *PixelGrid
		questions  *Questionnaire
		editor     *RichTextEditor
		sidebar    *Sidebar
		tags       *TagInput
		terminal   *Terminal
		text       *TextView
		toaster    *Toaster
		tree       *TreeView
		cards      *VirtualGrid
		list       *VirtualList
		menubar    *Menubar
		navigation *NavigationMenu
	)
	elements := []Element{
		NewDataTable("table", DataTableOptions{Columns: []DataTableColumn{{ID: "name"}}}).Into(&table),
		NewTable("plain", TableOptions{Columns: []TableColumn{{Label: "Name"}}}).Into(&plain),
		NewDiffView("diff", DiffViewOptions{}).Into(&diff),
		NewDrawer("drawer", DrawerOptions{}).Into(&drawer),
		NewMarkdownView("markdown", MarkdownViewOptions{Text: "# Title"}).Into(&markdown),
		NewMessageScroller("messages", MessageScrollerOptions{}).Into(&messages),
		NewPixelGrid("pixels", PixelGridOptions{Rows: 2, Cols: 2}).Into(&pixels),
		NewQuestionnaire("questions", QuestionnaireOptions{Questions: []Question{{ID: "name", Title: "Name", Type: QuestionText}}}).Into(&questions),
		NewRichTextEditor("editor", RichTextEditorOptions{}).Into(&editor),
		NewSidebar("sidebar", SidebarOptions{Items: []SidebarItem{{Value: "inbox"}}}).Into(&sidebar),
		NewTagInput("tags", TagInputOptions{}).Into(&tags),
		NewTerminal("terminal", TerminalOptions{}).Into(&terminal),
		NewTextView("text", TextViewOptions{}).Into(&text),
		NewToaster("toaster", ToasterOptions{}).Into(&toaster),
		NewTreeView("tree", TreeViewOptions{Nodes: []TreeNode{{ID: "a", Text: "A", Branch: true}}}).Into(&tree),
		NewVirtualGrid("cards", VirtualGridOptions{Items: []GridItem{{ID: "a"}}, Paint: func(*Renderer, GridItem, int, Rect, GridItemState) {}}).Into(&cards),
		NewVirtualList("list", VirtualListOptions{Count: 3, Paint: func(*Renderer, int, Rect, VirtualRowState) {}}).Into(&list),
		NewMenubar("menubar", MenubarOptions{Menus: []MenubarMenu{{ID: "file", Label: "File"}}}).Into(&menubar),
		NewNavigationMenu("navigation", NavigationMenuOptions{Items: []NavigationItem{{ID: "start", Label: "Start"}}}).Into(&navigation),
	}
	rows := []DataTableRow{{ID: "a", Cells: map[string]string{"name": "Ada"}}}
	for name, call := range map[string]func(){
		"DataTable.SetRows":          func() { _ = table.SetRows(rows) },
		"DataTable.SetFilter":        func() { table.SetFilter("a") },
		"DataTable.SetPage":          func() { _ = table.SetPage(0) },
		"Table.SetRows":              func() { _ = plain.SetRows([][]string{{"a"}}) },
		"DiffView.SetDiff":           func() { _ = diff.SetDiff(TextDiff{}) },
		"Drawer.Open":                func() { _ = drawer.Open() },
		"MarkdownView.SetText":       func() { _ = markdown.SetText("# Changed") },
		"MessageScroller.Append":     func() { _ = messages.Append(Text("message", "Hello")) },
		"PixelGrid.SetCell":          func() { _ = pixels.SetCell(0, 0, PixelGridCell{}) },
		"Questionnaire.SetAnswer":    func() { _ = questions.SetAnswer("name", Answer{Text: "Ada"}) },
		"RichTextEditor.SetDocument": func() { _ = editor.SetDocument(RichTextDocument{}) },
		"Sidebar.Toggle":             func() { _ = sidebar.Toggle() },
		"TagInput.AddTag":            func() { _ = tags.AddTag("go") },
		"TagInput.SetTags":           func() { _ = tags.SetTags([]string{"go", "ui"}) },
		"Terminal.Write":             func() { _, _ = terminal.Write([]byte("hello\r\n")) },
		"TextView.SetText":           func() { _ = text.SetText("changed") },
		"Toaster.Add":                func() { _, _ = toaster.Add(ToastOptions{Title: "Saved"}) },
		"TreeView.SetExpanded":       func() { _ = tree.SetExpanded("a", true) },
		"NavigationMenu.Close":       func() { navigation.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			call()
			if len(unmounted.widgets) != 0 {
				t.Fatalf("left %d widgets in the shared UI", len(unmounted.widgets))
			}
		})
	}
	// None of that stops the elements mounting afterwards.
	app := NewUI()
	if err := app.AddTree(FlexColumn("root", elements...)); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	if err := text.SetText("after"); err != nil {
		t.Fatal(err)
	}
	if _, err := terminal.Write(bytes.Repeat([]byte("x"), 10)); err != nil {
		t.Fatal(err)
	}
}
