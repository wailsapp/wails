// Package maps provides renderer-neutral geographic maps: Web Mercator
// projection, slippy-map tiles, a camera/view transform, visible-tile scenes,
// OpenStreetMap tile loading, geocoding and a script-free HTML serializer.
//
// The package has no FluidUI, Wails or ASMR dependency, so one scene can be
// painted by the native FluidUI map widget and serialized for an HTML renderer.
// It is the map counterpart of animations: state and geometry are ordinary
// Go values, and presentation belongs to the host.
//
// Tile data is © OpenStreetMap contributors, available under the Open Database
// License (ODbL). Applications must keep the attribution visible and follow the
// OSM tile usage policy: identify the application with a User-Agent, cache
// tiles, and do not prefetch or mirror the tile service.
package maps

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	// TileSize is the conventional slippy-map raster size in logical pixels.
	TileSize = 256
	// MaxLatitude is the Web Mercator cutoff: the projection approaches
	// infinity at the poles, so maps stop at +/-85.05112878 degrees.
	MaxLatitude = 85.05112877980659
	// MaxTileZoom bounds tile coordinates. Extents beyond this are shown by
	// upscaling the closest available zoom level.
	MaxTileZoom = 22
)

// LatLng is a WGS84 latitude/longitude pair in degrees. Longitude may be any
// finite value; use Normalized or Clamped before display or storage.
type LatLng struct {
	Lat, Lng float64
}

// Valid reports whether both components are finite.
func (l LatLng) Valid() bool { return finite(l.Lat) && finite(l.Lng) }

// Normalized clamps latitude to the Web Mercator range and wraps longitude
// into [-180, 180). A non-finite point becomes (0, 0); use Valid first when the
// distinction matters.
func (l LatLng) Normalized() LatLng {
	if !l.Valid() {
		return LatLng{}
	}
	l.Lat = clampLat(l.Lat)
	l.Lng = NormalizeLng(l.Lng)
	return l
}

// Clamped is Normalized under a shorter, map-oriented name.
func (l LatLng) Clamped() LatLng { return l.Normalized() }

// String formats the point with five decimal places (about one metre).
func (l LatLng) String() string {
	return strconv.FormatFloat(l.Lat, 'f', 5, 64) + ", " + strconv.FormatFloat(l.Lng, 'f', 5, 64)
}

// Point is a position in projected world pixels or in screen pixels.
type Point struct {
	X, Y float64
}

// Rect is an axis-aligned rectangle. Zero width or height is empty.
type Rect struct {
	X, Y, W, H float64
}

// Right, Bottom and Empty report the far edges and emptiness of a rectangle.
func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }
func (r Rect) Empty() bool     { return !(r.W > 0 && r.H > 0) }

// Contains reports whether p lies inside the rectangle, including its top and
// left edges and excluding its bottom and right edges.
func (r Rect) Contains(p Point) bool {
	return p.X >= r.X && p.X < r.Right() && p.Y >= r.Y && p.Y < r.Bottom()
}

// Bounds is a geographic bounding box in degrees. East lower than West denotes
// a box crossing the antimeridian; WidthDegrees reports the shorter span.
type Bounds struct {
	South, West, North, East float64
}

// Valid reports whether the box has a northward and finite extent. Longitudes
// may cross the antimeridian, so East is not required to exceed West.
func (b Bounds) Valid() bool {
	return finite(b.South) && finite(b.West) && finite(b.North) && finite(b.East) &&
		b.North > b.South && b.North <= 90 && b.South >= -90
}

// WidthDegrees returns the shorter longitude span of the box.
func (b Bounds) WidthDegrees() float64 {
	if !finite(b.West) || !finite(b.East) {
		return 0
	}
	if b.East >= b.West {
		return b.East - b.West
	}
	return b.East + 360 - b.West
}

// HeightDegrees returns the latitude span of the box.
func (b Bounds) HeightDegrees() float64 { return b.North - b.South }

// Center returns the box's midpoint. Latitude is the arithmetic midpoint;
// callers that need a Mercator-centered view use Camera.FitBounds.
func (b Bounds) Center() LatLng {
	return LatLng{Lat: (b.South + b.North) / 2, Lng: NormalizeLng(b.West + b.WidthDegrees()/2)}
}

// Contains reports whether the point is inside the box, including crossing
// boxes whose East is less than their West.
func (b Bounds) Contains(p LatLng) bool {
	if !b.Valid() || !p.Valid() || p.Lat < b.South || p.Lat > b.North {
		return false
	}
	lng := NormalizeLng(p.Lng)
	west := NormalizeLng(b.West)
	east := NormalizeLng(b.East)
	if west <= east {
		return lng >= west && lng <= east
	}
	return lng >= west || lng <= east
}

// NormalizeLng wraps a longitude into [-180, 180).
func NormalizeLng(lng float64) float64 {
	if !finite(lng) {
		return 0
	}
	lng = math.Mod(lng+180, 360)
	if lng < 0 {
		lng += 360
	}
	return lng - 180
}

