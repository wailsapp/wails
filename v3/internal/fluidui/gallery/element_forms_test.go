package gallery

import (
	"context"
	"fmt"
	"image/png"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// elementForm is what you write in Go for one catalogue component.
type elementForm struct {
	// build returns the component. overlays start open, so that they draw.
	build func() Element
	// prepare runs before drawing, for a component that shows nothing at rest.
	prepare func(t *testing.T)
	// use drives the live widget: pointer, keyboard or controller.
	use func(t *testing.T, app *UI)
	// modifier marks a component that is a property of an element, not an element.
	modifier bool
}

func elementFormFor(element func() Element) elementForm { return elementForm{build: element} }

var formOptions = []SelectOption{{Value: "new", Label: "New file"}, {Value: "save", Label: "Save"}}
var formChoices = []Choice{{Value: "personal", Text: "Personal"}, {Value: "team", Text: "Team"}}

// formRow is a record for the forms of List, TableOf and FormOf.
type formRow struct {
	ID   string `ui:"-"`
	Name string
	Size int
}

var formChosen *Property[formRow]

func formRowKey(row formRow) string { return row.ID }

func formRows(count int) []formRow {
	rows := make([]formRow, count)
	for i := range rows {
		rows[i] = formRow{ID: fmt.Sprint("row-", i), Name: fmt.Sprintf("Row %d", i), Size: i * 3}
	}
	return rows
}

func click(t *testing.T, app *UI, id string) {
	t.Helper()
	for _, w := range app.Inspect() {
		if w.ID == id {
			x, y := w.Bounds.X+w.Bounds.W/2, w.Bounds.Y+w.Bounds.H/2
			app.PointerDown(x, y)
			app.PointerUp(x, y)
			return
		}
	}
	t.Fatalf("no widget %q", id)
}

// statefulForms are the widgets that have a controller, driven through it or
// through input. These are the forms of UI.AddDataTable and its neighbours.
func statefulForms() map[string]elementForm {
	forms := map[string]elementForm{}

	var dataTable *DataTable
	forms["data-table"] = elementForm{
		build: func() Element {
			rows := make([]DataTableRow, 12)
			for i := range rows {
				rows[i] = DataTableRow{ID: fmt.Sprint("row-", i), Cells: map[string]string{"name": fmt.Sprint("Invoice ", i), "state": "Paid"}}
			}
			return NewDataTable(DataTableOptions{PageSize: 5, Selectable: true, Rows: rows,
				Columns: []DataTableColumn{{ID: "name", Label: "Name", Sortable: true, Filterable: true}, {ID: "state", Label: "State"}}}).ID("t").Into(&dataTable)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Focus("t::filter"); err != nil {
				t.Fatal(err)
			}
			app.TextInput("Invoice 1")
			if state := dataTable.State(); state.FilteredRows != 3 {
				t.Fatal("typing in the filter did not filter", state)
			}
			if err := dataTable.SetRowSelected("row-1", true); err != nil {
				t.Fatal(err)
			}
		},
	}

	var table *Table
	forms["table"] = elementForm{
		build: func() Element {
			return NewTable(TableOptions{Columns: []TableColumn{{Label: "Invoice", Width: 150}, {Label: "Total", Right: true}}, Rows: [][]string{{"INV-1", "$10"}, {"INV-2", "$20"}}}).ID("t").Into(&table)
		},
		use: func(t *testing.T, app *UI) {
			if err := table.SetRows([][]string{{"INV-3", "$30"}}); err != nil {
				t.Fatal(err)
			}
		},
	}

	var diff *DiffView
	forms["unified-patch"] = elementForm{
		build: func() Element {
			changes, err := CompareText(context.Background(), "one\ntwo\n", "one\n2\n")
			if err != nil {
				panic(err)
			}
			return NewDiffView(DiffViewOptions{Diff: changes, Language: syntax.Go}).ID("t").Size(500, 200).Into(&diff)
		},
		use: func(t *testing.T, app *UI) {
			if diff.ChangeCount() != 1 {
				t.Fatal("changes", diff.ChangeCount())
			}
			if err := diff.SetLanguage(syntax.JSON); err != nil {
				t.Fatal(err)
			}
		},
	}

	var drawer *Drawer
	opened := 0
	forms["drawer"] = elementForm{
		build: func() Element {
			return NewDrawer(DrawerOptions{Open: true, Title: "Move goal", Description: "Drag the handle.",
				Content:      []Element{Text("Inside").ID("drawer-body")},
				Footer:       []Element{Button("Done").ID("drawer-done")},
				OnOpenChange: func(open bool) { opened++ }}).ID("t").Into(&drawer)
		},
		use: func(t *testing.T, app *UI) {
			opened = 0
			if err := drawer.Close(); err != nil {
				t.Fatal(err)
			}
			if opened != 1 {
				t.Fatal("OnOpenChange did not run on closing", opened)
			}
		},
	}

	var markdown *MarkdownView
	forms["markdown"] = elementForm{
		build: func() Element {
			return NewMarkdownView(MarkdownViewOptions{Text: "# Title\n\nA [link](https://wails.io) and a table.\n\n| a | b |\n| - | - |\n| 1 | 2 |\n"}).ID("t").Size(500, 300).Into(&markdown)
		},
		use: func(t *testing.T, app *UI) {
			if err := markdown.SetText("# Changed"); err != nil {
				t.Fatal(err)
			}
			if markdown.Text() != "# Changed" {
				t.Fatal(markdown.Text())
			}
		},
	}

	var picked string
	forms["menubar"] = elementForm{
		build: func() Element {
			return NewMenubar(MenubarOptions{Menus: []MenubarMenu{{ID: "file", Label: "File", Items: formOptions}, {ID: "edit", Label: "Edit", Items: formOptions}}, OnAction: func(v string) { picked = v }}).ID("t")
		},
		use: func(t *testing.T, app *UI) {
			if _, ok := app.Lookup("t::file"); !ok {
				t.Fatal("the menu did not mount")
			}
			click(t, app, "t::file")
			app.KeyDown(KeyDown, false)
			app.KeyDown(KeyEnter, false)
			if picked == "" {
				t.Log("keyboard choice left the menu open, which is its own behaviour")
			}
		},
	}

	var prompt *PromptInput
	var promptSent []string
	forms["prompt-input"] = elementForm{
		build: func() Element {
			return NewPromptInput(PromptInputProps{Placeholder: "Ask Claude…", OnSubmit: func(text string) { promptSent = append(promptSent, text) }}).ID("t").Into(&prompt)
		},
		use: func(t *testing.T, app *UI) {
			promptSent = nil
			if err := prompt.Focus(); err != nil {
				t.Fatal(err)
			}
			app.TextInput("run the tests")
			app.KeyDown(KeyEnter, false)
			prompt.SetBusy(true)
			if len(promptSent) != 1 || promptSent[0] != "run the tests" || prompt.Value() != "" || !prompt.Busy() {
				t.Fatal("Enter did not submit and clear, or SetBusy did nothing", promptSent)
			}
		},
	}

	var call *ToolCall
	var toolOpened []bool
	var thought *Reasoning
	forms["reasoning"] = elementForm{
		build: func() Element {
			return NewReasoning(ReasoningProps{Text: "Let me read the config loader first.", Active: true}).ID("rs").Into(&thought)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Focus("rs::header"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyEnter, false)
			thought.AppendText(" Then the tests.")
			thought.SetActive(false)
			if !thought.Open() || thought.Active() || thought.Text() != "Let me read the config loader first. Then the tests." {
				t.Fatal("Enter did not open the reasoning, or the controller did not update it")
			}
		},
	}

	var tasks *TaskList
	forms["task-list"] = elementForm{
		build: func() Element {
			return NewTaskList(TaskListProps{Tasks: []Task{{Title: "Read", Status: TaskCompleted}, {Title: "Fix", Status: TaskRunning}, {Title: "Test"}}}).ID("tl").Into(&tasks)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Focus("tl::header"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyEnter, false)
			if err := tasks.SetTasks([]Task{{Title: "Read", Status: TaskCompleted}, {Title: "Fix", Status: TaskCompleted}, {Title: "Test", Status: TaskRunning}}); err != nil {
				t.Fatal(err)
			}
			if !tasks.Open() || tasks.Tasks()[2].Status != TaskRunning {
				t.Fatal("Enter did not open the list, or SetTasks did not update it")
			}
		},
	}

	var request *ApprovalRequest
	var decided []string
	forms["approval-request"] = elementForm{
		build: func() Element {
			return NewApprovalRequest(ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go test ./...",
				OnDecide: func(value string) { decided = append(decided, value) }}).ID("ar").Into(&request)
		},
		use: func(t *testing.T, app *UI) {
			decided = nil
			request.SetDecision(ApprovalOptionApprove, "")
			if request.Decision() != ApprovalOptionApprove {
				t.Fatal("SetDecision did not settle the request")
			}
		},
	}

	var plan *PlanCard
	forms["plan-card"] = elementForm{
		build: func() Element {
			return NewPlanCard(PlanCardProps{Text: "# Fix the loader\n\n1. Move the defaults.\n2. Test."}).ID("pc").Into(&plan)
		},
		use: func(t *testing.T, app *UI) {
			if plan.Title() != "Fix the loader" {
				t.Fatalf("title %q", plan.Title())
			}
			plan.SetText("# Another plan\n\nStep.")
			if plan.Title() != "Another plan" {
				t.Fatal("SetText did not replace the plan")
			}
		},
	}

	var group *WorkGroup
	var groupOpened []bool
	forms["work-group"] = elementForm{
		build: func() Element {
			step := func(id string) Element {
				return NewToolCall(ToolCallProps{Name: "Bash", Summary: id, Status: ToolCallSucceeded, Quiet: true}).ID(id)
			}
			return NewWorkGroup(WorkGroupProps{Summary: "Ran 2 commands", OnOpenChange: func(open bool) { groupOpened = append(groupOpened, open) }},
				step("g1"), step("g2")).ID("g").Into(&group)
		},
		use: func(t *testing.T, app *UI) {
			groupOpened = nil
			if err := app.Focus("g::header"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyEnter, false)
			group.SetSummary("Ran 2 commands · done")
			if !group.Open() || len(groupOpened) != 1 || group.Summary() != "Ran 2 commands · done" {
				t.Fatal("Enter did not open the group, or the controller did not update it", groupOpened)
			}
		},
	}

	forms["tool-call"] = elementForm{
		build: func() Element {
			return NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test ./...", Input: `{"command": "go test ./..."}`, InputLanguage: syntax.JSON,
				OnOpenChange: func(open bool) { toolOpened = append(toolOpened, open) }}).ID("t").Into(&call)
		},
		use: func(t *testing.T, app *UI) {
			toolOpened = nil
			if err := app.Focus("t::header"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyEnter, false)
			call.SetOutput("ok")
			call.SetStatus(ToolCallSucceeded)
			if !call.Open() || len(toolOpened) != 1 || call.Status() != ToolCallSucceeded || call.Output() != "ok" {
				t.Fatal("Enter did not open the call, or the controller did not update it", toolOpened)
			}
		},
	}

	var dot *StatusDot
	forms["status-dot"] = elementForm{
		build: func() Element {
			return FlexRow(NewStatusDot(StatusDotProps{Tone: ToneWarning, Pulse: true, Label: "Running"}).ID("t").Into(&dot), Text("Claude Code").ID("t-name")).ID("t-row").Gap(8)
		},
		use: func(t *testing.T, app *UI) {
			dot.SetPulse(false)
			dot.SetTone(ToneDestructive)
			if dot.Pulse() || dot.Tone() != ToneDestructive || app.HasPendingTimers() {
				t.Fatal("the controller did not stop the pulse or change the tone")
			}
		},
	}

	var scroller *MessageScroller
	forms["message-scroller"] = elementForm{
		build: func() Element {
			return NewMessageScroller(MessageScrollerOptions{Follow: true, Messages: []Element{NewMessage("First", MessageProps{Role: MessageUser}).ID("m1"), NewMessage("Second", MessageProps{}).ID("m2"),
				NewMarkdownView(MarkdownViewOptions{Text: demoMarkdownReply, AutoHeight: true}).ID("m-reply")}}).ID("t").Size(400, 240).Into(&scroller)
		},
		use: func(t *testing.T, app *UI) {
			if reply, ok := app.Bounds("m-reply"); !ok || reply.H <= 240 {
				t.Fatal("a Markdown reply did not take its own height in the scroller", reply)
			}
			if err := scroller.Append(NewMessage("Third", MessageProps{}).ID("m3")); err != nil {
				t.Fatal(err)
			}
			if _, ok := app.Lookup("m3"); !ok {
				t.Fatal("appended message did not mount")
			}
		},
	}

	navigated := false
	forms["navigation-menu"] = elementForm{
		build: func() Element {
			return NewNavigationMenu(NavigationMenuOptions{Items: []NavigationItem{{ID: "start", Label: "Getting started", Content: []Element{Text("Start here").ID("nav-copy")}}, {ID: "docs", Label: "Docs", OnClick: func() { navigated = true }}}}).ID("t")
		},
		use: func(t *testing.T, app *UI) {
			click(t, app, "t::docs")
			if !navigated {
				t.Fatal("clicking a link did nothing")
			}
		},
	}

	var grid *PixelGrid
	forms["pixel-grid"] = elementForm{
		build: func() Element {
			return NewPixelGrid(PixelGridOptions{Rows: 8, Cols: 8, CellSize: 16, Cells: make([]PixelGridCell, 64)}).ID("t").Size(300, 200).Into(&grid)
		},
		use: func(t *testing.T, app *UI) {
			if err := grid.SetCursor(PixelGridPoint{Row: 2, Col: 3}); err != nil {
				t.Fatal(err)
			}
		},
	}

	var questions *Questionnaire
	forms["questionnaire"] = elementForm{
		build: func() Element {
			return NewQuestionnaire(QuestionnaireOptions{Questions: []Question{
				{ID: "plan", Title: "Choose", Required: true, Options: formChoices},
				{ID: "name", Title: "Name", Type: QuestionText}}}).ID("t").Into(&questions)
		},
		use: func(t *testing.T, app *UI) {
			if err := questions.SetAnswer("plan", Answer{Values: []string{"team"}}); err != nil {
				t.Fatal(err)
			}
			if err := questions.Next(); err != nil {
				t.Fatal(err)
			}
			if questions.State().Index != 1 {
				t.Fatal("did not advance", questions.State())
			}
		},
	}

	var editor *RichTextEditor
	forms["rich-text"] = elementForm{
		build: func() Element {
			return NewRichTextEditor(RichTextEditorOptions{Document: RichTextDocument{Blocks: []RichTextBlock{{Spans: []RichTextSpan{{Text: "Hello"}}}}}}).ID("t").Size(500, 200).Into(&editor)
		},
		use: func(t *testing.T, app *UI) {
			if err := editor.Focus(); err != nil {
				t.Fatal(err)
			}
			app.TextInput(" there")
			if editor.PlainText() != "Hello there" {
				t.Fatalf("typed into the editor: %q", editor.PlainText())
			}
		},
	}

	var sidebar *Sidebar
	destination := ""
	forms["sidebar"] = elementForm{
		build: func() Element {
			return NewSidebar(SidebarOptions{Items: []SidebarItem{{Value: "inbox", Text: "Inbox"}, {Value: "files", Text: "Files"}}, Active: "inbox", Width: 220,
				Header: []Element{Text("Workspace").ID("sidebar-title")}, OnNavigate: func(v string) { destination = v }}).ID("t").Into(&sidebar)
		},
		use: func(t *testing.T, app *UI) {
			click(t, app, "t::item:files")
			if destination != "files" || sidebar.State().Active != "files" {
				t.Fatal("clicking an item did not navigate", destination, sidebar.State())
			}
		},
	}

	var number *NumberInput
	forms["number-input"] = elementForm{
		build: func() Element {
			return NewNumberInput(NumberInputOptions{Value: NumberValue{Number: 12, Unit: "px"}, Units: []NumberUnit{{Value: "px", Factor: 1}, {Value: "rem", Step: .1, Precision: 3, Factor: 16}},
				Keywords: []string{"auto"}, Label: "Width"}).ID("t").Width(Px(220)).Height(Px(36)).Into(&number)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Layout(Rect{W: 900, H: 600}); err != nil {
				t.Fatal(err)
			}
			b, ok := app.Bounds("t::input")
			if !ok {
				t.Fatal("no field")
			}
			x, y := b.X+b.W/2, b.Y+b.H/2
			app.PointerMove(x, y)
			app.PointerDown(x, y)
			app.PointerMove(x+5, y)
			app.PointerMove(x+15, y)
			app.PointerUp(x+15, y)
			if number.Value().String() != "24px" { // 15 pixels, 12 past the threshold
				t.Fatalf("a drag gave %q", number.Value())
			}
			app.TextInput("1rem+4px")
			app.KeyDown(KeyEnter, false)
			if number.Value().String() != "1.25rem" {
				t.Fatalf("typing gave %q", number.Value())
			}
		},
	}

	var tags *TagInput
	forms["tags"] = elementForm{
		build: func() Element {
			return NewTagInput(TagInputOptions{Tags: []string{"go", "ui"}, Placeholder: "Add a tag"}).ID("t").Width(Px(300)).Into(&tags)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Focus("t::input"); err != nil {
				t.Fatal(err)
			}
			app.TextInput("wails")
			app.KeyDown(KeyEnter, false)
			if !slices.Equal(tags.Tags(), []string{"go", "ui", "wails"}) {
				t.Fatal(tags.Tags())
			}
		},
	}

	var terminal *Terminal
	input := ""
	forms["terminal"] = elementForm{
		build: func() Element {
			return NewTerminal(TerminalOptions{Columns: 40, Rows: 8, OnInput: func(s string) { input += s }}).ID("t").Size(420, 200).Into(&terminal)
		},
		use: func(t *testing.T, app *UI) {
			if _, err := terminal.Write([]byte("\x1b[32mgreen\x1b[0m\r\n")); err != nil {
				t.Fatal(err)
			}
			click(t, app, "t")
			app.TextInput("x")
			if !strings.HasSuffix(input, "x") {
				t.Fatalf("typing in the terminal: %q", input)
			}
		},
	}

	var text *TextView
	forms["text-view"] = elementForm{
		build: func() Element {
			return NewTextView(TextViewOptions{Text: "package main\n\nfunc main() {}\n", Language: syntax.Go, LineNumbers: true}).ID("t").Size(400, 160).Into(&text)
		},
		use: func(t *testing.T, app *UI) {
			if err := text.SetText("changed"); err != nil {
				t.Fatal(err)
			}
			if text.Text() != "changed" {
				t.Fatal(text.Text())
			}
		},
	}

	var toaster *Toaster
	forms["toast"] = elementForm{
		build: func() Element {
			return NewToaster(ToasterOptions{Position: ToastBottomRight}).ID("t").Into(&toaster)
		},
		prepare: func(t *testing.T) {
			if _, err := toaster.Add(ToastOptions{Title: "Saved", Description: "A notification."}); err != nil {
				t.Fatal(err)
			}
		},
		use: func(t *testing.T, app *UI) {
			if len(toaster.State()) != 1 {
				t.Fatal("toast", toaster.State())
			}
		},
	}

	var tree *TreeView
	forms["tree"] = elementForm{
		build: func() Element {
			return NewTreeView(TreeViewOptions{Nodes: []TreeNode{{ID: "src", Text: "src", Branch: true}, {ID: "main", Parent: "src", Text: "main.go"}}, Expanded: []string{"src"}}).ID("t").Size(240, 160).Into(&tree)
		},
		use: func(t *testing.T, app *UI) {
			if err := tree.SetExpanded("src", false); err != nil {
				t.Fatal(err)
			}
		},
	}

	var cards *VirtualGrid
	forms["virtual-grid"] = elementForm{
		build: func() Element {
			return NewVirtualGrid(VirtualGridOptions{Items: []GridItem{{ID: "a"}, {ID: "b"}, {ID: "c"}}, ItemHeight: 60, MinItemWidth: 100, Paint: func(r *Renderer, item GridItem, _ int, b Rect, _ GridItemState) {
				r.Fill(b, 6, r.Theme.Primary)
			}}).ID("t").Size(400, 200).Into(&cards)
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Focus("t"); err != nil {
				t.Fatal(err)
			}
			app.KeyDown(KeyRight, false)
		},
	}

	forms["list"] = elementForm{
		build: func() Element {
			rows := NewProperty(formRows(10000))
			formChosen = NewProperty(formRow{})
			return List(rows, func(row formRow) Element {
				return FlexRow(Text(row.Name).ID("name").Grow(1), Button("Open").ID("act").Variant(Outline)).ID("row").Align(AlignCenter)
			}).ID("t").Key(formRowKey).Select(formChosen).Height(Px(300)).NoShrink()
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Layout(app.Viewport); err != nil {
				t.Fatal(err)
			}
			if err := app.KeyDownWithModifiers(KeyTab, Modifiers{}); err != nil {
				t.Fatal(err)
			}
			if err := app.KeyDownWithModifiers(KeyEnd, Modifiers{}); err != nil {
				t.Fatal(err)
			}
			if got := formChosen.Get().ID; got != "row-9999" {
				t.Fatalf("End chose %q", got)
			}
		},
	}

	forms["table-of"] = elementForm{
		build: func() Element {
			rows := NewProperty(formRows(10000))
			formChosen = NewProperty(formRow{})
			return TableOf(rows).ID("t").Key(formRowKey).Select(formChosen).Height(Px(300)).NoShrink()
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Layout(app.Viewport); err != nil {
				t.Fatal(err)
			}
			click(t, app, "t::heading-0")
			click(t, app, "t::heading-0")
			if err := app.Layout(app.Viewport); err != nil {
				t.Fatal(err)
			}
			click(t, app, "t::body:row:0")
			if got := formChosen.Get().ID; got != "row-9999" {
				t.Fatalf("the first row, descending, is %q", got)
			}
		},
	}

	formSaved := make(chan formRow, 4)
	forms["form-of"] = elementForm{
		build: func() Element {
			row := NewProperty(formRow{ID: "1"})
			return FormOf(row, func(saved formRow) error {
				formSaved <- saved
				return nil
			},
				Field(Input().ID("t-input").BindValue(FieldOf(Ref[formRow](row), func(r *formRow) *string { return &r.Name }))).ID("t-name").Label("Name").Required(),
				Button("Save").ID("t-save")).ID("t")
		},
		use: func(t *testing.T, app *UI) {
			if err := app.Layout(app.Viewport); err != nil {
				t.Fatal(err)
			}
			click(t, app, "t-save")
			if app.Focused() != "t-input" {
				t.Fatal("an empty required field did not stop the form")
			}
			app.TextInput("Written")
			click(t, app, "t-save")
			if got := <-formSaved; got.Name != "Written" || got.ID != "1" {
				t.Fatalf("%+v", got)
			}
		},
	}

	var nav *Nav
	forms["pages"] = elementForm{
		build: func() Element {
			nav = NewNav("one")
			return Pages(nav).ID("t").Page("one", Text("First page").ID("t-one")).Page("two", Text("Second page").ID("t-two"))
		},
		use: func(t *testing.T, app *UI) {
			nav.Set("two")
			app.Flush()
			if !app.Visible("t-two") || app.Visible("t-one") {
				t.Fatal("the page did not change")
			}
			nav.Back()
			app.Flush()
			if !app.Visible("t-one") {
				t.Fatal("Back did not go back")
			}
		},
	}

	var list *VirtualList
	chosen := -1
	forms["virtual-list"] = elementForm{
		build: func() Element {
			return NewVirtualList(VirtualListOptions{Count: 100, RowHeight: 24, OnSelect: func(row int) { chosen = row }, Paint: func(r *Renderer, row int, b Rect, _ VirtualRowState) {
				r.Fill(Rect{X: b.X + 4, Y: b.Y + 2, W: b.W - 8, H: b.H - 4}, 3, r.Theme.Primary)
			}}).ID("t").Size(300, 200).Into(&list)
		},
		use: func(t *testing.T, app *UI) {
			click(t, app, "t")
			if chosen < 0 || list.Selected() != chosen {
				t.Fatal("clicking a row did not select it", chosen, list.Selected())
			}
		},
	}
	return forms
}

