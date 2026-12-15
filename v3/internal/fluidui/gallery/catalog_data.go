package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
	"strconv"
	"time"
)

func (c *ComponentCatalog) dataExample(id string) (bool, error) {
	app := c.UI
	switch id {
	case "chart":
		for i, kind := range []ChartType{ChartLine, ChartArea, ChartBar, ChartPie, ChartDonut, ChartRadial} {
			options := ChartOptions{Type: kind, Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}, Series: []ChartSeries{{Key: "desktop", Label: "Desktop", Values: []float64{186, 305, 237, 173, 209, 314}}}, Title: "Monthly activity"}
			if !chartCircular(&options) {
				options.Series = append(options.Series, ChartSeries{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}})
			}
			chart := NewChart(fmt.Sprintf("demo-chart-%d", i), ChartProps{Options: options, OnChange: func(v ChartSelection) { c.status(fmt.Sprintf("%s / %s: %.0f", v.Label, v.SeriesKey, v.Value)) }}).Height(Px(300)).NoShrink()
			if err := c.add(Card(fmt.Sprintf("demo-chart-card-%d", i), Text(fmt.Sprintf("demo-chart-title-%d", i), string(kind)).FontSize(16).Weight(600), chart)); err != nil {
				return true, err
			}
		}
		return true, nil
	case "data-table":
		rows := make([]DataTableRow, 23)
		for i := range rows {
			status := "Paid"
			if i%4 == 0 {
				status = "Pending"
			}
			rows[i] = DataTableRow{ID: fmt.Sprintf("inv-%03d", i+1), Cells: map[string]string{"invoice": fmt.Sprintf("INV-%03d", i+1), "status": status, "amount": strconv.Itoa(100 + i*37)}}
		}
		_, err := app.AddDataTable(DataTableOptions{ID: "demo-table", Parent: "catalog-page", PageSize: 5, Selectable: true, Rows: rows, Columns: []DataTableColumn{{ID: "invoice", Label: "Invoice", Width: 150, Sortable: true, Filterable: true}, {ID: "status", Label: "Status", Width: 150, Sortable: true, Filterable: true}, {ID: "amount", Label: "Amount", Width: 130, Right: true, Sortable: true, Compare: func(a, b string) int { x, _ := strconv.Atoi(a); y, _ := strconv.Atoi(b); return x - y }}}, OnChange: func(v DataTableState) {
			c.status(fmt.Sprintf("%d results · %d selected · page %d", v.FilteredRows, len(v.SelectedIDs), v.Page+1))
		}})
		return true, err
	case "table":
		_, err := app.AddTable(TableOptions{ID: "demo-table", Parent: "catalog-page", Columns: []TableColumn{{Label: "Invoice", Width: 150}, {Label: "Status", Width: 150}, {Label: "Amount", Width: 140, Right: true}}, Rows: [][]string{{"INV-001", "Paid", "$250.00"}, {"INV-002", "Pending", "$150.00"}, {"INV-003", "Paid", "$350.00"}}})
		return true, err
	case "command":
		return true, c.add(NewCommand("demo-command", CommandProps{Options: CommandOptions{Placeholder: "Search for an action…", Items: []CommandItem{{ID: "calendar", Text: "Calendar", Shortcut: "Ctrl+C"}, {ID: "search", Text: "Search files", Shortcut: "Ctrl+K"}, {ID: "settings", Text: "Settings"}, {ID: "help", Text: "Help and documentation"}}}, OnSelect: func(v CommandSelection) { c.status("Command invoked: " + v.Text) }}).Fluid().Height(Px(280)).NoShrink())
	case "questionnaire":
		_, err := app.AddQuestionnaire(QuestionnaireOptions{ID: "demo-questionnaire", Parent: "catalog-page", Questions: []Question{{ID: "plan", Title: "Choose your workspace", Description: "Required questions prevent advancing until answered.", Required: true, Options: []Choice{{Value: "personal", Text: "Personal"}, {Value: "team", Text: "Team"}}}, {ID: "features", Title: "What do you need?", Type: QuestionMultiple, Options: []Choice{{Value: "charts", Text: "Charts"}, {Value: "forms", Text: "Forms"}, {Value: "messages", Text: "Messaging"}}}, {ID: "name", Title: "What should we call you?", Required: true, Type: QuestionText, Placeholder: "Your name"}}, OnSubmit: func(answers map[string]Answer) { c.status(fmt.Sprintf("Submitted %d real answers", len(answers))) }})
		return true, err
	case "message-scroller":
		messages := []Element{NewMarker("demo-chat-day", "Today", MarkerProps{})}
		for i := 0; i < 12; i++ {
			role := MessageAssistant
			if i%2 == 0 {
				role = MessageUser
			}
			messages = append(messages, NewMessage(fmt.Sprintf("demo-message-%d", i), fmt.Sprintf("Message %d. Scroll upward, then append or prepend history: your reading position stays stable.", i+1), MessageProps{Role: role, Initials: "GO"}))
		}
		// An assistant reply in Markdown takes its own height, so the scroller
		// scrolls it with the rest of the history instead of boxing it in.
		messages = append(messages, NewMarkdownView("demo-reply-markdown", MarkdownViewOptions{Text: demoMarkdownReply, AutoHeight: true, OnLink: func(url string) { c.status("Link: " + url) }}))
		scroller, err := app.AddMessageScroller(MessageScrollerOptions{ID: "demo-messages", Parent: "catalog-page", Follow: true, Flex: &FlexStyle{Width: Percent(100), Height: Px(380), NoShrink: true}, Messages: messages, Padding: AllEdges(12)})
		if err != nil {
			return true, err
		}
		count := 12
		older := 0
		return true, c.add(FlexRow("demo-message-actions",
			Button("demo-append", "Append message").Variant(Outline).OnClick(func() {
				count++
				_ = scroller.Append(NewMessage(fmt.Sprintf("demo-appended-%d", count), fmt.Sprintf("New message %d arrived.", count), MessageProps{Author: "Teammate", Initials: "CN"}))
				c.status("Appended a real retained message")
			}),
			Button("demo-prepend", "Load earlier").Variant(Outline).OnClick(func() {
				older++
				_ = scroller.Prepend(NewMessage(fmt.Sprintf("demo-older-%d", older), fmt.Sprintf("Earlier message %d. The current viewport remains anchored.", older), MessageProps{Initials: "CN"}))
			}),
			Button("demo-latest", "Jump to latest").OnClick(scroller.JumpToLatest)).Gap(8).Wrap().NoShrink())
	case "prompt-input":
		var scroller *MessageScroller
		var prompt *PromptInput
		turn, run := 0, 0
		model := NewProperty("opus")
		chat := NewMessageScroller("demo-prompt-chat", MessageScrollerOptions{Follow: true, Padding: AllEdges(12), Messages: []Element{
			NewMessage("demo-prompt-ask", "Why does the config ignore my defaults?", MessageProps{Role: MessageUser, Initials: "ME"}),
			NewMarkdownView("demo-prompt-reply", MarkdownViewOptions{Text: demoMarkdownReply, AutoHeight: true}),
		}}).Into(&scroller).Height(Px(300)).NoShrink()
		composer := NewPromptInput("demo-prompt", PromptInputProps{
			Placeholder: "Ask Claude to change something…",
			Footer: []Element{
				Select("demo-prompt-model").Options([]SelectOption{{Value: "opus", Label: "Opus 4.1"}, {Value: "sonnet", Label: "Sonnet 4.5"}}).BindValue(model).Width(Px(140)),
				NewText("demo-prompt-hint", "Enter to send · Shift+Enter for a new line", TextProps{Size: 12, Truncate: true}).Muted(),
			},
			OnSubmit: func(text string) {
				turn++
				run++
				_ = scroller.Append(NewMessage(fmt.Sprintf("demo-prompt-user-%d", turn), text, MessageProps{Role: MessageUser, Initials: "ME"}))
				prompt.SetBusy(true)
				c.status("Sent to " + model.Get())
				// A real application would stream the agent's reply; this one answers later.
				current := run
				time.AfterFunc(1200*time.Millisecond, func() {
					app.Post(func() {
						if current != run || !prompt.Busy() {
							return
						}
						_ = scroller.Append(NewMarkdownView(fmt.Sprintf("demo-prompt-answer-%d", turn), MarkdownViewOptions{AutoHeight: true,
							Text: "Done. I updated `config.go` and the tests pass."}))
						prompt.SetBusy(false)
						c.status("Reply received")
					})
				})
			},
			OnStop: func() {
				run++
				prompt.SetBusy(false)
				_ = scroller.Append(NewMarker(fmt.Sprintf("demo-prompt-stopped-%d", run), "Stopped", MarkerProps{}))
				c.status("Stopped the agent")
			},
		}).Into(&prompt)
		return true, c.add(FlexColumn("demo-prompt-root", chat, composer).Gap(12).NoShrink())
	case "reasoning":
		var thinking *Reasoning
		text := "The user wants the **defaults** applied before the file is read. Let me look at `LoadConfig` first."
		return true, c.add(FlexColumn("demo-reasoning-root",
			NewReasoning("demo-reasoning-done", ReasoningProps{Text: text + "\n\nIt zeroes the struct, so the defaults are lost. I'll move `applyDefaults` ahead of the decode."}),
			NewReasoning("demo-reasoning-live", ReasoningProps{Text: "Let me check the tests", Active: true}).Into(&thinking),
			FlexRow("demo-reasoning-actions",
				Button("demo-reasoning-more", "Stream more").Variant(Outline).OnClick(func() { thinking.AppendText(" for an empty path, then run them.") }),
				Button("demo-reasoning-finish", "Finish").Variant(Outline).OnClick(func() {
					thinking.SetActive(!thinking.Active())
					c.status(fmt.Sprintf("Thinking: %t", thinking.Active()))
				})).Gap(8).NoShrink(),
		).Gap(8).NoShrink())
	case "task-list":
		var list *TaskList
		tasks := []Task{{Title: "Read the config loader", Status: TaskCompleted}, {Title: "Apply defaults before decoding", Status: TaskRunning},
			{Title: "Add a test for an empty path"}, {Title: "Run go test ./pkg/config/..."}}
		step := 1
		return true, c.add(FlexColumn("demo-tasks-root",
			NewTaskList("demo-tasks", TaskListProps{Tasks: tasks, Open: true, Active: true}).Into(&list),
			Button("demo-tasks-next", "Next step").Variant(Outline).OnClick(func() {
				if step < len(tasks) {
					tasks[step].Status = TaskCompleted
				}
				step++
				if step < len(tasks) {
					tasks[step].Status = TaskRunning
				}
				_ = list.SetTasks(tasks)
				c.status(fmt.Sprintf("Step %d", min(step+1, len(tasks))))
			}),
		).Gap(8).NoShrink())
	case "approval-request":
		var request *ApprovalRequest
		return true, c.add(FlexColumn("demo-approval-root",
			NewApprovalRequest("demo-approval", ApprovalRequestProps{Kind: ApprovalCommand, Detail: "go test ./pkg/config/... -run TestParseConfig -count=1",
				Reason: "Run the config tests after the change", OnDecide: func(value string) {
					request.SetDecision(value, "")
					c.status("Decision: " + value)
				}}).Into(&request),
			Button("demo-approval-again", "Ask again").Variant(Outline).OnClick(func() { request.SetDecision("", "") }),
		).Gap(8).NoShrink())
	case "plan-card":
		plan := "# Apply config defaults before decoding\n\n1. Move `applyDefaults` ahead of `json.Unmarshal` in `LoadConfig`.\n2. Add a test for an empty path.\n3. Run `go test ./pkg/config/...`."
		return true, c.add(NewPlanCard("demo-plan", PlanCardProps{Text: plan,
			Actions:  []SelectOption{{Value: "copy", Label: "Copy to clipboard"}},
			Buttons:  []PlanAction{{Value: "keep", Label: "Keep planning"}, {Value: "implement", Label: "Implement plan", Primary: true}},
			OnAction: func(value string) { c.status("Plan action: " + value) }}))
	case "work-group":
		var group *WorkGroup
		step := func(id, name, summary string, status ToolCallStatus) Element {
			return NewToolCall(id, ToolCallProps{Name: name, Summary: summary, Status: status, Quiet: true})
		}
		steps := 2
		return true, c.add(FlexColumn("demo-work-root",
			NewWorkGroup("demo-work-done", WorkGroupProps{Summary: "Ran 2 commands and read 2 files"},
				step("demo-work-d1", "Read", "pkg/config/config.go", ToolCallSucceeded), step("demo-work-d2", "Read", "pkg/config/config_test.go", ToolCallSucceeded),
				step("demo-work-d3", "Bash", "go test ./pkg/config/...", ToolCallSucceeded), step("demo-work-d4", "Bash", "go vet ./...", ToolCallSucceeded)),
			NewWorkGroup("demo-work-live", WorkGroupProps{Summary: "Running go test ./...", Active: true,
				OnOpenChange: func(open bool) { c.status(fmt.Sprintf("Live group open: %t", open)) }},
				step("demo-work-l1", "Read", "main.go", ToolCallSucceeded), step("demo-work-l2", "Bash", "go test ./...", ToolCallRunning)).Into(&group),
			FlexRow("demo-work-actions",
				Button("demo-work-step", "Add a step").Variant(Outline).OnClick(func() {
					steps++
					_ = group.Append(step(fmt.Sprintf("demo-work-l%d", steps+1), "Read", fmt.Sprintf("file%d.go", steps), ToolCallSucceeded))
					group.SetSummary(fmt.Sprintf("Reading file%d.go", steps))
					c.status(fmt.Sprintf("%d steps", group.Len()))
				}),
				Button("demo-work-finish", "Finish").Variant(Outline).OnClick(func() {
					group.SetActive(!group.Active())
					if group.Active() {
						group.SetSummary("Running go test ./...")
					} else {
						group.SetSummary(fmt.Sprintf("Ran 1 command and read %d files", group.Len()-1))
					}
					c.status(fmt.Sprintf("Active: %t", group.Active()))
				})).Gap(8).NoShrink(),
		).Gap(8).NoShrink())
	case "tool-call":
		var test *ToolCall
		calls := FlexColumn("demo-tool-calls",
			NewToolCall("demo-tool-read", ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded,
				Input: `{"file_path": "pkg/config/config.go"}`, InputLanguage: syntax.JSON, Output: "package config\n\nfunc parseConfig(path string) (Config, error) {", OutputLanguage: syntax.Go}),
			NewToolCall("demo-tool-edit", ToolCallProps{Name: "Edit", Summary: "config.go · +2 -1", Status: ToolCallSucceeded, Open: true,
				Input: `{"file_path": "pkg/config/config.go"}`, InputLanguage: syntax.JSON, Output: demoPatch, OutputLanguage: syntax.Diff,
				OnOpenChange: func(open bool) { c.status(fmt.Sprintf("Edit open: %t", open)) }}),
			NewToolCall("demo-tool-test", ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/...",
				Input: `{"command": "go test ./pkg/config/..."}`, InputLanguage: syntax.JSON}).Into(&test),
			NewToolCall("demo-tool-vet", ToolCallProps{Name: "Bash", Summary: "go vet ./...", Status: ToolCallFailed,
				Output: "# example.com/config\n./config.go:14:2: declared and not used: err\nexit status 1"}),
		).Gap(8).NoShrink()
		finished := false
		return true, c.add(FlexColumn("demo-tool-root", calls, Button("demo-tool-finish", "Finish the test run").Variant(Outline).OnClick(func() {
			if finished {
				test.SetOutput("")
				test.SetStatus(ToolCallRunning)
				test.SetSummary("go test ./pkg/config/...")
			} else {
				test.SetOutput("=== RUN   TestParseConfig\n--- PASS: TestParseConfig (0.00s)\nPASS\nok  \texample.com/config\t0.012s")
				test.SetStatus(ToolCallSucceeded)
				test.SetSummary("go test ./pkg/config/... · ok")
				test.SetOpen(true)
			}
			finished = !finished
			c.status(fmt.Sprintf("Test run finished: %t", finished))
		}).AlignSelf(AlignStart)).Gap(12).NoShrink())
	case "list":
		rows := NewProperty(demoInvoices(10000))
		chosen := NewProperty(demoInvoice{})
		list := List("demo-list", rows, func(row demoInvoice) Element {
			return FlexRow("row", Text("name", row.Invoice).Grow(1), Text("status", row.Status).FontSize(12)).Align(AlignCenter).Gap(8)
		}).Key(func(row demoInvoice) string { return row.Invoice }).Select(chosen)
		return true, c.add(list.Height(Px(320)).NoShrink())
	case "table-of":
		rows := NewProperty(demoInvoices(10000))
		return true, c.add(TableOf("demo-table-of", rows).Key(func(row demoInvoice) string { return row.Invoice }).Height(Px(360)).NoShrink())
	case "form-of":
		invoice := NewProperty(demoInvoice{Invoice: "INV-001"})
		return true, c.add(FormOf("demo-form", invoice, func(saved demoInvoice) error {
			app.Post(func() { c.status("Saved " + saved.Invoice) })
			return nil
		},
			Field("demo-form-invoice", Input("demo-form-name").BindValue(FieldOf(Ref[demoInvoice](invoice), func(row *demoInvoice) *string { return &row.Invoice }))).Label("Invoice").Required(),
			Button("demo-form-save", "Save")))
	case "pages":
		nav := NewNav("first")
		return true, c.add(FlexColumn("demo-pages-root",
			FlexRow("demo-pages-bar",
				Button("demo-pages-back", "Back").Variant(Outline).OnClick(nav.Back),
				Button("demo-pages-next", "Next page").Variant(Outline).OnClick(func() { nav.Set("second") })).Gap(8),
			Pages("demo-pages", nav).
				Page("first", Input("demo-pages-input").Placeholder("Type here, then change page")).
				Page("second", Text("demo-pages-text", "The first page is still mounted."))).Gap(12).Height(Px(160)).NoShrink())
	case "sidebar":
		_, err := app.AddSidebar(SidebarOptions{ID: "demo-sidebar", Parent: "catalog-page", Flex: &FlexStyle{Height: Px(430), NoShrink: true}, Header: []Element{NewTypography("demo-sidebar-title", "Workspace", TypographyProps{Style: Heading4}), Input("demo-sidebar-search").Placeholder("Search…")}, Items: []SidebarItem{{Value: "inbox", Text: "Inbox"}, {Value: "projects", Text: "Projects"}, {Value: "calendar", Text: "Calendar"}, {Value: "settings", Text: "Settings"}}, Footer: []Element{Text("demo-sidebar-footer", "Signed in as Alex").FontSize(12)}, Active: "inbox", OnNavigate: func(v string) { c.status("Sidebar destination: " + v) }})
		return true, err
	default:
		return false, nil
	}
}

