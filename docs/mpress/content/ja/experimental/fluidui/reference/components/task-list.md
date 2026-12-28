---
title: "タスクリスト"
description: "タスクリストは、エージェントの計画を順序付きのステップとして表示し、各ステップが完了、実行中、待機中のいずれであるかを示します。リストは折りたため、エージェントの作業中は実行中のステップがきらめきます。"
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="4つのステップのリスト。最初はチェック済み、2番目は実行中、残りの2つは待機中" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="4つのステップのリスト。最初はチェック済み、2番目は実行中、残りの2つは待機中" width="795" height="214">
</figure>

## 例

上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取れる場所ならどこにでも配置できます。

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

NewTaskListは、エージェントの計画を表示する行です。閉じた状態では、リストアイコン、「タスク」、全件数のうちの完了件数、実行中のステップ（なければ次に実行するステップ。収まるように省略されます）、およびシェブロンを1行に表示します。すべてのステップが完了すると、その旨を表示します。ポインター、Enter、またはSpaceで開くと、各ステップとその状態が一覧表示されます。完了したステップにはチェック、実行中のステップには円で囲まれた点ときらめくタイトル、未着手のステップには空の円が表示されます。エージェントが計画を修正したときは、SetTasksで計画を置き換えます。BindOpenで開閉状態をバインドします。Intoを使用すると、その\*TaskListにアクセスできます。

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

TaskListPropsはTaskListを構成します。Tasksには、計画のステップを実行順に指定します。Openを指定すると、リストは開いた状態で開始します。ユーザーがリストを開閉すると、OnOpenChangeが呼び出されます。

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Taskは、エージェントの計画に含まれる1つのステップであり、その内容と進捗状態を表します。

### TaskStatus

```go
type TaskStatus string
```

TaskStatusは、エージェントの計画に含まれる1つのステップの進捗状態を表します。

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

空のステータスはTaskPendingです。タスクは、エージェントが開始するまで待機します。

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskListは、ClaudeのTodoWriteやCodexのupdate\_planのように、エージェントの計画またはTODOリストを時系列で表示します。進捗を1行で示し、開くとすべてのステップを一覧表示します。

#### メソッド

```go
func (c *TaskList) Active() bool
```

Activeは、実行中のステップがきらめくかどうかを返します。

```go
func (c *TaskList) Open() bool
```

Openは、リストにすべてのステップが表示されているかどうかを返します。

```go
func (c *TaskList) Root() *Widget
```

Rootは、リストの折りたたみ可能なウィジェットを返します。

```go
func (c *TaskList) SetActive(active bool)
```

SetActiveは、実行中のステップのきらめきを開始または停止します。エージェントのターンが終了したら停止してください。これにより、過去のリストは静止し、フレームを要求しなくなります。

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpenは、ユーザーが操作した場合と同様にリストを開閉するため、OnOpenChangeが呼び出されます。

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasksは、エージェントが計画を修正したり次へ進んだりするときに、計画のステップを置き換えます。ステータスが不明なステップがある場合はそれを報告し、リストは変更せず元の状態に保ちます。

```go
func (c *TaskList) Tasks() []Task
```

Tasksは、計画のステップのコピーを返します。ステータスが指定されていないステップはTaskPendingとして返されます。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`を実行します。
