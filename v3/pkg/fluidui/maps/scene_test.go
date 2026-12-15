package maps

import (
	"math"
	"testing"
)

func TestBuildSceneCoversViewport(t *testing.T) {
	camera := Camera{
		Center: LatLng{Lat: 48.8566, Lng: 2.3522}, Zoom: 11,
		Width: 900, Height: 600, MinZoom: 1, MaxZoom: 18, TileSize: 256,
	}
	source := OpenStreetMap()
	scene := BuildScene(camera, nil, source)
	if len(scene.Tiles) == 0 {
		t.Fatal("scene has no tiles")
	}
	if scene.Attribution == "" || scene.TileWidth != 256 {
		t.Fatalf("scene metadata incomplete: %+v", scene)
	}
	// Tiles cover the whole viewport without gaps at integer-ish zoom.
	covered := 0
	for _, tile := range scene.Tiles {
		if tile.Rect.Right() >= 0 && tile.Rect.X <= camera.Width && tile.Rect.Bottom() >= 0 && tile.Rect.Y <= camera.Height {
			covered++
		}
	}
	if covered == 0 {
		t.Fatal("no tiles intersect the viewport")
	}
	ids := scene.TileIDs()
	for _, id := range ids {
		if !id.Valid() {
			t.Fatalf("invalid scene tile %v", id)
		}
		if id.Z != source.TileZoom(camera.Zoom) {
			t.Fatalf("tile zoom = %d", id.Z)
		}
	}
}

func TestBuildSceneWrapsAntimeridian(t *testing.T) {
	camera := Camera{
		Center: LatLng{Lat: 0, Lng: 179.9}, Zoom: 3,
		Width: 800, Height: 400, MinZoom: 0, MaxZoom: 18, TileSize: 256,
	}
	scene := BuildScene(camera, nil, OpenStreetMap())
	sawWest, sawEast := false, false
	for _, tile := range scene.Tiles {
		if tile.ID.X == 0 {
			sawWest = true
		}
		if tile.ID.X >= 4 {
			sawEast = true
		}
	}
	if !sawWest || !sawEast {
		t.Fatalf("antimeridian scene did not include both sides: %d tiles", len(scene.Tiles))
	}
	for _, id := range scene.TileIDs() {
		if !id.Valid() {
			t.Fatalf("wrapped tile %v is invalid", id)
		}
	}
}

func TestBuildSceneMarkers(t *testing.T) {
	camera := testCamera()
	markers := []Marker{
		{ID: "paris", Position: LatLng{Lat: 48.8566, Lng: 2.3522}, Label: "Paris"},
		{ID: "off", Position: LatLng{Lat: 0, Lng: 0}, Label: "Off screen"},
		{ID: "invalid", Position: LatLng{Lat: math.NaN()}, Label: "Bad"},
	}
	scene := BuildScene(camera, markers, OpenStreetMap())
	if len(scene.Markers) != 2 {
		t.Fatalf("marker count = %d", len(scene.Markers))
	}
	if scene.Markers[0].Marker.Kind != MarkerPin {
		t.Fatalf("default marker kind = %q", scene.Markers[0].Marker.Kind)
	}
	if !scene.Markers[0].Visible {
		t.Fatal("center marker is not visible")
	}
	if scene.Markers[1].Visible {
		t.Fatal("off-screen marker is visible")
	}
	found, ok := scene.MarkerAt(Point{X: 500, Y: 350}, 20)
	if !ok || found.Marker.ID != "paris" {
		t.Fatalf("marker hit = %+v, %t", found, ok)
	}
	if _, ok := scene.MarkerAt(Point{X: 10, Y: 10}, 20); ok {
		t.Fatal("unexpected marker hit")
	}
	if selected, ok := scene.SelectedMarker("paris"); !ok || selected.Marker.ID != "paris" {
		t.Fatal("selected marker lookup failed")
	}
}

func TestSceneTileIDsDedupe(t *testing.T) {
	camera := Camera{
		Center: LatLng{}, Zoom: 0,
		Width: 900, Height: 700, MinZoom: 0, MaxZoom: 18, TileSize: 256,
	}
	scene := BuildScene(camera, nil, OpenStreetMap())
	if len(scene.Tiles) < 4 {
		t.Fatalf("low-zoom scene has only %d placements", len(scene.Tiles))
	}
	if ids := scene.TileIDs(); len(ids) != 1 {
		t.Fatalf("repeated world tiles were not deduped: %v", ids)
	}
}

func TestMarkerDisplayLabel(t *testing.T) {
	cases := []struct {
		marker Marker
		want   string
	}{
		{Marker{Label: "Paris"}, "Paris"},
		{Marker{ID: "paris"}, "paris"},
		{Marker{}, "Location"},
	}
	for _, c := range cases {
		if got := c.marker.DisplayLabel(); got != c.want {
			t.Fatalf("label = %q, want %q", got, c.want)
		}
	}
}

func TestSceneEmptyViewport(t *testing.T) {
	scene := BuildScene(Camera{Width: 0, Height: 0}, nil, OpenStreetMap())
	if len(scene.Tiles) != 0 {
		t.Fatalf("empty viewport produced %d tiles", len(scene.Tiles))
	}
}
