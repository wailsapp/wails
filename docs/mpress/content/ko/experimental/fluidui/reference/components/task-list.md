---
title: "작업 목록"
description: "작업 목록은 에이전트의 계획을 순서대로 나열된 단계로 보여 주며, 각 단계는 완료, 실행 중 또는 대기 상태입니다. 목록을 접을 수 있으며, 에이전트가 작업하는 동안 실행 중인 단계가 반짝입니다."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="네 단계로 구성된 목록: 첫 번째는 완료 표시, 두 번째는 실행 중 표시, 나머지 두 단계는 대기 중" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="네 단계로 구성된 목록: 첫 번째는 완료 표시, 두 번째는 실행 중 표시, 나머지 두 단계는 대기 중" width="795" height="214">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디든 넣을 수 있습니다.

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

NewTaskList는 에이전트의 계획을 표시하는 행입니다. 닫혀 있을 때는 목록 아이콘, "작업", 전체 작업 중 완료된 작업 수, 현재 진행 중인 단계(없으면 다음에 수행할 단계)를 공간에 맞게 줄인 문구, 펼침표로 구성된 한 줄로 표시됩니다. 모든 단계가 완료되면 완료되었다고 표시합니다. 포인터, Enter 또는 Space로 열면 각 단계와 상태가 나열됩니다. 완료된 단계에는 체크 표시, 실행 중인 단계에는 테두리가 있는 점과 반짝이는 제목, 아직 수행하지 않은 단계에는 빈 원이 표시됩니다. 에이전트가 계획을 수정할 때 SetTasks로 계획을 교체합니다. BindOpen으로 목록을 열고 닫습니다. Into를 사용하여 목록의 \*TaskList에 접근합니다:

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

TaskListProps는 TaskList를 구성합니다. Tasks는 계획의 단계를 순서대로 담습니다. Open은 목록이 열린 상태로 시작하게 합니다. OnOpenChange는 사용자가 목록을 열거나 닫을 때 호출됩니다.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task는 에이전트 계획의 한 단계로, 수행할 작업과 현재 진행 상태를 나타냅니다.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus는 에이전트 계획에 포함된 한 단계의 진행 상태입니다.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

빈 상태는 TaskPending입니다. 작업은 에이전트가 시작할 때까지 대기합니다.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList는 Claude의 TodoWrite나 Codex의 update\_plan처럼 에이전트의 계획 또는 할 일 목록을 시간 순서대로 보여 줍니다. 진행 상황을 한 줄로 표시하며, 열면 모든 단계가 나열됩니다.

#### 메서드

```go
func (c *TaskList) Active() bool
```

Active는 실행 중인 단계가 반짝이는지 알려 줍니다.

```go
func (c *TaskList) Open() bool
```

Open은 목록에 모든 단계가 표시되는지 알려 줍니다.

```go
func (c *TaskList) Root() *Widget
```

Root는 목록의 접이식 위젯을 반환합니다.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive는 실행 중인 단계의 반짝임을 시작하거나 중지합니다. 에이전트의 차례가 끝나면 반짝임을 중지하여, 이전 목록이 움직이지 않고 프레임을 요청하지 않게 하십시오.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen은 사용자가 조작한 것처럼 목록을 열거나 닫으므로 OnOpenChange가 호출됩니다.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks는 에이전트가 계획을 수정하거나 다음 작업으로 넘어갈 때 계획의 단계를 교체합니다. 상태를 알 수 없는 단계가 있으면 이를 보고한 다음 목록을 기존 상태로 유지합니다.

```go
func (c *TaskList) Tasks() []Task
```

Tasks는 계획 단계의 복사본을 반환합니다. 상태가 지정되지 않은 단계는 TaskPending으로 보고됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`을 실행하십시오.
