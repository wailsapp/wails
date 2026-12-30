package main

import (
	"context"
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

func testApp(t *testing.T) *app {
	t.Helper()
	a, err := newApp(appOptions{
		Offline: true,
		TileProvider: geomap.TileProviderFunc(func(_ context.Context, id geomap.TileID) (image.Image, error) {
			return syntheticTile(id), nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.close)
	if err := a.ui.Layout(fluidui.Rect{W: windowWidth, H: windowHeight}); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestCityAutocompleteAndEnterFliesToTokyo(t *testing.T) {
	a := testApp(t)
	if !a.ui.FocusWidget("city-search::input") {
		t.Fatal("could not focus the city search input")
	}
	a.ui.TextInput("Tok")
	state, err := a.ui.ComboboxState("city-search")
	if err != nil {
		t.Fatal(err)
	}
	if !state.Open || len(state.VisibleValues) == 0 {
		t.Fatalf("autocomplete did not open: %+v", state)
	}
	if state.VisibleValues[0] != "city:tokyo:jp" {
		t.Fatalf("first suggestion = %q", state.VisibleValues[0])
	}
	if state.Highlighted != "city:tokyo:jp" {
		t.Fatalf("auto-highlight = %q", state.Highlighted)
	}

	a.ui.KeyDown(fluidui.KeyEnter, false)
	if a.infoName == nil || a.infoName.Text != "Tokyo" {
		t.Fatalf("selection info = %q", a.infoName.Text)
	}
	state2 := a.mapView.State()
	if state2.Center.Lat < 35 || state2.Center.Lat > 36 {
		t.Fatalf("map center latitude = %g", state2.Center.Lat)
	}
	if state2.Center.Lng < 138 || state2.Center.Lng > 141 {
		t.Fatalf("map center longitude = %g", state2.Center.Lng)
	}
	if state2.Markers != 1 {
		t.Fatalf("markers = %d", state2.Markers)
	}
	if state2.Animating {
		t.Fatal("headless fly-to should be instant")
	}
}

func TestQuickPickAndSearchState(t *testing.T) {
	a := testApp(t)
	a.selectByName("Paris")
	if a.infoName.Text != "Paris" || a.place.CountryCode != "FR" {
		t.Fatalf("quick pick = %q %q", a.infoName.Text, a.place.CountryCode)
	}
	if !a.ui.FocusWidget("city-search::input") {
		t.Fatal("could not focus the city search input")
	}
	a.ui.TextInput("No such city")
	state, _ := a.ui.ComboboxState("city-search")
	if len(state.VisibleValues) != 0 {
		t.Fatalf("unexpected suggestions for nonsense: %+v", state.VisibleValues)
	}
	a.goToFirstMatch()
	if a.searchState == nil || a.searchState.Text == "" {
		t.Fatal("search state is empty")
	}
}

func TestMapAppLayoutAtMinimumSize(t *testing.T) {
	a := testApp(t)
	if err := a.ui.Layout(fluidui.Rect{W: 980, H: 700}); err != nil {
		t.Fatal(err)
	}
	mapRoot, ok := a.ui.Lookup("map")
	if !ok || mapRoot.Bounds.W <= 0 || mapRoot.Bounds.H <= 0 {
		t.Fatalf("map bounds = %+v", mapRoot.Bounds)
	}
	sidebar, ok := a.ui.Lookup("sidebar")
	if !ok || sidebar.Bounds.W != 300 {
		t.Fatalf("sidebar bounds = %+v", sidebar.Bounds)
	}
}
