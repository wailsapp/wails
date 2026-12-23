package maps

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Place is a geocoded location. Label is a display string; Name is the short
// name used for matching and markers. Bounds is optional and zero when the
// provider does not supply an extent.
type Place struct {
	ID          string
	Name        string
	Label       string
	LatLng      LatLng
	Bounds      Bounds
	Type        string
	Country     string
	CountryCode string
	Region      string
	Importance  float64
}

// Valid reports whether the place has a usable name and position.
func (p Place) Valid() bool { return ValidatePlace(p) == nil }

// Zoom returns a sensible fallback zoom for the place's kind. Bounds, when
// present, are fitted instead by CameraForPlace.
func (p Place) Zoom() float64 {
	switch strings.ToLower(strings.TrimSpace(p.Type)) {
	case "country", "country_code", "country code":
		return 4
	case "state", "region", "province", "administrative":
		return 6.5
	case "county":
		return 8
	case "city":
		return 11
	case "town", "municipality":
		return 12
	case "village", "borough", "suburb", "district", "locality", "neighbourhood", "neighborhood":
		return 13
	case "street", "road", "highway", "footway", "path":
		return 15
	case "house", "house_number", "building", "address", "amenity", "poi":
		return 17
	}
	if p.Importance >= .8 {
		return 11
	}
	return 12
}

// DisplayLabel returns Label, falling back to Name and then the position.
func (p Place) DisplayLabel() string {
	if label := strings.TrimSpace(p.Label); label != "" {
		return label
	}
	if name := strings.TrimSpace(p.Name); name != "" {
		return name
	}
	return p.LatLng.String()
}

// Geocoder resolves free text into places. Suggestions must preserve the
// provider's relevance order and be safe for autocomplete: callers debounce,
// cache and identify their application.
type Geocoder interface {
	Suggest(ctx context.Context, query string, limit int) ([]Place, error)
}

// PhotonOptions configures the Photon geocoder. Photon (photon.komoot.io) is an
// OpenStreetMap-based search service with an autocomplete-friendly API. Public
// instances have fair-use limits; production applications should host or
// licence a suitable endpoint.
type PhotonOptions struct {
	Endpoint   string
	Language   string
	HTTPClient *http.Client
	UserAgent  string
}

// PhotonGeocoder queries a Photon-compatible GeoJSON endpoint.
type PhotonGeocoder struct {
	endpoint  string
	language  string
	client    *http.Client
	userAgent string
}

// NewPhotonGeocoder creates a Photon geocoder. Empty options select the public
// Photon endpoint, English labels and the default FluidUI User-Agent.
func NewPhotonGeocoder(options PhotonOptions) *PhotonGeocoder {
	endpoint := strings.TrimSpace(options.Endpoint)
	if endpoint == "" {
		endpoint = "https://photon.komoot.io/api/"
	}
	language := strings.TrimSpace(options.Language)
	if language == "" {
		language = "en"
	}
	userAgent := strings.TrimSpace(options.UserAgent)
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}
	client := options.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 12 * time.Second}
	}
	return &PhotonGeocoder{endpoint: endpoint, language: language, client: client, userAgent: userAgent}
}

const maxGeocodeBytes = 2 << 20

type photonResponse struct {
	Features []photonFeature `json:"features"`
}

type photonFeature struct {
	Properties photonProperties `json:"properties"`
	Geometry   struct {
		Type        string `json:"type"`
		Coordinates []any  `json:"coordinates"`
	} `json:"geometry"`
}

type photonProperties struct {
	OSMType     string      `json:"osm_type"`
	OSMID       json.Number `json:"osm_id"`
	Type        string      `json:"type"`
	OSMKey      string      `json:"osm_key"`
	OSMValue    string      `json:"osm_value"`
	Name        string      `json:"name"`
	City        string      `json:"city"`
	District    string      `json:"district"`
	County      string      `json:"county"`
	State       string      `json:"state"`
	Country     string      `json:"country"`
	CountryCode string      `json:"countrycode"`
	Street      string      `json:"street"`
	HouseNumber string      `json:"housenumber"`
	Extent      []float64   `json:"extent"`
}

