package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
)

const honeycombKind Kind = "honeycomb"

const (
	honeycombMaxTiles  = 1024
	honeycombMaxRadius = 56.0
)

func validateHoneycomb(w *Widget) error {
	c := w.honeycomb
	if c == nil {
		return fmt.Errorf("honeycomb requires HoneycombOptions")
	}
	if len(c.Tiles) == 0 {
		if c.Selection != nil {
			return fmt.Errorf("empty honeycomb cannot have a selection")
		}
		return nil
	}
	if len(c.Tiles) > honeycombMaxTiles {
		return fmt.Errorf("honeycomb accepts at most %d tiles", honeycombMaxTiles)
	}
	keys := make(map[string]bool, len(c.Tiles))
	for _, tile := range c.Tiles {
		if tile.Key == "" || keys[tile.Key] {
			return fmt.Errorf("honeycomb tiles require unique nonempty Keys")
		}
		keys[tile.Key] = true
		if !finite(tile.Value) {
			return fmt.Errorf("honeycomb values must be finite")
		}
	}
	if c.Min != nil && !finite(*c.Min) || c.Max != nil && !finite(*c.Max) {
		return fmt.Errorf("honeycomb domain must be finite")
	}
	lo, hi := honeycombDomain(c)
	if !finite(hi-lo) || hi < lo {
		return fmt.Errorf("honeycomb domain requires Max to be at least Min")
	}
	if c.Selection != nil {
		selection, ok := honeycombTileAt(c, c.Selection.Index)
		if !ok {
			return fmt.Errorf("honeycomb selection is outside the dataset")
		}
		c.Selection = &selection
	}
	return nil
}

func honeycombDomain(c *HoneycombOptions) (lo, hi float64) {
	if c == nil || len(c.Tiles) == 0 {
		return 0, 0
	}
	lo, hi = c.Tiles[0].Value, c.Tiles[0].Value
	for _, tile := range c.Tiles[1:] {
		lo, hi = min(lo, tile.Value), max(hi, tile.Value)
	}
	if c.Min != nil {
		lo = *c.Min
	}
	if c.Max != nil {
		hi = *c.Max
	}
	return lo, hi
}

func honeycombTileAt(c *HoneycombOptions, index int) (HoneycombSelection, bool) {
	if c == nil || index < 0 || index >= len(c.Tiles) {
		return HoneycombSelection{}, false
	}
	tile := c.Tiles[index]
	return HoneycombSelection{Index: index, Key: tile.Key, Label: honeycombLabel(tile), Value: tile.Value}, true
}

func honeycombLabel(tile HoneycombTile) string {
	if tile.Label != "" {
		return tile.Label
	}
	return tile.Key
}

// SetHoneycombSelection selects the tile at index in the honeycomb id, and emits
// Change when that differs. Pass -1 to clear the selection.
func (ui *UI) SetHoneycombSelection(id string, index int) error {
	return ui.setHoneycombSelection(id, index)
}

// setHoneycombSelection selects a tile and emits Change when it differs. Pass -1
// to clear selection. It does not move keyboard focus.
func (ui *UI) setHoneycombSelection(id string, index int) error {
	w := ui.byID[id]
	if w == nil || w.Kind != honeycombKind || w.honeycomb == nil {
		return fmt.Errorf("%q is not a honeycomb", id)
	}
	c := w.honeycomb
	if index == -1 {
		if c.Selection != nil {
			c.Selection = nil
			ui.emit(w, Change, nil)
		}
		return nil
	}
	selection, ok := honeycombTileAt(c, index)
	if !ok {
		return fmt.Errorf("honeycomb selection is outside the dataset")
	}
	if c.Selection == nil || *c.Selection != selection {
		c.Selection = &selection
		ui.emit(w, Change, selection)
	}
	return nil
}