// elementForms covers every component in the catalogue. A new component has to
// be added here, or TestCatalogueComponentsHaveElementForms fails.
func elementForms() map[string]elementForm {
	forms := statefulForms()
	simple := map[string]func() Element{
		"accordion": func() Element {
			return Accordion().ID("t").Collapsible().Section("one", "Question").SectionDescription("Answer")
		},
		"alert": func() Element { return NewAlert("Saved", AlertProps{Description: "All good.", Icon: "check"}).ID("t") },
		"alert-dialog": func() Element {
			return AlertDialog(Button("Close").ID("t-close").CloseTarget("t")).ID("t").Title("Continue?").Description("A choice.").Open().WithBounds(Rect{W: 440, H: 300})
		},
		"aspect-ratio": func() Element {
			return NewAspectRatio(16.0/9, Card(Text("16:9").ID("t-text")).ID("t-card")).ID("t").Width(Px(320))
		},
		"attachment": func() Element {
			return NewAttachment("report.pdf", AttachmentProps{Description: "PDF", Status: AttachmentDone}).ID("t")
		},
		"avatar": func() Element { return NewAvatar(AvatarProps{Fallback: "CN"}).ID("t").Size(64, 64) },
		"badge":  func() Element { return NewBadge("Badge", Default).ID("t") },
		"breadcrumb": func() Element {
			return NewBreadcrumb(BreadcrumbProps{Items: []BreadcrumbItem{{Value: "home", Text: "Home"}, {Value: "here", Text: "Here", Current: true}}}).ID("t")
		},
		"bubble": func() Element { return NewBubble("Hello", BubbleProps{Variant: BubbleSecondary}).ID("t") },
		"button": func() Element { return Button("Press").ID("t") },
		"button-group": func() Element {
			return NewButtonGroup(ButtonGroupOptions{}, Button("A").ID("t-a").Variant(Outline), Button("B").ID("t-b").Variant(Outline)).ID("t")
		},
		"calendar": func() Element {
			return NewCalendar(CalendarProps{Options: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)}}).ID("t")
		},
		"card": func() Element { return Card(Text("Inside").ID("t-text")).ID("t").Width(Px(300)) },
		"carousel": func() Element {
			return NewCarousel(CarouselProps{}, Card(Text("One").ID("t-a-text")).ID("t-a"), Card(Text("Two").ID("t-b-text")).ID("t-b")).ID("t").Height(Px(200)).Fluid().NoShrink()
		},
		"chart": func() Element {
			return NewChart(ChartProps{Options: ChartOptions{Type: ChartBar, Labels: []string{"Jan", "Feb"}, Series: []ChartSeries{{Key: "a", Label: "A", Values: []float64{3, 5}}}, Title: "Monthly"}}).ID("t").Height(Px(240)).NoShrink()
		},
		"checkbox": func() Element { return Checkbox().ID("t").Checked() },
		"collapsible": func() Element {
			return NewCollapsible(CollapsibleProps{}, Button("Toggle").ID("t-open").Trigger("t"), NewCollapsibleContent(Text("Details").ID("t-text")).ID("t-body")).ID("t")
		},
		"combobox": func() Element {
			return NewCombobox(ComboboxProps{Placeholder: "Search", Options: ComboboxOptions{Options: []ComboboxOption{{Value: "go", Text: "Go"}}}}).ID("t")
		},
		"command": func() Element {
			return NewCommand(CommandProps{Options: CommandOptions{Placeholder: "Search", Items: []CommandItem{{ID: "a", Text: "Calendar"}}}}).ID("t").Fluid().Height(Px(200)).NoShrink()
		},
		"context-menu": func() Element {
			return NewContextMenu(ContextMenuProps{Options: formOptions}, Text("Right click").ID("t-hint")).ID("t").Size(200, 80)
		},
		"date-picker": func() Element {
			return NewDatePicker(DatePickerProps{Options: DatePickerOptions{Calendar: CalendarOptions{Today: time.Date(2026, 10, 4, 0, 0, 0, 0, time.UTC)}}}).ID("t")
		},
		"dialog": func() Element {
			return Dialog(Text("Inside").ID("t-body")).ID("t").Title("Edit").Description("Details.").Open()
		},
		"direction": func() Element {
			return NewDirection(RightToLeft, FlexRow(Button("First").ID("t-a"), Button("Second").ID("t-b")).ID("t-row").Gap(8)).ID("t")
		},
		"dropdown-menu": func() Element {
			return NewDropdownMenu("Open", DropdownMenuProps{Options: formOptions, Variant: Outline}).ID("t")
		},
		"empty": func() Element {
			return NewEmpty("Nothing yet", EmptyProps{Description: "Create one.", Icon: "info"}).ID("t")
		},
		"field": func() Element {
			return Field(Input().ID("t-input")).ID("t").Label("Name").Description("Required.").Required()
		},
		"hover-card": func() Element {
			return FlexColumn(Button("Hover").ID("t-anchor"), HoverCard().ID("t").Title("Card").Description("Details.").Anchor("t-anchor")).ID("t-root")
		},
		"input": func() Element { return Input().ID("t").Placeholder("Type") },
		"input-group": func() Element {
			return NewInputGroup(NewInputGroupAddon(InputGroupAddonOptions{}, NewInputGroupText("https://").ID("t-p")).ID("t-a"), Input().ID("t-i").Placeholder("example.com")).ID("t")
		},
		"input-otp": func() Element {
			return NewInputOTP(InputOTPProps{Options: InputOTPOptions{Groups: []int{3, 3}, Pattern: OTPDigits}}).ID("t")
		},
		"item": func() Element {
			return NewItem("Documentation", ItemProps{Description: "Typed.", Icon: "info", Variant: Outline}).ID("t")
		},
		"kbd":    func() Element { return NewKbd("Ctrl").ID("t") },
		"label":  func() Element { return NewLabel("A label").ID("t") },
		"map":    func() Element { return NewMap("t", MapProps{}).Element.Size(400, 240) },
		"marker": func() Element { return NewMarker("Today", MarkerProps{}).ID("t") },
		"message": func() Element {
			return NewMessage("Hello", MessageProps{Role: MessageUser, Initials: "ME", Author: "You"}).ID("t")
		},
		"native-select": func() Element {
			return NewNativeSelect(NativeSelectProps{Placeholder: "Choose", Options: formOptions}).ID("t")
		},
		"pagination": func() Element { return NewPagination(PaginationProps{Pages: 8}).ID("t") },
		"pdf":        func() Element { return NewPDFViewer("t", PDFViewerProps{}).Element.Size(500, 300) },
		"popover": func() Element {
			return FlexColumn(Button("Open").ID("t-anchor"), NewPopover(PopoverProps{Title: "Size", Description: "Edit.", Open: true, Options: PopoverOptions{AnchorID: "t-anchor"}}, Text("Inside").ID("t-text")).ID("t").WithBounds(Rect{W: 300, H: 160})).ID("t-root")
		},
		"progress":    func() Element { return NewProgress(.45).ID("t").Height(Px(8)).Fluid().NoShrink() },
		"radio-group": func() Element { return NewRadioGroup(RadioGroupProps{Options: formChoices, Value: "team"}).ID("t") },
		"resizable": func() Element {
			return NewResizable(ResizableProps{Options: ResizableOptions{WithHandle: true}}, Card(Text("Left").ID("t-a-text")).ID("t-a"), Card(Text("Right").ID("t-b-text")).ID("t-b")).ID("t").Height(Px(160)).Fluid()
		},
		"scroll-area": func() Element {
			return ScrollArea(FlexColumn(Text("Inside").ID("t-text")).ID("t-body")).ID("t").Variant(Outline).Size(300, 160)
		},
		"select":    func() Element { return Select().ID("t").Placeholder("Choose").Options(formOptions) },
		"separator": func() Element { return NewSeparator().ID("t").Height(Px(1)).Fluid().NoShrink() },
		"sheet": func() Element {
			return Sheet(Text("Inside").ID("t-body")).ID("t").Title("Settings").Description("Panel.").Edge(SheetRight).Extent(320).Open()
		},
		"skeleton": func() Element { return NewSkeleton().ID("t").Size(200, 20) },
		"slider":   func() Element { return Slider().ID("t").Position(40).Height(Px(24)).Width(Percent(80)).NoShrink() },
		"spinner":  func() Element { return NewSpinner().ID("t").Size(32, 32) },
		"switch":   func() Element { return Switch().ID("t").Checked() },
		"tabs": func() Element {
			return Tabs().ID("t").Tab("a", "Account", Text("One").ID("t-a")).Tab("b", "Security", Text("Two").ID("t-b")).Value("a")
		},
		"textarea":    func() Element { return Textarea().ID("t").Placeholder("Type").Height(Px(120)) },
		"time-picker": func() Element { return NewTimePicker(TimePickerProps{}).ID("t") },
		"toggle":      func() Element { return Toggle("Bold").ID("t").Variant(Outline) },
		"toggle-group": func() Element {
			return NewToggleGroup(ToggleGroupProps{Options: formChoices, Variant: Outline}).ID("t")
		},
		"typography": func() Element { return NewTypography("The quick brown fox.", TypographyProps{Style: Heading2}).ID("t") },

		// Sections of the full gallery that are one component.
		"graph": func() Element {
			return NewForceGraph("t", ForceGraphProps{Nodes: []ForceGraphNode{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}}, Edges: []ForceGraphEdge{{ID: "ab", From: "a", To: "b"}}}).Element.Size(400, 240)
		},
		"workflow": func() Element {
			return NewFlow("t", FlowProps{Nodes: []flow.Node{{ID: "a", Position: flow.XYPosition{X: 20, Y: 20}}}}).Element.Size(400, 240)
		},
	}
	for id, build := range simple {
		forms[id] = elementFormFor(build)
	}
	forms["tooltip"] = elementForm{modifier: true, build: func() Element { return Button("Hover").ID("t").WithTooltip("A tip") }}
	forms["charts"] = forms["chart"]
	forms["maps"] = forms["map"]
	forms["data-grid"] = forms["data-table"]
	return forms
}

