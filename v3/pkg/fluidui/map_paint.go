package fluidui

import (
	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

// drawMap paints a retained map. The scene, camera and tile loader are shared
// with the HTML serialiser; this function is only the GPU presentation.
func (ui *UI) drawMap(r *Renderer, w *Widget, s State) {
	if w == nil || w.Map == nil || !validRenderBounds(w.Bounds) {
		return
	}
	m := w.Map.controller
	if m == nil {
		return
	}
	b := w.Bounds
	style := mergeMapStyle(DefaultMapStyle(r.Theme), w.Map.Style)
	camera := m.viewportCamera()
	scene := geomap.BuildScene(camera, w.Map.Markers, w.Map.Source)
	if s.Focused {
		r.Border(b.Inset(-3), style.Radius+3, 2, alpha(r.Theme.Ring, .5))
	}
	r.Fill(b, style.Radius, style.Background)
	r.Clip(b, style.Radius, func() {
		ui.paintMapTiles(r, m, scene, b, style)
		ui.paintMapMarkers(r, m, scene, b, style)
		if !w.Map.HideControls {
			ui.paintMapControls(r, m, b, style)
		}
		if !w.Map.HideAttribution {
			ui.paintMapAttribution(r, m, scene, b, style)
		}
		ui.paintMapStatus(r, m, scene, b, style)
	})
}

func (ui *UI) paintMapTiles(r *Renderer, m *Map, scene geomap.Scene, bounds Rect, style MapStyle) {
	for _, tile := range scene.Tiles {
		rect := mapScreenRect(tile.Rect)
		// Scene coordinates are local to the map; clipping does not translate.
		rect.X += bounds.X
		rect.Y += bounds.Y
		if bitmap := m.bitmapFor(tile.ID); bitmap != nil {
			_ = r.DrawBitmap(rect, bitmap, ImageFill, 0)
			continue
		}
		r.Fill(rect, 0, style.Placeholder)
		r.Border(rect, 0, 1, style.PlaceholderBorder)
	}
}

func mapScreenRect(rect geomap.Rect) Rect {
	return Rect{X: rect.X, Y: rect.Y, W: rect.W, H: rect.H}
}

func (ui *UI) paintMapMarkers(r *Renderer, m *Map, scene geomap.Scene, bounds Rect, style MapStyle) {
	for _, placement := range scene.Markers {
		if !placement.Visible {
			continue
		}
		placement.Point.X += bounds.X
		placement.Point.Y += bounds.Y
		marker := placement.Marker
		selected := marker.Kind == geomap.MarkerSelected
		hovered := m.hoverMarker == marker.ID
		radius := 8.0
		if selected {
			radius = 10.0
		}
		ink := style.Marker
		if selected {
			ink = style.MarkerSelected
		}
		if hovered {
			r.Fill(Rect{
				X: placement.Point.X - radius - 5, Y: placement.Point.Y - radius - 5,
				W: 2*radius + 10, H: 2*radius + 10,
			}, radius+5, mapWithAlpha(ink, .18))
		}
		r.Fill(Rect{
			X: placement.Point.X - radius - 3, Y: placement.Point.Y - radius - 3,
			W: 2*radius + 6, H: 2*radius + 6,
		}, radius+3, style.MarkerBorder)
		r.Fill(Rect{
			X: placement.Point.X - radius, Y: placement.Point.Y - radius,
			W: 2 * radius, H: 2 * radius,
		}, radius, ink)
		ui.paintMapMarkerLabel(r, placement, bounds, style)
	}
}

func (ui *UI) paintMapMarkerLabel(r *Renderer, placement geomap.MarkerPlacement, bounds Rect, style MapStyle) {
	label := placement.Marker.DisplayLabel()
	if label == "" {
		return
	}
	size := style.FontSize
	width, height := r.Measure(label, size, 600)
	labelW, labelH := width+14, max(height+7, 21)
	right, bottom := bounds.X+bounds.W, bounds.Y+bounds.H
	x := placement.Point.X + 14
	y := placement.Point.Y - labelH/2
	if x+labelW > right-6 {
		x = placement.Point.X - labelW - 14
	}
	x = clamp(x, bounds.X+6, max(bounds.X+6, right-labelW-6))
	y = clamp(y, bounds.Y+6, max(bounds.Y+6, bottom-labelH-6))
	box := Rect{X: x, Y: y, W: labelW, H: labelH}
	r.Fill(box, 6, style.LabelBackground)
	r.Border(box, 6, 1, style.LabelBorder)
	r.Text(Rect{X: box.X + 7, Y: box.Y + 3, W: box.W - 14, H: box.H - 6}, label, size, 600, style.LabelText, false)
}

func (ui *UI) paintMapControls(r *Renderer, m *Map, bounds Rect, style MapStyle) {
	local := Rect{W: bounds.W, H: bounds.H}
	rects := mapControlRects(local)
	canIn := m.viewportCamera().Zoom < m.options.Camera.MaxZoom-1e-6
	canOut := m.viewportCamera().Zoom > m.options.Camera.MinZoom+1e-6
	for index, control := range rects {
		rect := Rect{X: bounds.X + control.X, Y: bounds.Y + control.Y, W: control.W, H: control.H}
		active := true
		switch index {
		case 0:
			active = canIn
		case 1:
			active = canOut
		}
		fill, border, ink := style.ControlBackground, style.ControlBorder, style.ControlText
		if !active {
			ink = mapWithAlpha(style.ControlText, .35)
		} else if m.hoverControl == index+1 {
			fill = mapWithAlpha(style.ControlHover, .16)
			border = mapWithAlpha(style.ControlHover, .8)
			ink = style.ControlHover
		}
		r.Fill(rect, 7, fill)
		r.Border(rect, 7, 1, border)
		midX, midY := rect.X+rect.W/2, rect.Y+rect.H/2
		switch index {
		case 0:
			r.Stroke([][2]float64{{midX - 5, midY}, {midX + 5, midY}}, 1.6, ink)
			r.Stroke([][2]float64{{midX, midY - 5}, {midX, midY + 5}}, 1.6, ink)
		case 1:
			r.Stroke([][2]float64{{midX - 5, midY}, {midX + 5, midY}}, 1.6, ink)
		case 2:
			// A small house outline for "fit the map".
			r.Stroke([][2]float64{
				{midX - 5, midY + 5}, {midX - 5, midY - 1}, {midX, midY - 6},
				{midX + 5, midY - 1}, {midX + 5, midY + 5}, {midX - 5, midY + 5},
			}, 1.4, ink)
		}
	}
}

func (ui *UI) paintMapAttribution(r *Renderer, m *Map, scene geomap.Scene, bounds Rect, style MapStyle) {
	if scene.Attribution == "" {
		return
	}
	size := max(9.0, style.FontSize-1)
	width, height := r.Measure(scene.Attribution, size, 500)
	box := Rect{
		X: bounds.X + bounds.W - width - 18, Y: bounds.Y + bounds.H - height - 14,
		W: width + 10, H: height + 6,
	}
	r.Fill(box, 5, style.AttributionBackground)
	r.Text(Rect{X: box.X + 5, Y: box.Y + 3, W: box.W - 10, H: box.H - 6},
		scene.Attribution, size, 500, style.AttributionText, false)
}

func (ui *UI) paintMapStatus(r *Renderer, m *Map, scene geomap.Scene, bounds Rect, style MapStyle) {
	ids := scene.TileIDs()
	if len(ids) == 0 || m.options.Loader.Ready(ids) > 0 {
		return
	}
	loading := m.options.Loader.Loading()
	failed := m.options.Loader.Failed(ids)
	label := "Loading map tiles…"
	if loading == 0 && failed > 0 {
		label = "Map tiles unavailable"
	}
	if loading == 0 && failed == 0 {
		label = "Waiting for map tiles"
	}
	size := style.FontSize
	width, height := r.Measure(label, size, 600)
	box := Rect{
		X: bounds.X + (bounds.W-width-24)/2, Y: bounds.Y + 14,
		W: width + 24, H: max(height+12, 28),
	}
	r.Fill(box, 7, style.StatusBackground)
	r.Border(box, 7, 1, style.Border)
	r.Text(Rect{X: box.X + 12, Y: box.Y + 6, W: box.W - 24, H: box.H - 12},
		label, size, 600, style.StatusText, false)
}
