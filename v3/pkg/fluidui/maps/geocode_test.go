package maps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPhotonGeocoderParsesFeatures(t *testing.T) {
	var query, limit, userAgent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query, limit = r.URL.Query().Get("q"), r.URL.Query().Get("limit")
		userAgent = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"type":"FeatureCollection",
			"features":[
				{"type":"Feature",
				 "properties":{"osm_type":"R","osm_id":71525,"type":"city","name":"Paris",
					"state":"Île-de-France","country":"France","countrycode":"fr",
					"extent":[2.224122,48.902156,2.4697602,48.8155755]},
				 "geometry":{"type":"Point","coordinates":[2.3483915,48.8534951]}},
				{"type":"Feature",
				 "properties":{"osm_type":"N","osm_id":123,"type":"house","name":"",
					"street":"Rue de Rivoli","housenumber":"10","city":"Paris",
					"country":"France","countrycode":"FR"},
				 "geometry":{"type":"Point","coordinates":[2.3401,48.8606]}},
				{"type":"Feature",
				 "properties":{"osm_type":"R","osm_id":71525,"type":"city","name":"Paris duplicate",
					"country":"France","countrycode":"FR"},
				 "geometry":{"type":"Point","coordinates":[2.3483915,48.8534951]}},
				{"type":"Feature",
				 "properties":{"type":"city","name":"Broken"},
				 "geometry":{"type":"Point","coordinates":["x",2]}}
			]
		}`))
	}))
	defer server.Close()
	geocoder := NewPhotonGeocoder(PhotonOptions{
		Endpoint: server.URL + "/api/", Language: "en",
		HTTPClient: server.Client(), UserAgent: "FluidUIMapTest/1.0",
	})
	places, err := geocoder.Suggest(context.Background(), "paris", 5)
	if err != nil {
		t.Fatal(err)
	}
	if query != "paris" || limit != "5" || userAgent != "FluidUIMapTest/1.0" {
		t.Fatalf("request mismatch q=%q limit=%q ua=%q", query, limit, userAgent)
	}
	if len(places) != 2 {
		t.Fatalf("places = %d (%+v)", len(places), places)
	}
	paris := places[0]
	if paris.Name != "Paris" || paris.CountryCode != "FR" || paris.Type != "city" {
		t.Fatalf("paris = %+v", paris)
	}
	if paris.Label != "Paris, Île-de-France, France" {
		t.Fatalf("label = %q", paris.Label)
	}
	if !paris.Bounds.Valid() || paris.Bounds.South != 48.8155755 || paris.Bounds.West != 2.224122 {
		t.Fatalf("bounds = %+v", paris.Bounds)
	}
	if paris.ID != "osm:R/71525" {
		t.Fatalf("id = %q", paris.ID)
	}
	address := places[1]
	if address.Name != "Rue de Rivoli" || address.Label == "" {
		t.Fatalf("address = %+v", address)
	}
}

func TestPhotonGeocoderErrorsAndEmptyQuery(t *testing.T) {
	geocoder := NewPhotonGeocoder(PhotonOptions{Endpoint: "https://example.invalid/api", HTTPClient: &http.Client{}})
	places, err := geocoder.Suggest(context.Background(), "   ", 4)
	if err != nil || len(places) != 0 {
		t.Fatalf("empty query = %v, %v", places, err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusTooManyRequests)
	}))
	defer server.Close()
	geocoder = NewPhotonGeocoder(PhotonOptions{Endpoint: server.URL, HTTPClient: server.Client()})
	if _, err := geocoder.Suggest(context.Background(), "x", 4); err == nil {
		t.Fatal("status error was not reported")
	}
}

func TestStaticCityIndex(t *testing.T) {
	index := NewCityIndex(BuiltinCities())
	if index.Len() < 100 {
		t.Fatalf("builtin city count = %d", index.Len())
	}
	seen := make(map[string]bool)
	for _, place := range index.Places() {
		if seen[place.ID] {
			t.Fatalf("duplicate city id %q", place.ID)
		}
		seen[place.ID] = true
		if err := ValidatePlace(place); err != nil {
			t.Fatalf("invalid city %q: %v", place.Name, err)
		}
	}
	tokyo := index.Matches("tok", 3)
	if len(tokyo) == 0 || tokyo[0].Name != "Tokyo" {
		t.Fatalf("tokyo suggestion = %+v", tokyo)
	}
	sao := index.Matches("sao paulo", 3)
	if len(sao) == 0 || sao[0].Name != "São Paulo" {
		t.Fatalf("accent-insensitive suggestion = %+v", sao)
	}
	zurich := index.Matches("zurich", 3)
	if len(zurich) == 0 || zurich[0].CountryCode != "CH" {
		t.Fatalf("zurich suggestion = %+v", zurich)
	}
	newCities := index.Matches("new", 10)
	foundNewYork := false
	for _, place := range newCities {
		if place.Name == "New York" {
			foundNewYork = true
		}
	}
	if !foundNewYork {
		t.Fatalf("new york missing from %+v", newCities)
	}
	if places := index.Matches("", 3); len(places) != 0 {
		t.Fatalf("empty query returned %+v", places)
	}
	place, ok := index.Lookup("city:tokyo:jp")
	if !ok || place.Name != "Tokyo" {
		t.Fatalf("lookup = %+v, %t", place, ok)
	}
	if !strings.Contains(place.Label, "Japan") {
		t.Fatalf("label = %q", place.Label)
	}
}

func TestMergePlaces(t *testing.T) {
	local := []Place{
		{ID: "a", Name: "Paris", Label: "Paris, France", LatLng: LatLng{48.85, 2.35}},
		{ID: "b", Name: "Paris", Label: "Paris, Texas", LatLng: LatLng{33.66, -95.55}},
	}
	remote := []Place{
		{ID: "a", Name: "Paris remote", Label: "Paris, France", LatLng: LatLng{48.85, 2.35}},
		{ID: "c", Name: "Parma", Label: "Parma, Italy", LatLng: LatLng{44.8, 10.33}},
	}
	merged := MergePlaces(local, remote)
	if len(merged) != 3 {
		t.Fatalf("merged = %+v", merged)
	}
	if merged[0].ID != "a" || merged[1].ID != "b" || merged[2].ID != "c" {
		t.Fatalf("order = %+v", merged)
	}
}

func TestPlaceZoomAndLabelFallbacks(t *testing.T) {
	cases := []struct {
		kind string
		zoom float64
	}{
		{"country", 4}, {"city", 11}, {"town", 12}, {"street", 15}, {"house", 17}, {"unknown", 12},
	}
	for _, c := range cases {
		place := Place{Type: c.kind, Importance: .2}
		if got := place.Zoom(); got != c.zoom {
			t.Fatalf("%s zoom = %g", c.kind, got)
		}
	}
	if got := (Place{Name: "Paris"}).DisplayLabel(); got != "Paris" {
		t.Fatalf("label = %q", got)
	}
	if got := (Place{LatLng: LatLng{1, 2}}).DisplayLabel(); got == "" {
		t.Fatal("empty display label")
	}
}
