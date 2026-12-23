---
title: "Mapa"
description: "Um mapa exibe um mapa navegável composto por blocos, que o usuário pode arrastar, ampliar, reduzir e clicar. Ele desenha marcadores, desloca a câmera rapidamente até um local e informa onde ela está. Os blocos vêm do OpenStreetMap, a menos que outra fonte seja definida."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="Um mapa da Europa Ocidental com três marcadores, em Londres, Paris e Berlim, botões de zoom em um dos cantos e uma linha de atribuição na parte inferior, acima de uma linha que orienta o leitor a arrastar, rolar e clicar em um marcador" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="Um mapa da Europa Ocidental com três marcadores, em Londres, Paris e Berlim, botões de zoom em um dos cantos e uma linha de atribuição na parte inferior, acima de uma linha que orienta o leitor a arrastar, rolar e clicar em um marcador" width="828" height="544">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse elemento.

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

NewMap cria um elemento de mapa. Dados inválidos fazem AddTree retornar um erro.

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

MapProps configura um mapa nativo. Camera é a visualização inicial; sua largura e altura são substituídas pelo tamanho do widget definido pelo layout. Uma Camera com valor zero começa na visualização do mundo inteiro. Os valores de blocos, marcadores e callbacks pertencem à aplicação.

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

MapInteraction habilita os gestos do mapa. Edite uma cópia de DefaultMapInteraction; uma Interaction nil mantém os valores padrão.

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

MapStyle é a paleta do mapa nativo. Campos com valor zero usam valores derivados do tema ativo; defina um campo para substituir seu valor.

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

MapState é um instantâneo independente de um mapa montado.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map mantém um widget de mapa e seus métodos de controle. Todos os métodos devem ser executados na goroutine da interface do usuário. Element monta o mapa em um layout normal com um tamanho flexível diferente de zero.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap` usando qualquer um dos nomes acima.
