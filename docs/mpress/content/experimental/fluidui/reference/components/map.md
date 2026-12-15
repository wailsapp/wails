---
title: "Map"
description: "A map shows a slippy map from tiles, which the user pans, zooms and clicks. It draws markers, flies to a place and reports where the camera is. Tiles come from OpenStreetMap unless another source is set."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="A map of Western Europe with three markers, London, Paris and Berlin, zoom buttons at one corner and an attribution line at the bottom, above a line telling the reader to drag, scroll and click a marker" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="A map of Western Europe with three markers, London, Paris and Berlin, zoom buttons at one corner and an attribution line at the bottom, above a line telling the reader to drag, scroll and click a marker" width="828" height="544">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func mapExample() fluidui.Element {
	status := fluidui.NewText("map-status", "Drag to pan, scroll to zoom, click a marker", fluidui.TextProps{})
	return fluidui.NewFlex("map-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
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

NewMap creates a map element. Invalid data makes AddTree return an error.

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

MapProps configures a native map. Camera is the initial view; its width and height are replaced by the laid-out widget size. A zero Camera starts at the world view. Tiles, markers and callbacks are application-owned values.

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

MapInteraction enables the map's gestures. Edit a copy of DefaultMapInteraction; a nil Interaction keeps the defaults.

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

MapStyle is the native map's palette. Zero fields take values derived from the active theme; set a field to override it.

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

MapState is a detached snapshot of a mounted map.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map retains a map widget and its controller methods. All methods belong on the UI goroutine. The Element mounts the map in a normal layout with a nonzero flex size.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap`, with any name above.
