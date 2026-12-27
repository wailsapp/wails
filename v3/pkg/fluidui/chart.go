package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
)

const ChartKind Kind = "chart"

// ChartType selects a native chart geometry. The zero value is a line chart.
type ChartType string

const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)

// ChartSeries maps one value to each ChartOptions.Labels entry. An omitted
// colour uses the theme palette; DarkColor optionally overrides Color in dark mode.
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}

// ChartOptions describes categorical data. Line, area and grouped bar charts
// accept multiple series. Pie, donut and radial charts accept one nonnegative
// series; Colors optionally supplies a colour per category. A radial chart shows
// each value as a concentric progress arc against Max (or the largest value).
// Treemap charts use Nodes instead of Labels and Series, tiling hierarchical
// values into nested rectangles.
//
// Cartesian domains include zero unless Min/Max override the bounds. Axes,
// legends and tooltips are visible by default. Selection is updated on click or
// keyboard navigation; hover is temporary. Change carries ChartSelection, or nil
// when Escape clears selection. Options and data must not be mutated during Draw.
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes              []ChartNode
	Title, Description string
	// EmptyText is what a chart with no data says in its plot, muted;
	// empty means "No data". A chart waiting for a choice says what to
	// choose ("Choose a project").
	EmptyText                         string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	// TooltipFormat formats the value a tooltip shows; nil uses
	// ValueFormat. A chart whose axis ticks are compact ("£4.5k") can show
	// the hovered value in full ("£4,500.00").
	TooltipFormat func(float64) string
	Selection     *ChartSelection
	hover         *ChartSelection
}

// ChartSelection identifies an actual value, not a screen coordinate. The
// indices are authoritative; labels and Value are refreshed from the dataset.
// Treemap selections also carry the node Key and its root-to-node Path.
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}

func chartCircular(c *ChartOptions) bool {
	return c.Type == ChartPie || c.Type == ChartDonut || c.Type == ChartRadial
}

func validateChart(w *Widget) error {
	c := w.Chart
	if c == nil {
		return fmt.Errorf("chart requires ChartOptions")
	}
	switch c.Type {
	case "", ChartLine, ChartArea, ChartBar, ChartPie, ChartDonut, ChartRadial, ChartTreemap:
	default:
		return fmt.Errorf("unsupported chart type %q", c.Type)
	}
	if c.Type == ChartTreemap {
		return validateChartTreemap(c)
	}
	if len(c.Labels) == 0 && len(c.Series) == 0 {
		if c.Selection != nil {
			return fmt.Errorf("empty chart cannot have a selection")
		}
		return nil
	}
	if len(c.Labels) == 0 || len(c.Labels) > 4096 || len(c.Series) == 0 || len(c.Series) > 16 {
		return fmt.Errorf("chart requires 1–4096 labels and 1–16 series")
	}
	if chartCircular(c) && (len(c.Series) != 1 || len(c.Labels) > 64) {
		return fmt.Errorf("circular chart requires one series and at most 64 labels")
	}
	if len(c.Colors) != 0 && len(c.Colors) != len(c.Labels) {
		return fmt.Errorf("chart Colors must match Labels")
	}
	keys := make(map[string]bool, len(c.Series))
	total := 0.
	for _, s := range c.Series {
		if s.Key == "" || keys[s.Key] || len(s.Values) != len(c.Labels) {
			return fmt.Errorf("chart series requires a unique Key and one value per label")
		}
		keys[s.Key] = true
		for _, value := range s.Values {
			if !finite(value) || chartCircular(c) && value < 0 {
				return fmt.Errorf("chart values must be finite; circular values must be nonnegative")
			}
			if chartCircular(c) {
				total += value
			}
		}
	}
	if !finite(total) {
		return fmt.Errorf("circular chart total exceeds the supported numeric range")
	}
	if c.Min != nil && !finite(*c.Min) || c.Max != nil && !finite(*c.Max) {
		return fmt.Errorf("chart domain must be finite")
	}
	if c.Type == ChartRadial && c.Min != nil && *c.Min != 0 {
		return fmt.Errorf("radial chart Min must be zero")
	}
	if (c.Type == ChartPie || c.Type == ChartDonut) && (c.Min != nil || c.Max != nil) {
		return fmt.Errorf("pie and donut charts derive proportions from their total, not Min or Max")
	}
	lo, hi := chartDomain(c)
	if hi <= lo || !finite(hi-lo) {
		return fmt.Errorf("chart domain requires a finite Max greater than Min")
	}
	if c.Selection != nil {
		s, ok := chartSelection(c, c.Selection.Index, c.Selection.Series)
		if !ok {
			return fmt.Errorf("chart selection is outside the dataset")
		}
		c.Selection = &s
	}
	return nil
}