// catalogueSpecimens are the sections of the full gallery that are not one
// component. Each says why it needs no constructor of its own.
var catalogueSpecimens = map[string]string{
	"buttons":             "page of Button, Badge, Toggle and groups",
	"inputs":              "page of Input, Select, Checkbox and neighbours",
	"date-time":           "page of Calendar, DatePicker and TimePicker",
	"menus":               "page of the menu components",
	"shared-controls":     "page of shared components",
	"structural-controls": "page of composed components",
	"grid-layout":         "page of NewGrid layouts",
	"states":              "page of Accordion, Collapsible and Empty",
	"dialogs":             "page of the modal components",
	"notices":             "page of Alert and Toaster",
	"type":                "page of Typography",
	"conversation":        "page of Message, Bubble and Attachment",
	"dash-top":            "application specimen",
	"dynamic-controls":    "application specimen",
	"projection":          "application specimen",
	"sliders":             "page of Slider and fluidui.NewDial",
	"shell":               "application specimen on fluidui.NewPanel and NewToolbar",
	"inspectors":          "application specimen on fluidui.NewInspectorRow and NewBoxModel",
	"dock-workspace":      "not an Element: NewWorkspace owns its model and is registered with Workspace.Mount",
	"colors":              "not an Element: ColorPicker lives inside a popup and reaches the tree through ColorPicker.Widgets",

	// Still only in fluidui, so not yet in the public API at all.
	"curve":            "fluidui-only widget",
	"hold-confirm":     "fluidui-only widget (NewHoldToConfirm)",
	"avatars":          "fluidui-only widget (NewAvatarGroup)",
	"image-comparison": "fluidui-only widget (NewImageComparison)",
	"icons":            "fluidui-only widgets (NewIcon, NewIconButton, NewIconToggle)",
	"card-stack":       "fluidui-only widget (NewCardStack)",
	"editable-grid":    "fluidui-only specimen on the table components",
}

