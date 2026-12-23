package main

import (
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

//go:embed sample.pdf
var samplePDF []byte

// offlineTiles makes the Map demo draw labelled placeholder tiles instead of
// fetching OpenStreetMap tiles, so scripted runs never touch the network.
var offlineTiles bool

func demoMap() fluidui.Element {
	status := fluidui.NewText("Drag to pan, scroll to zoom, click a marker", fluidui.TextProps{}).ID("map-status")
	var tiles geomap.TileProvider
	if offlineTiles {
		tiles = offlineTileProvider()
	}
	places := []geomap.Marker{
		{ID: "london", Label: "London", Position: geomap.LatLng{Lat: 51.5074, Lng: -0.1278}},
		{ID: "sydney", Label: "Sydney", Position: geomap.LatLng{Lat: -33.8688, Lng: 151.2093}},
		{ID: "sf", Label: "San Francisco", Position: geomap.LatLng{Lat: 37.7749, Lng: -122.4194}},
	}
	m := fluidui.NewMap("map-view", fluidui.MapProps{
		Camera:       geomap.Camera{Center: places[0].Position, Zoom: 4},
		TileProvider: tiles,
		Markers:      places,
		Label:        "World map",
		OnMarkerClick: func(mk geomap.Marker) {
			status.Widget.Text = "Selected " + mk.Label
		},
		OnViewportChange: func(c geomap.Camera) {
			status.Widget.Text = fmt.Sprintf("Centre %.2f, %.2f · zoom %.1f", c.Center.Lat, c.Center.Lng, c.Zoom)
		},
	})
	fly := func(id, text string, marker geomap.Marker) fluidui.Element {
		return fluidui.NewButton(text, fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			camera := m.Camera()
			camera.Center, camera.Zoom = marker.Position, 5
			m.FlyToCamera(camera, 600*time.Millisecond)
		}}).ID(id)
	}
	return column("map-demo",
		row("map-controls",
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, OnClick: m.ZoomIn}).ID("map-zoom-in"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, OnClick: m.ZoomOut}).ID("map-zoom-out"),
			fly("map-fly-london", "London", places[0]),
			fly("map-fly-sydney", "Sydney", places[1]),
			fly("map-fly-sf", "San Francisco", places[2])),
		m.Element.WithWidth(fluidui.Px(640)).WithHeight(fluidui.Px(380)),
		status)
}

// offlineTileProvider draws a labelled checkerboard so tiles are visible and
// distinguishable without a network.
func offlineTileProvider() geomap.TileProvider {
	return geomap.TileProviderFunc(func(_ context.Context, id geomap.TileID) (image.Image, error) {
		img := image.NewRGBA(image.Rect(0, 0, 256, 256))
		shade := color.RGBA{R: 226, G: 232, B: 240, A: 255}
		if (id.X+id.Y)%2 == 0 {
			shade = color.RGBA{R: 203, G: 213, B: 225, A: 255}
		}
		for y := 0; y < 256; y++ {
			for x := 0; x < 256; x++ {
				img.SetRGBA(x, y, shade)
			}
		}
		return img, nil
	})
}

func demoPDF() fluidui.Element {
	viewer, err := fluidui.NewPDFViewerFromBytes("pdf-viewer", samplePDF, fluidui.PDFViewerProps{Label: "Sample document", FitWidth: true})
	if err != nil {
		return fluidui.NewText("Cannot open the sample PDF: "+err.Error(), fluidui.TextProps{}).ID("pdf-error")
	}
	return viewer.Element.WithWidth(fluidui.Px(760)).WithHeight(fluidui.Px(520))
}
