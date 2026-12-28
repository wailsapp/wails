---
title: "Список задач"
description: "Список задач показывает план агента в виде последовательности шагов, каждый из которых завершён, выполняется или ожидает выполнения. Список можно свернуть, а выполняемый шаг переливается, пока агент работает."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="Список из четырёх шагов: первый отмечен как завершённый, второй — как выполняемый, ещё два ожидают выполнения" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="Список из четырёх шагов: первый отмечен как завершённый, второй — как выполняемый, ещё два ожидают выполнения" width="795" height="214">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой объект.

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

NewTaskList — это строка с планом агента. В закрытом виде она занимает одну строку и содержит значок списка, надпись «Задачи», количество завершённых шагов относительно общего количества, текущий шаг или, если его нет, следующий шаг (текст сокращается до доступной длины), а также шеврон. Когда завершены все шаги, строка сообщает об этом. Её можно открыть указателем, клавишей Enter или пробелом, чтобы увидеть каждый шаг и его состояние: галочку для завершённого шага, точку в кольце и переливающийся заголовок для выполняемого, а также пустое кольцо для шага, который ещё предстоит выполнить. SetTasks заменяет план, когда агент его пересматривает. BindOpen открывает и закрывает список. Используйте Into для доступа к его \*TaskList:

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

TaskListProps настраивает TaskList. Tasks содержит шаги плана по порядку. Open задаёт изначально открытое состояние списка. OnOpenChange вызывается, когда пользователь открывает или закрывает его.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task — это один шаг плана агента: его описание и текущее состояние.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus обозначает текущее состояние одного шага плана агента.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

Пустое состояние соответствует TaskPending: задача ожидает, пока агент не приступит к ней.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList — это план или список дел агента в хронологическом порядке, например TodoWrite в Claude или update\_plan в Codex: строка хода выполнения, которую можно открыть, чтобы увидеть все шаги.

#### Методы

```go
func (c *TaskList) Active() bool
```

Active сообщает, переливается ли выполняемый шаг.

```go
func (c *TaskList) Open() bool
```

Open сообщает, отображает ли список все шаги.

```go
func (c *TaskList) Root() *Widget
```

Root возвращает сворачиваемый виджет списка.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive включает или выключает переливание выполняемого шага: выключайте его по завершении хода агента, чтобы старый список оставался неподвижным и не запрашивал кадры.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen открывает или закрывает список так же, как это сделал бы пользователь, поэтому вызывается OnOpenChange.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks заменяет шаги плана, когда агент пересматривает их или переходит дальше. При неизвестном состоянии шага метод сообщает об ошибке, после чего оставляет список без изменений.

```go
func (c *TaskList) Tasks() []Task
```

Tasks возвращает копию шагов плана. Для шага без указанного состояния возвращается TaskPending.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList`, указав любое из приведённых выше имён.
