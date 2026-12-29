---
title: "地图"
description: "地图使用瓦片显示可拖动地图，用户可以平移、缩放和点击。它可以绘制标记、飞至某个地点，并报告相机所在位置。除非设置了其他来源，否则瓦片来自 OpenStreetMap。"
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="西欧地图，其中有伦敦、巴黎和柏林三个标记，一个角落设有缩放按钮，底部有署名行，其上方的一行文字提示读者拖动、滚动并点击标记" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="西欧地图，其中有伦敦、巴黎和柏林三个标记，一个角落设有缩放按钮，底部有署名行，其上方的一行文字提示读者拖动、滚动并点击标记" width="828" height="544">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，你可以将其放在窗口树中任何接受该类型元素的位置。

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

NewMap 创建一个地图元素。数据无效会导致 AddTree 返回错误。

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

MapProps 用于配置原生地图。Camera 是初始视图；其宽度和高度会替换为布局后控件的尺寸。Camera 为零值时，从世界视图开始。瓦片、标记和回调都是由应用程序所有的值。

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

MapInteraction 用于启用地图手势。请编辑 DefaultMapInteraction 的副本；Interaction 为 nil 时保留默认设置。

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

MapStyle 是原生地图的调色板。值为零的字段采用根据当前主题派生的值；设置字段即可覆盖该值。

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

MapState 是已挂载地图的分离快照。

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map 持有地图控件及其控制器方法。所有方法都必须在 UI goroutine 上调用。Element 以非零弹性尺寸将地图挂载到常规布局中。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap`，并使用上方任意名称。
