---
title: "Aufgabenliste"
description: "Eine Aufgabenliste zeigt den Plan eines Agenten als geordnete Schritte, die jeweils abgeschlossen sind, ausgeführt werden oder warten. Sie lässt sich einklappen; während der Agent arbeitet, schimmert der ausgeführte Schritt."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="Eine Liste mit vier Schritten: Der erste ist abgehakt, der zweite als ausgeführt markiert und zwei warten" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="Eine Liste mit vier Schritten: Der erste ist abgehakt, der zweite als ausgeführt markiert und zwei warten" width="795" height="214">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das Sie überall dort einsetzen können, wo der Baum eines Fensters ein solches Element annimmt.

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

NewTaskList ist eine Zeile für den Plan eines Agenten. Im geschlossenen Zustand besteht sie aus einer einzigen Zeile: einem Listensymbol, „Aufgaben“, der Anzahl abgeschlossener Schritte im Verhältnis zur Gesamtzahl, dem derzeit ausgeführten oder andernfalls dem nächsten auszuführenden Schritt, passend gekürzt, sowie einem Chevron-Symbol. Sobald alle Schritte abgeschlossen sind, wird dies angezeigt. Mit dem Zeiger, der Eingabetaste oder der Leertaste öffnen Sie die Liste. Dann zeigt sie jeden Schritt mit seinem Status an: ein Häkchen für einen abgeschlossenen Schritt, einen Punkt in einem Ring und einen schimmernden Titel für den ausgeführten Schritt sowie einen leeren Ring für einen noch auszuführenden Schritt. SetTasks ersetzt den Plan, wenn der Agent ihn überarbeitet. BindOpen öffnet und schließt ihn. Verwenden Sie Into, um auf das \*TaskList zuzugreifen:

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

TaskListProps konfiguriert eine TaskList. Tasks enthält die Schritte des Plans in ihrer Reihenfolge. Open legt fest, dass die Liste anfangs geöffnet ist. OnOpenChange wird aufgerufen, wenn der Benutzer sie öffnet oder schließt.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task ist ein einzelner Schritt im Plan eines Agenten: seine Aufgabe und sein aktueller Stand.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus gibt den aktuellen Stand eines Schritts im Plan eines Agenten an.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

Der leere Status entspricht TaskPending: Eine Aufgabe wartet, bis der Agent sie startet.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList stellt den Plan oder die Aufgabenliste eines Agenten als zeitlichen Ablauf dar, etwa Claude TodoWrite oder Codex update\_plan: eine einzeilige Fortschrittsanzeige, die sich öffnen lässt, um alle Schritte aufzulisten.

#### Methoden

```go
func (c *TaskList) Active() bool
```

Active meldet, ob der ausgeführte Schritt schimmert.

```go
func (c *TaskList) Open() bool
```

Open meldet, ob die Liste alle Schritte anzeigt.

```go
func (c *TaskList) Root() *Widget
```

Root gibt das einklappbare Widget der Liste zurück.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive startet oder beendet das Schimmern des ausgeführten Schritts. Beenden Sie es, wenn der Zug des Agenten endet, damit eine frühere Liste stillsteht und keine Frames anfordert.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen öffnet oder schließt die Liste so, wie es der Benutzer tun würde, sodass OnOpenChange aufgerufen wird.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks ersetzt die Schritte des Plans, wenn ein Agent sie überarbeitet oder zum nächsten Schritt übergeht. Die Methode meldet einen Schritt mit unbekanntem Status und belässt die Liste anschließend unverändert.

```go
func (c *TaskList) Tasks() []Task
```

Tasks gibt eine Kopie der Schritte des Plans zurück. Ein Schritt ohne angegebenen Status meldet TaskPending.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList` mit einem beliebigen der obigen Namen aus.