func chartDomain(c *ChartOptions) (lo, hi float64) {
	lo, hi = chartDataDomain(c)
	if c.Min == nil && c.Max == nil && !chartCircular(c) && c.Type != ChartTreemap {
		lo, hi, _ = chartNiceDomain(lo, hi, chartWholeData(c)) // chart_ticks.go
	}
	return lo, hi
}

// chartDataDomain is the range the chart's values and zero span, or the
// Min and Max given.
func chartDataDomain(c *ChartOptions) (lo, hi float64) {
	for _, s := range c.Series {
		for _, value := range s.Values {
			lo, hi = min(lo, value), max(hi, value)
		}
	}
	if lo == hi {
		hi = lo + 1
	}
	if c.Min != nil {
		lo = *c.Min
	}
	if c.Max != nil {
		hi = *c.Max
	}
	return lo, hi
}

func chartSelection(c *ChartOptions, index, series int) (ChartSelection, bool) {
	if c == nil || series < 0 || series >= len(c.Series) || index < 0 || index >= len(c.Labels) || index >= len(c.Series[series].Values) {
		return ChartSelection{}, false
	}
	s := c.Series[series]
	return ChartSelection{Index: index, Series: series, Label: c.Labels[index], SeriesKey: s.Key, Value: s.Values[index]}, true
}

// SetChartSelection selects a point and emits Change if it differs. Pass -1 for
// both indices to clear selection. For a treemap, index addresses the node in
// pre-order and series is ignored. It does not move keyboard focus.
func (ui *UI) SetChartSelection(id string, index, series int) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ChartKind || w.Chart == nil {
		return fmt.Errorf("%q is not a chart", id)
	}
	if index == -1 && series == -1 {
		ui.setChartSelection(w, nil)
		return nil
	}
	var s ChartSelection
	var ok bool
	if w.Chart.Type == ChartTreemap {
		s, ok = chartTreemapSelectionAt(w.Chart, index)
	} else {
		s, ok = chartSelection(w.Chart, index, series)
	}
	if !ok {
		return fmt.Errorf("chart selection is outside the dataset")
	}
	ui.setChartSelection(w, &s)
	return nil
}

// SetChartTreemapSelection selects a treemap node by its stable Key and emits
// Change if it differs. Pass an empty key to clear selection.
func (ui *UI) SetChartTreemapSelection(id, key string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ChartKind || w.Chart == nil || w.Chart.Type != ChartTreemap {
		return fmt.Errorf("%q is not a treemap chart", id)
	}
	if key == "" {
		ui.setChartSelection(w, nil)
		return nil
	}
	s, ok := chartTreemapSelectionByKey(w.Chart, key)
	if !ok {
		return fmt.Errorf("treemap selection is outside the dataset")
	}
	ui.setChartSelection(w, &s)
	return nil
}

func (ui *UI) setChartSelection(w *Widget, selection *ChartSelection) {
	c := w.Chart
	if c.Selection == nil && selection == nil || c.Selection != nil && selection != nil && *c.Selection == *selection {
		return
	}
	c.Selection = selection
	if selection == nil {
		ui.emit(w, Change, nil)
	} else {
		ui.emit(w, Change, *selection)
	}
}

// ChartSelection returns the persistent selection, excluding temporary hover.
func (ui *UI) ChartSelection(id string) (ChartSelection, bool) {
	w := ui.byID[id]
	if w == nil || w.Kind != ChartKind || w.Chart == nil || w.Chart.Selection == nil {
		return ChartSelection{}, false
	}
	if w.Chart.Type == ChartTreemap {
		if w.Chart.Selection.Key != "" {
			return chartTreemapSelectionByKey(w.Chart, w.Chart.Selection.Key)
		}
		return chartTreemapSelectionAt(w.Chart, w.Chart.Selection.Index)
	}
	return chartSelection(w.Chart, w.Chart.Selection.Index, w.Chart.Selection.Series)
}

