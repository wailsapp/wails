---
title: "任务列表"
description: "任务列表按顺序显示代理计划的各个步骤，每个步骤处于已完成、运行中或等待状态。列表可以折叠；代理工作时，运行中的步骤会呈现微光动画。"
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="包含四个步骤的列表：第一个已勾选，第二个标记为运行中，另有两个正在等待" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="包含四个步骤的列表：第一个已勾选，第二个标记为运行中，另有两个正在等待" width="795" height="214">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可以放在窗口树中任何接受该类型的位置。

```go
func taskListExample() fluidui.Element {
	return fluidui.NewTaskList(fluidui.TaskListProps{
		Open:   true,
		Active: true,
		Tasks: []fluidui.Task{
			{Title: "Read the config loader", Status: fluidui.TaskCompleted},
			{Title: "Apply defaults before decoding", Status: fluidui.TaskRunning},
			{Title: "Add a test for an empty path"},
			{Title: "Run go test ./pkg/config/..."},
		},
	}).ID("plan")
}
```

## API

### NewTaskList

```go
func NewTaskList(props TaskListProps) Element
```

NewTaskList 是用于显示代理计划的一行内容。折叠时，它只占一行，其中依次显示列表图标、“任务”、已完成数与总数、当前正在进行的步骤（若没有，则显示下一待办步骤，过长时截短以适应可用空间），以及一个 V 形图标。所有步骤完成后，它会显示相应提示。使用指针、Enter 键或空格键可将其展开，列出每个步骤及其状态：已完成步骤显示勾号，运行中的步骤显示带圆环的实心点和带微光动画的标题，仍待处理的步骤显示空心圆环。代理修订计划时，可用 SetTasks 替换计划。BindOpen 用于展开和折叠列表。使用 Into 可访问其\*TaskList：

	var plan *fluidui.TaskList
	fluidui.NewTaskList(fluidui.TaskListProps{Tasks: []fluidui.Task{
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

TaskListProps 用于配置 TaskList。Tasks 是计划中按顺序排列的步骤。Open 使列表在初始状态下保持展开。用户展开或折叠列表时，会调用 OnOpenChange。

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task 表示代理计划中的一个步骤：该步骤的内容及其当前进度。

### TaskStatus

```go
type TaskStatus string
```

TaskStatus 表示代理计划中某个步骤的当前进度。

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

空状态表示 TaskPending：任务会一直等待，直到代理开始执行它。

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList 按时间顺序显示代理的计划或待办列表，例如 Claude 的 TodoWrite 或 Codex 的 update\_plan：它以一行显示进度，展开后可列出所有步骤。

#### 方法

```go
func (c *TaskList) Active() bool
```

Active 报告运行中的步骤是否显示微光动画。

```go
func (c *TaskList) Open() bool
```

Open 报告列表是否显示所有步骤。

```go
func (c *TaskList) Root() *Widget
```

Root 返回列表的可折叠组件。

```go
func (c *TaskList) SetActive(active bool)
```

SetActive 启动或停止运行中步骤的微光动画：代理的轮次结束时应停止动画，使过去的列表保持静止且不再请求渲染帧。

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen 像用户操作一样展开或折叠列表，因此会调用 OnOpenChange。

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

当代理修订计划或继续执行后续步骤时，SetTasks 会替换计划中的步骤。如果某个步骤具有未知状态，它会报告该步骤，然后让列表保持原样。

```go
func (c *TaskList) Tasks() []Task
```

Tasks 返回计划步骤的副本。未指定状态的步骤报告为 TaskPending。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`，并使用上面的任意名称。
