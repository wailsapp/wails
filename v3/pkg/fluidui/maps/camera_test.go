package maps

import (
	"math"
	"testing"
)

func testCamera() Camera {
	return Camera{
		Center: LatLng{Lat: 48.8566, Lng: 2.3522}, Zoom: 10,
		Width: 1000, Height: 700, MinZoom: 1, MaxZoom: 18, TileSize: 256,
	}
}

func TestCameraScreenRoundTrip(t *testing.T) {
	camera := testCamera()
	center := camera.ScreenPoint(camera.Center)
	if math.Abs(center.X-500) > 1e-6 || math.Abs(center.Y-350) > 1e-6 {
		t.Fatalf("centre projected to %v", center)
	}
	point := Point{X: 321, Y: 654}
	back := camera.ScreenPoint(camera.LocationAt(point))
	if math.Abs(back.X-point.X) > 1e-6 || math.Abs(back.Y-point.Y) > 1e-6 {
		t.Fatalf("screen round trip: %v -> %v", point, back)
	}
}

func TestCameraPanAndZoomAnchor(t *testing.T) {
	camera := testCamera()
	anchor := Point{X: 720, Y: 240}
	location := camera.LocationAt(anchor)
	zoomed := camera.SetZoomAt(camera.Zoom+2, anchor)
	if zoomed.Zoom != camera.Zoom+2 {
		t.Fatalf("zoom = %g", zoomed.Zoom)
	}
	after := zoomed.ScreenPoint(location)
	if math.Abs(after.X-anchor.X) > .01 || math.Abs(after.Y-anchor.Y) > .01 {
		t.Fatalf("zoom anchor moved from %v to %v", anchor, after)
	}
	panned := camera.PanBy(120, -40)
	if panned.Zoom != camera.Zoom || panned.Center == camera.Center {
		t.Fatalf("pan did not move the centre: %+v", panned)
	}
	restored := panned.PanBy(-120, 40)
	if math.Abs(restored.Center.Lat-camera.Center.Lat) > 1e-9 || math.Abs(NormalizeLng(restored.Center.Lng-camera.Center.Lng)) > 1e-9 {
		t.Fatalf("pan round trip %v -> %v", camera.Center, restored.Center)
	}
}

func TestCameraFitBounds(t *testing.T) {
	bounds := Bounds{South: 48.80, West: 2.22, North: 48.91, East: 2.47}
	camera := Camera{Width: 900, Height: 640, MinZoom: 1, MaxZoom: 18, TileSize: 256}
	fitted := camera.FitBounds(bounds, .1)
	view := fitted.ViewBounds()
	if !view.Contains(bounds.Center()) {
		t.Fatalf("fitted view %+v does not contain centre", view)
	}
	if fitted.Zoom < 10 || fitted.Zoom > 15 {
		t.Fatalf("unexpected fitted zoom %g", fitted.Zoom)
	}
	topLeft := fitted.ScreenPoint(LatLng{Lat: bounds.North, Lng: bounds.West})
	bottomRight := fitted.ScreenPoint(LatLng{Lat: bounds.South, Lng: bounds.East})
	if topLeft.X < 0 || topLeft.Y < 0 || bottomRight.X > fitted.Width || bottomRight.Y > fitted.Height {
		t.Fatalf("fitted bounds escape the viewport: %v %v", topLeft, bottomRight)
	}
}

func TestCameraForPlace(t *testing.T) {
	place := Place{
		Name: "Paris", LatLng: LatLng{Lat: 48.8566, Lng: 2.3522}, Type: "city",
		Bounds: Bounds{South: 48.80, West: 2.22, North: 48.91, East: 2.47},
	}
	camera := CameraForPlace(place, 800, 600)
	if camera.Zoom <= 8 || camera.Zoom > 14 {
		t.Fatalf("place zoom = %g", camera.Zoom)
	}
	if !camera.ViewBounds().Contains(place.LatLng) {
		t.Fatal("place centre is not visible")
	}
	point := Place{Name: "Nowhere", LatLng: LatLng{Lat: 0, Lng: 0}, Type: "town"}
	if got := CameraForPlace(point, 800, 600); math.Abs(got.Zoom-12) > 1e-9 {
		t.Fatalf("fallback zoom = %g", got.Zoom)
	}
}

func TestCameraTween(t *testing.T) {
	from := Camera{Center: LatLng{Lat: 0, Lng: 0}, Zoom: 2, Width: 800, Height: 600, MinZoom: 0, MaxZoom: 18, TileSize: 256}
	to := Camera{Center: LatLng{Lat: 51.5074, Lng: -.1278}, Zoom: 10, Width: 800, Height: 600, MinZoom: 0, MaxZoom: 18, TileSize: 256}
	tween := NewCameraTween(from, to, .8)
	start := tween.At(0)
	if math.Abs(start.Center.Lat) > 1e-9 || math.Abs(start.Zoom-2) > 1e-9 {
		t.Fatalf("tween start = %+v", start)
	}
	end := tween.At(1)
	if math.Abs(end.Center.Lat-to.Center.Lat) > 1e-9 || math.Abs(end.Zoom-to.Zoom) > 1e-9 {
		t.Fatalf("tween end = %+v", end)
	}
	middle := tween.At(.5)
	if middle.Zoom != 6 || middle.Center.Lat <= 0 || middle.Center.Lat >= 52 {
		t.Fatalf("tween midpoint = %+v", middle)
	}
	// The shorter path across the antimeridian is used.
	to.Center = LatLng{Lat: 0, Lng: 170}
	from.Center = LatLng{Lat: 0, Lng: -170}
	crossing := NewCameraTween(from, to, 1).At(.5)
	if math.Abs(math.Abs(crossing.Center.Lng)-180) > 1e-6 {
		t.Fatalf("antimeridian midpoint = %v", crossing.Center)
	}
}

func TestCameraZeroValue(t *testing.T) {
	camera := Camera{}.Normalized()
	if camera.TileSize <= 0 || camera.MaxZoom < camera.MinZoom || camera.Width != 0 {
		t.Fatalf("zero camera = %+v", camera)
	}
	if got := camera.WorldSize(); got <= 0 {
		t.Fatalf("world size = %g", got)
	}
}