// HoneycombSelection returns the selected tile of the honeycomb id, not the one
// under the pointer, and false when none is selected.
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool) {
	w := ui.byID[id]
	if w == nil || w.Kind != honeycombKind || w.honeycomb == nil || w.honeycomb.Selection == nil {
		return HoneycombSelection{}, false
	}
	return honeycombTileAt(w.honeycomb, w.honeycomb.Selection.Index)
}

type honeycombLayout struct {
	plot, legend Rect
	centers      [][2]float64
	radius       float64
	cols, rows   int
}

// honeycombLayoutFor lays tiles out in staggered pointy-top rows. It chooses the
// column count that maximises the tile radius for the available plot, which
// keeps small datasets proportionate instead of stretching one tile huge.
func honeycombLayoutFor(b Rect, c *HoneycombOptions) honeycombLayout {
	plot := b.Inset(16)
	if c.Title != "" {
		plot.Y += 26
		plot.H -= 26
	}
	if c.Description != "" {
		plot.Y += 22
		plot.H -= 22
	}
	layout := honeycombLayout{plot: plot}
	if !c.HideLegend && len(c.Tiles) > 0 {
		layout.legend = Rect{plot.X, plot.Y + plot.H - 22, plot.W, 22}
		plot.H -= 34
	}
	plot.W, plot.H = max(0, plot.W), max(0, plot.H)
	layout.plot = plot
	n := len(c.Tiles)
	if n == 0 || plot.W <= 0 || plot.H <= 0 {
		return layout
	}
	layout.cols, layout.rows, layout.radius = honeycombGrid(n, plot.W, plot.H)
	if layout.radius <= 0 {
		return layout
	}
	layout.centers = honeycombCenters(plot, n, layout.cols, layout.rows, layout.radius)
	return layout
}

func honeycombGrid(n int, width, height float64) (cols, rows int, radius float64) {
	if n <= 0 || width <= 0 || height <= 0 {
		return 0, 0, 0
	}
	best := 0.
	for candidate := 1; candidate <= n; candidate++ {
		candidateRows := int(math.Ceil(float64(n) / float64(candidate)))
		unitWidth := math.Sqrt(3) * (float64(candidate) + .5)
		unitHeight := 1.5*float64(candidateRows) + .5
		scale := math.Min(width/unitWidth, height/unitHeight)
		if scale > best+1e-9 {
			best, cols, rows = scale, candidate, candidateRows
		}
	}
	return cols, rows, math.Min(best, honeycombMaxRadius)
}

func honeycombCenters(plot Rect, n, cols, rows int, radius float64) [][2]float64 {
	hexWidth := math.Sqrt(3) * radius
	extra := 0.
	if rows > 1 {
		extra = hexWidth / 2
	}
	gridWidth := float64(cols)*hexWidth + extra
	fullSpan := float64(cols-1)*hexWidth + extra
	left := plot.X + (plot.W-gridWidth)/2
	top := plot.Y + (plot.H-(1.5*float64(rows)+.5)*radius)/2 + radius
	centers := make([][2]float64, n)
	for i := range centers {
		row, column := i/cols, i%cols
		count := min(cols, n-row*cols)
		// Incomplete rows stay on the hexagonal lattice: shift by whole tile
		// widths rather than an arbitrary centring offset that would overlap
		// the row above. Rounded centring keeps the short row balanced.
		snap := 0.
		if count < cols {
			span := float64(count-1) * hexWidth
			snap = math.Round((fullSpan-span)/(2*hexWidth)) * hexWidth
		}
		x := left + hexWidth/2 + float64(row%2)*hexWidth/2 + snap + float64(column)*hexWidth
		y := top + float64(row)*1.5*radius
		centers[i] = [2]float64{x, y}
	}
	return centers
}

func honeycombPolygon(center [2]float64, radius float64) [][2]float64 {
	points := make([][2]float64, 6)
	for i := range points {
		angle := -math.Pi/2 + float64(i)*math.Pi/3
		points[i] = [2]float64{center[0] + radius*math.Cos(angle), center[1] + radius*math.Sin(angle)}
	}
	return points
}

