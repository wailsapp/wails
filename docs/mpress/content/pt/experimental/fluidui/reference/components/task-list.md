---
title: "Lista de tarefas"
description: "Uma lista de tarefas mostra o plano de um agente como etapas em ordem, cada uma concluída, em execução ou aguardando. Ela pode ser recolhida, e a etapa em execução cintila enquanto o agente trabalha."
slug: "experimental/fluidui/reference/components/task-list"
sourcePath: "experimental/fluidui/reference/components/task-list.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/task-list-dark.webp?theme=dark" alt="Uma lista de quatro etapas: a primeira marcada como concluída, a segunda marcada como em execução e duas aguardando" width="795" height="214">
<img src="/assets/fluidui/reference/task-list-light.webp?theme=light" alt="Uma lista de quatro etapas: a primeira marcada como concluída, a segunda marcada como em execução e duas aguardando" width="795" height="214">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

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

NewTaskList é uma linha que representa o plano de um agente. Quando fechada, ocupa uma única linha: um ícone de lista, "Tarefas", quantas tarefas foram concluídas do total, a etapa em andamento — ou, caso não haja uma, a próxima a executar —, abreviada para caber, e uma seta. Quando todas as etapas são concluídas, ela informa isso. O ponteiro, Enter e Espaço abrem a lista para mostrar cada etapa com seu status: uma marca de seleção para uma etapa concluída, um ponto com contorno e um título cintilante para a etapa em execução e um círculo vazio para uma etapa ainda pendente. SetTasks substitui o plano à medida que o agente o revisa. BindOpen abre e fecha a lista. Use Into para acessar seu \*TaskList:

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

TaskListProps configura uma TaskList. Tasks contém as etapas do plano em ordem. Open faz com que a lista comece aberta. OnOpenChange é chamado quando o usuário a abre ou fecha.

### Task

```go
type Task struct {
	Title  string
	Status TaskStatus
}
```

Task é uma etapa do plano de um agente: o que ela é e até onde avançou.

### TaskStatus

```go
type TaskStatus string
```

TaskStatus indica até onde uma etapa do plano de um agente avançou.

```go
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)
```

O status vazio corresponde a TaskPending: uma tarefa aguarda até que o agente a inicie.

### TaskList

```go
type TaskList struct {
	// contains filtered or unexported fields
}
```

TaskList é o plano ou a lista de tarefas de um agente em sua linha do tempo, como TodoWrite do Claude ou update\_plan do Codex: uma linha de progresso que pode ser aberta para listar todas as etapas.

#### Métodos

```go
func (c *TaskList) Active() bool
```

Active informa se a etapa em execução está cintilando.

```go
func (c *TaskList) Open() bool
```

Open informa se a lista está mostrando todas as etapas.

```go
func (c *TaskList) Root() *Widget
```

Root retorna o widget recolhível da lista.

```go
func (c *TaskList) SetActive(active bool)
```

SetActive inicia ou interrompe a cintilação da etapa em execução: interrompa-a quando o turno do agente terminar, para que uma lista de uma interação anterior permaneça estática e não solicite novos quadros.

```go
func (c *TaskList) SetOpen(open bool)
```

SetOpen abre ou fecha a lista, como o usuário faria, fazendo com que OnOpenChange seja chamado.

```go
func (c *TaskList) SetTasks(tasks []Task) error
```

SetTasks substitui as etapas do plano à medida que o agente as revisa ou avança. Se uma etapa tiver um status desconhecido, o método o informa e mantém a lista como estava.

```go
func (c *TaskList) Tasks() []Task
```

Tasks retorna uma cópia das etapas do plano. Uma etapa sem status informado é retornada como TaskPending.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTaskList` com qualquer um dos nomes acima.
