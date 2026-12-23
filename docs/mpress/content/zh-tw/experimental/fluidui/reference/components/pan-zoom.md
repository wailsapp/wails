---
title: "平移與縮放"
description: "平移與縮放畫布是可放置一般小工具的無邊界區域。滾動滾輪或雙指捏合會以指標為中心縮放，拖曳背景則會平移畫布，點狀背景也會隨之移動。"
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="點狀畫布中有一張標題為「Launch poster」的卡片，另有一行文字提示讀者滾動以縮放、拖曳背景以平移" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="點狀畫布中有一張標題為「Launch poster」的卡片，另有一行文字提示讀者滾動以縮放、拖曳背景以平移" width="798" height="394">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此類值的位置。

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

PanZoomOptions 用於設定 PanZoom。Viewport 為零值時，初始縮放比例為1。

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

PanZoom 是放置一般小工具的無邊界畫布，由 flow.Viewport 移動及縮放。對於內容為小工具樹的情況，它與 Flow 之於其節點的作用相同：滾動滑鼠滾輪或雙指捏合會以指標為中心縮放；在觸控板上使用雙指或拖曳空白區域會平移畫布；背景也會隨之移動。Flow 與 PanZoom 共用 viewport、滾輪操作的含義、縮放曲線及背景。

將內容新增為 Root 的子項，並使用 SetContent 指定它。所有方法都必須在 UI goroutine 上呼叫。

#### 方法

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform 是 viewport 套用至內容的變換，用於正在建構但尚未註冊的樹。

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit 會將畫布上的矩形置中，縮放比例不超過 maxZoom。padding 是畫布各邊需保留空白的比例。

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground 會變更圖樣。FlowBackgroundNone 會讓畫布保持純色。

```go
func (p *PanZoom) SetContent(id string)
```

SetContent 指定由 viewport 移動的子項。

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin 指定內容本身像素座標中的一個點，使該點位於畫布的0,0；這適用於 viewport 所聚焦位置周圍還有其他部分的內容。

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures 會啟用或停用滾輪與拖曳操作。停用後，內容會自行處理滾輪操作，而畫布會保持原位。

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab 會讓使用者在畫布上的任何位置按下時都能進行平移，包括按在其內容上；這就是按住 Space 時通常的行為。若將其停用，會終止正在進行的拖曳。

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport 會在縮放限制內移動畫布。

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport 表示畫布的位置。其中的一個點會依照 screen = point\*Zoom + (X, Y) 對應至小工具本身的座標。

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt 會進行縮放，並讓小工具本身座標中的 x、y 點保持在原位。

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy 會以畫布中央為中心進行縮放。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom`。