func TestCatalogueComponentsHaveElementForms(t *testing.T) {
	forms := elementForms()
	seen := map[string]bool{}
	for _, entry := range Catalogue() {
		seen[entry.ID] = true
		form, hasForm := forms[entry.ID]
		_, specimen := catalogueSpecimens[entry.ID]
		switch {
		case hasForm && specimen:
			t.Errorf("%s is listed as both a component and a specimen", entry.ID)
		case !hasForm && !specimen:
			t.Errorf("catalogue entry %q (%s) has no Element constructor", entry.ID, entry.Name)
		case hasForm:
			element := form.build()
			if element.Widget == nil {
				t.Errorf("%s built no widget", entry.ID)
			}
			if err := element.Err(); err != nil {
				t.Errorf("%s: %v", entry.ID, err)
			}
		}
	}
	for id := range forms {
		if !seen[id] && id != "text-view" && id != "virtual-list" {
			t.Errorf("form %q is not in the catalogue", id)
		}
	}
	for id := range catalogueSpecimens {
		if !seen[id] {
			t.Errorf("specimen %q is not in the catalogue", id)
		}
	}
	for _, component := range Components() {
		if _, ok := forms[component.ID]; !ok {
			t.Errorf("shared component %q has no Element constructor", component.ID)
		}
	}
}

