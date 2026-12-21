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
			return FlexColumn(
				NewReasoning(ReasoningProps{Text: "Let me look at **LoadConfig** and the `parseConfig` helper before changing anything.", Active: true}).ID("thinking"),
				NewReasoning(ReasoningProps{Text: demoReasoningText}).ID("thought"),
				NewReasoning(ReasoningProps{Active: true}).ID("empty"),
				NewReasoning(ReasoningProps{Text: demoReasoningText, Open: true}).ID("open"),
			).ID("thoughts").Gap(4).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			app.KeyDown(KeyTab, false) // keyboard focus on the first row
		}},
		{name: "reasoning-streaming", width: 560, height: 520, build: func() Element {
			return FlexColumn(
				NewToolCall(ToolCallProps{Name: "Read", Summary: "pkg/config/config.go", Status: ToolCallSucceeded, Quiet: true}).ID("read"),
				NewReasoning(ReasoningProps{Text: streaming, Active: true, Open: true}).ID("live"),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/...", Quiet: true}).ID("bash"),
			).ID("stream").Gap(2).Grow(1)
		}},
		{name: "task-list", width: 640, height: 560, build: func() Element {
			done := demoTaskPlan()
			for i := range done {
				done[i].Status = TaskCompleted
			}
			next := demoTaskPlan()
			next[2].Status = TaskCompleted
			return FlexColumn(
				NewTaskList(TaskListProps{Tasks: demoTaskPlan()}).ID("running"),
				NewTaskList(TaskListProps{Tasks: next}).ID("next"),
				NewTaskList(TaskListProps{Tasks: done}).ID("done"),
				NewTaskList(TaskListProps{}).ID("empty"),
				NewTaskList(TaskListProps{Tasks: demoTaskPlan(), Open: true}).ID("open"),
			).ID("plans").Gap(4).Grow(1)
		}},
		{name: "task-list-narrow", width: 340, height: 300, build: func() Element {
			plan := demoTaskPlan()
			plan[3].Title = "Add a test for an empty path, and one for a path that does not exist"
			return FlexColumn(
				NewTaskList(TaskListProps{Tasks: plan, Open: true}).ID("plan"),
				NewReasoning(ReasoningProps{Text: "A long preview that has to be cut short well before the chevron at this width."}).ID("why"),
			).ID("narrow").Gap(4).Grow(1)
		}},
		{name: "ai-timeline", width: 640, height: 520, build: func() Element {
			return FlexColumn(
				NewReasoning(ReasoningProps{Text: demoReasoningText}).ID("t1"),
				NewTaskList(TaskListProps{Tasks: demoTaskPlan()}).ID("t2"),
				NewToolCall(ToolCallProps{Name: "Edit", Summary: "pkg/config/config.go · +2 -1", Status: ToolCallSucceeded, Quiet: true}).ID("t3"),
				NewToolCall(ToolCallProps{Name: "Bash", Summary: "go test ./pkg/config/...", Quiet: true}).ID("t4"),
				NewReasoning(ReasoningProps{Text: "The test passes. Now the empty path.", Active: true}).ID("t5"),
			).ID("timeline").Gap(2).Grow(1)
		}, after: func(t *testing.T, app *UI) {
			_ = app.Focus("t2::header")
		}},
	})
}
