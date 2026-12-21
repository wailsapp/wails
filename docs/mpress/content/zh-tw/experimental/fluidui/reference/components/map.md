---
title: "地圖"
description: "地圖會以圖磚顯示可平移的互動式地圖，使用者可平移、縮放及點擊地圖。它能繪製標記、快速移動至某個地點，並回報相機所在位置。除非設定其他來源，否則圖磚來自 OpenStreetMap。"
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="西歐地圖，包含倫敦、巴黎和柏林三個標記；其中一角有縮放按鈕，底部有出處標示行，其下方的一行文字指示讀者拖曳、捲動及點擊標記" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="西歐地圖，包含倫敦、巴黎和柏林三個標記；其中一角有縮放按鈕，底部有出處標示行，其下方的一行文字指示讀者拖曳、捲動及點擊標記" width="828" height="544">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此元素的位置。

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

NewMap 會建立地圖元素。資料無效時，AddTree 會傳回錯誤。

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

MapProps 用於設定原生地圖。Camera 是初始檢視；其寬度與高度會由完成版面配置後的小工具尺寸取代。Camera 為零值時，會從世界全圖檢視開始。Tiles、markers 和 callbacks 的值由應用程式擁有。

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

MapInteraction 用於啟用地圖手勢。請編輯 DefaultMapInteraction 的副本；Interaction 為 nil 時會保留預設值。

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

MapStyle 是原生地圖的調色盤。零值欄位會採用衍生自目前使用中佈景主題的值；設定欄位即可覆寫該值。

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

MapState 是已掛載地圖的獨立快照。

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map 會保留地圖小工具及其控制器方法。所有方法都必須在 UI goroutine 上執行。Element 會以非零的 flex 尺寸，將地圖掛載於一般版面配置中。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap`，並使用上述任一名稱。
