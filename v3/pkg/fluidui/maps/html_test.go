package maps

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestHTMLSerializesTilesMarkersAndEscapes(t *testing.T) {
	camera := Camera{
		Center: LatLng{Lat: 48.8566, Lng: 2.3522}, Zoom: 10,
		Width: 512, Height: 256, MinZoom: 1, MaxZoom: 18, TileSize: 256,
	}
	markers := []Marker{{ID: "paris", Position: camera.Center, Label: `<Paris & "France">`, Kind: MarkerSelected}}
	scene := BuildScene(camera, markers, OpenStreetMap())
	tiles := make(map[TileID]image.Image)
	for _, tile := range scene.Tiles {
		tiles[tile.ID] = solidImage(color.NRGBA{R: 210, G: 120, B: 80, A: 255})
	}
	document, err := HTML(scene, HTMLOptions{
		Width: 512, Height: 256, Theme: DarkHTMLTheme(), Title: `<script>alert("x")</script>`,
		Tiles: tiles})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(document, "<!doctype html>") {
		t.Fatal("document does not begin with a doctype")
	}
	if strings.Contains(document, "<script>") {
		t.Fatal("HTML serializer emitted a script element")
	}
	if !strings.Contains(document, "&lt;script&gt;") {
		t.Fatal("title was not escaped")
	}
	if !strings.Contains(document, "&lt;Paris &amp; &#34;France&#34;&gt;") {
		t.Fatalf("marker label was not escaped: %s", document)
	}
	if got := strings.Count(document, "data:image/png;base64,"); got != len(scene.Tiles) {
		t.Fatalf("tile images = %d, want %d", got, len(scene.Tiles))
	}
	if !strings.Contains(document, "data-marker=\"paris\"") {
		t.Fatal("marker element is missing")
	}
	if !strings.Contains(document, "© OpenStreetMap contributors") {
		t.Fatal("attribution is missing")
	}
	if !strings.Contains(document, "data-fluidui-zoom=\"10.00\"") {
		t.Fatalf("zoom data attribute is missing: %s", document)
	}
}

func TestHTMLCanHideAttribution(t *testing.T) {
	camera := Camera{Width: 512, Height: 256, Zoom: 2, MinZoom: 0, MaxZoom: 18, TileSize: 256}
	scene := BuildScene(camera, nil, OpenStreetMap())
	document, err := HTML(scene, HTMLOptions{Theme: LightHTMLTheme(), HideAttribution: true})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(document, "map-attribution") || strings.Contains(document, "© OpenStreetMap") {
		t.Fatal("attribution was not hidden")
	}
}

func TestHTMLPlaceholdersWithoutTiles(t *testing.T) {
	camera := Camera{Width: 512, Height: 256, Zoom: 2, MinZoom: 0, MaxZoom: 18, TileSize: 256}
	scene := BuildScene(camera, nil, OpenStreetMap())
	document, err := HTML(scene, HTMLOptions{Theme: LightHTMLTheme()})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(document, "class=\"am-tile am-placeholder\""); got != len(scene.Tiles) {
		t.Fatalf("placeholders = %d, want %d", got, len(scene.Tiles))
	}
	if strings.Contains(document, "data:image/png") {
		t.Fatal("placeholder document contains an image")
	}
	if !strings.Contains(document, LightHTMLTheme().FontFamily) {
		t.Fatal("theme font family is missing")
	}
}

func TestRenderTilesAndMarker(t *testing.T) {
	camera := Camera{
		Center: LatLng{Lat: 0, Lng: 0}, Zoom: 1,
		Width: 512, Height: 512, MinZoom: 0, MaxZoom: 18, TileSize: 256,
	}
	markers := []Marker{{ID: "origin", Position: LatLng{Lat: 0, Lng: 0}, Label: "Origin", Kind: MarkerSelected}}
	scene := BuildScene(camera, markers, OpenStreetMap())
	tiles := make(map[TileID]image.Image)
	for _, tile := range scene.Tiles {
		tiles[tile.ID] = solidImage(color.NRGBA{R: 20, G: 110, B: 200, A: 255})
	}
	theme := DarkHTMLTheme()
	img := Render(scene, HTMLOptions{Width: 512, Height: 512, Theme: theme, Tiles: tiles})
	if got := img.RGBAAt(8, 8); got.R < 20 || got.B < 190 {
		t.Fatalf("tile pixel = %+v", got)
	}
	if got := img.RGBAAt(256, 256); got != (color.RGBA(theme.MarkerSelected)) {
		t.Fatalf("marker center = %+v", got)
	}
	if got := img.RGBAAt(0, 0); got == (color.RGBA(theme.Placeholder)) {
		t.Fatal("rendered a placeholder despite supplied tiles")
	}
}

func TestRenderPlaceholder(t *testing.T) {
	camera := Camera{Width: 256, Height: 256, Zoom: 2, MinZoom: 0, MaxZoom: 18, TileSize: 256}
	scene := BuildScene(camera, nil, OpenStreetMap())
	theme := DarkHTMLTheme()
	img := Render(scene, HTMLOptions{Width: 256, Height: 256, Theme: theme})
	if got := img.RGBAAt(8, 8); got != (color.RGBA(theme.Placeholder)) {
		t.Fatalf("placeholder pixel = %+v", got)
	}
	png, err := EncodePNG(img)
	if err != nil || len(png) == 0 {
		t.Fatalf("encode = %d bytes, %v", len(png), err)
	}
}