func honeycombContains(center [2]float64, radius, x, y float64) bool {
	dx, dy := math.Abs(x-center[0]), math.Abs(y-center[1])
	return radius > 0 && dx <= math.Sqrt(3)*radius/2 && dy <= radius && dx+math.Sqrt(3)*dy <= math.Sqrt(3)*radius
}

func honeycombHit(c *HoneycombOptions, b Rect, x, y float64) (HoneycombSelection, bool) {
	layout := honeycombLayoutFor(b, c)
	if len(layout.centers) == 0 || !b.Contains(x, y) {
		return HoneycombSelection{}, false
	}
	for i, center := range layout.centers {
		if honeycombContains(center, layout.radius, x, y) {
			return honeycombTileAt(c, i)
		}
	}
	return HoneycombSelection{}, false
}

func honeycombNormalize(value, lo, hi float64) float64 {
	if hi <= lo {
		return .5
	}
	return max(0, min(1, (value-lo)/(hi-lo)))
}

func honeycombMix(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

// honeycombValueColor maps one value through ColorMap or the Colors/theme stops.
// It does not consult per-tile colour overrides, so legends always explain the
// shared value mapping.
func honeycombValueColor(c *HoneycombOptions, t Theme, value, lo, hi float64) color.NRGBA {
	if c.ColorMap != nil {
		return c.ColorMap(value, lo, hi)
	}
	stops := c.Colors
	reverse := false
	if len(stops) == 0 {
		stops = t.Chart[:]
		// Theme chart stops run light-to-dark. On a dark surface the scale is
		// reversed so high values become the brightest tiles.
		reverse = t.Dark
	}
	if len(stops) == 1 {
		return stops[0]
	}
	normalized := honeycombNormalize(value, lo, hi)
	if reverse {
		normalized = 1 - normalized
	}
	position := normalized * float64(len(stops)-1)
	index := min(len(stops)-2, int(math.Floor(position)))
	return honeycombMix(stops[index], stops[index+1], position-float64(index))
}

func honeycombTileColor(c *HoneycombOptions, t Theme, index int, lo, hi float64) color.NRGBA {
	tile := c.Tiles[index]
	if t.Dark && tile.DarkColor.A != 0 {
		return tile.DarkColor
	}
	if tile.Color.A != 0 {
		return tile.Color
	}
	return honeycombValueColor(c, t, tile.Value, lo, hi)
}

func honeycombFormat(c *HoneycombOptions, value float64) string {
	if c.ValueFormat != nil {
		return c.ValueFormat(value)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func honeycombTextInk(ink color.NRGBA) color.NRGBA {
	luminance := (.2126*float64(ink.R) + .7152*float64(ink.G) + .0722*float64(ink.B)) / 255
	if luminance > .55 {
		return color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0a, A: 255}
	}
	return color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfb, A: 255}
}

func (ui *UI) drawHoneycomb(r *Renderer, w *Widget, s State) {
	ui.skinPart(r, &PartPaint{Kind: PartChartFrame, Bounds: w.Bounds, State: s})
	r.honeycomb(w.Bounds, w.honeycomb, s)
}

// Honeycomb draws a hexagonal tile chart directly through the renderer. Use a
// honeycombKind widget for pointer, focus, keyboard and accessibility behaviour.
func (r *Renderer) honeycomb(b Rect, c *HoneycombOptions, s State) {
	if c == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	r.control(b, r.Theme.Corner(RadiusMD), s, func() {
		r.clip(b, r.Theme.Corner(RadiusMD), func() { r.honeycombContent(b, c) })
	})
}

func (r *Renderer) honeycombContent(b Rect, c *HoneycombOptions) {
	layout := honeycombLayoutFor(b, c)
	y := b.Y + 16
	if c.Title != "" {
		r.Text(Rect{b.X + 16, y, b.W - 32, 22}, c.Title, 16, 600, r.Theme.Foreground, false)
		y += 26
	}
	if c.Description != "" {
		r.Text(Rect{b.X + 16, y, b.W - 32, 20}, c.Description, 12, 400, r.Theme.MutedForeground, false)
	}
	if len(c.Tiles) == 0 {
		r.Text(layout.plot, "No data", 14, 400, r.Theme.MutedForeground, true)
		return
	}
	if layout.radius <= 0 || len(layout.centers) == 0 {
		return
	}
	active := c.Selection
	if c.Hover != nil {
		active = c.Hover
	}
	if active != nil {
		if refreshed, ok := honeycombTileAt(c, active.Index); ok {
			active = &refreshed
		} else {
			active = nil
		}
	}
	lo, hi := honeycombDomain(c)
	// Draw the highlighted tile last so its ring is not hidden by neighbours.
	for pass := 0; pass < 2; pass++ {
		for i := range c.Tiles {
			highlighted := active != nil && active.Index == i
			if highlighted != (pass == 1) {
				continue
			}
			r.honeycombTile(c, layout, i, highlighted, lo, hi)
		}
	}
	if !c.HideLegend {
		r.honeycombLegend(c, layout.legend)
	}
	if active != nil && !c.HideTooltip {
		r.honeycombTooltip(c, b, layout, *active)
	}
}

func (r *Renderer) honeycombTile(c *HoneycombOptions, layout honeycombLayout, index int, highlighted bool, lo, hi float64) {
	ink := honeycombTileColor(c, r.Theme, index, lo, hi)
	if highlighted {
		r.Polygon(honeycombPolygon(layout.centers[index], layout.radius+2), alpha(r.Theme.Foreground, .8))
	}
	fill := max(0, layout.radius-1)
	r.Polygon(honeycombPolygon(layout.centers[index], fill), ink)
	if c.HideValues || fill < 15 {
		return
	}
	value := honeycombFormat(c, c.Tiles[index].Value)
	size := max(9, min(12, fill*.3))
	width, _ := r.Measure(value, size, 600)
	if width > fill*1.45 {
		return
	}
	center := layout.centers[index]
	r.Text(Rect{center[0] - width/2, center[1] - 8, width, 16}, value, size, 600, honeycombTextInk(ink), true)
}

func (r *Renderer) honeycombLegend(c *HoneycombOptions, b Rect) {
	if c.HideLegend || len(c.Tiles) == 0 || b.W <= 0 || b.H <= 0 {
		return
	}
	lo, hi := honeycombDomain(c)
	if hi <= lo {
		r.Fill(Rect{b.X, b.Y + 7, 9, 9}, 2, honeycombValueColor(c, r.Theme, lo, lo, hi))
		text := "All values " + honeycombFormat(c, lo)
		width, _ := r.Measure(text, 11, 400)
		r.Text(Rect{b.X + 14, b.Y, min(width, max(0, b.W-14)), b.H}, text, 11, 400, r.Theme.MutedForeground, false)
		return
	}
	start := honeycombFormat(c, lo)
	end := honeycombFormat(c, hi)
	startWidth, _ := r.Measure(start, 11, 400)
	endWidth, _ := r.Measure(end, 11, 400)
	bar := Rect{b.X + startWidth + 8, b.Y + 7, max(0, b.W-startWidth-endWidth-16), 8}
	r.Text(Rect{b.X, b.Y, startWidth, b.H}, start, 11, 400, r.Theme.MutedForeground, false)
	for i := 0; i < 5; i++ {
		segment := Rect{bar.X + bar.W*float64(i)/5, bar.Y, bar.W / 5, bar.H}
		value := lo + (hi-lo)*float64(i)/4
		r.Fill(segment, 1, honeycombValueColor(c, r.Theme, value, lo, hi))
	}
	r.Text(Rect{b.X + b.W - endWidth, b.Y, endWidth, b.H}, end, 11, 400, r.Theme.MutedForeground, false)
}

func (r *Renderer) honeycombTooltip(c *HoneycombOptions, b Rect, layout honeycombLayout, selection HoneycombSelection) {
	label := selection.Label
	value := "Value  " + honeycombFormat(c, selection.Value)
	if !strings.EqualFold(selection.Label, selection.Key) {
		label += "  " + selection.Key
	}
	w1, _ := r.Measure(label, 11, 500)
	w2, _ := r.Measure(value, 12, 500)
	width := min(max(w1, w2)+32, max(0, b.W-16))
	center := layout.centers[selection.Index]
	x := center[0] + layout.radius + 10
	y := center[1] - 26
	x = max(b.X+8, min(b.X+b.W-width-8, x))
	y = max(b.Y+8, min(b.Y+b.H-60, y))
	lo, hi := honeycombDomain(c)
	tip := Rect{x, y, width, 52}
	r.Fill(tip, r.Theme.Corner(RadiusSM), r.Theme.Popover)
	r.Border(tip, r.Theme.Corner(RadiusSM), 1, r.Theme.Border)
	r.clip(tip.Inset(8), 0, func() {
		r.Text(Rect{tip.X + 10, tip.Y + 6, tip.W - 20, 18}, label, 11, 500, r.Theme.PopoverForeground, false)
		r.Fill(Rect{tip.X + 10, tip.Y + 30, 7, 7}, 2, honeycombTileColor(c, r.Theme, selection.Index, lo, hi))
		r.Text(Rect{tip.X + 22, tip.Y + 25, tip.W - 32, 20}, value, 12, 500, r.Theme.PopoverForeground, false)
	})
}

func (ui *UI) honeycombPointerMove(x, y float64) {
	for _, w := range ui.widgets {
		if w.Kind != honeycombKind || w.honeycomb == nil {
			continue
		}
		w.honeycomb.Hover = nil
		if ui.hover != w.ID || !ui.available(w) {
			continue
		}
		if selection, ok := honeycombHit(w.honeycomb, ui.worldBounds(w), x, y); ok {
			w.honeycomb.Hover = &selection
		}
	}
}

func (ui *UI) honeycombPointerDown(w *Widget, x, y float64) bool {
	if w == nil || w.Kind != honeycombKind || w.honeycomb == nil {
		return false
	}
	if selection, ok := honeycombHit(w.honeycomb, ui.worldBounds(w), x, y); ok {
		_ = ui.setHoneycombSelection(w.ID, selection.Index)
	}
	return true
}

func (ui *UI) honeycombKey(w *Widget, key Key) bool {
	if w == nil || w.Kind != honeycombKind || w.honeycomb == nil {
		return false
	}
	c := w.honeycomb
	if len(c.Tiles) == 0 {
		return false
	}
	index := 0
	selected := c.Selection != nil
	if selected {
		index = c.Selection.Index
	}
	layout := honeycombLayoutFor(w.Bounds, c)
	columns := max(1, layout.cols)
	switch key {
	case KeyRight:
		if selected {
			index++
		}
	case KeyLeft:
		if selected {
			index--
		}
	case KeyDown:
		if selected {
			index += columns
		}
	case KeyUp:
		if selected {
			index -= columns
		}
	case KeyHome:
		index = 0
	case KeyEnd:
		index = len(c.Tiles) - 1
	case KeyEnter, KeySpace:
		if selected {
			if selection, ok := honeycombTileAt(c, index); ok {
				ui.emit(w, Commit, selection)
			}
		}
		return true
	case KeyEscape:
		c.Hover = nil
		_ = ui.setHoneycombSelection(w.ID, -1)
		return true
	default:
		return false
	}
	c.Hover = nil
	_ = ui.setHoneycombSelection(w.ID, max(0, min(len(c.Tiles)-1, index)))
	return true
}
