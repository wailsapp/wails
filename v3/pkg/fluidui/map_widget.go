package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

// MapKind is a retained OpenStreetMap raster view. The widget pan/wheel/key
// zooms around the cursor, animates fly-to moves, fetches and caches tiles
// through shared/maps, and paints markers and attribution on the GPU canvas.
const MapKind Kind = "map"

const (
	mapDefaultMinZoom     = 1.0
	mapDefaultMaxZoom     = 19.0
	mapDefaultTileSize    = 256.0
	mapControlSize        = 26.0
	mapControlGap         = 4.0
	mapControlMargin      = 12.0
	mapMarkerHitRadius    = 14.0
	mapDoubleClickWindow  = 350 * time.Millisecond
	mapDoubleClickSlop    = 8.0
	mapDefaultFlyDuration = 750 * time.Millisecond
	mapDefaultLoaderTiles = 384
)

// MapInteraction enables the map's gestures. Edit a copy of
// DefaultMapInteraction; a nil Interaction keeps the defaults.
type MapInteraction struct {
	PanOnDrag         bool
	ZoomOnScroll      bool
	ZoomOnDoubleClick bool
	ZoomOnKeys        bool
	KeyboardPanPixels float64
}

// DefaultMapInteraction is the expected desktop map behaviour.
func DefaultMapInteraction() MapInteraction {
	return MapInteraction{
		PanOnDrag: true, ZoomOnScroll: true, ZoomOnDoubleClick: true, ZoomOnKeys: true,
		KeyboardPanPixels: 64,
	}
}

// MapStyle is the native map's palette. Zero fields take values derived from
// the active theme; set a field to override it.
type MapStyle struct {
	Background, Placeholder, PlaceholderBorder color.NRGBA
	Border                                     color.NRGBA
	Marker, MarkerSelected, MarkerBorder       color.NRGBA
	LabelBackground, LabelBorder, LabelText    color.NRGBA
	ControlBackground, ControlBorder           color.NRGBA
	ControlText, ControlHover                  color.NRGBA
	AttributionBackground, AttributionText     color.NRGBA
	StatusBackground, StatusText               color.NRGBA
	Radius, FontSize                           float64
}

// DefaultMapStyle derives a map palette from a FluidUI theme.
func DefaultMapStyle(theme Theme) MapStyle {
	return MapStyle{
		Background:            mapBlendNRGBA(theme.Background, theme.Card, .30),
		Placeholder:           mapBlendNRGBA(theme.Muted, theme.Background, .25),
		PlaceholderBorder:     mapWithAlpha(theme.Border, .55),
		Border:                theme.Border,
		Marker:                theme.Primary,
		MarkerSelected:        theme.Destructive,
		MarkerBorder:          color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		LabelBackground:       mapWithAlpha(theme.Card, .96),
		LabelBorder:           theme.Border,
		LabelText:             theme.CardForeground,
		ControlBackground:     mapWithAlpha(theme.Card, .94),
		ControlBorder:         theme.Border,
		ControlText:           theme.Foreground,
		ControlHover:          theme.Primary,
		AttributionBackground: mapWithAlpha(theme.Card, .88),
		AttributionText:       theme.MutedForeground,
		StatusBackground:      mapWithAlpha(theme.Card, .95),
		StatusText:            theme.Foreground,
		Radius:                max(10, theme.Corner(RadiusLG)),
		FontSize:              11,
	}
}

func mergeMapStyle(base, over MapStyle) MapStyle {
	merge := func(dst *color.NRGBA, src color.NRGBA) {
		if src.A != 0 || src.R != 0 || src.G != 0 || src.B != 0 {
			*dst = src
		}
	}
	merge(&base.Background, over.Background)
	merge(&base.Placeholder, over.Placeholder)
	merge(&base.PlaceholderBorder, over.PlaceholderBorder)
	merge(&base.Border, over.Border)
	merge(&base.Marker, over.Marker)
	merge(&base.MarkerSelected, over.MarkerSelected)
	merge(&base.MarkerBorder, over.MarkerBorder)
	merge(&base.LabelBackground, over.LabelBackground)
	merge(&base.LabelBorder, over.LabelBorder)
	merge(&base.LabelText, over.LabelText)
	merge(&base.ControlBackground, over.ControlBackground)
	merge(&base.ControlBorder, over.ControlBorder)
	merge(&base.ControlText, over.ControlText)
	merge(&base.ControlHover, over.ControlHover)
	merge(&base.AttributionBackground, over.AttributionBackground)
	merge(&base.AttributionText, over.AttributionText)
	merge(&base.StatusBackground, over.StatusBackground)
	merge(&base.StatusText, over.StatusText)
	if over.Radius > 0 {
		base.Radius = over.Radius
	}
	if over.FontSize > 0 {
		base.FontSize = over.FontSize
	}
	return base
}

