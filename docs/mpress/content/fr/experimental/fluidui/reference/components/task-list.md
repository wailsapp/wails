---
title: "Liste de tâches"
description: "Une liste de tâches présente le plan d’un agent sous forme d’étapes ordonnées, chacune étant terminée, en cours ou en attente. Elle peut être repliée, et l’étape en cours scintille pendant que l’agent travaille."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="Une liste de quatre étapes : la première cochée, la deuxième marquée comme en cours et deux en attente" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="Une liste de quatre étapes : la première cochée, la deuxième marquée comme en cours et deux en attente" width="795" height="214">
</figure>

## Exemple

Voici le code qui a produit l’illustration ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

NewTaskList est une ligne qui représente le plan d’un agent. Lorsqu’elle est repliée, elle tient sur une seule ligne : une icône de liste, « Tâches », le nombre de tâches terminées sur le total, l’étape en cours ou, à défaut, la prochaine étape à effectuer, tronquée pour tenir dans l’espace disponible, ainsi qu’un chevron. Une fois toutes les étapes terminées, elle l’indique. Le pointeur, Entrée et Espace permettent de la déplier afin d’afficher chaque étape avec son état : une coche pour une étape terminée, un point cerclé et un titre scintillant pour celle en cours, et un cercle vide pour une étape restant à effectuer. SetTasks remplace le plan lorsque l’agent le révise. BindOpen permet de le déplier et de le replier. Utilisez Into pour accéder à son \*TaskList :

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

TaskListProps configure une TaskList. Tasks contient les étapes ordonnées du plan. Open affiche initialement la liste dépliée. OnOpenChange est appelée lorsque l’utilisateur la déplie ou la replie.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task représente une étape du plan d’un agent : sa nature et son état d’avancement.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus représente l’état d’avancement d’une étape du plan d’un agent.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

L’état vide correspond à TaskPending : une tâche reste en attente jusqu’à ce que l’agent la démarre.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList représente la chronologie du plan ou de la liste de tâches d’un agent, comme TodoWrite de Claude ou update\_plan de Codex : une ligne de progression qui se déplie pour afficher toutes les étapes.

#### Méthodes

```go
func (c *TaskList) Active() bool
```

Active indique si l’étape en cours scintille.

```go
func (c *TaskList) Open() bool
```

Open indique si la liste affiche toutes les étapes.

```go
func (c *TaskList) Root() *Widget
```

Root renvoie le widget repliable de la liste.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive démarre ou arrête le scintillement de l’étape en cours : arrêtez-le à la fin du tour de l’agent afin qu’une ancienne liste reste immobile et ne demande aucune trame.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen déplie ou replie la liste comme le ferait l’utilisateur, de sorte que OnOpenChange soit appelée.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks remplace les étapes du plan lorsque l’agent les révise ou passe à la suite. Si une étape possède un état inconnu, la méthode le signale puis laisse la liste inchangée.

```go
func (c *TaskList) Tasks() []Task
```

Tasks renvoie une copie des étapes du plan. Une étape sans état est signalée comme TaskPending.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList` avec n’importe lequel des noms ci-dessus.
