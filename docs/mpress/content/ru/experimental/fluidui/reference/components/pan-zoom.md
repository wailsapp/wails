---
title: "Панорамирование и масштабирование"
description: "Холст с панорамированием и масштабированием — это неограниченная область для обычных виджетов. Колесо мыши или жест сведения пальцев изменяет масштаб относительно указателя, перетаскивание фона панорамирует холст, а точечный фон следует за его перемещением."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Точечный холст с карточкой «Плакат запуска» и строкой текста, предлагающей прокручивать для масштабирования и перетаскивать фон для панорамирования" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Точечный холст с карточкой «Плакат запуска» и строкой текста, предлагающей прокручивать для масштабирования и перетаскивать фон для панорамирования" width="798" height="394">
</figure>

## Пример

Это код, который создал изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

```go
func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom(fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("Scroll to zoom, drag the background to pan.", fluidui.TextProps{})).ID("poster")
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
```

## API

### NewPanZoom

```go
func NewPanZoom(options PanZoomOptions) Element
```

### PanZoomOptions

```go
type PanZoomOptions struct {
	ID, Parent       string
	Bounds           Rect
	Viewport         flow.Viewport
	MinZoom, MaxZoom float64 // Default to the flow canvas's.
	Background       FlowBackground
	BackgroundGap    float64
	// Paint draws over the background and under the content, in the canvas's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}
```

PanZoomOptions настраивает PanZoom. При нулевом значении Viewport начальный масштаб равен 1.

### UI.AddPanZoom

```go
func (ui *UI) AddPanZoom(options PanZoomOptions) (*PanZoom, error)
```

### PanZoom

```go
type PanZoom struct {
	// contains filtered or unexported fields
}
```

PanZoom — это неограниченный холст для обычных виджетов, который перемещается и масштабируется с помощью flow.Viewport. Для содержимого в виде дерева виджетов он играет ту же роль, что Flow для своих узлов: колесо мыши или жест сведения пальцев изменяет масштаб относительно указателя, перемещение двумя пальцами по трекпаду и перетаскивание пустого пространства панорамируют холст, а фон следует за его перемещением. Flow и PanZoom используют общий viewport, одинаковое назначение колеса, кривую масштабирования и фон.

Добавьте содержимое в Root как дочерний элемент и укажите его с помощью SetContent. Все методы должны вызываться в горутине UI.

#### Методы

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform — это преобразование, которое viewport применяет к содержимому при построении ещё не зарегистрированного дерева.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit центрирует прямоугольную область холста, не превышая maxZoom. padding — доля холста, которую следует оставить свободной с каждой стороны.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground изменяет узор. FlowBackgroundNone оставляет холст без узора.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent указывает дочерний элемент, который перемещает viewport.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin задаёт точку содержимого в его собственных пикселях, которая располагается в точке 0,0 холста; это предназначено для содержимого, окружающего область, относительно которой работает viewport.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures включает или отключает управление колесом и перетаскиванием. Когда оно отключено, содержимое самостоятельно обрабатывает колесо, а холст остаётся на месте.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab позволяет панорамировать холст нажатием в любой его точке, в том числе поверх содержимого, — как обычно при удержании клавиши Space. При отключении этот метод завершает текущее перетаскивание.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport перемещает холст с соблюдением пределов масштабирования.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport определяет положение холста. Точка на нём преобразуется в собственные координаты виджета по формуле screen = point\*Zoom + (X, Y).

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt изменяет масштаб, сохраняя точку x, y в собственных координатах виджета на прежнем месте.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy изменяет масштаб относительно центра холста.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` с любым из указанных выше имён.