// MapProps configures a native map. Camera is the initial view; its width and
// height are replaced by the laid-out widget size. A zero Camera starts at the
// world view. Tiles, markers and callbacks are application-owned values.
type MapProps struct {
	Camera     geomap.Camera
	MinZoom    float64
	MaxZoom    float64
	TileSize   float64
	TileSource geomap.TileSource
	// TileProvider overrides the HTTP provider used by the default loader.
	// TileLoader takes precedence over both when supplied.
	TileProvider    geomap.TileProvider
	TileLoader      *geomap.TileLoader
	LoaderOptions   geomap.TileLoaderOptions
	Markers         []geomap.Marker
	Interaction     *MapInteraction
	Style           *MapStyle
	HideControls    bool
	HideAttribution bool
	FlyDuration     time.Duration

	Label, Description string
	OnViewportChange   func(geomap.Camera)
	OnMarkerClick      func(geomap.Marker)
}

// MapOptions is the retained state of a mounted map. Applications use the Map
// controller methods instead of mutating it directly.
type MapOptions struct {
	Camera             geomap.Camera
	Source             geomap.TileSource
	Loader             *geomap.TileLoader
	ownsLoader         bool
	controller         *Map
	Markers            []geomap.Marker
	Interaction        MapInteraction
	Style              MapStyle
	HideControls       bool
	HideAttribution    bool
	FlyDuration        time.Duration
	Label, Description string

	onViewportChange func(geomap.Camera)
	onMarkerClick    func(geomap.Marker)
}

// MapState is a detached snapshot of a mounted map.
type MapState struct {
	Camera       geomap.Camera
	Center       geomap.LatLng
	Zoom         float64
	Markers      int
	VisibleTiles int
	ReadyTiles   int
	FailedTiles  int
	LoadingTiles int
	Dragging     bool
	Animating    bool
}

// Map retains a map widget and its controller methods. All methods belong on the
// UI goroutine. The Element mounts the map in a normal layout with a nonzero
// flex size.
type Map struct {
	ownerUI *UI
	Element Element
	root    *Widget
	options *MapOptions

	loaderVersion uint64
	bitmaps       map[geomap.TileID]*Bitmap

	tween        geomap.CameraTween
	tweenStarted bool
	tweenStart   float64
	animating    bool

	dragging      bool
	dragMoved     bool
	dragStart     geomap.Point
	dragLast      geomap.Point
	pressedMarker geomap.Marker
	lastClick     time.Time
	lastClickAt   geomap.Point
	hoverControl  int
	hoverMarker   string
	clockSeen     bool
	dirty         bool
	closed        bool
}

