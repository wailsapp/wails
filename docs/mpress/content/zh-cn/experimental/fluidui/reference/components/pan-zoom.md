---
title: "平移和缩放"
description: "平移和缩放画布是一个可放置普通控件的无边界区域。滚动滚轮或双指捏合可围绕指针缩放，拖动背景可平移画布，点状背景会随之移动。"
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="一个点状画布，其中有一张标题为“发布海报”的卡片，还有一行文字提示读者滚动以缩放、拖动背景以平移" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="一个点状画布，其中有一张标题为“发布海报”的卡片，还有一行文字提示读者滚动以缩放、拖动背景以平移" width="798" height="394">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

PanZoomOptions 用于配置 PanZoom。Viewport 为零值时，初始缩放级别为1。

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

PanZoom 是用于放置普通控件的无边界画布，由 flow.Viewport 控制移动和缩放。对于由控件树构成的内容，它相当于节点所使用的 Flow：滚动鼠标滚轮或双指捏合可围绕指针缩放；在触控板上用双指操作或拖动空白区域可平移；背景也会随之移动。Flow 和 PanZoom 共享视口、滚轮行为及其曲线和背景。

将内容作为 Root 的子项添加，并使用 SetContent 指定它。所有方法都必须在 UI goroutine 上调用。

#### 方法

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform 是视口应用于内容的变换，用于正在构建但尚未注册的树。

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit 将画布中的一个矩形居中，缩放级别不超过 maxZoom。padding 表示画布每一侧需要留空的比例。

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground 更改背景图案。FlowBackgroundNone 使画布保持纯色。

```go
func (p *PanZoom) SetContent(id string)
```

SetContent 指定由视口移动的子项。

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

对于在视口中心对象周围还包含其他内容的情况，SetContentOrigin 指定内容中位于画布0,0处的点；该点以内容自身的像素坐标表示。

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures 启用或禁用滚轮和拖动手势。禁用后，内容将自行处理滚轮事件，而画布保持原位。

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab 使按下画布上的任意位置都能进行平移，包括其内容所在区域；这通常相当于按住 Space 键。若将其禁用，会结束正在进行的拖动。

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport 在缩放限制范围内移动画布。

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport 表示画布当前所在的位置。视口上的点通过 screen = point\*Zoom + (X, Y) 映射到控件自身的坐标。

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt 执行缩放，并使控件自身坐标中的 x、y 点保持在原位。

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy 以画布中心为基准进行缩放。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom`，并使用以上任意名称。
