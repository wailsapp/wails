---
title: "Древовидное представление"
description: "Древовидное представление отображает иерархию, например папку с файлами. Ветви раскрываются и сворачиваются с помощью стрелки или клавиатуры, а каждая строка может содержать значок, ненавязчивые дополнительные сведения и метки."
slug: "experimental/fluidui/reference/components/tree-view"
sourcePath: "experimental/fluidui/reference/components/tree-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tree-view-dark.webp?theme=dark" alt="Дерево проекта Go с раскрытыми папками cmd и internal, значками файлов, размером после имени каждого файла и выбранным файлом сервера" width="808" height="389">
<img src="/assets/fluidui/reference/tree-view-light.webp?theme=light" alt="Дерево проекта Go с раскрытыми папками cmd и internal, значками файлов, размером после имени каждого файла и выбранным файлом сервера" width="808" height="389">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить в любое место, где дерево окна принимает такой объект.

```go
func treeViewExample() fluidui.Element {
	status := fluidui.NewText("Choose a file", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewTreeView(fluidui.TreeViewOptions{
			Nodes: []fluidui.TreeNode{
				{ID: "cmd", Text: "cmd", Branch: true, Icon: lucide.Folder},
				{ID: "main", Parent: "cmd", Text: "main.go", Icon: lucide.File, Detail: "1.2 kB"},
				{ID: "internal", Text: "internal", Branch: true, Icon: lucide.Folder},
				{ID: "server", Parent: "internal", Text: "server.go", Icon: lucide.File, Detail: "4.8 kB"},
				{ID: "server-test", Parent: "internal", Text: "server_test.go", Icon: lucide.File, Detail: "2.1 kB"},
				{ID: "mod", Text: "go.mod", Icon: lucide.File, Detail: "312 B"},
				{ID: "readme", Text: "README.md", Icon: lucide.File, Detail: "1.8 kB"},
			},
			Expanded: []string{"cmd", "internal"},
			Selected: "server",
			Guides:   true,
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(220)},
			OnSelect: func(id string) { status.Widget.Text = "Selected " + id },
		}),
		status)
}
```

## API

### NewTreeView

```go
func NewTreeView(options TreeViewOptions) Element
```

NewTreeView создаёт раскрываемое дерево. Значение Options.ID заменяется значением id. Используйте Into, чтобы получить доступ к его \*TreeView.

### TreeViewOptions

```go
type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}
```

### TreeNode

```go
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}
```

TreeNode использует стабильные идентификаторы узлов и родительских узлов вместо указателей. Узлы одного уровня сохраняют порядок входных данных. Branch позволяет раскрыть пустой узел до загрузки дочерних узлов. Отключённые узлы остаются видимыми, но пользователь не может выбирать или раскрывать их.

### TreeExpansion

```go
type TreeExpansion struct {
	ID       string
	Expanded bool
}
```

### UI.AddTreeView

```go
func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error)
```

### TreeView

```go
type TreeView struct {
	// contains filtered or unexported fields
}
```

TreeView — дерево с выбором одного элемента и одной точкой остановки при навигации клавишей Tab. Оно отрисовывает только строки в области просмотра независимо от количества узлов. Все методы должны выполняться в горутине UI. Загружайте дочерние узлы в другом месте и передавайте их с помощью SetNodes.

#### Методы

```go
func (t *TreeView) Root() *Widget
```

```go
func (t *TreeView) RowAt(x, y float64) (string, bool)
```

RowAt находит строку под заданной точкой в координатах UI.

```go
func (t *TreeView) RowBounds(id string) (Rect, bool)
```

RowBounds определяет положение строки в координатах UI независимо от того, прокручена ли она в область просмотра. Для строки внутри свёрнутой ветви метод возвращает false.

```go
func (t *TreeView) Select(id string) error
```

Select прокручивает представление до узла и выбирает его, не вызывая OnSelect. Пустое значение снимает выделение. Родительские узлы раскрываются без уведомлений; OnExpand сообщает только о действиях пользователя.

```go
func (t *TreeView) SetDrop(drop TreeDrop)
```

SetDrop показывает, куда будет помещён перетаскиваемый объект. При нулевом значении ничего не отображается.

```go
func (t *TreeView) SetExpanded(id string, expanded bool) error
```

SetExpanded изменяет состояние ветви, не вызывая OnExpand. При сворачивании выделение сохраняется, а скрытый клавиатурный фокус перемещается на ближайшего видимого предка.

```go
func (t *TreeView) SetMarked(ids []string)
```

SetMarked дополнительно отображает указанные строки как выбранные, обеспечивая множественное выделение. Дерево не выбирает их самостоятельно: Selected по-прежнему содержит единственный узел, от которого начинается перемещение с помощью клавиатуры.

```go
func (t *TreeView) SetNodes(input []TreeNode) error
```

SetNodes атомарно заменяет лес, по возможности сохраняя выделение и состояние раскрытия по идентификаторам. При недопустимых входных данных текущее дерево остаётся без изменений. Метод не вызывает обработчики действий. Входные данные копируются.

```go
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error
```

SetTree за один шаг заменяет узлы и задаёт раскрытые ветви, не вызывая OnExpand. Ветвь, отсутствующая в expanded, сворачивается.

```go
func (t *TreeView) State() TreeViewState
```


Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTreeView`, указав любое из приведённых выше имён.
