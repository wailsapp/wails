package gallery

import (
	"strings"
	"testing"

	. "github.com/wailsapp/wails/v3/pkg/fluidui"
)

const demoReasoningText = `The user wants the **defaults** applied before the file is read. Let me look at ` + "`LoadConfig`" + ` first.

## What I found

- ` + "`parseConfig`" + ` zeroes the struct, so the defaults are lost.
- The test only covers a [complete file](https://example.com/config).

I'll move ` + "`applyDefaults`" + ` ahead of the decode:

` + "```go\ncfg := Defaults()\nerr := json.Unmarshal(data, &cfg)\n```" + `

Then add a test for an empty path.`

func demoTaskPlan() []Task {
	return []Task{
		{Title: "Read the config loader", Status: TaskCompleted},
		{Title: "Find where the defaults are lost", Status: TaskCompleted},
		{Title: "Apply defaults before decoding the file", Status: TaskRunning},
		{Title: "Add a test for an empty path"},
		{Title: "Run go test ./pkg/config/..."},
	}
}

func TestAIShotsA(t *testing.T) {
	streaming := strings.Repeat("I should check where the defaults are applied before the file is read, and whether an empty path is handled. ", 30)
	drawAgentShots(t, []agentShot{
		{name: "reasoning", width: 640, height: 720, build: func() Element {
			return FlexColumn("thoughts",
				NewReasoning("thinking", ReasoningProps{Text: "Let me look at **LoadConfig** and the `parseConfig` helper before changing anything.", Active: true}),
				NewReasoning("thought", ReasoningProps{Text: demoReasoningText}),
				NewReasoning("empty", ReasoningProps{Active: true}),
				NewReasoning("open", ReasoningProps{Text: demoReasoningText, Open: true}),
			).Gap(4).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			app.KeyDown(KeyTab, false) // keyboard focus on the first row
		}},
		{name: "reasoning-streaming", width: 560, height: 520, build: func() Element {
			return FlexColumn("stream",
				NewToolCall("read", ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded, Quiet: true}),
				NewReasoning("live", ReasoningProps{Text: streaming, Active: true, Open: true}),
				NewToolCall("bash", ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/...", Quiet: true}),
			).Gap(2).Grow(1)
		}},
		{name: "task-list", width: 640, height: 560, build: func() Element {
			done := demoTaskPlan()
			for i := range done {
				done[i].Status = TaskCompleted
			}
			next := demoTaskPlan()
			next[2].Status = TaskCompleted
			return FlexColumn("plans",
				NewTaskList("running", TaskListProps{Tasks: demoTaskPlan()}),
				NewTaskList("next", TaskListProps{Tasks: next}),
				NewTaskList("done", TaskListProps{Tasks: done}),
				NewTaskList("empty", TaskListProps{}),
				NewTaskList("open", TaskListProps{Tasks: demoTaskPlan(), Open: true}),
			).Gap(4).Grow(1)
		}},
		{name: "task-list-narrow", width: 340, height: 300, build: func() Element {
			plan := demoTaskPlan()
			plan[3].Title = "Add a test for an empty path, and one for a path that does not exist"
			return FlexColumn("narrow",
				NewTaskList("plan", TaskListProps{Tasks: plan, Open: true}),
				NewReasoning("why", ReasoningProps{Text: "A long preview that has to be cut short well before the chevron at this width."}),
			).Gap(4).Grow(1)
		}},
		{name: "ai-timeline", width: 640, height: 520, build: func() Element {
			return FlexColumn("timeline",
				NewReasoning("t1", ReasoningProps{Text: demoReasoningText}),
				NewTaskList("t2", TaskListProps{Tasks: demoTaskPlan()}),
				NewToolCall("t3", ToolCallProps{Name: "Edit", Summary: "pkg/config/config.go · +2 -1", Status: ToolCallSucceeded, Quiet: true}),
				NewToolCall("t4", ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/...", Quiet: true}),
				NewReasoning("t5", ReasoningProps{Text: "The test passes. Now the empty path.", Active: true}),
			).Gap(2).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			_ = app.Focus("t2::header")
		}},
	})
}
