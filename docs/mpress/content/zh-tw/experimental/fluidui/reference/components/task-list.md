---
title: "工作清單"
description: "工作清單會依序顯示代理程式計畫中的各個步驟，每個步驟的狀態為已完成、執行中或等待中。清單可以收合；代理程式工作時，執行中的步驟會呈現微光動畫。"
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="包含四個步驟的清單：第一個已勾選，第二個標示為執行中，另有兩個等待中" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="包含四個步驟的清單：第一個已勾選，第二個標示為執行中，另有兩個等待中" width="795" height="214">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹中任何接受此型別的位置。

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

NewTaskList 是用來顯示代理程式計畫的一列。收合時只顯示一行：清單圖示、「工作」、已完成數與總數、目前進行中的步驟（若無則顯示下一個待辦步驟，並截短以符合可用空間），以及一個 V 形圖示。所有步驟完成後，它會顯示已全部完成。使用指標、Enter 鍵或空白鍵可將其展開，列出每個步驟及其狀態：已完成的步驟顯示勾號，執行中的步驟顯示帶圓環的圓點與呈現微光動畫的標題，仍待處理的步驟則顯示空心圓環。代理程式修訂計畫時，SetTasks 會取代該計畫。BindOpen 用於展開及收合清單。使用 Into 可存取其\*TaskList：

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

TaskListProps 用於設定 TaskList。Tasks 是計畫中依序排列的步驟。Open 會讓清單在初始時處於展開狀態。使用者展開或收合清單時，會呼叫 OnOpenChange。

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task 是代理程式計畫中的一個步驟，包含步驟內容及其目前進度。

### TaskStatus

```go
type TaskStatus string
```

TaskStatus 表示代理程式計畫中某個步驟的目前進度。

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

空白狀態為 TaskPending：工作會等待，直到代理程式開始執行。

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList 是依時間順序顯示的代理程式計畫或待辦清單，例如 Claude 的 TodoWrite 或 Codex 的 update\_plan：它以單行顯示進度，展開後則列出所有步驟。

#### 方法

```go
func (c *TaskList) Active() bool
```

Active 回報執行中的步驟是否呈現微光動畫。

```go
func (c *TaskList) Open() bool
```

Open 回報清單是否顯示所有步驟。

```go
func (c *TaskList) Root() *Widget
```

Root 傳回清單的可收合小工具。

```go
func (c *TaskList) SetActive(active bool)
```

SetActive 會啟動或停止執行中步驟的微光動畫：代理程式的回合結束時應停止動畫，讓過去的清單保持靜止且不再要求繪製影格。

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen 會像使用者操作一樣展開或收合清單，因此會呼叫 OnOpenChange。

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

代理程式修訂計畫或繼續下一步時，SetTasks 會取代計畫中的步驟。若某個步驟的狀態未知，它會回報該步驟，然後讓清單保持原狀。

```go
func (c *TaskList) Tasks() []Task
```

Tasks 會傳回計畫步驟的副本。未指定狀態的步驟會回報為 TaskPending。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`，並使用上述任一名稱。
