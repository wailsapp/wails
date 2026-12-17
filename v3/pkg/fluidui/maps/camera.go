package maps

import (
	"math"
	"strconv"
)

// Camera is an immutable view over the Web Mercator world. Center is the
// geographic point at the middle of WidthxHeight logical pixels. Zoom follows
// the slippy-map convention: zoom 0 fits the world into one 256px tile.
//
// Methods return copies. Normalized applies defaults and clamps every field, so
// a zero Camera is still safe to use.
type Camera struct {
	Center           LatLng
	Zoom             float64
	Width, Height    float64
	MinZoom, MaxZoom float64
	TileSize         float64
}

// DefaultCamera returns a world view suitable for an empty map.
func DefaultCamera() Camera {
	return Camera{
		Center: LatLng{Lat: 20, Lng: 0}, Zoom: 2,
		Width: 960, Height: 600, MinZoom: 1, MaxZoom: 19,
		TileSize: TileSize,
	}
}

// Normalized returns a copy with finite bounds, default zoom limits, a clamped
// centre and a valid tile size. A zero value is a valid zoom-0 world view; the
// native and HTML hosts choose their own starting camera.
func (c Camera) Normalized() Camera {
	if !finite(c.Zoom) {
		c.Zoom = 0
	}
	if !c.Center.Valid() {
		c.Center = LatLng{}
	}
	c.Center = c.Center.Normalized()
	if !finite(c.Width) || c.Width < 0 {
		c.Width = 0
	}
	if !finite(c.Height) || c.Height < 0 {
		c.Height = 0
	}
	if !finite(c.MinZoom) || c.MinZoom < 0 {
		c.MinZoom = 0
	}
	if c.MinZoom > MaxTileZoom {
		c.MinZoom = MaxTileZoom
	}
	if !finite(c.MaxZoom) || c.MaxZoom < c.MinZoom {
		c.MaxZoom = 19
	}
	if c.MaxZoom > 24 {
		c.MaxZoom = 24
	}
	if c.MaxZoom < c.MinZoom {
		c.MaxZoom = c.MinZoom
	}
	c.Zoom = clamp(c.Zoom, c.MinZoom, c.MaxZoom)
	if !finite(c.TileSize) || c.TileSize <= 0 {
		c.TileSize = TileSize
	}
	c.TileSize = clamp(c.TileSize, 64, 1024)
	return c
}

// WorldSize returns the projected world width in pixels at the camera's zoom.
func (c Camera) WorldSize() float64 {
	c = c.Normalized()
	return c.TileSize * math.Pow(2, c.Zoom)
}

// TileZoom returns the integer tile level that supplies the current view.
func (c Camera) TileZoom() int {
	c = c.Normalized()
	return clamp(int(math.Floor(c.Zoom+1e-9)), 0, MaxTileZoom)
}

// ScreenPoint maps a geographic point into the camera's screen rectangle.
// Longitude differences take the shorter path across the antimeridian.
func (c Camera) ScreenPoint(p LatLng) Point {
	c = c.Normalized()
	size := c.TileSize * math.Pow(2, c.Zoom)
	center := Project(c.Center, c.Zoom)
	projected := Project(p, c.Zoom)
	return Point{
		X: c.Width/2 + wrapWorldX(projected.X-center.X, size),
		Y: c.Height/2 + projected.Y - center.Y,
	}
}

// LocationAt maps a screen point back to WGS84. Points outside the viewport are
// allowed; latitude is clamped to the Web Mercator range.
func (c Camera) LocationAt(p Point) LatLng {
	c = c.Normalized()
	center := Project(c.Center, c.Zoom)
	return Unproject(Point{
		X: center.X + p.X - c.Width/2,
		Y: center.Y + p.Y - c.Height/2,
	}, c.Zoom).Normalized()
}

// PanBy moves the map by a screen-space delta. A positive dx moves the content
// right, so the centre moves west.
func (c Camera) PanBy(dx, dy float64) Camera {
	c = c.Normalized()
	if !finite(dx) || !finite(dy) {
		return c
	}
	center := Project(c.Center, c.Zoom)
	center.X -= dx
	center.Y -= dy
	c.Center = Unproject(center, c.Zoom).Normalized()
	return c
}

// SetZoomAt sets a clamped zoom while keeping the geographic point under at
// fixed on screen. This is the cursor-anchored wheel and pinch behaviour.
func (c Camera) SetZoomAt(zoom float64, at Point) Camera {
	c = c.Normalized()
	if !finite(zoom) {
		return c
	}
	anchor := c.LocationAt(at)
	c.Zoom = clamp(zoom, c.MinZoom, c.MaxZoom)
	screen := c.ScreenPoint(anchor)
	center := Project(c.Center, c.Zoom)
	center.X += screen.X - at.X
	center.Y += screen.Y - at.Y
	c.Center = Unproject(center, c.Zoom).Normalized()
	return c
}

// ZoomByAt multiplies the zoom around a screen anchor.
func (c Camera) ZoomByAt(factor float64, at Point) Camera {
	c = c.Normalized()
	if !finite(factor) || factor <= 0 {
		return c
	}
	return c.SetZoomAt(c.Zoom+math.Log2(factor), at)
}