// Suggest queries Photon. The returned places are de-duplicated and limited.
func (g *PhotonGeocoder) Suggest(ctx context.Context, query string, limit int) ([]Place, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}
	limit = min(limit, 20)
	endpoint, err := url.Parse(g.endpoint)
	if err != nil {
		return nil, fmt.Errorf("parse photon endpoint: %w", err)
	}
	values := endpoint.Query()
	values.Set("q", query)
	values.Set("limit", strconv.Itoa(limit))
	if g.language != "" {
		values.Set("lang", g.language)
	}
	endpoint.RawQuery = values.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", g.userAgent)
	request.Header.Set("Accept", "application/json")
	response, err := g.client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return nil, fmt.Errorf("photon returned %s", response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxGeocodeBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxGeocodeBytes {
		return nil, fmt.Errorf("photon response is too large")
	}
	var parsed photonResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, fmt.Errorf("decode photon response: %w", err)
	}
	places := make([]Place, 0, limit)
	seen := make(map[string]bool, limit)
	for _, feature := range parsed.Features {
		if len(feature.Geometry.Coordinates) < 2 {
			continue
		}
		lng, lngOK := coordinate(feature.Geometry.Coordinates[0])
		lat, latOK := coordinate(feature.Geometry.Coordinates[1])
		if !lngOK || !latOK || !finite(lng) || !finite(lat) || lat < -90 || lat > 90 {
			continue
		}
		properties := feature.Properties
		name := strings.TrimSpace(properties.Name)
		if name == "" {
			name = strings.TrimSpace(properties.Street)
		}
		if name == "" {
			name = strings.TrimSpace(properties.City)
		}
		if name == "" {
			continue
		}
		kind := strings.TrimSpace(properties.Type)
		if kind == "" {
			kind = strings.TrimSpace(properties.OSMValue)
		}
		place := Place{
			Name: name, LatLng: LatLng{Lat: lat, Lng: lng}.Normalized(),
			Type: kind, Country: strings.TrimSpace(properties.Country), Region: strings.TrimSpace(properties.State),
			CountryCode: strings.ToUpper(strings.TrimSpace(properties.CountryCode)),
		}
		place.ID = placeID(properties, name, place.LatLng)
		if len(properties.Extent) == 4 {
			west, north, east, south := properties.Extent[0], properties.Extent[1], properties.Extent[2], properties.Extent[3]
			bounds := Bounds{South: south, West: west, North: north, East: east}
			if bounds.Valid() {
				place.Bounds = bounds
			}
		}
		place.Label = placeLabel(name, properties.City, properties.District, properties.State, properties.Country)
		place.Importance = placeImportance(kind)
		key := place.ID
		if key == "" {
			key = strings.ToLower(place.Label) + "|" + strconv.FormatFloat(lat, 'f', 4, 64) + "," + strconv.FormatFloat(lng, 'f', 4, 64)
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		places = append(places, place)
		if len(places) >= limit {
			break
		}
	}
	return places, nil
}

func coordinate(value any) (float64, bool) {
	switch number := value.(type) {
	case float64:
		return number, true
	case json.Number:
		parsed, err := number.Float64()
		return parsed, err == nil
	}
	return 0, false
}

func placeID(properties photonProperties, name string, point LatLng) string {
	if id := strings.TrimSpace(properties.OSMID.String()); id != "" {
		kind := strings.TrimSpace(properties.OSMType)
		if kind != "" {
			return "osm:" + kind + "/" + id
		}
		return "osm:" + id
	}
	return "geocode:" + slug(name) + "@" + strconv.FormatFloat(point.Lat, 'f', 4, 64) + "," + strconv.FormatFloat(point.Lng, 'f', 4, 64)
}

func placeLabel(name, city, district, region, country string) string {
	parts := []string{name}
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		for _, part := range parts {
			if strings.EqualFold(part, value) {
				return
			}
		}
		parts = append(parts, value)
	}
	add(city)
	add(district)
	add(region)
	add(country)
	return strings.Join(parts, ", ")
}

func placeImportance(kind string) float64 {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "country":
		return 1
	case "state", "region":
		return .9
	case "city":
		return .8
	case "town":
		return .65
	case "village", "district", "suburb":
		return .5
	case "street", "road":
		return .3
	}
	return .2
}

// CityIndex is an in-memory, accent-insensitive autocomplete index. It powers
// instant local suggestions and the bundled offline city list; the interface is
// deliberately the same as a network geocoder.
type CityIndex struct {
	places []Place
	search []cityEntry
	byID   map[string]Place
}

type cityEntry struct {
	name, label, country, region string
}

// NewCityIndex validates and copies places, dropping duplicates by ID. Invalid
// places and empty IDs are ignored.
func NewCityIndex(places []Place) *CityIndex {
	index := &CityIndex{byID: make(map[string]Place, len(places))}
	for _, place := range places {
		if err := ValidatePlace(place); err != nil || strings.TrimSpace(place.ID) == "" {
			continue
		}
		if _, exists := index.byID[place.ID]; exists {
			continue
		}
		place.LatLng = place.LatLng.Normalized()
		if place.Label == "" {
			place.Label = placeLabel(place.Name, "", "", place.Region, place.Country)
		}
		index.places = append(index.places, place)
		index.byID[place.ID] = place
		index.search = append(index.search, cityEntry{
			name: fold(place.Name), label: fold(place.Label),
			country: fold(place.Country), region: fold(place.Region),
		})
	}
	return index
}