func clampLat(lat float64) float64 {
	return clamp(lat, -MaxLatitude, MaxLatitude)
}

// WorldSize is the width and height of the whole Web Mercator world in pixels
// at the given fractional zoom.
func WorldSize(zoom float64) float64 {
	if !finite(zoom) {
		return TileSize
	}
	zoom = clamp(zoom, 0, 30)
	return TileSize * math.Pow(2, zoom)
}

// ProjectWorld projects a point into the unit square: X increases eastward and
// Y increases southward, both in [0, 1]. It is the zoom-independent form used by
// fitting and tile math.
func ProjectWorld(l LatLng) Point {
	lat := clampLat(l.Lat)
	x := (NormalizeLng(l.Lng) + 180) / 360
	sin := math.Sin(lat * math.Pi / 180)
	y := .5 - math.Log((1+sin)/(1-sin))/(4*math.Pi)
	return Point{X: clamp(x, 0, 1), Y: clamp(y, 0, 1)}
}

// UnprojectWorld is the inverse of ProjectWorld. X values outside [0, 1] wrap
// by longitude, which lets callers pan across the antimeridian.
func UnprojectWorld(p Point) LatLng {
	n := math.Pi * (1 - 2*p.Y)
	lat := 180 / math.Pi * math.Atan(math.Sinh(n))
	return LatLng{Lat: clampLat(lat), Lng: NormalizeLng(p.X*360 - 180)}
}

// Project projects a point into world pixels at a fractional zoom.
func Project(l LatLng, zoom float64) Point {
	p := ProjectWorld(l)
	size := WorldSize(zoom)
	return Point{X: p.X * size, Y: p.Y * size}
}

// Unproject maps world pixels at a fractional zoom back to WGS84.
func Unproject(p Point, zoom float64) LatLng {
	size := WorldSize(zoom)
	if size == 0 {
		return LatLng{}
	}
	return UnprojectWorld(Point{X: p.X / size, Y: p.Y / size})
}

// TileID identifies one slippy-map tile. X is normalized to [0, 2^Z); Y is
// limited to the same range.
type TileID struct {
	Z, X, Y int
}

// Valid reports whether the tile coordinates exist at its zoom level.
func (t TileID) Valid() bool {
	if t.Z < 0 || t.Z > MaxTileZoom {
		return false
	}
	n := 1 << t.Z
	return t.X >= 0 && t.X < n && t.Y >= 0 && t.Y < n
}

// String formats the tile as z/x/y.
func (t TileID) String() string {
	return strconv.Itoa(t.Z) + "/" + strconv.Itoa(t.X) + "/" + strconv.Itoa(t.Y)
}

// NormalizeTileX wraps a tile column into the zoom level's valid range.
func NormalizeTileX(x, zoom int) int {
	if zoom < 0 || zoom > MaxTileZoom {
		return 0
	}
	n := 1 << zoom
	x %= n
	if x < 0 {
		x += n
	}
	return x
}

// TileForLatLng returns the tile containing a point at an integer zoom.
func TileForLatLng(l LatLng, zoom int) TileID {
	if zoom < 0 {
		zoom = 0
	}
	if zoom > MaxTileZoom {
		zoom = MaxTileZoom
	}
	n := 1 << zoom
	p := ProjectWorld(l)
	x := int(math.Floor(p.X * float64(n)))
	y := int(math.Floor(p.Y * float64(n)))
	x = clamp(x, 0, n-1)
	y = clamp(y, 0, n-1)
	return TileID{Z: zoom, X: x, Y: y}
}

// TileBounds returns the geographic box covered by a tile.
func TileBounds(t TileID) Bounds {
	if t.Z < 0 || t.Z > MaxTileZoom {
		return Bounds{}
	}
	n := float64(int(1) << t.Z)
	west := float64(t.X)/n*360 - 180
	east := float64(t.X+1)/n*360 - 180
	north := tileYToLat(float64(t.Y)/n, t.Z)
	south := tileYToLat(float64(t.Y+1)/n, t.Z)
	return Bounds{South: south, West: west, North: north, East: east}
}

func tileYToLat(y float64, zoom int) float64 {
	n := math.Pi * (1 - 2*y)
	return clampLat(180 / math.Pi * math.Atan(math.Sinh(n)))
}

func wrapWorldX(x, size float64) float64 {
	if size <= 0 {
		return x
	}
	x = math.Mod(x+size/2, size)
	if x < 0 {
		x += size
	}
	return x - size/2
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func clamp[T ~int | ~float64](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// ValidatePlace rejects values that cannot be rendered or searched safely.
func ValidatePlace(p Place) error {
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("place requires a name")
	}
	if !p.LatLng.Valid() || p.LatLng.Lat < -90 || p.LatLng.Lat > 90 {
		return fmt.Errorf("place %q has an invalid position", p.Name)
	}
	return nil
}
