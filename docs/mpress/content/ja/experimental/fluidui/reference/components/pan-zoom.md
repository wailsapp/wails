---
title: "パンとズーム"
description: "パン・ズームキャンバスは、通常のウィジェットを配置できる境界のない領域です。ホイール操作またはピンチ操作でポインターを中心にズームし、背景をドラッグするとパンします。ドット模様の背景もそれに追従します。"
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="「Launch poster」というタイトルのカードが配置されたドット模様のキャンバス。ズームするにはスクロールし、パンするには背景をドラッグするよう案内するテキストが表示されています" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="「Launch poster」というタイトルのカードが配置されたドット模様のキャンバス。ズームするにはスクロールし、パンするには背景をドラッグするよう案内するテキストが表示されています" width="798" height="394">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

PanZoomOptions は PanZoom を構成します。Viewport がゼロ値の場合、ズーム値 1 から開始します。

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

PanZoom は通常のウィジェットを配置するための境界のないキャンバスで、flow.Viewport によって移動および拡大縮小されます。ウィジェットツリーであるコンテンツに対して、Flow がそのノードに果たす役割を担います。マウスホイールまたはピンチ操作でポインターを中心にズームし、トラックパッド上の2本指操作および空白領域のドラッグでパンします。背景もそれに追従します。Flow と PanZoom は、ビューポート、ホイール操作の意味、その変化曲線、および背景を共有します。

コンテンツを Root の子として追加し、SetContent で指定します。すべてのメソッドは UI goroutine 上で呼び出す必要があります。

#### メソッド

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform は、まだ登録されていない構築中のツリーに対して、ビューポートがコンテンツに適用する変換です。

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit は、キャンバス上の矩形を maxZoom 以下のズーム値で中央に配置します。padding は、キャンバスの各辺に空けておく余白の割合です。

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground は背景パターンを変更します。FlowBackgroundNone を指定すると、キャンバスは無地になります。

```go
func (p *PanZoom) SetContent(id string)
```

SetContent は、ビューポートが移動する子を指定します。

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin は、ビューポートの中心となる対象の周囲にもコンテンツがある場合に、キャンバスの 0,0 に置かれるコンテンツ上の点を、そのコンテンツ固有のピクセル座標で指定します。

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures は、ホイール操作とドラッグ操作を有効または無効にします。無効にすると、コンテンツが独自にホイール操作を処理し、キャンバスは現在の位置に留まります。

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab を有効にすると、コンテンツ上を含むキャンバス上の任意の場所を押してパンできるようになります。これは通常、Space を押している間の動作です。無効にすると、進行中のドラッグは終了します。

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport は、ズーム範囲内でキャンバスを移動します。

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport はキャンバスの現在位置を表します。その上の点は、screen = point\*Zoom + (X, Y) により、ウィジェット固有の座標に対応付けられます。

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt は、ウィジェット固有の座標 x, y にある点の位置を維持したままズームします。

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy は、キャンバスの中央を中心にズームします。

この API をターミナルで参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` を実行します。
