---
title: "Всплывающая панель"
description: "Всплывающая панель — это небольшая панель, которая открывается рядом с кнопкой и содержит немного интерактивного содержимого, например короткую форму. Она не является модальной: щелчок в другом месте или нажатие Escape закрывает её."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Открытая всплывающая панель под кнопкой «Размеры» с заголовком «Размеры», приглушённой подсказкой и двумя полями для ввода ширины и высоты" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Открытая всплывающая панель под кнопкой «Размеры» с заголовком «Размеры», приглушённой подсказкой и двумя полями для ввода ширины и высоты" width="473" height="351">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой объект.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover создаёт панель, привязанную к Options.AnchorID. Она открывается кнопкой, в свойстве Trigger которой указано её имя. Если заданы Title или Description, обычные дочерние элементы располагаются под ними в столбец с промежутком 12 пикселей; дочерние элементы, размещённые с помощью Bounds, сохраняют своё положение, отсчитываемое от угла панели.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions размещает всплывающее окно относительно существующего элемента привязки. Нулевые значения параметров сохраняют заданные вручную Bounds. По умолчанию Side/Align имеют значения bottom/center, а nil для SideOffset задаёт отступ в 4 логических пикселей; указатель на нулевое значение убирает отступ. Start/end учитывают направление текста элемента привязки. По умолчанию Bounds.W равен 288, а автоматически рассчитанная высота охватывает дочерние элементы с нижним внутренним отступом 17 пикселей. Размеры Flex могут переопределить эти размеры. По умолчанию Parent указывает на родителя элемента привязки; при размещении панель выходит за пределы областей прокрутки предков, обрезающих содержимое.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay показывает диалоговое окно или всплывающую панель, генерирует OpenChange и переводит фокус на первый включённый дочерний элемент. При закрытии восстанавливается предыдущий фокус. Диалоговые окна удерживают фокус клавиатуры внутри себя.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay закрывает оверлей и все вложенные оверлеи и списки выбора, не активируя расположенный под ним элемент управления.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover`, указав любое из приведённых выше имён.
