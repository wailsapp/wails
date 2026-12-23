package gallery

import (
	"context"
	"image"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

func mapGalleryFixture(t *testing.T, provider geomap.TileProvider, spacer float64) (*fluidui.UI, *galleryMap) {
	t.Helper()
	app := fluidui.NewUI()
	app.SetSkin(look.Skin)
	if provider == nil {
		provider = geomap.ImageTiles{}
	}
	m := newGalleryMap(app, provider, nil)
	t.Cleanup(m.close)
	m.element.Widget.Flex = &fluidui.FlexStyle{Direction: fluidui.Column, Height: fluidui.Px(520), NoShrink: true}
	content := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100)},
		fluidui.NewFlex(fluidui.FlexStyle{Height: fluidui.Px(spacer), NoShrink: true}).ID("map-test-spacer"), m.element).ID("map-test-content")
	if err := app.AddTree(fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, content).ID("gallery")); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(fluidui.Rect{W: 720, H: 560}); err != nil {
		t.Fatal(err)
	}
	return app, m
}

func TestMapGalleryCitySearchAndNavigation(t *testing.T) {
	app, m := mapGalleryFixture(t, nil, 0)
	if !app.FocusWidget("map-city-search::input") {
		t.Fatal("city search did not take focus")
	}
	app.TextInput("sao paulo")
	choices, err := app.ComboboxState("map-city-search")
	if err != nil {
		t.Fatal(err)
	}
	if !choices.Open || len(choices.VisibleValues) != 1 || choices.Highlighted != "city:sao-paulo:br" {
		t.Fatalf("accent-insensitive local suggestions: %+v", choices)
	}
	app.KeyDown(fluidui.KeyEnter, false)
	state := m.view.State()
	if math.Abs(state.Center.Lat-(-23.5505)) > .001 || math.Abs(state.Center.Lng-(-46.6333)) > .001 || state.Markers != 1 {
		t.Fatalf("city selection did not move the native map: %+v", state)
	}
	if !strings.HasPrefix(m.status.Text, "São Paulo") {
		t.Fatalf("selected place label = %q", m.status.Text)
	}
	if !app.FocusWidget("map-canvas") {
		t.Fatal("map did not take keyboard focus")
	}
	app.KeyDown(fluidui.KeyEqual, false)
	if m.view.Camera().Zoom <= state.Zoom {
		t.Fatal("map keyboard zoom did not change its camera")
	}
	before := m.view.Camera()
	app.KeyDown(fluidui.KeyRight, false)
	if m.view.Camera().Center.Lng <= before.Center.Lng {
		t.Fatal("map keyboard pan did not move east")
	}
	if !app.FocusWidget("map-reset") {
		t.Fatal("Sydney reset did not take focus")
	}
	app.KeyDown(fluidui.KeyEnter, false)
	if got := m.view.Markers(); len(got) != 1 || got[0].Label != "Sydney" {
		t.Fatalf("reset did not restore Sydney: %+v", got)
	}
	if m.view.Root().Map.HideAttribution || m.view.Root().Map.Source.Attribution == "" {
		t.Fatal("map attribution is not visible")
	}
	for _, width := range []float64{720, 340} {
		if err := app.Layout(fluidui.Rect{W: width, H: 560}); err != nil {
			t.Fatal(err)
		}
		mapBounds, _ := app.Bounds("map-canvas")
		searchBounds, _ := app.Bounds("map-city-search")
		if mapBounds.W <= 0 || mapBounds.H < 160 || mapBounds.X+mapBounds.W > width || searchBounds.W <= 0 {
			t.Fatalf("map layout at width %.0f: canvas %+v, search %+v", width, mapBounds, searchBounds)
		}
	}
}

func TestMapGalleryDefersTilesAndCancelsRequestsOnClose(t *testing.T) {
	started, cancelled := make(chan struct{}, 16), make(chan struct{}, 16)
	provider := geomap.TileProviderFunc(func(ctx context.Context, _ geomap.TileID) (image.Image, error) {
		started <- struct{}{}
		<-ctx.Done()
		cancelled <- struct{}{}
		return nil, ctx.Err()
	})
	app, m := mapGalleryFixture(t, provider, 900)
	app.Update(time.Second)
	if m.view.Root().Map.Loader.Len() != 0 {
		t.Fatal("offscreen map started tile requests")
	}
	if app.HasPendingTimers() {
		t.Fatal("offscreen map kept idle polling active")
	}
	if err := app.ScrollTo("gallery", 0, 900); err != nil {
		t.Fatal(err)
	}
	app.Update(2 * time.Second)
	if !app.HasPendingTimers() {
		t.Fatal("visible map stopped polling for pending tile work")
	}
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("visible map did not load tiles")
	}
	m.close()
	if app.HasPendingTimers() {
		t.Fatal("closed map kept idle polling active")
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("gallery close did not cancel pending tile work")
	}
}

func TestMapGalleryPollsCompletedTiles(t *testing.T) {
	release := make(chan struct{})
	provider := geomap.TileProviderFunc(func(ctx context.Context, _ geomap.TileID) (image.Image, error) {
		select {
		case <-release:
			return image.NewRGBA(image.Rect(0, 0, 256, 256)), nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	app, m := mapGalleryFixture(t, provider, 0)
	app.Update(time.Second)
	if !app.HasPendingTimers() {
		t.Fatal("map did not schedule a poll while tiles were loading")
	}
	close(release)
	deadline := time.Now().Add(time.Second)
	for m.view.Root().Map.Loader.Version() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if m.view.Root().Map.Loader.Version() == 0 {
		t.Fatal("tile provider did not finish")
	}
	if !app.Update(1100*time.Millisecond) || m.view.State().ReadyTiles == 0 {
		t.Fatal("idle update did not notice completed visible tiles")
	}
}

func TestMapGalleryAnimationGateSettlesOffscreenFlight(t *testing.T) {
	app, m := mapGalleryFixture(t, nil, 900)
	if err := app.ScrollTo("gallery", 0, 900); err != nil {
		t.Fatal(err)
	}
	app.Update(time.Second)
	tokyo, _ := m.index.Lookup("city:tokyo:jp")
	m.selectPlace(tokyo)
	app.Update(1100 * time.Millisecond)
	if !m.view.State().Animating {
		t.Fatal("city selection did not animate")
	}
	if err := app.ScrollTo("gallery", 0, 0); err != nil {
		t.Fatal(err)
	}
	app.ReducedMotion = true
	app.Update(1200 * time.Millisecond)
	state := m.view.State()
	if state.Animating || math.Abs(state.Center.Lat-tokyo.LatLng.Lat) > .001 || math.Abs(state.Center.Lng-tokyo.LatLng.Lng) > .001 {
		t.Fatalf("animations off did not settle the hidden map: %+v", state)
	}
}
