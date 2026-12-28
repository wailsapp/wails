---
title: "Область прокрутки"
description: "Область прокрутки предоставляет для содержимого, превышающего размеры своего контейнера, прокручиваемую область просмотра с полосами прокрутки и поддержкой прокрутки колесом мыши, касаниями и с клавиатуры. Она сообщает текущее смещение, и ей можно указать, куда прокрутить содержимое."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="Контурная рамка со списком версий, начинающимся с 2.30.0 и продолжающимся вниз; список обрезан у нижнего края рамки и снабжён полосой прокрутки, а под рамкой находится строка с предложением прокрутить список" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="Контурная рамка со списком версий, начинающимся с 2.30.0 и продолжающимся вниз; список обрезан у нижнего края рамки и снабжён полосой прокрутки, а под рамкой находится строка с предложением прокрутить список" width="828" height="345">
</figure>

## Пример

Этот код создал приведённое выше изображение. Он возвращает `Element`, который можно поместить в любое место дерева окна, где принимается такой объект.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea создаёт область просмотра размером 300×200; задайте её размер с помощью WithBounds/WithFlex. Размеры содержимого можно не указывать, если их определяют сохраняемые дочерние элементы.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset выражается в логических пикселях содержимого.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions настраивает ScrollAreaKind. Значение nil включает плавное движение и автоматическую упругость. Instant также отключает пружинную анимацию и анимацию замедления для уменьшения движения; прямое перетаскивание и явно заданное удержание для обновления остаются доступными.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea`, указав любое из приведённых выше имён.
