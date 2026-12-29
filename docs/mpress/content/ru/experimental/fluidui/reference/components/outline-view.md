---
title: "Представление структуры"
description: "Представление структуры отображает большое дерево, узлы которого предоставляются по запросу, например элементы документа. Свёрнутые узлы показывают краткое содержимое, а развёрнутые — закрывающую строку."
slug: "experimental/fluidui/reference/components/outline-view"
sourcePath: "experimental/fluidui/reference/components/outline-view.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/outline-view-dark.webp?theme=dark" alt="Структура HTML-документа с развёрнутыми элементами html, body и main, где каждый элемент изображён в виде тега, а строка ниже указывает, какой элемент выбран" width="417" height="237">
<img src="/assets/fluidui/reference/outline-view-light.webp?theme=light" alt="Структура HTML-документа с развёрнутыми элементами html, body и main, где каждый элемент изображён в виде тега, а строка ниже указывает, какой элемент выбран" width="417" height="237">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно передать в любое место, где дерево окна принимает такое значение.

```go
// outlineSource serves the nodes of a small document to an OutlineView.
type outlineSource struct{ children map[string][]string }

func (s outlineSource) Children(id string) []string { return s.children[id] }

func (s outlineSource) Parent(id string) string {
	for parent, kids := range s.children {
		for _, kid := range kids {
			if kid == id {
				return parent
			}
		}
	}
	return ""
}

func (s outlineSource) Row(id string) fluidui.OutlineRow {
	return fluidui.OutlineRow{Text: "<" + id + ">", Close: "</" + id + ">", Summary: "…", Expandable: len(s.children[id]) > 0}
}

func outlineViewExample() fluidui.Element {
	status := fluidui.NewText("Choose an element", fluidui.TextProps{})
	// An outline asks its source for children only when a node is opened.
	source := outlineSource{children: map[string][]string{
		"":     {"html"},
		"html": {"head", "body"},
		"head": {"title", "style"},
		"body": {"header", "main", "footer"},
		"main": {"h1", "p"},
	}}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewOutlineView(fluidui.OutlineViewOptions{
			Source:   source,
			Expanded: []string{"html", "body"},
			Flex:     &fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(104)},
			OnSelect: func(id string) { status.Widget.Text = "Selected <" + id + ">" },
		}),
		status)
}
```

## API

### NewOutlineView

```go
func NewOutlineView(o OutlineViewOptions) Element
```

NewOutlineView — это дерево узлов документа, которые считываются из его Source по мере появления строк в области просмотра, поэтому оно остаётся быстрым при любом количестве узлов. Options.ID заменяется на id. Используйте Into для доступа к его \*OutlineView.

### OutlineViewOptions

```go
type OutlineViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Source     OutlineSource
	// RowHeight (20), Indent (14) and FontSize (12) in logical pixels.
	RowHeight, Indent, FontSize float64
	Expanded                    []string
	OnSelect, OnActivate        func(id string)
	OnHover                     func(id string) // "" when the pointer leaves the rows
	OnExpand                    func(id string, expanded bool)
}
```

### OutlineSource

```go
type OutlineSource interface {
	Children(id string) []string // the children of id; of the roots for ""
	Parent(id string) string     // "" for a root
	Row(id string) OutlineRow
}
```

OutlineSource предоставляет узлы структуры по запросу, используя стабильные ID. Дочерние узлы запрашиваются при разворачивании узла, поэтому затраты на большое дерево зависят от числа развёрнутых узлов.

### OutlineRow

```go
type OutlineRow struct {
	Text  string
	Spans []TextSpan
	// Close is the row painted after the children while the node is expanded
	// (a closing tag); "" for none. Summary is painted after Text, muted,
	// while the node is collapsed ("…</div>").
	Close      string
	CloseSpans []TextSpan
	Summary    string
	Expandable bool
}
```

OutlineRow — это содержимое, которое представление структуры отрисовывает для одного узла.

### UI.AddOutlineView

```go
func (ui *UI) AddOutlineView(o OutlineViewOptions) (*OutlineView, error)
```

AddOutlineView добавляет представление структуры в пользовательский интерфейс, как и NewOutlineView и AddTree.

### OutlineView

```go
type OutlineView struct {
	// contains filtered or unexported fields
}
```

OutlineView — это виртуализированное дерево, строки которого состоят из цветных фрагментов моноширинного текста; оно также содержит закрывающие строки и краткое содержимое свёрнутых узлов, подобно тому как инспектор разметки отображает документ. Все методы должны выполняться в горутине пользовательского интерфейса.

#### Методы

```go
func (t *OutlineView) ExpandAll(id string, depth int)
```

ExpandAll разворачивает узел и его потомков до указанного количества уровней depth (0: только сам узел), не вызывая OnExpand.

```go
func (t *OutlineView) Expanded() []string
```

Expanded возвращает список развёрнутых узлов без определённого порядка.

```go
func (t *OutlineView) Hovered() string
```

```go
func (t *OutlineView) IsExpanded(id string) bool
```

```go
func (t *OutlineView) Refresh()
```

Refresh повторно считывает источник, сохраняя состояние разворачивания и выбор по ID.

```go
func (t *OutlineView) Reveal(id string)
```

Reveal разворачивает предков узла и прокручивает его строку в область просмотра, не изменяя выбор.

```go
func (t *OutlineView) Root() *Widget
```

```go
func (t *OutlineView) RowBounds(id string) Rect
```

RowBounds — это прямоугольник строки узла в области просмотра.

```go
func (t *OutlineView) RowID(index int) string
```

RowID возвращает узел по индексу строки (для закрывающей строки возвращается соответствующий ей узел).

```go
func (t *OutlineView) Select(id string)
```

Select показывает узел (разворачивая его предков) и выбирает его, не вызывая OnSelect; "" снимает выбор.

```go
func (t *OutlineView) Selected() string
```

Selected — это ID выбранного узла ("", если ничего не выбрано), а Hovered — ID узла под указателем.

```go
func (t *OutlineView) SetExpanded(id string, expanded bool)
```

SetExpanded разворачивает или сворачивает узел, не вызывая OnExpand.

```go
func (t *OutlineView) SetHighlights(ids []string)
```

SetHighlights выделяет узлы (совпадения при поиске), тонируя их строки.

```go
func (t *OutlineView) SetSource(src OutlineSource)
```

SetSource заменяет источник узлов и заново формирует строки; состояние разворачивания и выбор для тех ID, которые по-прежнему присутствуют в новом источнике, сохраняются.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewOutlineView`, указав любое из приведённых выше имён.