func (ui *UI) chartKey(w *Widget, key Key) bool {
	if w == nil || w.Kind != ChartKind || w.Chart == nil {
		return false
	}
	c := w.Chart
	if c.Type == ChartTreemap {
		return ui.chartTreemapKey(w, key)
	}
	if len(c.Labels) == 0 || len(c.Series) == 0 {
		return false
	}
	index, series := 0, 0
	selected := c.Selection != nil
	if selected {
		index, series = c.Selection.Index, c.Selection.Series
	}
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
			series++
		}
	case KeyUp:
		if selected {
			series--
		}
	case KeyHome:
		index = 0
	case KeyEnd:
		index = len(c.Labels) - 1
	case KeyEnter, KeySpace:
		if s, ok := chartSelection(c, index, series); ok {
			ui.emit(w, Commit, s)
		}
		return true
	case KeyEscape:
		c.hover = nil
		_ = ui.SetChartSelection(w.ID, -1, -1)
		return true
	default:
		return false
	}
	c.hover = nil
	_ = ui.SetChartSelection(w.ID, max(0, min(len(c.Labels)-1, index)), max(0, min(len(c.Series)-1, series)))
	return true
}

func (ui *UI) chartPointerMove(x, y float64) {
	for _, w := range ui.widgets {
		if w.Kind != ChartKind || w.Chart == nil {
			continue
		}
		w.Chart.hover = nil
		if ui.hover != w.ID || !ui.available(w) {
			continue
		}
		if s, ok := chartHit(w.Chart, ui.worldBounds(w), x, y); ok {
			w.Chart.hover = &s
		}
	}
}

func (ui *UI) chartPointerDown(w *Widget, x, y float64) bool {
	if w == nil || w.Kind != ChartKind || w.Chart == nil {
		return false
	}
	if s, ok := chartHit(w.Chart, ui.worldBounds(w), x, y); ok {
		_ = ui.SetChartSelection(w.ID, s.Index, s.Series)
	}
	return true
}

type chartLayout struct{ plot, legend Rect }

func chartLayoutFor(b Rect, c *ChartOptions) chartLayout {
	plot := b.Inset(16)
	if c.Title != "" {
		plot.Y += 26
		plot.H -= 26
	}
	if c.Description != "" {
		// Leaves room for the top axis label, which is centred on the plot's edge.
		plot.Y += 28
		plot.H -= 28
	}
	legend := Rect{}
	if !c.HideLegend {
		legend = Rect{plot.X, plot.Y + plot.H - 22, plot.W, 22}
		plot.H -= 34
	}
	if !chartCircular(c) && c.Type != ChartTreemap && !c.HideAxes {
		plot.X += 44
		plot.W -= 48
		plot.H -= 24
		if c.Title != "" && c.Description == "" {
			// The top tick's label is centred on the top gridline: keep
			// it clear of the title. A description already leaves room
			// for it.
			plot.Y += chartTitleClearance
			plot.H -= chartTitleClearance
		}
	}
	plot.W, plot.H = max(0, plot.W), max(0, plot.H)
	return chartLayout{plot: plot, legend: legend}
}

func chartX(c *ChartOptions, plot Rect, index int) float64 {
	if c.Type == ChartBar {
		return plot.X + (float64(index)+.5)*plot.W/float64(len(c.Labels))
	}
	if len(c.Labels) <= 1 {
		return plot.X + plot.W/2
	}
	return plot.X + float64(index)*plot.W/float64(len(c.Labels)-1)
}

func chartY(value, lo, hi float64, plot Rect) float64 {
	return plot.Y + (1-(value-lo)/(hi-lo))*plot.H
}

func chartBarRect(c *ChartOptions, plot Rect, index, series int, lo, hi float64) Rect {
	slot := plot.W / float64(len(c.Labels))
	width := slot * .76 / float64(len(c.Series))
	x := chartX(c, plot, index) - slot*.38 + float64(series)*width
	base := chartY(max(lo, min(hi, 0)), lo, hi, plot)
	y := chartY(c.Series[series].Values[index], lo, hi, plot)
	return Rect{x + width*.06, min(y, base), width * .88, math.Abs(base - y)}
}