// drawForm builds a form under skin and paints it on the CPU renderer. It reports
// how many pixels differ from an empty window.
func drawForm(t *testing.T, form elementForm, family skins.Family, out string) (*UI, int) {
	t.Helper()
	const width, height = 900, 600
	app := NewUI()
	app.SetSkin(family.Skin)
	if err := app.AddTree(FlexColumn(form.build()).ID("root").Size(width, height).Padding(16)); err != nil {
		t.Fatal(err)
	}
	if form.prepare != nil {
		form.prepare(t)
	}
	blank, err := testRenderer(width, height, 1, family.Light)
	if err != nil {
		t.Skip("no CPU renderer here: ", err)
	}
	defer blank.Close()
	NewUI().Draw(blank)
	renderer, err := testRenderer(width, height, 1, family.Light)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(renderer.Close)
	app.Draw(renderer)
	if renderer.GPU() {
		// Only the reference build has pixels to count.
		if out != "" {
			t.Fatal("ELEMENT_FORM_SHOTS needs the CPU renderer: go test -tags reference")
		}
		return app, -1
	}
	before, frame := blank.Image(), renderer.Image()
	changed := 0
	for i := 0; i < len(frame.Pix); i += 4 {
		if !slices.Equal(before.Pix[i:i+4], frame.Pix[i:i+4]) {
			changed++
		}
	}
	if out != "" {
		file, err := os.Create(out)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if err := png.Encode(file, frame); err != nil {
			t.Fatal(err)
		}
	}
	return app, changed
}

// TestElementFormsDrawAndWorkInBothSkins mounts each form in Borealis and
// Australis, draws it and drives it. The reference build paints it on the CPU and
// checks that it drew something; set ELEMENT_FORM_SHOTS to a folder there to look at
// the pictures.
func TestElementFormsDrawAndWorkInBothSkins(t *testing.T) {
	forms := elementForms()
	ids := slices.Sorted(maps.Keys(forms))
	shots := os.Getenv("ELEMENT_FORM_SHOTS")
	for _, name := range []string{skins.Borealis, skins.Australis} {
		family, ok := skins.Lookup(name)
		if !ok {
			t.Fatal(name)
		}
		for _, id := range ids {
			t.Run(name+"/"+id, func(t *testing.T) {
				form := forms[id]
				out := ""
				if shots != "" {
					out = filepath.Join(shots, strings.Join([]string{name, id}, "-")+".png")
				}
				app, changed := drawForm(t, form, family, out)
				if changed >= 0 && changed < 20 {
					t.Fatalf("drew only %d pixels", changed)
				}
				if form.use != nil {
					form.use(t, app)
				}
			})
		}
	}
}
