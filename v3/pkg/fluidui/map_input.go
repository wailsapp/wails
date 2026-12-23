package fluidui

import (
	"math"
	"time"

	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

// pointer handles all captured input for a map. Coordinates are relative to the
// widget's top-left corner.
func (m *Map) pointer(event PointerEvent) bool {
	if m == nil || m.closed || m.options == nil {
		return false
	}
	bounds := Rect{W: event.Bounds.W, H: event.Bounds.H}
	local := geomap.Point{X: event.X, Y: event.Y}
	switch event.Phase {
	case PointerPress:
		return m.pointerDown(local, bounds)
	case PointerMove:
		return m.pointerMove(local, bounds)
	case PointerRelease:
		return m.pointerUp(local, bounds)
	case PointerCancel:
		m.cancelInteraction()
		return true
	}
	return false
}

func (m *Map) pointerDown(local geomap.Point, bounds Rect) bool {
	m.animating, m.tweenStarted = false, false
	if !m.options.HideControls {
		if control := mapControlHit(local, bounds); control > 0 {
			m.hoverControl = control
			m.pressControl(control)
			return true
		}
	}
	now := time.Now()
	if m.options.Interaction.ZoomOnDoubleClick && !m.lastClick.IsZero() &&
		now.Sub(m.lastClick) <= mapDoubleClickWindow &&
		math.Hypot(local.X-m.lastClickAt.X, local.Y-m.lastClickAt.Y) <= mapDoubleClickSlop {
		m.lastClick = time.Time{}
		factor := 1.6
		m.zoomBy(factor, local)
		return true
	}
	m.lastClick, m.lastClickAt = now, local
	m.dragStart, m.dragLast = local, local
	m.dragMoved, m.pressedMarker = false, geomap.Marker{}
	scene := geomap.BuildScene(m.viewportCamera(), m.options.Markers, m.options.Source)
	if marker, ok := scene.MarkerAt(local, mapMarkerHitRadius); ok {
		m.pressedMarker = marker.Marker
		m.setCursor(CursorPointer)
		return true
	}
	if m.options.Interaction.PanOnDrag {
		m.dragging = true
		m.setCursor(CursorGrabbing)
		return true
	}
	return false
}

func (m *Map) pointerMove(local geomap.Point, bounds Rect) bool {
	if m.dragging {
		dx, dy := local.X-m.dragLast.X, local.Y-m.dragLast.Y
		if math.Hypot(local.X-m.dragStart.X, local.Y-m.dragStart.Y) > 2 {
			m.dragMoved = true
		}
		m.dragLast = local
		if dx != 0 || dy != 0 {
			camera := m.viewportCamera().PanBy(dx, dy)
			m.setCameraNow(camera)
			m.dirty = true
			m.notifyViewport()
		}
		m.setCursor(CursorGrabbing)
		return true
	}
	m.updateHover(local, bounds)
	return false
}

func (m *Map) pointerUp(local geomap.Point, bounds Rect) bool {
	marker := m.pressedMarker
	dragging, moved := m.dragging, m.dragMoved
	m.pressedMarker = geomap.Marker{}
	m.dragging = false
	m.setCursor(CursorGrab)
	m.updateHover(local, bounds)
	if marker.ID != "" && !moved && m.options.onMarkerClick != nil {
		m.options.onMarkerClick(marker)
	}
	if dragging && !moved {
		// A click on empty map space leaves the view unchanged.
		return true
	}
	if dragging {
		m.notifyViewport()
	}
	return dragging || marker.ID != ""
}

func (m *Map) cancelInteraction() {
	m.dragging = false
	m.dragMoved = false
	m.pressedMarker = geomap.Marker{}
	m.hoverControl = 0
	m.setCursor(CursorGrab)
}

func (m *Map) pressControl(control int) {
	center := m.viewportCenter()
	switch control {
	case 1:
		m.zoomBy(1.35, center)
	case 2:
		m.zoomBy(1/1.35, center)
	case 3:
		m.FitMarkers()
	}
}

// key handles the map's keyboard shortcuts while it owns focus. Application
// shortcuts still run afterwards when this returns false.
func (m *Map) key(key Key, mods Modifiers) bool {
	if m == nil || m.closed || m.options == nil {
		return false
	}
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	pan := m.options.Interaction.KeyboardPanPixels
	if pan <= 0 {
		pan = 64
	}
	switch key {
	case KeyEqual, KeyNumpadAdd:
		if !m.options.Interaction.ZoomOnKeys {
			return false
		}
		m.zoomBy(1.35, m.viewportCenter())
		return true
	case KeyMinus, KeyNumpadSubtract:
		if !m.options.Interaction.ZoomOnKeys {
			return false
		}
		m.zoomBy(1/1.35, m.viewportCenter())
		return true
	case KeyLeft, KeyRight, KeyUp, KeyDown:
		camera := m.viewportCamera()
		switch key {
		case KeyLeft:
			camera = camera.PanBy(pan, 0)
		case KeyRight:
			camera = camera.PanBy(-pan, 0)
		case KeyUp:
			camera = camera.PanBy(0, pan)
		case KeyDown:
			camera = camera.PanBy(0, -pan)
		}
		m.animating, m.tweenStarted = false, false
		m.setCameraNow(camera)
		m.dirty = true
		m.notifyViewport()
		return true
	case KeyHome, Key0:
		m.FitMarkers()
		return true
	case KeyEnter:
		if marker, ok := m.sceneMarker(); ok {
			camera := m.viewportCamera()
			camera.Center = marker.Position
			m.FlyToCamera(camera, 0)
			return true
		}
		return false
	case KeyEscape:
		m.animating, m.tweenStarted = false, false
		return true
	}
	return false
}

func (m *Map) sceneMarker() (geomap.Marker, bool) {
	if len(m.options.Markers) == 0 {
		return geomap.Marker{}, false
	}
	if len(m.options.Markers) == 1 {
		return m.options.Markers[0], true
	}
	camera := m.viewportCamera()
	for _, marker := range m.options.Markers {
		point := camera.ScreenPoint(marker.Position)
		if point.X >= 0 && point.Y >= 0 && point.X < camera.Width && point.Y < camera.Height {
			return marker, true
		}
	}
	return m.options.Markers[0], true
}

func (m *Map) setCursor(cursor Cursor) {
	if m.root == nil {
		return
	}
	copied := cursor
	m.root.CursorOverride = &copied
}

func (m *Map) updateHover(local geomap.Point, bounds Rect) {
	control := 0
	if !m.options.HideControls {
		control = mapControlHit(local, bounds)
	}
	hoverMarker := ""
	scene := geomap.BuildScene(m.viewportCamera(), m.options.Markers, m.options.Source)
	if marker, ok := scene.MarkerAt(local, mapMarkerHitRadius); ok {
		hoverMarker = marker.Marker.ID
	}
	if m.hoverControl != control || m.hoverMarker != hoverMarker {
		m.hoverControl, m.hoverMarker = control, hoverMarker
		m.dirty = true
	}
	switch {
	case control > 0, hoverMarker != "":
		m.setCursor(CursorPointer)
	case m.dragging:
		m.setCursor(CursorGrabbing)
	default:
		m.setCursor(CursorGrab)
	}
}

func mapControlRects(bounds Rect) []Rect {
	x := bounds.W - mapControlMargin - mapControlSize
	y := mapControlMargin
	return []Rect{
		{X: x, Y: y, W: mapControlSize, H: mapControlSize},
		{X: x, Y: y + mapControlSize + mapControlGap, W: mapControlSize, H: mapControlSize},
		{X: x, Y: y + 2*(mapControlSize+mapControlGap), W: mapControlSize, H: mapControlSize},
	}
}

func mapControlHit(local geomap.Point, bounds Rect) int {
	for index, rect := range mapControlRects(bounds) {
		if rect.Contains(local.X, local.Y) {
			return index + 1
		}
	}
	return 0
}

func (ui *UI) mapWheel(w *Widget, x, y, dx, dy float64) bool {
	if w == nil || w.Kind != MapKind || w.Map == nil || dy == 0 {
		return false
	}
	m := mapController(w)
	if m == nil || m.closed || !m.options.Interaction.ZoomOnScroll {
		return false
	}
	b := ui.worldBounds(w)
	localX, localY := ui.inputPoint(w, x, y)
	camera := m.viewportCamera()
	next := camera.ZoomByAt(math.Exp(-dy*.0015), geomap.Point{X: localX - b.X, Y: localY - b.Y})
	if next.Zoom == camera.Zoom {
		return false
	}
	m.animating, m.tweenStarted = false, false
	m.setCameraNow(next)
	m.dirty = true
	m.notifyViewport()
	return true
}

// mapPointerMove updates hover state for mounted maps. It runs before captured
// drag handling so a hover can never consume a drag.
func (ui *UI) mapPointerMove(x, y float64) {
	for _, w := range ui.widgets {
		if w.Kind != MapKind || w.Map == nil || !ui.available(w) || !ui.pointVisible(w, x, y) {
			continue
		}
		m := mapController(w)
		if m == nil || m.closed {
			continue
		}
		b := ui.worldBounds(w)
		lx, ly := ui.inputPoint(w, x, y)
		local := geomap.Point{X: lx - b.X, Y: ly - b.Y}
		inside := local.X >= 0 && local.Y >= 0 && local.X < b.W && local.Y < b.H
		if !inside && ui.captured != w.ID {
			if m.hoverControl != 0 || m.hoverMarker != "" {
				m.hoverControl, m.hoverMarker, m.dirty = 0, "", true
			}
			m.setCursor(CursorGrab)
			continue
		}
		m.updateHover(local, Rect{W: b.W, H: b.H})
	}
}

func mapController(w *Widget) *Map {
	if w == nil || w.Map == nil {
		return nil
	}
	return w.Map.controller
}