func chartHit(c *ChartOptions, b Rect, x, y float64) (ChartSelection, bool) {
	plot := chartLayoutFor(b, c).plot
	if c.Type == ChartTreemap {
		return chartTreemapHit(c, plot, x, y)
	}
	if len(c.Labels) == 0 || len(c.Series) == 0 || !plot.Contains(x, y) {
		return ChartSelection{}, false
	}
	if chartCircular(c) {
		return chartCircularHit(c, plot, x, y)
	}
	index := 0
	if c.Type == ChartBar {
		index = min(len(c.Labels)-1, int((x-plot.X)/plot.W*float64(len(c.Labels))))
	} else if len(c.Labels) > 1 {
		index = int(math.Round((x - plot.X) / plot.W * float64(len(c.Labels)-1)))
	}
	lo, hi := chartDomain(c)
	series, distance := 0, math.Inf(1)
	for i, s := range c.Series {
		d := math.Abs(chartY(s.Values[index], lo, hi, plot) - y)
		if c.Type == ChartBar {
			bar := chartBarRect(c, plot, index, i, lo, hi)
			d = math.Abs(bar.X + bar.W/2 - x)
		}
		if d < distance {
			series, distance = i, d
		}
	}
	return chartSelection(c, index, series)
}

func chartCircularGeometry(plot Rect) (x, y, radius float64) {
	return plot.X + plot.W/2, plot.Y + plot.H/2, max(0, min(plot.W, plot.H)/2-4)
}

func chartCircularHit(c *ChartOptions, plot Rect, x, y float64) (ChartSelection, bool) {
	cx, cy, radius := chartCircularGeometry(plot)
	distance := math.Hypot(x-cx, y-cy)
	if radius <= 0 || distance > radius {
		return ChartSelection{}, false
	}
	if c.Type == ChartRadial {
		step := radius * .72 / float64(len(c.Labels))
		index := int((radius - distance) / step)
		if index < 0 || index >= len(c.Labels) || (radius-distance)-float64(index)*step > step*.72 {
			return ChartSelection{}, false
		}
		return chartSelection(c, index, 0)
	}
	if c.Type == ChartDonut && distance < radius*.62 {
		return ChartSelection{}, false
	}
	angle := math.Mod(math.Atan2(y-cy, x-cx)+math.Pi/2+2*math.Pi, 2*math.Pi)
	total := chartTotal(c)
	if total == 0 {
		return ChartSelection{}, false
	}
	end := 0.
	for i, value := range c.Series[0].Values {
		end += value / total * 2 * math.Pi
		if angle < end && value > 0 {
			return chartSelection(c, i, 0)
		}
	}
	return ChartSelection{}, false
}

func chartTotal(c *ChartOptions) float64 {
	total := 0.
	if len(c.Series) > 0 {
		for _, v := range c.Series[0].Values {
			total += v
		}
	}
	return total
}

func chartPalette(t Theme, index int) color.NRGBA {
	return t.Chart[index%len(t.Chart)]
}

func chartColor(c *ChartOptions, t Theme, index int) color.NRGBA {
	if chartCircular(c) {
		if len(c.Colors) > index && c.Colors[index].A != 0 {
			return c.Colors[index]
		}
	} else if index < len(c.Series) {
		s := c.Series[index]
		if t.Dark && s.DarkColor.A != 0 {
			return s.DarkColor
		}
		if s.Color.A != 0 {
			return s.Color
		}
	}
	return chartPalette(t, index)
}

// chartTooltipFormat is value as a tooltip shows it: TooltipFormat when
// set, else as the axis does.
func chartTooltipFormat(c *ChartOptions, value float64) string {
	if c.TooltipFormat != nil {
		return c.TooltipFormat(value)
	}
	return chartFormat(c, value)
}