// NewMap creates a map element. Invalid data makes AddTree return an error.
func NewMap(id string, props MapProps) *Map {
	m := &Map{bitmaps: make(map[geomap.TileID]*Bitmap), options: &MapOptions{}}
	o := m.options
	camera := props.Camera
	if camera == (geomap.Camera{}) {
		camera = geomap.DefaultCamera()
	}
	if props.MinZoom > 0 {
		camera.MinZoom = props.MinZoom
	} else if camera.MinZoom <= 0 {
		camera.MinZoom = mapDefaultMinZoom
	}
	if props.MaxZoom > 0 {
		camera.MaxZoom = props.MaxZoom
	} else if camera.MaxZoom <= 0 {
		camera.MaxZoom = mapDefaultMaxZoom
	}
	if camera.MaxZoom < camera.MinZoom {
		camera.MaxZoom = camera.MinZoom
	}
	if props.TileSize <= 0 {
		props.TileSize = mapDefaultTileSize
		if props.TileSource.TileSize > 0 {
			props.TileSize = float64(props.TileSource.TileSize)
		}
	}
	source := props.TileSource
	if strings.TrimSpace(source.Template) == "" {
		source = geomap.OpenStreetMap()
	}
	source.TileSize = int(props.TileSize)
	o.Source = source.Normalized()
	camera.TileSize = float64(o.Source.TileSize)
	camera.Width, camera.Height = 0, 0
	o.Camera = camera.Normalized()

	loaderOptions := props.LoaderOptions
	if loaderOptions.MaxTiles <= 0 {
		loaderOptions.MaxTiles = mapDefaultLoaderTiles
	}
	if props.TileLoader != nil {
		o.Loader = props.TileLoader
	} else {
		provider := props.TileProvider
		if provider == nil {
			provider = geomap.NewOSMProvider(o.Source)
		}
		o.Loader = geomap.NewTileLoader(provider, loaderOptions)
		o.ownsLoader = true
	}
	o.Markers = append([]geomap.Marker(nil), props.Markers...)
	o.Interaction = DefaultMapInteraction()
	if props.Interaction != nil {
		o.Interaction = *props.Interaction
	}
	if !finite(o.Interaction.KeyboardPanPixels) || o.Interaction.KeyboardPanPixels <= 0 {
		o.Interaction.KeyboardPanPixels = 64
	}
	o.Style = MapStyle{}
	if props.Style != nil {
		o.Style = *props.Style
	}
	o.HideControls, o.HideAttribution = props.HideControls, props.HideAttribution
	o.FlyDuration = props.FlyDuration
	if o.FlyDuration <= 0 {
		o.FlyDuration = mapDefaultFlyDuration
	}
	o.Label, o.Description = props.Label, props.Description
	o.onViewportChange, o.onMarkerClick = props.OnViewportChange, props.OnMarkerClick
	for i := range o.Markers {
		if o.Markers[i].Kind == "" {
			o.Markers[i].Kind = geomap.MarkerPin
		}
	}

	o.controller = m
	m.root = &Widget{ID: id, Kind: MapKind, Map: o}
	m.root.OnPointer = m.pointer
	m.root.OnKey = m.key
	m.root.OnStep = m.step
	m.Element = Element{Widget: m.root}
	m.syncAccessibility()
	return m
}

// Root returns the map's widget for advanced configuration.
func (m *Map) Root() *Widget { return m.root }

// Camera returns a normalised copy of the current view.
func (m *Map) Camera() geomap.Camera {
	if m == nil {
		return geomap.Camera{}
	}
	return m.viewportCamera()
}

// State returns a snapshot of the view and tile state.
func (m *Map) State() MapState {
	if m == nil {
		return MapState{}
	}
	camera := m.viewportCamera()
	scene := geomap.BuildScene(camera, m.options.Markers, m.options.Source)
	ids := scene.TileIDs()
	return MapState{
		Camera: camera, Center: camera.Center, Zoom: camera.Zoom,
		Markers: len(m.options.Markers), VisibleTiles: len(scene.Tiles), ReadyTiles: m.options.Loader.Ready(ids),
		FailedTiles: m.options.Loader.Failed(ids), LoadingTiles: m.options.Loader.Loading(),
		Dragging: m.dragging, Animating: m.animating,
	}
}

// Scene returns the current placement list. It is shared with HTML hosts.
func (m *Map) Scene() geomap.Scene {
	if m == nil {
		return geomap.Scene{}
	}
	return geomap.BuildScene(m.viewportCamera(), m.options.Markers, m.options.Source)
}

// SetCamera jumps to a camera immediately and stops any fly-to animation.
func (m *Map) SetCamera(camera geomap.Camera) {
	if m == nil {
		return
	}
	m.animating, m.tweenStarted = false, false
	m.setCameraNow(camera)
	m.notifyViewport()
}

// CenterOn jumps to a geographic point at the current zoom.
func (m *Map) CenterOn(point geomap.LatLng) {
	camera := m.viewportCamera()
	camera.Center = point
	m.SetCamera(camera)
}

// SetZoom jumps to a zoom level centred on the current view.
func (m *Map) SetZoom(zoom float64) {
	camera := m.viewportCamera()
	camera.Zoom = zoom
	m.SetCamera(camera)
}

// ZoomIn and ZoomOut change the zoom around the viewport centre.
func (m *Map) ZoomIn()  { m.zoomBy(1.35, m.viewportCenter()) }
func (m *Map) ZoomOut() { m.zoomBy(1/1.35, m.viewportCenter()) }

