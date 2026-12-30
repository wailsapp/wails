---
title: "Carte"
description: "Une carte affiche une carte interactive à partir de tuiles, que l’utilisateur peut déplacer, agrandir, réduire et sur laquelle il peut cliquer. Elle affiche des marqueurs, effectue un déplacement animé vers un lieu et indique la position de la caméra. Les tuiles proviennent d’OpenStreetMap, sauf si une autre source est définie."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="Une carte de l’Europe occidentale avec trois marqueurs pour Londres, Paris et Berlin, des boutons de zoom dans un coin et une ligne d’attribution en bas, au-dessus d’une ligne invitant le lecteur à faire glisser la carte, à utiliser la molette et à cliquer sur un marqueur" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="Une carte de l’Europe occidentale avec trois marqueurs pour Londres, Paris et Berlin, des boutons de zoom dans un coin et une ligne d’attribution en bas, au-dessus d’une ligne invitant le lecteur à faire glisser la carte, à utiliser la molette et à cliquer sur un marqueur" width="828" height="544">
</figure>

## Exemple

Voici le code qui a produit l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre accepte ce type d’élément.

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

NewMap crée un élément de carte. Si les données ne sont pas valides, AddTree renvoie une erreur.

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

MapProps configure une carte native. Camera définit la vue initiale ; sa largeur et sa hauteur sont remplacées par les dimensions du widget après sa mise en page. Une valeur Camera nulle affiche initialement le monde entier. Les tuiles, les marqueurs et les fonctions de rappel sont des valeurs qui appartiennent à l’application.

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

MapInteraction active les gestes de la carte. Modifiez une copie de DefaultMapInteraction ; si Interaction vaut nil, les valeurs par défaut sont conservées.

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

MapStyle définit la palette de la carte native. Les champs nuls prennent des valeurs dérivées du thème actif ; définissez un champ pour remplacer la valeur correspondante.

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

MapState est un instantané indépendant d’une carte montée.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map conserve un widget de carte et ses méthodes de contrôle. Toutes les méthodes doivent être appelées dans la goroutine de l’interface utilisateur. Element monte la carte dans une mise en page normale avec une taille flex non nulle.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap` avec l’un des noms ci-dessus.
