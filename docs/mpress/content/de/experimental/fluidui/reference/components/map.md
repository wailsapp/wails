---
title: "Karte"
description: "Eine Karte zeigt eine aus Kacheln zusammengesetzte, verschiebbare Karte, die Benutzer verschieben, zoomen und anklicken können. Sie zeichnet Markierungen, fliegt zu einem Ort und meldet die Kameraposition. Sofern keine andere Quelle festgelegt ist, stammen die Kacheln von OpenStreetMap."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="Eine Karte von Westeuropa mit drei Markierungen für London, Paris und Berlin, Zoomschaltflächen in einer Ecke und einer Attributionszeile am unteren Rand über einer Zeile, die zum Ziehen, Scrollen und Anklicken einer Markierung auffordert" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="Eine Karte von Westeuropa mit drei Markierungen für London, Paris und Berlin, Zoomschaltflächen in einer Ecke und einer Attributionszeile am unteren Rand über einer Zeile, die zum Ziehen, Scrollen und Anklicken einer Markierung auffordert" width="828" height="544">
</figure>

## Beispiel

Dieser Code hat die obige Abbildung erzeugt. Er gibt ein `Element` zurück, das überall verwendet werden kann, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewMap erstellt ein Kartenelement. Bei ungültigen Daten gibt AddTree einen Fehler zurück.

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

MapProps konfiguriert eine native Karte. Camera ist die anfängliche Ansicht; Breite und Höhe werden durch die Größe des im Layout angeordneten Widgets ersetzt. Bei einer Camera mit Nullwert beginnt die Karte mit der Weltansicht. Kacheln, Markierungen und Callbacks sind anwendungseigene Werte.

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

MapInteraction aktiviert die Gesten der Karte. Bearbeiten Sie eine Kopie von DefaultMapInteraction; bei einer nil-Interaction bleiben die Standardwerte erhalten.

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

MapStyle ist die Farbpalette der nativen Karte. Felder mit Nullwert übernehmen Werte, die vom aktiven Theme abgeleitet sind; legen Sie einen Feldwert fest, um ihn zu überschreiben.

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

MapState ist eine losgelöste Momentaufnahme einer eingebundenen Karte.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map verwaltet ein Karten-Widget und dessen Controller-Methoden. Alle Methoden müssen in der UI-Goroutine ausgeführt werden. Das Element bindet die Karte mit einer Flex-Größe ungleich null in ein normales Layout ein.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap` mit einem beliebigen der oben genannten Namen aus.