// FlyToCamera animates to a camera. A zero duration uses the map's configured
// duration; when no UI clock has advanced yet (headless construction or the
// first frame), the move is instant.
func (m *Map) FlyToCamera(camera geomap.Camera, duration time.Duration) {
	if m == nil {
		return
	}
	target := m.withViewport(camera.Normalized())
	from := m.viewportCamera()
	if duration <= 0 {
		duration = m.options.FlyDuration
	}
	if duration <= 0 || !m.clockSeen || m.options.FlyDuration <= 0 || m.ownerUI != nil && m.ownerUI.ReducedMotion {
		m.animating, m.tweenStarted = false, false
		m.setCameraNow(target)
		m.notifyViewport()
		return
	}
	m.tween = geomap.NewCameraTween(from, target, duration.Seconds())
	m.tweenStart, m.tweenStarted = 0, false
	m.animating, m.dirty = true, true
	m.syncAccessibility()
}

// FlyToPlace frames a place using its bounds and kind. The same shared camera
// calculation is used by the HTML renderer.
func (m *Map) FlyToPlace(place geomap.Place) {
	if m == nil {
		return
	}
	camera := geomap.CameraForPlace(place, m.viewportWidth(), m.viewportHeight())
	m.FlyToCamera(camera, 0)
}

// SetMarkers replaces the marker list. Duplicate or invalid markers are errors.
func (m *Map) SetMarkers(markers []geomap.Marker) error {
	if m == nil {
		return fmt.Errorf("map is nil")
	}
	seen := make(map[string]bool, len(markers))
	copied := make([]geomap.Marker, 0, len(markers))
	for _, marker := range markers {
		if strings.TrimSpace(marker.ID) == "" {
			return fmt.Errorf("map marker requires a nonempty ID")
		}
		if seen[marker.ID] {
			return fmt.Errorf("map marker %q is repeated", marker.ID)
		}
		if !marker.Position.Valid() || marker.Position.Lat < -90 || marker.Position.Lat > 90 {
			return fmt.Errorf("map marker %q has an invalid position", marker.ID)
		}
		if marker.Kind == "" {
			marker.Kind = geomap.MarkerPin
		}
		seen[marker.ID] = true
		copied = append(copied, marker)
	}
	m.options.Markers = copied
	m.dirty = true
	m.syncAccessibility()
	return nil
}

// AddMarker appends one marker, rejecting a duplicate ID.
func (m *Map) AddMarker(marker geomap.Marker) error {
	markers := append(m.Markers(), marker)
	return m.SetMarkers(markers)
}

// Markers returns a copy of the current marker list.
func (m *Map) Markers() []geomap.Marker {
	if m == nil {
		return nil
	}
	return append([]geomap.Marker(nil), m.options.Markers...)
}

// ClearMarkers removes every marker.
func (m *Map) ClearMarkers() {
	if m == nil {
		return
	}
	m.options.Markers = nil
	m.dirty = true
	m.syncAccessibility()
}

// FitMarkers frames all markers, or the world when there are none.
func (m *Map) FitMarkers() {
	if m == nil {
		return
	}
	camera := m.viewportCamera()
	if len(m.options.Markers) == 0 {
		camera.Center, camera.Zoom = geomap.DefaultCamera().Center, 2
		m.FlyToCamera(camera, 0)
		return
	}
	bounds := geomap.Bounds{South: 90, West: 180, North: -90, East: -180}
	for _, marker := range m.options.Markers {
		if marker.Position.Lat < bounds.South {
			bounds.South = marker.Position.Lat
		}
		if marker.Position.Lat > bounds.North {
			bounds.North = marker.Position.Lat
		}
		if marker.Position.Lng < bounds.West {
			bounds.West = marker.Position.Lng
		}
		if marker.Position.Lng > bounds.East {
			bounds.East = marker.Position.Lng
		}
	}
	camera = camera.FitBounds(bounds, .22)
	if camera.Zoom > 14 {
		camera.Zoom = 14
	}
	m.FlyToCamera(camera, 0)
}

// Close releases the loader when the map created it. Calling it more than once
// is harmless.
func (m *Map) Close() {
	if m == nil || m.closed {
		return
	}
	m.closed = true
	if m.options.ownsLoader {
		m.options.Loader.Close()
	}
	m.bitmaps = nil
}