// demoMarkdownReply is an agent's answer, as a chat timeline shows it.
// demoPatch is what an agent's edit tool reports.
const demoPatch = "diff --git a/config.go b/config.go\nindex 3b18e51..a9c2f04 100644\n--- a/config.go\n+++ b/config.go\n" +
	"@@ -10,6 +10,7 @@ func parseConfig(path string) (Config, error) {\n \tif path == \"\" {\n \t\treturn Config{}, errNoPath\n \t}\n" +
	"-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err\n }\n"

const demoMarkdownReply = "I found the cause. `parseConfig` reads the file before the [defaults](https://wails.io/docs) are applied, so an empty value wins.\n\n" +
	"| File | Change |\n| --- | --- |\n| config.go | +6 -2 |\n| config_test.go | +18 |\n\n" +
	"```diff\n@@ -12,3 +12,4 @@ func parseConfig(path string) (Config, error) {\n-\tcfg, err := load(path)\n+\tcfg := defaults()\n+\terr := load(path, &cfg)\n \treturn cfg, err\n```\n\nRun `go test ./...` to check."

// demoInvoice is a row of the List and Table of Structs previews.
type demoInvoice struct {
	Invoice string
	Status  string
	Amount  float64
}

func demoInvoices(count int) []demoInvoice {
	rows := make([]demoInvoice, count)
	for i := range rows {
		rows[i] = demoInvoice{Invoice: fmt.Sprintf("INV-%05d", i+1), Status: []string{"Paid", "Pending", "Overdue"}[i%3], Amount: float64(100 + i*37)}
	}
	return rows
}
