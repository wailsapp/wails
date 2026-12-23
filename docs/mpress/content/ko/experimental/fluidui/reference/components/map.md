---
title: "지도"
description: "지도는 타일로 구성된 슬리피 맵을 표시하며, 사용자는 지도를 이동하고 확대·축소하고 클릭할 수 있습니다. 마커를 표시하고, 특정 장소로 빠르게 이동하며, 카메라의 현재 위치를 알려 줍니다. 별도의 소스를 설정하지 않으면 OpenStreetMap에서 타일을 가져옵니다."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="서유럽 지도에 런던, 파리, 베를린을 나타내는 마커 세 개가 있고, 한쪽 모서리에는 확대·축소 버튼이, 하단에는 저작자 표시 문구가 있으며, 그 아래에는 지도를 드래그하고 스크롤한 뒤 마커를 클릭하라는 안내 문구가 있습니다" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="서유럽 지도에 런던, 파리, 베를린을 나타내는 마커 세 개가 있고, 한쪽 모서리에는 확대·축소 버튼이, 하단에는 저작자 표시 문구가 있으며, 그 아래에는 지도를 드래그하고 스크롤한 뒤 마커를 클릭하라는 안내 문구가 있습니다" width="828" height="544">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에든 넣을 수 있습니다.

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

NewMap은 지도 요소를 생성합니다. 데이터가 유효하지 않으면 AddTree가 오류를 반환합니다.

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

MapProps는 네이티브 지도를 구성합니다. Camera는 초기 뷰이며, 너비와 높이는 레이아웃이 적용된 위젯의 크기로 대체됩니다. Camera가 영 값이면 세계 전체를 보여 주는 뷰에서 시작합니다. 타일, 마커 및 콜백은 애플리케이션이 소유하는 값입니다.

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

MapInteraction은 지도의 제스처를 활성화합니다. DefaultMapInteraction의 복사본을 수정하십시오. Interaction이 nil이면 기본값을 유지합니다.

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

MapStyle은 네이티브 지도의 색상 팔레트입니다. 영 값인 필드는 활성 테마에서 파생된 값을 사용합니다. 값을 재정의하려면 해당 필드를 설정하십시오.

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

MapState는 마운트된 지도의 분리된 스냅샷입니다.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map은 지도 위젯과 해당 컨트롤러 메서드를 유지합니다. 모든 메서드는 UI 고루틴에서 호출해야 합니다. Element는 0이 아닌 플렉스 크기로 일반 레이아웃에 지도를 마운트합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap`을 실행하십시오.
