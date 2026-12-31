---
title: "マップ"
description: "マップは、ユーザーがパン、ズーム、クリックできるタイル式のスリッピーマップを表示します。マーカーの描画、指定地点へのフライ移動、カメラ位置の報告が可能です。別のソースを設定しない限り、タイルには OpenStreetMap を使用します。"
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="西ヨーロッパの地図。ロンドン、パリ、ベルリンの3つのマーカー、一隅のズームボタン、下部の帰属表示があり、その上にドラッグ、スクロール、マーカーのクリックを促す説明があります" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="西ヨーロッパの地図。ロンドン、パリ、ベルリンの3つのマーカー、一隅のズームボタン、下部の帰属表示があり、その上にドラッグ、スクロール、マーカーのクリックを促す説明があります" width="828" height="544">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func mapExample() fluidui.Element {
	status := fluidui.NewText("Drag to pan, scroll to zoom, click a marker", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		// With no tile source set, tiles come from OpenStreetMap.
		fluidui.NewMap("europe", fluidui.MapProps{
			Camera: geomap.Camera{Center: geomap.LatLng{Lat: 48.5, Lng: 8}, Zoom: 4},
			Markers: []geomap.Marker{
				{ID: "london", Label: "London", Position: geomap.LatLng{Lat: 51.5074, Lng: -0.1278}},
				{ID: "paris", Label: "Paris", Position: geomap.LatLng{Lat: 48.8566, Lng: 2.3522}},
				{ID: "berlin", Label: "Berlin", Position: geomap.LatLng{Lat: 52.52, Lng: 13.405}},
			},
			Label:         "Offices in Europe",
			OnMarkerClick: func(m geomap.Marker) { status.Widget.Text = "Selected " + m.Label },
		}).Element.WithHeight(fluidui.Px(320)),
		status)
}
```

## API

### NewMap

```go
func NewMap(id string, props MapProps) *Map
```

NewMap はマップ要素を作成します。データが無効な場合、AddTree はエラーを返します。

### MapProps

```go
type MapProps struct {
	Camera     geomap.Camera
	MinZoom    float64
	MaxZoom    float64
	TileSize   float64
	TileSource geomap.TileSource
	// TileProvider overrides the HTTP provider used by the default loader.
	// TileLoader takes precedence over both when supplied.
	TileProvider    geomap.TileProvider
	TileLoader      *geomap.TileLoader
	LoaderOptions   geomap.TileLoaderOptions
	Markers         []geomap.Marker
	Interaction     *MapInteraction
	Style           *MapStyle
	HideControls    bool
	HideAttribution bool
	FlyDuration     time.Duration

	Label, Description string
	OnViewportChange   func(geomap.Camera)
	OnMarkerClick      func(geomap.Marker)
}
```

MapProps はネイティブマップを構成します。Camera は初期ビューです。その幅と高さは、レイアウト後のウィジェットのサイズに置き換えられます。Camera がゼロ値の場合は、世界全体を表示するビューから開始します。タイル、マーカー、コールバックはアプリケーションが所有する値です。

### MapInteraction

```go
type MapInteraction struct {
	PanOnDrag         bool
	ZoomOnScroll      bool
	ZoomOnDoubleClick bool
	ZoomOnKeys        bool
	KeyboardPanPixels float64
}
```

MapInteraction はマップのジェスチャーを有効にします。DefaultMapInteraction のコピーを編集してください。Interaction が nil の場合は、デフォルト設定が維持されます。

### MapStyle

```go
type MapStyle struct {
	Background, Placeholder, PlaceholderBorder color.NRGBA
	Border                                     color.NRGBA
	Marker, MarkerSelected, MarkerBorder       color.NRGBA
	LabelBackground, LabelBorder, LabelText    color.NRGBA
	ControlBackground, ControlBorder           color.NRGBA
	ControlText, ControlHover                  color.NRGBA
	AttributionBackground, AttributionText     color.NRGBA
	StatusBackground, StatusText               color.NRGBA
	Radius, FontSize                           float64
}
```

MapStyle はネイティブマップのカラーパレットです。ゼロ値のフィールドには、アクティブなテーマから導出された値が使用されます。上書きするには、そのフィールドを設定します。

### MapState

```go
type MapState struct {
	Camera       geomap.Camera
	Center       geomap.LatLng
	Zoom         float64
	Markers      int
	VisibleTiles int
	ReadyTiles   int
	FailedTiles  int
	LoadingTiles int
	Dragging     bool
	Animating    bool
}
```

MapState は、マウントされたマップから切り離されたスナップショットです。

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map はマップウィジェットとそのコントローラーメソッドを保持します。すべてのメソッドは UI goroutine 上で呼び出す必要があります。Element は、ゼロでない flex サイズを持つ通常のレイアウトにマップをマウントします。

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap` を実行します。