// CenterOn returns a copy centred on the supplied point.
func (c Camera) CenterOn(p LatLng) Camera {
	c = c.Normalized()
	c.Center = p.Normalized()
	return c
}

// FitBounds returns a camera showing the whole box with a fractional padding.
// Padding is clamped to [0, .45]. Invalid bounds leave the camera unchanged.
// A degenerate box fits at the camera's maximum zoom.
func (c Camera) FitBounds(b Bounds, padding float64) Camera {
	c = c.Normalized()
	if !b.Valid() {
		return c
	}
	if !finite(padding) || padding < 0 {
		padding = 0
	}
	padding = clamp(padding, 0, .45)
	west := ProjectWorld(LatLng{Lat: b.South, Lng: b.West})
	east := ProjectWorld(LatLng{Lat: b.South, Lng: b.East})
	north := ProjectWorld(LatLng{Lat: b.North, Lng: b.West})
	south := ProjectWorld(LatLng{Lat: b.South, Lng: b.West})
	eastX := east.X
	if b.East < b.West {
		eastX += 1 // the box crosses the antimeridian
	}
	spanX := math.Abs(eastX - west.X)
	spanY := math.Abs(south.Y - north.Y)
	availableW := c.Width * (1 - 2*padding)
	availableH := c.Height * (1 - 2*padding)
	zoom := c.MaxZoom
	if spanX > 1e-12 && availableW > 0 {
		zoom = math.Min(zoom, math.Log2(availableW/(spanX*c.TileSize)))
	}
	if spanY > 1e-12 && availableH > 0 {
		zoom = math.Min(zoom, math.Log2(availableH/(spanY*c.TileSize)))
	}
	c.Zoom = clamp(zoom, c.MinZoom, c.MaxZoom)
	c.Center = UnprojectWorld(Point{
		X: (west.X + eastX) / 2,
		Y: (north.Y + south.Y) / 2,
	}).Normalized()
	return c
}

// ViewBounds returns the geographic box currently visible. The box may cross
// the antimeridian, in which case East is less than West.
func (c Camera) ViewBounds() Bounds {
	c = c.Normalized()
	center := Project(c.Center, c.Zoom)
	north := Unproject(Point{X: center.X, Y: center.Y - c.Height/2}, c.Zoom)
	south := Unproject(Point{X: center.X, Y: center.Y + c.Height/2}, c.Zoom)
	west := Unproject(Point{X: center.X - c.Width/2, Y: center.Y}, c.Zoom)
	east := Unproject(Point{X: center.X + c.Width/2, Y: center.Y}, c.Zoom)
	return Bounds{South: south.Lat, West: west.Lng, North: north.Lat, East: east.Lng}
}

// CameraForPlace frames a place in a viewport. A valid place bounding box is
// fitted with padding; otherwise a kind-specific default zoom is used. The
// result is capped so a small administrative boundary does not fill the screen
// with one street block.
func CameraForPlace(p Place, width, height float64) Camera {
	c := Camera{
		Center: p.LatLng.Normalized(), Zoom: p.Zoom(),
		Width: width, Height: height, MinZoom: 1, MaxZoom: 19, TileSize: TileSize,
	}
	if p.Bounds.Valid() && p.Bounds.WidthDegrees() > 0 && p.Bounds.HeightDegrees() > 0 {
		c = c.FitBounds(p.Bounds, .16)
		if c.Zoom > 14 {
			c.Zoom = 14
		}
	}
	return c.Normalized()
}

// CameraTween interpolates between two camera positions. Center interpolation
// follows the shorter longitude path; callers supply an easing function for the
// progress value. A nil or nonpositive duration should be treated as instant by
// the host.
type CameraTween struct {
	From, To Camera
	Duration float64
}

// NewCameraTween creates a normalised tween. Nonpositive durations are stored
// as zero; At clamps progress to 1.
func NewCameraTween(from, to Camera, duration float64) CameraTween {
	if !finite(duration) || duration < 0 {
		duration = 0
	}
	return CameraTween{From: from.Normalized(), To: to.Normalized(), Duration: duration}
}

// At samples the tween at a linear progress value. The viewport size and limits
// come from the target camera.
func (t CameraTween) At(progress float64) Camera {
	if !finite(progress) {
		progress = 0
	}
	progress = clamp(progress, 0, 1)
	if progress >= 1 {
		return t.To
	}
	from, to := ProjectWorld(t.From.Center), ProjectWorld(t.To.Center)
	dx := to.X - from.X
	if dx > .5 {
		dx -= 1
	} else if dx < -.5 {
		dx += 1
	}
	return Camera{
		Center: UnprojectWorld(Point{
			X: from.X + dx*progress,
			Y: from.Y + (to.Y-from.Y)*progress,
		}).Normalized(),
		Zoom:  t.From.Zoom + (t.To.Zoom-t.From.Zoom)*progress,
		Width: maxFloat(t.From.Width, t.To.Width), Height: maxFloat(t.From.Height, t.To.Height),
		MinZoom: t.To.MinZoom, MaxZoom: t.To.MaxZoom, TileSize: t.To.TileSize,
	}.Normalized()
}

// String reports the centre and zoom for diagnostics and accessible summaries.
func (c Camera) String() string {
	c = c.Normalized()
	return "center " + c.Center.String() + ", zoom " + strconv.FormatFloat(c.Zoom, 'f', 2, 64)
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
