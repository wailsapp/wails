---
title: "Карта"
description: "Карта отображает панорамируемую карту из тайлов, которую пользователь может перемещать, масштабировать и на которой может щёлкать. На ней можно размещать маркеры, выполнять плавный перелёт к указанному месту и получать текущее положение камеры. Если другой источник не задан, используются тайлы OpenStreetMap."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="Карта Западной Европы с тремя маркерами — в Лондоне, Париже и Берлине, кнопками масштабирования в одном из углов и строкой атрибуции внизу; под картой приведена подсказка о том, что её можно перетаскивать и прокручивать, а также щёлкнуть по маркеру" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="Карта Западной Европы с тремя маркерами — в Лондоне, Париже и Берлине, кнопками масштабирования в одном из углов и строкой атрибуции внизу; под картой приведена подсказка о том, что её можно перетаскивать и прокручивать, а также щёлкнуть по маркеру" width="828" height="544">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, где принимается такой элемент.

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

NewMap создаёт элемент карты. При недопустимых данных AddTree возвращает ошибку.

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

MapProps настраивает нативную карту. Camera задаёт начальный вид; её ширина и высота заменяются размерами виджета, полученными при компоновке. При нулевом значении Camera изначально отображается весь мир. Значения тайлов, маркеров и функций обратного вызова принадлежат приложению.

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

MapInteraction включает жесты для управления картой. Изменяйте копию DefaultMapInteraction; если Interaction равен nil, сохраняются настройки по умолчанию.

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

MapStyle задаёт палитру нативной карты. Для полей с нулевыми значениями используются значения, полученные из активной темы; чтобы переопределить такое значение, задайте соответствующее поле.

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

MapState — независимый снимок состояния смонтированной карты.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map хранит виджет карты и методы его контроллера. Все методы должны вызываться в горутине пользовательского интерфейса. Element монтирует карту в обычную компоновку с ненулевым flex-размером.

Чтобы прочитать документацию по этому API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap`, указав любое из приведённых выше имён.
