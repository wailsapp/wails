---
title: "Силовой граф"
description: "Силовой граф отображает граф связей. Узлы отталкиваются друг от друга, а рёбра стягиваются, пока компоновка не стабилизируется. Пользователь может перетаскивать граф для панорамирования, прокручивать для масштабирования и выбирать узлы; каждой группе назначается собственный цвет."
slug: "experimental/fluidui/reference/components/force-graph"
sourcePath: "experimental/fluidui/reference/components/force-graph.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/force-graph-dark.webp?theme=dark" alt="Граф из семи пакетов Go в виде цветных кругов, соединённых линиями; выбран пакет server, название которого указано под графом" width="828" height="516">
<img src="/assets/fluidui/reference/force-graph-light.webp?theme=light" alt="Граф из семи пакетов Go в виде цветных кругов, соединённых линиями; выбран пакет server, название которого указано под графом" width="828" height="516">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой элемент.

```go
func forceGraphExample() fluidui.Element {
	status := fluidui.NewText("Choose a package", fluidui.TextProps{})
	graph := fluidui.NewForceGraph("packages", fluidui.ForceGraphProps{
		Label: "Package dependencies",
		Nodes: []fluidui.ForceGraphNode{
			{ID: "app", Label: "app", Group: "main"},
			{ID: "server", Label: "server", Group: "services"},
			{ID: "store", Label: "store", Group: "services"},
			{ID: "auth", Label: "auth", Group: "services"},
			{ID: "log", Label: "log", Group: "libraries"},
			{ID: "config", Label: "config", Group: "libraries"},
			{ID: "sql", Label: "sql", Group: "libraries"},
		},
		Edges: []fluidui.ForceGraphEdge{
			{From: "app", To: "server"}, {From: "app", To: "config"},
			{From: "server", To: "store"}, {From: "server", To: "auth"}, {From: "server", To: "log"},
			{From: "store", To: "sql"}, {From: "auth", To: "store"}, {From: "auth", To: "log"},
		},
		Selected: "server",
		OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		graph.Element.WithFlex(fluidui.FlexStyle{Height: fluidui.Px(300), NoShrink: true}),
		status)
}
```

## API

### NewForceGraph

```go
func NewForceGraph(id string, props ForceGraphProps) *ForceGraph
```

NewForceGraph создаёт элемент графа. Исходные данные проверяются, а компоновка рассчитывается при добавлении элемента; если данные недопустимы, AddTree возвращает ошибку.

### ForceGraphProps

```go
type ForceGraphProps struct {
	Nodes       []ForceGraphNode
	Edges       []ForceGraphEdge
	Selected    string
	Label       string
	Description string
	NodeRadius  float64
	EdgeWidth   float64
	Colors      []color.NRGBA
	HideLabels  bool
	MinZoom     float64
	MaxZoom     float64
	OnSelect    func(string)
	OnActivate  func(string)
}
```

ForceGraphProps настраивает граф связей. Label и Description используются как доступное имя группы и инструкции. Colors при необходимости переопределяет палитру диаграмм темы, используемую для групп. HideLabels скрывает подписи узлов, сохраняя доступное имя и подписи при наведении и выборе.

Указатель: перетаскивайте пустое пространство для панорамирования; прокручивайте над графом для масштабирования относительно указателя; щёлкните узел, чтобы выбрать его. Клавиатура: клавиши со стрелками перемещают выбор к ближайшему узлу в соответствующем направлении, Home/End — к крайнему узлу, Enter/Space активирует выбранный узел, а Escape снимает выбор или сбрасывает представление.

### ForceGraphNode

```go
type ForceGraphNode struct {
	ID, Label, Group string
	Color            color.NRGBA
	Radius           float64
}
```

ForceGraphNode — отдельный узел, принадлежащий приложению. ID должен быть непустым и уникальным. По умолчанию Label равен ID. Group выбирает цвет из палитры, а Color переопределяет его. Radius задаётся в немасштабированных единицах компоновки (0 использует ForceGraphProps.NodeRadius).

### ForceGraphEdge

```go
type ForceGraphEdge struct {
	ID, From, To, Label string
	Weight              float64
	Color               color.NRGBA
	Width               float64
}
```

ForceGraphEdge соединяет два узла по их ID. ID и Label необязательны. Weight масштабирует жёсткость пружины (0 использует 1), а Width переопределяет толщину линии ребра.

### ForceGraph

```go
type ForceGraph struct {
	Element Element
	// contains filtered or unexported fields
}
```

ForceGraph хранит компонент графа и методы его контроллера. Все методы должны выполняться в горутине пользовательского интерфейса. Element монтирует граф в обычную компоновку.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewForceGraph`, указав любое из приведённых выше имён.