func (m *Map) viewportCamera() geomap.Camera {
	camera := m.options.Camera
	if m.root != nil && m.root.Bounds.W > 0 && m.root.Bounds.H > 0 {
		camera.Width, camera.Height = m.root.Bounds.W, m.root.Bounds.H
	}
	return camera.Normalized()
}

func (m *Map) viewportWidth() float64 {
	if m.root != nil && m.root.Bounds.W > 0 {
		return m.root.Bounds.W
	}
	return 900
}

func (m *Map) viewportHeight() float64 {
	if m.root != nil && m.root.Bounds.H > 0 {
		return m.root.Bounds.H
	}
	return 600
}

func (m *Map) viewportCenter() geomap.Point {
	return geomap.Point{X: m.viewportWidth() / 2, Y: m.viewportHeight() / 2}
}

func (m *Map) withViewport(camera geomap.Camera) geomap.Camera {
	camera.Width, camera.Height = m.viewportWidth(), m.viewportHeight()
	camera.TileSize = float64(m.options.Source.TileSize)
	return camera.Normalized()
}

func (m *Map) setCameraNow(camera geomap.Camera) {
	m.options.Camera = m.withViewport(camera)
	m.syncAccessibility()
}

func (m *Map) zoomBy(factor float64, at geomap.Point) {
	camera := m.viewportCamera()
	next := camera.ZoomByAt(factor, at)
	if next.Zoom == camera.Zoom {
		return
	}
	m.animating, m.tweenStarted = false, false
	m.setCameraNow(next)
	m.notifyViewport()
}

// pinch zooms about a point, and moves that point with the fingers if a drag pans.
func (m *Map) pinch(from, to geomap.Point, factor float64) {
	before := m.viewportCamera()
	next := before.ZoomByAt(factor, from)
	if next.Zoom == before.Zoom { // at a limit, the center can still differ
		next = before
	}
	if m.options.Interaction.PanOnDrag && to != from { // else rounding could move it
		next = next.PanBy(to.X-from.X, to.Y-from.Y)
	}
	if next == before {
		return
	}
	m.animating, m.tweenStarted = false, false
	m.setCameraNow(next)
	m.dirty = true
	m.notifyViewport()
}

func (m *Map) notifyViewport() {
	if m.options.onViewportChange != nil {
		m.options.onViewportChange(m.viewportCamera())
	}
}

func (m *Map) syncAccessibility() {
	if m.root == nil {
		return
	}
	camera := m.viewportCamera()
	label := m.options.Label
	if strings.TrimSpace(label) == "" {
		label = "Map"
	}
	label += fmt.Sprintf(": %s, %.5f, %.5f, zoom %.2f", markerSummary(m.options.Markers),
		camera.Center.Lat, camera.Center.Lng, camera.Zoom)
	description := m.options.Description
	if strings.TrimSpace(description) == "" {
		description = "Drag to pan, scroll or use the plus and minus keys to zoom. Arrow keys pan the map."
	}
	m.root.Text = label
	m.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label, Description: description}
}

func markerSummary(markers []geomap.Marker) string {
	if len(markers) == 0 {
		return "no markers"
	}
	if len(markers) == 1 {
		return markers[0].DisplayLabel()
	}
	return fmt.Sprintf("%d markers", len(markers))
}

