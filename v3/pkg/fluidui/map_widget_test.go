package fluidui

import (
	"context"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

func mapTestImage(c color.NRGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 256, 256))
	for y := 0; y < 256; y++ {
		for x := 0; x < 256; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

func mapFixture(t *testing.T) (*UI, *Map) {
	t.Helper()
	ui := NewUI()
	ui.Viewport = Rect{W: 900, H: 600}
	img := mapTestImage(color.NRGBA{R: 40, G: 90, B: 160, A: 255})
	m := NewMap("map", MapProps{
		Camera: geomap.Camera{
			Center: geomap.LatLng{Lat: 48.8566, Lng: 2.3522}, Zoom: 10,
			MinZoom: 1, MaxZoom: 18, TileSize: 256,
		},
		TileProvider: geomap.TileProviderFunc(func(context.Context, geomap.TileID) (image.Image, error) {
			return img, nil
		}),
		Label: "Paris map",
	})
	if err := ui.AddTree(mapTestRoot(m)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	return ui, m
}

func mapTestRoot(m *Map) Element {
	m.Element.Widget.Flex = &FlexStyle{Grow: 1, MinWidth: Px(0), MinHeight: Px(0)}
	return idFlexColumn("app", m.Element)
}

func waitMapTiles(t *testing.T, ui *UI, m *Map) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	elapsed := 0.0
	for time.Now().Before(deadline) {
		elapsed += 1.0 / 60
		ui.AnimationTime = elapsed
		ui.Update(time.Duration(elapsed * float64(time.Second)))
		if m.State().ReadyTiles > 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("tiles did not load: %+v", m.State())
}

func TestMapMountsAndLoadsTiles(t *testing.T) {
	ui, m := mapFixture(t)
	state := m.State()
	if state.Zoom != 10 || state.Markers != 0 || state.VisibleTiles == 0 {
		t.Fatalf("initial state = %+v", state)
	}
	if got := m.Root().Text; got == "" {
		t.Fatal("map accessibility label is empty")
	}
	waitMapTiles(t, ui, m)
	state = m.State()
	if state.ReadyTiles == 0 || state.VisibleTiles == 0 {
		t.Fatalf("tiles did not become ready: %+v", state)
	}
	scene := m.Scene()
	if len(scene.Tiles) == 0 || scene.Attribution == "" {
		t.Fatalf("scene = %+v", scene)
	}
}

func TestMapPointerPan(t *testing.T) {
	ui, m := mapFixture(t)
	before := m.Camera()
	ui.PointerDown(450, 300)
	ui.PointerMove(550, 300)
	ui.PointerUp(550, 300)
	after := m.Camera()
	if after.Center.Lng >= before.Center.Lng {
		t.Fatalf("panning right did not move the center west: %v -> %v", before.Center, after.Center)
	}
	if after.Zoom != before.Zoom {
		t.Fatalf("panning changed zoom: %g -> %g", before.Zoom, after.Zoom)
	}
}

func TestMapWheelZoomAtCursor(t *testing.T) {
	ui, m := mapFixture(t)
	before := m.Camera()
	anchor := geomap.Point{X: 220, Y: 180}
	location := before.LocationAt(anchor)
	handled := ui.HandleScroll(ScrollInput{X: 220, Y: 180, DeltaY: -240, Phase: ScrollDelta})
	if !handled {
		t.Fatal("map did not handle the wheel")
	}
	after := m.Camera()
	if after.Zoom <= before.Zoom {
		t.Fatalf("wheel did not zoom in: %g -> %g", before.Zoom, after.Zoom)
	}
	got := after.ScreenPoint(location)
	if math.Abs(got.X-anchor.X) > .5 || math.Abs(got.Y-anchor.Y) > .5 {
		t.Fatalf("cursor anchor moved: %v -> %v", anchor, got)
	}
}

func TestMapKeyboardZoomAndPan(t *testing.T) {
	ui, m := mapFixture(t)
	ui.PointerDown(450, 300)
	ui.PointerUp(450, 300)
	if ui.focused != "map" {
		t.Fatalf("map did not take focus: %q", ui.focused)
	}
	before := m.Camera()
	if err := ui.KeyDownWithModifiers(KeyEqual, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if after := m.Camera(); after.Zoom <= before.Zoom {
		t.Fatalf("plus key did not zoom in: %g -> %g", before.Zoom, after.Zoom)
	}
	before = m.Camera()
	if err := ui.KeyDownWithModifiers(KeyRight, Modifiers{}); err != nil {
		t.Fatal(err)
	}
	if after := m.Camera(); after.Center.Lng <= before.Center.Lng {
		t.Fatalf("right key did not pan east: %v -> %v", before.Center, after.Center)
	}
}

func TestMapFlyToPlaceAnimates(t *testing.T) {
	ui, m := mapFixture(t)
	ui.AnimationTime = 10
	ui.Update(10 * time.Second)
	tokyo := geomap.Place{Name: "Tokyo", Type: "city", LatLng: geomap.LatLng{Lat: 35.6762, Lng: 139.6503}}
	m.FlyToPlace(tokyo)
	ui.AnimationTime = 10.01
	ui.Update(10010 * time.Millisecond)
	if !m.State().Animating {
		t.Fatal("fly-to did not start animating")
	}
	ui.AnimationTime = 11
	ui.Update(11 * time.Second)
	state := m.State()
	if state.Animating {
		t.Fatal("fly-to did not finish")
	}
	if math.Abs(state.Center.Lat-tokyo.LatLng.Lat) > .05 || math.Abs(geomap.NormalizeLng(state.Center.Lng-tokyo.LatLng.Lng)) > .05 {
		t.Fatalf("fly-to center = %v", state.Center)
	}
	if state.Zoom < 9 || state.Zoom > 14 {
		t.Fatalf("fly-to zoom = %g", state.Zoom)
	}
}

func TestMapMarkersAndClick(t *testing.T) {
	clicked := ""
	m := NewMap("map", MapProps{
		Camera: geomap.Camera{
			Center: geomap.LatLng{Lat: 48.8566, Lng: 2.3522}, Zoom: 10,
			MinZoom: 1, MaxZoom: 18, TileSize: 256,
		},
		TileProvider: geomap.TileProviderFunc(func(context.Context, geomap.TileID) (image.Image, error) {
			return mapTestImage(color.NRGBA{R: 40, G: 90, B: 160, A: 255}), nil
		}),
		Markers: []geomap.Marker{
			{ID: "paris", Position: geomap.LatLng{Lat: 48.8566, Lng: 2.3522}, Label: "Paris", Kind: geomap.MarkerSelected},
			{ID: "lyon", Position: geomap.LatLng{Lat: 45.7640, Lng: 4.8357}, Label: "Lyon"},
		},
		OnMarkerClick: func(marker geomap.Marker) { clicked = marker.ID },
	})
	ui := NewUI()
	ui.Viewport = Rect{W: 900, H: 600}
	if err := ui.AddTree(mapTestRoot(m)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if m.State().Markers != 2 {
		t.Fatalf("markers = %d", m.State().Markers)
	}
	ui.PointerDown(450, 300)
	ui.PointerUp(450, 300)
	if clicked != "paris" {
		t.Fatalf("marker click = %q", clicked)
	}
	if err := m.SetMarkers([]geomap.Marker{{ID: "a", Position: geomap.LatLng{Lat: 1, Lng: 1}}, {ID: "a", Position: geomap.LatLng{Lat: 2, Lng: 2}}}); err == nil {
		t.Fatal("duplicate marker was accepted")
	}
}

func TestMapValidation(t *testing.T) {
	ui := NewUI()
	w := &Widget{ID: "bad", Kind: MapKind, Map: &MapOptions{}}
	if err := ui.Add(w); err == nil {
		t.Fatal("empty map options were accepted")
	}
	m := NewMap("map", MapProps{})
	if err := ui.AddTree(m.Element); err != nil {
		t.Fatalf("valid map failed: %v", err)
	}
}

func TestMapDoubleClickZoom(t *testing.T) {
	ui, m := mapFixture(t)
	before := m.Camera().Zoom
	for i := 0; i < 2; i++ {
		ui.PointerDown(450, 300)
		ui.PointerUp(450, 300)
	}
	if after := m.Camera().Zoom; after <= before {
		t.Fatalf("double-click did not zoom in: %g -> %g", before, after)
	}
}

func TestMapHiddenControlsPan(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 900, H: 600}
	m := NewMap("map", MapProps{
		Camera:       geomap.Camera{Center: geomap.LatLng{Lat: 10, Lng: 10}, Zoom: 5, MinZoom: 1, MaxZoom: 18},
		HideControls: true,
		TileProvider: geomap.TileProviderFunc(func(context.Context, geomap.TileID) (image.Image, error) {
			return mapTestImage(color.NRGBA{R: 20, G: 40, B: 60, A: 255}), nil
		}),
	})
	if err := ui.AddTree(mapTestRoot(m)); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	before := m.Camera()
	// The top-right corner would be the zoom-in control when controls are shown.
	ui.PointerDown(880, 24)
	ui.PointerMove(780, 24)
	ui.PointerUp(780, 24)
	after := m.Camera()
	if after.Center.Lng == before.Center.Lng || after.Zoom != before.Zoom {
		t.Fatalf("hidden controls consumed the drag: %v -> %v", before, after)
	}
}

func TestMapClose(t *testing.T) {
	_, m := mapFixture(t)
	m.Close()
	m.Close()
	if err := m.SetMarkers([]geomap.Marker{{ID: "a", Position: geomap.LatLng{Lat: 1, Lng: 1}}}); err != nil {
		// SetMarkers is allowed after Close; the loader is simply empty.
		t.Fatal(err)
	}
}

func TestMapFlightHonorsGlobalReducedMotion(t *testing.T) {
	for _, when := range []string{"before", "during", "hidden"} {
		t.Run(when, func(t *testing.T) {
			view, m := mapFixture(t)
			defer m.Close()
			view.Update(10 * time.Second)
			target := m.Camera()
			target.Center = geomap.LatLng{Lat: 35.6762, Lng: 139.6503}
			if when == "before" {
				view.ReducedMotion = true
			}
			m.FlyToCamera(target, time.Second)
			if when != "before" {
				view.Update(10010 * time.Millisecond)
				if !m.State().Animating {
					t.Fatal("flight did not begin")
				}
				view.ReducedMotion = true
				if when == "hidden" {
					m.Root().Hidden = true
				}
				view.Update(10020 * time.Millisecond)
			}
			state := m.State()
			if state.Animating || math.Abs(state.Center.Lat-target.Center.Lat) > .001 || math.Abs(geomap.NormalizeLng(state.Center.Lng-target.Center.Lng)) > .001 {
				t.Fatal("reduced motion did not retain flight destination", state)
			}
		})
	}
}

func TestAPinchZoomsAndMovesAMap(t *testing.T) {
	ui, m := mapFixture(t)
	b, _ := ui.Bounds("map")
	x, y := b.X+b.W/3, b.Y+b.H/3
	place := func(x, y float64) geomap.LatLng {
		return m.viewportCamera().LocationAt(geomap.Point{X: x - b.X, Y: y - b.Y})
	}
	near := func(a, b geomap.LatLng) bool { return math.Hypot(a.Lat-b.Lat, a.Lng-b.Lng) < 1e-6 }
	held, zoom := place(x, y), m.viewportCamera().Zoom

	if !ui.Pinch(x, y, 2) {
		t.Fatal("the map did not take a trackpad's pinch")
	}
	if got := m.viewportCamera().Zoom; math.Abs(got-zoom-1) > 1e-9 || !near(place(x, y), held) {
		t.Fatalf("zoom %v, held %v, now %v", got, held, place(x, y))
	}

	if !ui.HostPinchStart(uihost.Key{}, x, y) {
		t.Fatal("the map did not take two fingers")
	}
	ui.HostPinchMove(uihost.Key{}, x, y, x+40, y+25, .5)
	if got := m.viewportCamera().Zoom; math.Abs(got-zoom) > 1e-9 || !near(place(x+40, y+25), held) {
		t.Fatalf("zoom %v, held %v, now %v", got, held, place(x+40, y+25))
	}

	m.options.Interaction.ZoomOnScroll = false
	if ui.Pinch(x, y, 2) || ui.HostPinchStart(uihost.Key{}, x, y) {
		t.Fatal("a map that does not zoom took a pinch")
	}
}

// Near a pole, zooming about a point moves the center even when the zoom is at its limit.
func TestAPinchAtTheZoomLimitOnlyMovesAMap(t *testing.T) {
	ui, m := mapFixture(t)
	m.options.Camera.Center, m.options.Camera.Zoom = geomap.LatLng{}, 1
	b, _ := ui.Bounds("map")
	x, y := b.X+b.W/3, b.Y+b.H/20
	before := m.viewportCamera()
	if !ui.Pinch(x, y, .5) || m.viewportCamera() != before {
		t.Fatalf("got %+v, want %+v", m.viewportCamera(), before)
	}
	if !ui.HostPinchStart(uihost.Key{}, x, y) {
		t.Fatal("the map did not take two fingers")
	}
	ui.HostPinchMove(uihost.Key{}, x, y, x+40, y, .5)
	if got, want := m.viewportCamera(), before.PanBy(40, 0); got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// Fingers that rest on a map do not stop a flight.
func TestAPinchThatChangesNothingLeavesAMapAlone(t *testing.T) {
	ui, m := mapFixture(t)
	b, _ := ui.Bounds("map")
	x, y := b.X+b.W/3, b.Y+b.H/3
	ui.Update(10 * time.Second) // a flight needs a clock
	target := m.viewportCamera()
	target.Center.Lat++
	m.FlyToCamera(target, time.Second)
	if !m.animating {
		t.Fatal("the flight did not begin")
	}
	changes := 0
	m.options.onViewportChange = func(geomap.Camera) { changes++ }
	before := m.viewportCamera()
	if !ui.Pinch(x, y, 1) || !ui.HostPinchStart(uihost.Key{}, x, y) {
		t.Fatal("the map did not take the pinch")
	}
	ui.HostPinchMove(uihost.Key{}, x, y, x, y, 1)
	if m.viewportCamera() != before || !m.animating || changes != 0 {
		t.Fatalf("got %+v, animating %v, %d changes, want %+v", m.viewportCamera(), m.animating, changes, before)
	}
}
