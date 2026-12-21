package gallery

import (
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

type galleryMap struct {
	ui      *fluidui.UI
	view    *fluidui.Map
	index   *geomap.CityIndex
	element fluidui.Element
	status  *fluidui.Widget
	cancel  context.CancelFunc
	changed func(string)
	closed  bool
}

func (d *Demo) maps() fluidui.Element {
	d.mapView = newGalleryMap(d.UI, nil, d.status)
	return d.mapView.element
}

func newGalleryMap(app *fluidui.UI, provider geomap.TileProvider, changed func(string)) *galleryMap {
	lifetime, cancel := context.WithCancel(context.Background())
	m := &galleryMap{ui: app, index: geomap.NewCityIndex(geomap.BuiltinCities()), cancel: cancel, changed: changed}
	source := geomap.OpenStreetMap()
	source.UserAgent = "FluidUIGallery/1.0 (+https://github.com/wailsapp/wails)"
	if provider == nil {
		provider = geomap.NewOSMProvider(source)
	}
	// TileLoader starts requests lazily, and this context also cancels pending
	// HTTP work when the gallery closes instead of waiting for its timeout.
	tiles := geomap.TileProviderFunc(func(ctx context.Context, id geomap.TileID) (image.Image, error) {
		request, cancelRequest := context.WithCancel(ctx)
		stop := context.AfterFunc(lifetime, cancelRequest)
		defer stop()
		defer cancelRequest()
		return provider.Tile(request, id)
	})
	initial, _ := m.index.Lookup("city:sydney:au")
	m.status = fluidui.Text(initial.DisplayLabel()).ID("map-place").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}).Widget
	m.view = fluidui.NewMap("map-canvas", fluidui.MapProps{
		Camera:       geomap.Camera{Center: initial.LatLng, Zoom: 11, MinZoom: 1, MaxZoom: 18},
		TileSource:   source,
		TileProvider: tiles,
		Markers:      []geomap.Marker{mapCityMarker(initial)},
		Label:        "City map",
		Description:  "Search for a city, drag to pan, or focus the map to zoom with the wheel. Arrow and plus/minus keys also navigate.",
		OnMarkerClick: func(marker geomap.Marker) {
			m.status.Text = marker.DisplayLabel()
			if m.changed != nil {
				m.changed("Map marker: " + marker.DisplayLabel())
			}
		},
	})
	m.view.Element.Widget.Flex = &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), MinHeight: fluidui.Px(160)}
	m.deferOffscreenTiles()
	search := grow(fluidui.NewCombobox(fluidui.ComboboxProps{
		Placeholder: "Find a city…",
		Options: fluidui.ComboboxOptions{
			Options: m.suggestions(""), AutoHighlight: true, ShowClear: true, MaxHeight: 240,
			EmptyText: "No city in the local index",
			// CityIndex already ranks and accent-folds the suggestions.
			Filter: func(fluidui.ComboboxOption, string) bool { return true },
		},
		OnQueryChange: func(query string) {
			_ = app.SetComboboxOptions("map-city-search", m.suggestions(query))
		},
		OnCommit: func(selection fluidui.ComboboxSelection) {
			if place, ok := m.index.Lookup(selection.Value); ok {
				m.selectPlace(place)
			}
		},
	}).ID("map-city-search"))
	search.Widget.Flex.MinWidth = fluidui.Px(0)
	reset := fluidui.Button("Sydney").ID("map-reset").OnClick(func() {
		_ = app.SetComboboxOptions("map-city-search", m.suggestions(initial.Name))
		_ = app.SetComboboxSelection("map-city-search", initial.ID)
		m.selectPlace(initial)
	})
	toolbar := fluidui.NewFlex(fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8, NoShrink: true}, search, reset).ID("map-toolbar")
	m.element = section("maps", "Map", "Live OpenStreetMap tiles · city search · pan and zoom", 680, 520,
		toolbar, m.view.Element, fluidui.Element{Widget: m.status},
		fluidui.Text("Click map for wheel zoom · drag to pan · Home fits the marker").ID("map-hint").FontSize(12).Muted().Truncate().WithFlex(fluidui.FlexStyle{Height: fluidui.TextPx(18), NoShrink: true}))
	return m
}

func (m *galleryMap) suggestions(query string) []fluidui.ComboboxOption {
	places := m.index.Matches(query, 10)
	if strings.TrimSpace(query) == "" {
		for _, id := range []string{"city:sydney:au", "city:tokyo:jp", "city:paris:fr", "city:london:gb", "city:new-york:us", "city:cape-town:za"} {
			if place, ok := m.index.Lookup(id); ok {
				places = append(places, place)
			}
		}
	}
	options := make([]fluidui.ComboboxOption, len(places))
	for i, place := range places {
		options[i] = fluidui.ComboboxOption{Value: place.ID, Text: place.DisplayLabel()}
	}
	return options
}

func (m *galleryMap) selectPlace(place geomap.Place) {
	_ = m.view.SetMarkers([]geomap.Marker{mapCityMarker(place)})
	m.view.FlyToPlace(place)
	m.status.Text = fmt.Sprintf("%s · %.4f, %.4f", place.Name, place.LatLng.Lat, place.LatLng.Lng)
	if m.changed != nil {
		m.changed("Map: " + place.DisplayLabel())
	}
}

func mapCityMarker(place geomap.Place) geomap.Marker {
	return geomap.Marker{ID: place.ID, Position: place.LatLng, Label: place.Name, Kind: geomap.MarkerSelected}
}

func (m *galleryMap) deferOffscreenTiles() {
	step := m.view.Root().OnStep
	reduced := m.ui.ReducedMotion
	// Visible maps poll for asynchronous arrivals, prefetch and failed-tile
	// retries. Scrolling/input still invokes OnStep when idle polling stops.
	m.view.Root().OnStepPending = m.onscreen
	m.view.Root().OnStep = func(app *fluidui.UI, w *fluidui.Widget) bool {
		motionDisabled := app.ReducedMotion && !reduced
		reduced = app.ReducedMotion
		if !m.onscreen() && !(motionDisabled && m.view.State().Animating) {
			return false
		}
		return step(app, w)
	}
}

func (m *galleryMap) onscreen() bool {
	if m.closed || !m.ui.Visible(m.view.Root().ID) {
		return false
	}
	bounds, _ := m.ui.Bounds(m.view.Root().ID)
	viewport := m.ui.Viewport
	if gallery, ok := m.ui.Bounds("gallery"); ok {
		viewport = gallery
	}
	return bounds.W > 0 && bounds.H > 0 && bounds.X < viewport.X+viewport.W && bounds.X+bounds.W > viewport.X && bounds.Y < viewport.Y+viewport.H && bounds.Y+bounds.H > viewport.Y
}

func (m *galleryMap) close() {
	m.closed = true
	m.cancel()
	m.view.Close()
}
