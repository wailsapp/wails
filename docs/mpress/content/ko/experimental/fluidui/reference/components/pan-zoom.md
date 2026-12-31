---
title: "이동 및 확대/축소"
description: "이동 및 확대/축소 캔버스는 일반 위젯을 배치할 수 있는 경계 없는 영역입니다. 휠을 돌리거나 핀치하면 포인터를 중심으로 확대 또는 축소되고, 배경을 드래그하면 캔버스가 이동하며 점무늬 배경도 함께 움직입니다."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Launch poster라는 제목의 카드가 있는 점무늬 캔버스와, 확대 또는 축소하려면 스크롤하고 이동하려면 배경을 드래그하라고 안내하는 텍스트 한 줄" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Launch poster라는 제목의 카드가 있는 점무늬 캔버스와, 확대 또는 축소하려면 스크롤하고 이동하려면 배경을 드래그하라고 안내하는 텍스트 한 줄" width="798" height="394">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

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

PanZoomOptions는 PanZoom을 구성합니다. Viewport가 0 값이면 확대/축소 배율 1에서 시작합니다.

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

PanZoom은 일반 위젯을 위한 경계 없는 캔버스로, flow.Viewport를 통해 이동하고 크기가 조정됩니다. 위젯 트리로 구성된 콘텐츠에 대해 PanZoom은 Flow가 노드에 제공하는 역할을 합니다. 마우스 휠이나 핀치로 포인터를 중심으로 확대 또는 축소하고, 트랙패드에서 두 손가락을 움직이거나 빈 공간을 드래그하여 이동하며, 배경도 함께 움직입니다. Flow와 PanZoom은 뷰포트, 휠 동작의 의미와 곡선, 배경을 공유합니다.

콘텐츠를 Root의 자식으로 추가하고 SetContent로 지정하세요. 모든 메서드는 UI 고루틴에서 호출해야 합니다.

#### 메서드

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform은 아직 등록되지 않은 트리를 빌드할 때 뷰포트가 콘텐츠에 적용하는 변환입니다.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit은 캔버스의 사각형을 중앙에 배치하되 확대/축소 배율이 maxZoom을 넘지 않게 합니다. padding은 캔버스의 각 변에서 비워 둘 영역의 비율입니다.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground는 패턴을 변경합니다. FlowBackgroundNone을 사용하면 캔버스에 패턴이 표시되지 않습니다.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent는 뷰포트가 이동할 자식을 지정합니다.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin은 뷰포트가 중심으로 삼는 대상 주위에 다른 요소가 있는 콘텐츠에서, 캔버스의 0,0에 놓일 콘텐츠상의 지점을 콘텐츠 자체 픽셀 좌표로 지정합니다.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures는 휠 및 드래그 동작을 켜거나 끕니다. 이 동작을 끄면 콘텐츠가 휠 입력을 직접 처리하고 캔버스는 현재 위치에 그대로 있습니다.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab을 켜면 콘텐츠 위를 포함하여 캔버스 어디서든 누르고 이동할 수 있습니다. 이는 일반적으로 Space를 누르고 있을 때의 동작입니다. 끄면 진행 중인 드래그가 종료됩니다.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport는 확대/축소 제한 범위 내에서 캔버스를 이동합니다.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport는 캔버스의 위치를 나타냅니다. 뷰포트상의 점은 screen = point\*Zoom + (X, Y)를 통해 위젯 자체 좌표에 매핑됩니다.

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt은 위젯 자체 좌표의 x, y 지점이 현재 위치에 유지되도록 확대하거나 축소합니다.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy는 캔버스 중앙을 중심으로 확대하거나 축소합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom`을 실행하세요.