func (m *Map) step(ui *UI, w *Widget) bool {
	if m == nil || w == nil || w.Map == nil || m.closed {
		return false
	}
	m.ownerUI = ui
	changed := false
	if ui.ReducedMotion && m.animating {
		m.animating, m.tweenStarted = false, false
		m.setCameraNow(m.tween.To)
		m.notifyViewport()
		changed = true
	}
	if w.Bounds.W <= 0 || w.Bounds.H <= 0 || !ui.visible(w) {
		return changed
	}
	camera := m.viewportCamera()
	if camera.Width != m.options.Camera.Width || camera.Height != m.options.Camera.Height {
		m.options.Camera.Width, m.options.Camera.Height = camera.Width, camera.Height
		changed = true
	}
	if ui.AnimationTime > 0 {
		m.clockSeen = true
	}
	if m.animating {
		if !m.clockSeen {
			m.options.Camera = m.withViewport(m.tween.To)
			m.animating = false
			changed = true
		} else {
			if !m.tweenStarted {
				m.tweenStart, m.tweenStarted = ui.AnimationTime, true
			}
			elapsed := ui.AnimationTime - m.tweenStart
			progress := 1.0
			if m.tween.Duration > 0 {
				progress = clamp(elapsed/m.tween.Duration, 0, 1)
			}
			m.options.Camera = m.withViewport(m.tween.At(animations.EaseInOut(progress)))
			changed = true
			if progress >= 1 {
				m.animating = false
				m.notifyViewport()
			}
		}
	}
	if m.dirty {
		m.dirty = false
		changed = true
	}
	scene := geomap.BuildScene(m.viewportCamera(), m.options.Markers, m.options.Source)
	visible := scene.TileIDs()
	for _, id := range visible {
		m.options.Loader.Request(id)
	}
	m.preloadTiles(scene, visible)
	if version := m.options.Loader.Version(); version != m.loaderVersion {
		m.loaderVersion = version
		changed = true
	}
	m.pruneBitmaps(scene)
	return changed
}

func (m *Map) pruneBitmaps(scene geomap.Scene) {
	if len(m.bitmaps) <= 96 {
		return
	}
	keep := make(map[geomap.TileID]bool, len(scene.Tiles))
	for _, tile := range scene.Tiles {
		keep[tile.ID] = true
	}
	for id := range m.bitmaps {
		if !keep[id] {
			delete(m.bitmaps, id)
		}
	}
}

func (m *Map) bitmapFor(id geomap.TileID) *Bitmap {
	if m == nil || m.bitmaps == nil {
		return nil
	}
	if bitmap := m.bitmaps[id]; bitmap != nil {
		return bitmap
	}
	img := m.options.Loader.Image(id)
	if img == nil {
		return nil
	}
	bitmap, err := NewBitmap(img)
	if err != nil {
		return nil
	}
	m.bitmaps[id] = bitmap
	return bitmap
}

func validateMap(w *Widget) error {
	o := w.Map
	if o == nil {
		return nil
	}
	if !finite(o.Camera.Zoom) || o.Camera.MinZoom < 0 || o.Camera.MaxZoom < o.Camera.MinZoom {
		return fmt.Errorf("map camera limits are invalid")
	}
	if o.Camera.MaxZoom > 24 {
		return fmt.Errorf("map maximum zoom exceeds 24")
	}
	if o.Source.TileSize < 64 || o.Source.TileSize > 1024 {
		return fmt.Errorf("map tile size must be between 64 and 1024")
	}
	if !strings.Contains(o.Source.Template, "{z}") || !strings.Contains(o.Source.Template, "{x}") ||
		!strings.Contains(o.Source.Template, "{y}") {
		return fmt.Errorf("map tile template must contain {z}, {x} and {y}")
	}
	if o.Loader == nil {
		return fmt.Errorf("map requires a tile loader")
	}
	if o.Style.Radius < 0 || !finite(o.Style.Radius) || o.Style.FontSize < 0 || !finite(o.Style.FontSize) {
		return fmt.Errorf("map style has invalid geometry")
	}
	seen := make(map[string]bool, len(o.Markers))
	for _, marker := range o.Markers {
		if strings.TrimSpace(marker.ID) == "" || seen[marker.ID] {
			return fmt.Errorf("map marker %q is empty or repeated", marker.ID)
		}
		if !marker.Position.Valid() || marker.Position.Lat < -90 || marker.Position.Lat > 90 {
			return fmt.Errorf("map marker %q has an invalid position", marker.ID)
		}
		seen[marker.ID] = true
	}
	if !finite(o.Interaction.KeyboardPanPixels) || o.Interaction.KeyboardPanPixels <= 0 {
		return fmt.Errorf("map keyboard pan distance must be positive")
	}
	return nil
}

func mapWithAlpha(c color.NRGBA, a float64) color.NRGBA {
	a = clamp(a, 0, 1)
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: uint8(math.Round(float64(c.A) * a))}
}

func mapBlendNRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	t = clamp(t, 0, 1)
	blend := func(x, y uint8) uint8 { return uint8(math.Round(float64(x)*(1-t) + float64(y)*t)) }
	return color.NRGBA{R: blend(a.R, b.R), G: blend(a.G, b.G), B: blend(a.B, b.B), A: blend(a.A, b.A)}
}
