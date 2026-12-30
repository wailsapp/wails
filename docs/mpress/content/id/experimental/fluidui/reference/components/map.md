---
title: "Peta"
description: "Peta menampilkan peta interaktif berbasis ubin yang dapat digeser, diperbesar, diperkecil, dan diklik oleh pengguna. Peta dapat menggambar penanda, berpindah secara animatif ke suatu tempat, dan melaporkan posisi kamera. Ubin berasal dari OpenStreetMap kecuali jika sumber lain ditetapkan."
slug: "experimental/fluidui/reference/components/map"
sourcePath: "experimental/fluidui/reference/components/map.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/map-dark.webp?theme=dark" alt="Peta Eropa Barat dengan tiga penanda, yaitu London, Paris, dan Berlin, tombol zoom di salah satu sudut, serta baris atribusi di bagian bawah, di atas baris yang meminta pembaca untuk menyeret, menggulir, dan mengeklik penanda" width="828" height="544">
<img src="/assets/fluidui/reference/map-light.webp?theme=light" alt="Peta Eropa Barat dengan tiga penanda, yaitu London, Paris, dan Berlin, tombol zoom di salah satu sudut, serta baris atribusi di bagian bawah, di atas baris yang meminta pembaca untuk menyeret, menggulir, dan mengeklik penanda" width="828" height="544">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam pohon jendela yang menerima elemen tersebut.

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

NewMap membuat elemen peta. Data yang tidak valid menyebabkan AddTree mengembalikan galat.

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

MapProps mengonfigurasi peta native. Camera adalah tampilan awal; lebar dan tingginya diganti dengan ukuran widget setelah tata letak diterapkan. Camera bernilai nol dimulai dengan tampilan seluruh dunia. Tiles, markers, dan callbacks adalah nilai yang dimiliki aplikasi.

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

MapInteraction mengaktifkan gestur peta. Edit salinan DefaultMapInteraction; Interaction bernilai nil mempertahankan nilai default.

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

MapStyle adalah palet peta native. Field bernilai nol menggunakan nilai yang diturunkan dari tema aktif; tetapkan suatu field untuk mengganti nilai tersebut.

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

MapState adalah snapshot terpisah dari peta yang telah dipasang.

### Map

```go
type Map struct {
	Element Element
	// contains filtered or unexported fields
}
```

Map menyimpan widget peta beserta metode pengontrolnya. Semua metode harus dijalankan di goroutine UI. Element memasang peta dalam tata letak normal dengan ukuran flex bukan nol.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMap` dengan salah satu nama di atas.
