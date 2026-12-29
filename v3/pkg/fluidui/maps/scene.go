package maps

import (
	"math"
	"strings"
)

// MarkerKind selects the marker's visual treatment. The kind is presentation
// intent; native and HTML renderers choose the matching shape and colours.
type MarkerKind string

const (
	MarkerPin      MarkerKind = "pin"
	MarkerSelected MarkerKind = "selected"
	MarkerDot      MarkerKind = "dot"
)

// Marker is an application-owned point of interest.
type Marker struct {
	ID       string
	Position LatLng
	Label    string
	Kind     MarkerKind
}

// TilePlacement is one tile image positioned in screen coordinates. Repeated
// worlds at low zoom produce multiple placements for the same tile ID.
type TilePlacement struct {
	ID   TileID
	Rect Rect
	URL  string
}

// MarkerPlacement is a marker resolved to screen coordinates.
type MarkerPlacement struct {
	Marker  Marker
	Point   Point
	Visible bool
}

// Scene is the renderer-neutral description of one map frame. Both the native
// painter and the HTML serialiser consume the same placement list.
type Scene struct {
	Camera                Camera
	Tiles                 []TilePlacement
	Markers               []MarkerPlacement
	Attribution           string
	AttributionURL        string
	TileWidth, TileHeight float64
}

const maxSceneTiles = 512

// BuildScene resolves a camera, its markers and the visible slippy-map tiles.
// The returned camera has the source's tile size so screen and tile math agree.
func BuildScene(camera Camera, markers []Marker, source TileSource) Scene {
	source = source.Normalized()
	camera = camera.Normalized()
	camera.TileSize = float64(source.TileSize)
	tileZoom := source.TileZoom(camera.Zoom)
	scene := Scene{
		Camera: camera, Attribution: source.Attribution, AttributionURL: source.AttributionURL,
		TileWidth: camera.TileSize, TileHeight: camera.TileSize,
	}
	for _, marker := range markers {
		if !marker.Position.Valid() {
			continue
		}
		if marker.Kind == "" {
			marker.Kind = MarkerPin
		}
		point := camera.ScreenPoint(marker.Position)
		visible := point.X >= -32 && point.X < camera.Width+32 && point.Y >= -32 && point.Y < camera.Height+32
		scene.Markers = append(scene.Markers, MarkerPlacement{Marker: marker, Point: point, Visible: visible})
	}
	if camera.Width <= 0 || camera.Height <= 0 {
		return scene
	}
	tilePixels := float64(source.TileSize)
	scale := math.Pow(2, camera.Zoom-float64(tileZoom))
	center := Project(camera.Center, float64(tileZoom))
	left := center.X - camera.Width/(2*scale)
	top := center.Y - camera.Height/(2*scale)
	right := left + camera.Width/scale
	bottom := top + camera.Height/scale
	worldTiles := 1 << tileZoom
	xMin := int(math.Floor(left / tilePixels))
	xMax := int(math.Floor((right - 1e-9) / tilePixels))
	yMin := clamp(int(math.Floor(top/tilePixels)), 0, worldTiles-1)
	yMax := clamp(int(math.Floor((bottom-1e-9)/tilePixels)), 0, worldTiles-1)
	for y := yMin; y <= yMax; y++ {
		for x := xMin; x <= xMax; x++ {
			if len(scene.Tiles) >= maxSceneTiles {
				return scene
			}
			id := TileID{Z: tileZoom, X: NormalizeTileX(x, tileZoom), Y: y}
			scene.Tiles = append(scene.Tiles, TilePlacement{
				ID: id,
				Rect: Rect{
					X: (float64(x)*tilePixels - left) * scale,
					Y: (float64(y)*tilePixels - top) * scale,
					W: tilePixels * scale,
					H: tilePixels * scale,
				},
				URL: source.URL(id),
			})
		}
	}
	return scene
}

// TileIDs returns the unique tile identifiers in placement order. Renderers use
// it to request loads without requesting a repeated world tile twice.
func (s Scene) TileIDs() []TileID {
	seen := make(map[TileID]bool, len(s.Tiles))
	ids := make([]TileID, 0, len(s.Tiles))
	for _, tile := range s.Tiles {
		if seen[tile.ID] {
			continue
		}
		seen[tile.ID] = true
		ids = append(ids, tile.ID)
	}
	return ids
}

// MarkerAt returns the nearest marker within radius logical pixels. When two
// markers overlap, the last (topmost) placement wins.
func (s Scene) MarkerAt(point Point, radius float64) (MarkerPlacement, bool) {
	if radius < 0 {
		radius = 0
	}
	var found MarkerPlacement
	best := math.Inf(1)
	for i := len(s.Markers) - 1; i >= 0; i-- {
		marker := s.Markers[i]
		if !marker.Visible {
			continue
		}
		distance := math.Hypot(marker.Point.X-point.X, marker.Point.Y-point.Y)
		if distance <= radius && distance < best {
			found, best = marker, distance
		}
	}
	return found, !math.IsInf(best, 1)
}

// SelectedMarker returns the first marker whose ID matches, if any.
func (s Scene) SelectedMarker(id string) (MarkerPlacement, bool) {
	if id == "" {
		return MarkerPlacement{}, false
	}
	for _, marker := range s.Markers {
		if marker.Marker.ID == id {
			return marker, true
		}
	}
	return MarkerPlacement{}, false
}

// MarkerLabel returns the marker's label, falling back to its ID and then to
// the generic "Location" text. It is shared by native accessibility and HTML.
func (m Marker) DisplayLabel() string {
	if label := strings.TrimSpace(m.Label); label != "" {
		return label
	}
	if id := strings.TrimSpace(m.ID); id != "" {
		return id
	}
	return "Location"
}
