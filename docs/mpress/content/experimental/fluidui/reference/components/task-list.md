---
title: "Task list"
description: "A task list shows an agent's plan as steps in order, each done, running or waiting. It folds, and the running step shimmers while the agent works."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="A list of four steps: the first checked, the second marked running, and two waiting" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="A list of four steps: the first checked, the second marked running, and two waiting" width="795" height="214">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func taskListExample() fluidui.Element {
	return fluidui.NewTaskList("plan", fluidui.TaskListProps{
		Open:   true,
		Active: true,
		Tasks: []fluidui.Task{
			{Title: "Read the config loader", Status: fluidui.TaskCompleted},
			{Title: "Apply defaults before decoding", Status: fluidui.TaskRunning},
			{Title: "Add a test for an empty path"},
			{Title: "Run go test ./pkg/config/..."},
		},
	})
}
```

## API

### NewTaskList

```go
func NewTaskList(id string, props TaskListProps) Element
```

NewTaskList is a row for an agent's plan. Closed, it is one line: a list icon, "Tasks", how many are done of how many, the step under way, or else the next one to do, cut short to fit, and a chevron. Once every step is done it says so. Pointer, Enter and Space open it, to list each step with its status: a check for a completed step, a ringed dot and a shimmering title for the one running, and an empty ring for one still to do. SetTasks replaces the plan as the agent revises it. BindOpen opens and closes it. Use Into to reach its \*TaskList:

	var plan *fluidui.TaskList
	fluidui.NewTaskList("plan", fluidui.TaskListProps{Tasks: []fluidui.Task{
		{Title: "Read the config loader", Status: fluidui.TaskCompleted},
		{Title: "Apply defaults first", Status: fluidui.TaskRunning},
		{Title: "Add a test for an empty path"},
	}}).Into(&plan)
	// when the agent updates its plan
	err := plan.SetTasks(tasks)

### TaskListProps

```go
type TaskListProps struct {
	Tasks []Task
	// Active shimmers the running step, while the agent is at work on it. A
	// list from an earlier turn, or one the agent has stopped, is still.
	Active       bool
	Open         bool
	OnOpenChange func(bool)
}
```

TaskListProps configures a TaskList. Tasks are the plan's steps in order. Open starts the list open. OnOpenChange is called when the user opens or closes it.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task is one step of an agent's plan: what it is, and where it has got to.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus is where one step of an agent's plan has got to.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

The empty status is TaskPending: a task waits until the agent starts it.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList is an agent's plan or todo list in its timeline, such as Claude's TodoWrite or Codex's update\_plan: one line of progress that opens to list every step.

#### Methods

```go
func (c *TaskList) Active() bool
```

Active reports whether the running step shimmers.

```go
func (c *TaskList) Open() bool
```

Open reports whether the list shows every step.

```go
func (c *TaskList) Root() *Widget
```

Root returns the list's collapsible widget.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive starts or stops the shimmer on the running step: stop it when the agent's turn ends, so a list from the past is still and asks for no frames.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen opens or closes the list, as the user would, so OnOpenChange is called.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks replaces the plan's steps, as an agent revises them or moves on. It reports a step with an unknown status, and then leaves the list as it was.

```go
func (c *TaskList) Tasks() []Task
```

Tasks returns a copy of the plan's steps. A step given no status reports TaskPending.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`, with any name above.