// Len reports the number of indexed places.
func (c *CityIndex) Len() int {
	if c == nil {
		return 0
	}
	return len(c.places)
}

// Places returns a copy of the indexed places in their supplied order.
func (c *CityIndex) Places() []Place {
	if c == nil {
		return nil
	}
	return append([]Place(nil), c.places...)
}

// Lookup returns a place by ID.
func (c *CityIndex) Lookup(id string) (Place, bool) {
	if c == nil {
		return Place{}, false
	}
	place, ok := c.byID[id]
	return place, ok
}

// Matches returns local autocomplete results, ranked by an exact name, name
// prefix, label prefix, substring, then region/country match. Ties prefer the
// provider importance and then the shorter name.
func (c *CityIndex) Matches(query string, limit int) []Place {
	query = fold(query)
	if c == nil || query == "" {
		return nil
	}
	if limit <= 0 {
		limit = 8
	}
	type scored struct {
		place Place
		score int
	}
	matches := make([]scored, 0, limit*2)
	for index, entry := range c.search {
		score := cityScore(query, entry)
		if score < 0 {
			continue
		}
		matches = append(matches, scored{place: c.places[index], score: score})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score < matches[j].score
		}
		if matches[i].place.Importance != matches[j].place.Importance {
			return matches[i].place.Importance > matches[j].place.Importance
		}
		if len(matches[i].place.Name) != len(matches[j].place.Name) {
			return len(matches[i].place.Name) < len(matches[j].place.Name)
		}
		return matches[i].place.Name < matches[j].place.Name
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	result := make([]Place, len(matches))
	for i, match := range matches {
		result[i] = match.place
	}
	return result
}

// Suggest implements Geocoder using the local index.
func (c *CityIndex) Suggest(_ context.Context, query string, limit int) ([]Place, error) {
	return c.Matches(query, limit), nil
}

func cityScore(query string, entry cityEntry) int {
	switch {
	case entry.name == query:
		return 0
	case strings.HasPrefix(entry.name, query):
		return 1
	case hasWordPrefix(entry.name, query):
		return 2
	case strings.HasPrefix(entry.label, query):
		return 3
	case strings.Contains(entry.name, query):
		return 4
	case strings.Contains(entry.label, query):
		return 5
	case strings.Contains(entry.region, query):
		return 6
	case strings.Contains(entry.country, query):
		return 7
	}
	return -1
}

func hasWordPrefix(value, query string) bool {
	for _, word := range strings.Fields(value) {
		if strings.HasPrefix(word, query) {
			return true
		}
	}
	return false
}

// MergePlaces combines result lists in order, removing duplicates by ID and by
// normalised label. It is how instant local suggestions are merged with a live
// geocoder without moving local matches down.
func MergePlaces(groups ...[]Place) []Place {
	var merged []Place
	ids := make(map[string]bool)
	labels := make(map[string]bool)
	for _, group := range groups {
		for _, place := range group {
			if !place.Valid() {
				continue
			}
			id := place.ID
			if id == "" {
				id = slug(place.Name) + "@" + place.LatLng.String()
			}
			label := fold(place.DisplayLabel())
			if ids[id] || labels[label] {
				continue
			}
			ids[id], labels[label] = true, true
			merged = append(merged, place)
		}
	}
	return merged
}

func slug(value string) string {
	value = fold(value)
	var builder strings.Builder
	dash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			builder.WriteRune(r)
			dash = false
		default:
			if !dash && builder.Len() > 0 {
				builder.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(builder.String(), "-")
}

var foldReplacer = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "ā", "a", "ă", "a", "ą", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "ē", "e", "ė", "e", "ę", "e", "ě", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i", "ī", "i", "į", "i", "ı", "i",
	"ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o", "ō", "o", "ő", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ū", "u", "ů", "u", "ű", "u", "ų", "u",
	"ç", "c", "ć", "c", "č", "c", "ĉ", "c", "ċ", "c",
	"ñ", "n", "ń", "n", "ň", "n",
	"š", "s", "ś", "s", "ş", "s", "ș", "s",
	"ž", "z", "ź", "z", "ż", "z",
	"ý", "y", "ÿ", "y", "ğ", "g", "ĝ", "g", "ġ", "g",
	"ř", "r", "ŕ", "r", "ľ", "l", "ł", "l", "ĺ", "l",
	"ť", "t", "ţ", "t", "ț", "t", "ď", "d", "đ", "d",
	"ß", "ss", "æ", "ae", "œ", "oe", "þ", "th", "ð", "d",
)

func fold(value string) string {
	return strings.Join(strings.Fields(foldReplacer.Replace(strings.ToLower(strings.TrimSpace(value)))), " ")
}