func chartFormat(c *ChartOptions, value float64) string {
	if c.ValueFormat != nil {
		return c.ValueFormat(value)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func chartSeriesLabel(s ChartSeries) string {
	if s.Label != "" {
		return s.Label
	}
	return s.Key
}

func (ui *UI) drawChart(r *Renderer, w *Widget, s State) {
	ui.skinPart(r, &PartPaint{Kind: PartChartFrame, Bounds: w.Bounds, State: s})
	r.Chart(w.Bounds, w.Chart, s)
}

// Chart draws directly through the selected renderer's vector and text APIs.
// Use a ChartKind widget for pointer, focus and keyboard behaviour.
func (r *Renderer) Chart(b Rect, c *ChartOptions, s State) {
	if c == nil || b.W <= 0 || b.H <= 0 {
		return
	}
	r.control(b, r.Theme.Corner(RadiusMD), s, func() { r.clip(b, r.Theme.Corner(RadiusMD), func() { r.chartContent(b, c) }) })
}

func (r *Renderer) chartContent(b Rect, c *ChartOptions) {
	layout := chartLayoutFor(b, c)
	y := b.Y + 16
	if c.Title != "" {
		r.Text(Rect{b.X + 16, y, b.W - 32, 22}, c.Title, 16, 600, r.Theme.Foreground, false)
		y += 26
	}
	if c.Description != "" {
		r.Text(Rect{b.X + 16, y, b.W - 32, 20}, c.Description, 12, 400, r.Theme.MutedForeground, false)
	}
	empty := c.EmptyText
	if empty == "" {
		empty = "No data"
	}
	if c.Type == ChartTreemap {
		if len(c.Nodes) == 0 {
			r.Text(layout.plot, empty, 14, 400, r.Theme.MutedForeground, true)
			return
		}
	} else if len(c.Labels) == 0 || len(c.Series) == 0 {
		r.Text(layout.plot, empty, 14, 400, r.Theme.MutedForeground, true)
		return
	}
	if layout.plot.W <= 0 || layout.plot.H <= 0 {
		return
	}
	active := c.Selection
	if c.hover != nil {
		active = c.hover
	}
	if active != nil {
		var refreshed ChartSelection
		var ok bool
		if c.Type == ChartTreemap {
			refreshed, ok = chartTreemapSelectionByKey(c, active.Key)
		} else {
			refreshed, ok = chartSelection(c, active.Index, active.Series)
		}
		if ok {
			active = &refreshed
		} else {
			active = nil
		}
	}
	switch {
	case c.Type == ChartTreemap:
		r.chartTreemap(c, layout.plot, active)
	case chartCircular(c):
		r.chartCircular(c, layout.plot, active)
	default:
		r.chartCartesian(c, layout.plot, active)
	}
	if !c.HideLegend {
		r.chartLegend(c, layout.legend)
	}
	if active != nil && !c.HideTooltip {
		r.chartTooltip(c, b, layout.plot, *active)
	}
}

func (r *Renderer) chartCartesian(c *ChartOptions, plot Rect, active *ChartSelection) {
	lo, hi := chartDomain(c)
	if !c.HideAxes {
		r.chartAxes(c, plot, lo, hi)
	}
	r.clip(plot.Inset(-4), 0, func() {
		for si, s := range c.Series {
			ink := chartColor(c, r.Theme, si)
			points := make([][2]float64, len(s.Values))
			for i, value := range s.Values {
				points[i] = [2]float64{chartX(c, plot, i), chartY(value, lo, hi, plot)}
				if c.Type == ChartBar {
					r.Fill(chartBarRect(c, plot, i, si, lo, hi), min(4, plot.W/float64(len(c.Labels)*len(c.Series))*.15), ink)
				}
			}
			if c.Type == ChartBar {
				continue
			}
			if c.Type == ChartArea {
				base := chartY(max(lo, min(hi, 0)), lo, hi, plot)
				for _, polygon := range chartAreaPolygons(points, base) {
					r.Polygon(polygon, alpha(ink, .18))
				}
			}
			r.line(points, 2.25, ink)
			if len(points) <= 32 {
				for _, p := range points {
					r.Fill(Rect{p[0] - 3, p[1] - 3, 6, 6}, 3, ink)
				}
			}
		}
		if active != nil {
			x := chartX(c, plot, active.Index)
			r.line([][2]float64{{x, plot.Y}, {x, plot.Y + plot.H}}, 1, r.Theme.MutedForeground)
			if c.Type == ChartBar {
				bar := chartBarRect(c, plot, active.Index, active.Series, lo, hi)
				r.Border(bar.Inset(-2), 4, 2, r.Theme.Foreground)
			} else {
				y := chartY(active.Value, lo, hi, plot)
				r.Fill(Rect{x - 5, y - 5, 10, 10}, 5, r.Theme.Background)
				r.Fill(Rect{x - 3, y - 3, 6, 6}, 3, chartColor(c, r.Theme, active.Series))
			}
		}
	})
}

// Splitting segments that cross zero prevents self-intersecting area polygons.
func chartAreaPolygons(points [][2]float64, base float64) [][][2]float64 {
	polygons := make([][][2]float64, 0, max(0, len(points)-1))
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		switch {
		case a[1] == base && b[1] == base:
			continue
		case a[1] == base:
			polygons = append(polygons, [][2]float64{a, b, {b[0], base}})
		case b[1] == base:
			polygons = append(polygons, [][2]float64{a, b, {a[0], base}})
		case (a[1]-base)*(b[1]-base) < 0:
			x := a[0] + (b[0]-a[0])*(base-a[1])/(b[1]-a[1])
			polygons = append(polygons, [][2]float64{a, {x, base}, {a[0], base}}, [][2]float64{{x, base}, b, {b[0], base}})
		default:
			polygons = append(polygons, [][2]float64{a, b, {b[0], base}, {a[0], base}})
		}
	}
	return polygons
}

func (r *Renderer) chartAxes(c *ChartOptions, plot Rect, lo, hi float64) {
	for _, value := range chartTicks(c, lo, hi) {
		y := chartY(value, lo, hi, plot)
		r.line([][2]float64{{plot.X, y}, {plot.X + plot.W, y}}, 1, r.Theme.Border)
		label := chartFormat(c, value)
		width, _ := r.Measure(label, 11, 400)
		r.clip(Rect{plot.X - 44, y - 9, 38, 18}, 0, func() {
			r.Text(Rect{plot.X - 6 - width, y - 9, width, 18}, label, 11, 400, r.Theme.MutedForeground, false)
		})
	}
	stride, box := r.chartXLabelStride(c, plot)
	for i, label := range c.Labels {
		if i%stride != 0 {
			continue
		}
		x := chartX(c, plot, i)
		r.clip(Rect{x - box/2, plot.Y + 5 + plot.H, box, 18}, 0, func() {
			r.Text(Rect{x - box/2, plot.Y + 5 + plot.H, box, 18}, label, 11, 400, r.Theme.MutedForeground, true)
		})
	}
}

func (r *Renderer) chartCircular(c *ChartOptions, plot Rect, active *ChartSelection) {
	x, y, radius := chartCircularGeometry(plot)
	if radius <= 0 {
		return
	}
	if c.Type == ChartRadial {
		_, maximum := chartDomain(c)
		step := radius * .72 / float64(len(c.Labels))
		for i, value := range c.Series[0].Values {
			outer := radius - float64(i)*step
			inner := outer - step*.72
			r.chartArc(x, y, inner, outer, -math.Pi/2, 2*math.Pi, r.Theme.Muted)
			var ink color.Color = chartColor(c, r.Theme, i)
			if active != nil && active.Index != i {
				ink = alpha(ink, .4)
			}
			r.chartArc(x, y, inner, outer, -math.Pi/2, max(0, min(1, value/maximum))*2*math.Pi, ink)
		}
		return
	}
	total := chartTotal(c)
	if total == 0 {
		r.Text(plot, "No nonzero values", 12, 400, r.Theme.MutedForeground, true)
		return
	}
	inner := 0.
	if c.Type == ChartDonut {
		inner = radius * .62
	}
	angle := -math.Pi / 2
	for i, value := range c.Series[0].Values {
		sweep := value / total * 2 * math.Pi
		var ink color.Color = chartColor(c, r.Theme, i)
		if active != nil && active.Index != i {
			ink = alpha(ink, .4)
		}
		r.chartArc(x, y, inner, radius, angle, sweep, ink)
		angle += sweep
	}
	if c.Type == ChartDonut {
		r.Text(Rect{x - inner, y - 16, inner * 2, 24}, chartFormat(c, total), 22, 600, r.Theme.Foreground, true)
		r.Text(Rect{x - inner, y + 10, inner * 2, 18}, "Total", 11, 400, r.Theme.MutedForeground, true)
	}
}

// Each sector spans at most a half turn so an annulus has no polygon hole or
// self-intersection. The inner region stays transparent on every backend.
func (r *Renderer) chartArc(x, y, inner, outer, start, sweep float64, ink color.Color) {
	if sweep <= 0 || outer <= inner {
		return
	}
	parts := max(1, int(math.Ceil(sweep/math.Pi)))
	for part := 0; part < parts; part++ {
		a := start + sweep*float64(part)/float64(parts)
		span := sweep / float64(parts)
		steps := max(2, int(math.Ceil(span*outer/4)))
		points := make([][2]float64, 0, 2*(steps+1))
		for i := 0; i <= steps; i++ {
			angle := a + span*float64(i)/float64(steps)
			points = append(points, [2]float64{x + outer*math.Cos(angle), y + outer*math.Sin(angle)})
		}
		if inner == 0 {
			points = append(points, [2]float64{x, y})
		} else {
			for i := steps; i >= 0; i-- {
				angle := a + span*float64(i)/float64(steps)
				points = append(points, [2]float64{x + inner*math.Cos(angle), y + inner*math.Sin(angle)})
			}
		}
		r.Polygon(points, ink)
	}
}

func (r *Renderer) chartLegend(c *ChartOptions, b Rect) {
	count := len(c.Series)
	if chartCircular(c) {
		count = len(c.Labels)
	}
	if c.Type == ChartTreemap {
		count = len(c.Nodes)
	}
	x := b.X
	for i := 0; i < count; i++ {
		label := ""
		switch {
		case c.Type == ChartTreemap:
			label = chartNodeLabel(c.Nodes[i])
		case chartCircular(c):
			label = c.Labels[i]
		default:
			label = chartSeriesLabel(c.Series[i])
		}
		width, _ := r.Measure(label, 11, 400)
		if x+width+18 > b.X+b.W {
			r.Text(Rect{x, b.Y, max(0, b.X+b.W-x), b.H}, "…", 11, 400, r.Theme.MutedForeground, false)
			break
		}
		ink := chartColor(c, r.Theme, i)
		if c.Type == ChartTreemap {
			ink = chartTreemapTopColor(c, r.Theme, i)
		}
		r.Fill(Rect{x, b.Y + (b.H-8)/2, 8, 8}, 2, ink)
		r.Text(Rect{x + 13, b.Y, width, b.H}, label, 11, 400, r.Theme.MutedForeground, false)
		x += width + 28
	}
}

func (r *Renderer) chartTooltip(c *ChartOptions, b, plot Rect, s ChartSelection) {
	label := s.Label
	line := chartTooltipFormat(c, s.Value)
	if c.Type != ChartTreemap {
		line = chartSeriesLabel(c.Series[s.Series]) + "  " + chartTooltipFormat(c, s.Value)
	}
	index := s.Series
	ink := chartColor(c, r.Theme, index)
	switch {
	case c.Type == ChartTreemap:
		label = s.Path
		if label == "" {
			label = s.Label
		}
		ink = chartTreemapNodeColor(c, r.Theme, s.Key)
	case chartCircular(c):
		index = s.Index
		ink = chartColor(c, r.Theme, index)
	}
	w1, _ := r.Measure(label, 11, 500)
	w2, _ := r.Measure(line, 12, 500)
	width := min(max(w1, w2)+32, max(0, b.W-16))
	x := plot.X + plot.W - width - 4
	if !chartCircular(c) && c.Type != ChartTreemap {
		x = chartX(c, plot, s.Index) + 12
	}
	x = max(b.X+8, min(b.X+b.W-width-8, x))
	tip := Rect{x, max(b.Y+8, plot.Y+8), width, 52}
	r.Fill(tip, r.Theme.Corner(RadiusSM), r.Theme.Popover)
	r.Border(tip, r.Theme.Corner(RadiusSM), 1, r.Theme.Border)
	r.clip(tip.Inset(8), 0, func() {
		r.Text(Rect{tip.X + 10, tip.Y + 6, tip.W - 20, 18}, label, 11, 500, r.Theme.PopoverForeground, false)
		r.Fill(Rect{tip.X + 10, tip.Y + 30, 7, 7}, 2, ink)
		r.Text(Rect{tip.X + 22, tip.Y + 25, tip.W - 32, 20}, line, 12, 500, r.Theme.PopoverForeground, false)
	})
}
