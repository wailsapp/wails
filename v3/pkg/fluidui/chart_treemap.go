package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strings"
)

const chartTreemapMaxNodes = 4096

// ChartNode is one rectangle in a ChartTreemap hierarchy. Key must be nonempty
// and unique across the tree; Label defaults to Key. A leaf's nonpositive Value
// and its rectangle are omitted. A branch is sized by the sum of its children,
// or by its own Value when that is larger, leaving the difference as unlabelled
// space. Color and DarkColor tint the node and its descendants unless a
// descendant supplies its own colour.
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}

func chartNodeLabel(n ChartNode) string {
	if n.Label != "" {
		return n.Label
	}
	return n.Key
}

// chartTreemapSize returns a node's rendered weight. Invalid values are caught
// during validation; nonpositive leaves simply contribute no area.
func chartTreemapSize(n *ChartNode) float64 {
	if n == nil {
		return 0
	}
	if len(n.Children) == 0 {
		if n.Value > 0 && finite(n.Value) {
			return n.Value
		}
		return 0
	}
	total := 0.
	for i := range n.Children {
		total += chartTreemapSize(&n.Children[i])
	}
	if n.Value > total && finite(n.Value) {
		return n.Value
	}
	return total
}

func validateChartTreemap(c *ChartOptions) error {
	if len(c.Labels) != 0 || len(c.Series) != 0 {
		return fmt.Errorf("treemap charts use Nodes, not Labels and Series")
	}
	count := 0
	keys := make(map[string]bool)
	var walk func(nodes []ChartNode) error
	walk = func(nodes []ChartNode) error {
		for i := range nodes {
			n := &nodes[i]
			count++
			if count > chartTreemapMaxNodes {
				return fmt.Errorf("treemap accepts at most %d nodes", chartTreemapMaxNodes)
			}
			if n.Key == "" || keys[n.Key] {
				return fmt.Errorf("treemap nodes require unique nonempty Keys")
			}
			keys[n.Key] = true
			if !finite(n.Value) {
				return fmt.Errorf("treemap values must be finite")
			}
			if n.Value < 0 {
				return fmt.Errorf("treemap values must be nonnegative")
			}
			if err := walk(n.Children); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(c.Nodes); err != nil {
		return err
	}
	if len(c.Nodes) == 0 {
		if c.Selection != nil {
			return fmt.Errorf("empty chart cannot have a selection")
		}
		return nil
	}
	if c.Selection != nil {
		var selection ChartSelection
		var ok bool
		if c.Selection.Key != "" {
			selection, ok = chartTreemapSelectionByKey(c, c.Selection.Key)
		} else {
			selection, ok = chartTreemapSelectionAt(c, c.Selection.Index)
		}
		if !ok {
			return fmt.Errorf("chart selection is outside the dataset")
		}
		c.Selection = &selection
	}
	return nil
}

// chartTreemapSelectable lists every rendered node in pre-order. Selection
// indices address this list, which is stable for a given dataset.
func chartTreemapSelectable(c *ChartOptions) []ChartSelection {
	if c == nil {
		return nil
	}
	selections := make([]ChartSelection, 0)
	var walk func(nodes []ChartNode, path []string)
	walk = func(nodes []ChartNode, path []string) {
		for i := range nodes {
			n := &nodes[i]
			label := chartNodeLabel(*n)
			nodePath := appendPath(path, label)
			if size := chartTreemapSize(n); size > 0 {
				selections = append(selections, ChartSelection{
					Index: len(selections), Series: 0,
					Label: label, SeriesKey: n.Key, Value: size,
					Key: n.Key, Path: strings.Join(nodePath, " / "),
				})
			}
			if len(n.Children) > 0 {
				walk(n.Children, nodePath)
			}
		}
	}
	walk(c.Nodes, nil)
	return selections
}

func appendPath(path []string, label string) []string {
	out := make([]string, len(path)+1)
	copy(out, path)
	out[len(path)] = label
	return out
}

func chartTreemapSelectionAt(c *ChartOptions, index int) (ChartSelection, bool) {
	selections := chartTreemapSelectable(c)
	if index < 0 || index >= len(selections) {
		return ChartSelection{}, false
	}
	return selections[index], true
}

func chartTreemapSelectionByKey(c *ChartOptions, key string) (ChartSelection, bool) {
	for _, selection := range chartTreemapSelectable(c) {
		if selection.Key == key {
			return selection, true
		}
	}
	return ChartSelection{}, false
}

func (ui *UI) chartTreemapKey(w *Widget, key Key) bool {
	c := w.Chart
	selections := chartTreemapSelectable(c)
	if len(selections) == 0 {
		return false
	}
	current := -1
	if c.Selection != nil {
		for i, selection := range selections {
			if selection.Key == c.Selection.Key {
				current = i
				break
			}
		}
	}
	switch key {
	case KeyRight, KeyDown:
		if current < 0 {
			current = 0
		} else {
			current = min(len(selections)-1, current+1)
		}
	case KeyLeft, KeyUp:
		if current < 0 {
			current = 0
		} else {
			current = max(0, current-1)
		}
	case KeyHome:
		current = 0
	case KeyEnd:
		current = len(selections) - 1
	case KeyEnter, KeySpace:
		index := max(0, current)
		ui.emit(w, Commit, selections[index])
		return true
	case KeyEscape:
		c.hover = nil
		_ = ui.SetChartSelection(w.ID, -1, -1)
		return true
	default:
		return false
	}
	c.hover = nil
	_ = ui.SetChartSelection(w.ID, current, 0)
	return true
}

type chartTreemapTile struct {
	Node      ChartNode
	Key       string
	Label     string
	Path      string
	Value     float64
	Depth     int
	Rect      Rect
	Branch    bool
	ParentKey string
	TopIndex  int
}

func chartTreemapHeaderHeight(rect Rect) float64 {
	if rect.W < 36 || rect.H < 34 {
		return 0
	}
	height := 16.
	if rect.H > 90 {
		height = 18
	}
	return min(height, rect.H*.35)
}

func chartTreemapContentRect(rect Rect, branch bool) Rect {
	if !branch {
		return rect
	}
	const padding = 2.
	header := chartTreemapHeaderHeight(rect)
	return Rect{rect.X + padding, rect.Y + header + padding, rect.W - 2*padding, rect.H - header - 2*padding}
}

// chartTreemapLayout tiles the hierarchy into the plot. A branch rectangle
// reserves a header band and lays its descendants out in the remaining area.
func chartTreemapLayout(c *ChartOptions, plot Rect) []chartTreemapTile {
	tiles := make([]chartTreemapTile, 0)
	if c == nil || plot.W <= 0 || plot.H <= 0 || len(c.Nodes) == 0 {
		return tiles
	}
	var place func(nodes []ChartNode, rect Rect, depth, topIndex int, parentKey string, path []string)
	place = func(nodes []ChartNode, rect Rect, depth, topIndex int, parentKey string, path []string) {
		weights := make([]float64, len(nodes))
		for i := range nodes {
			weights[i] = chartTreemapSize(&nodes[i])
		}
		rects := chartSquarify(weights, rect)
		for i := range nodes {
			n := &nodes[i]
			if weights[i] <= 0 || rects[i].W <= 0 || rects[i].H <= 0 {
				continue
			}
			label := chartNodeLabel(*n)
			nodePath := appendPath(path, label)
			branch := len(n.Children) > 0
			tiles = append(tiles, chartTreemapTile{
				Node: *n, Key: n.Key, Label: label, Path: strings.Join(nodePath, " / "),
				Value: weights[i], Depth: depth, Rect: rects[i], Branch: branch,
				ParentKey: parentKey, TopIndex: topIndex,
			})
			if branch {
				content := chartTreemapContentRect(rects[i], true)
				if content.W > 1 && content.H > 1 {
					place(n.Children, content, depth+1, topIndex, n.Key, nodePath)
				}
			}
		}
	}
	place(c.Nodes, plot, 0, 0, "", nil)
	return tiles
}

func chartTreemapHit(c *ChartOptions, plot Rect, x, y float64) (ChartSelection, bool) {
	if c == nil || !plot.Contains(x, y) {
		return ChartSelection{}, false
	}
	tiles := chartTreemapLayout(c, plot)
	for i := len(tiles) - 1; i >= 0; i-- {
		if tiles[i].Rect.Contains(x, y) {
			return chartTreemapSelectionByKey(c, tiles[i].Key)
		}
	}
	return ChartSelection{}, false
}

func chartTreemapTopColor(c *ChartOptions, t Theme, index int) color.NRGBA {
	if c != nil && len(c.Colors) > 0 {
		return c.Colors[index%len(c.Colors)]
	}
	return chartPalette(t, index)
}

func chartTreemapNodeInk(n *ChartNode, t Theme) color.NRGBA {
	if t.Dark && n.DarkColor.A != 0 {
		return n.DarkColor
	}
	if n.Color.A != 0 {
		return n.Color
	}
	return color.NRGBA{}
}

func chartTreemapNodeColor(c *ChartOptions, t Theme, key string) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	var walk func(nodes []ChartNode, inherited color.NRGBA) (color.NRGBA, bool)
	walk = func(nodes []ChartNode, inherited color.NRGBA) (color.NRGBA, bool) {
		for i := range nodes {
			ink := inherited
			if explicit := chartTreemapNodeInk(&nodes[i], t); explicit.A != 0 {
				ink = explicit
			}
			if nodes[i].Key == key {
				return ink, true
			}
			if next, ok := walk(nodes[i].Children, ink); ok {
				return next, true
			}
		}
		return color.NRGBA{}, false
	}
	for i := range c.Nodes {
		if next, ok := walk([]ChartNode{c.Nodes[i]}, chartTreemapTopColor(c, t, i)); ok {
			return next
		}
	}
	return chartPalette(t, 0)
}

func chartReadableInk(ink color.NRGBA) color.NRGBA {
	luminance := (.2126*float64(ink.R) + .7152*float64(ink.G) + .0722*float64(ink.B)) / 255
	if luminance > .55 {
		return color.NRGBA{R: 0x0a, G: 0x0a, B: 0x0b, A: 0xff}
	}
	return color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfb, A: 0xff}
}

func (r *Renderer) chartTreemap(c *ChartOptions, plot Rect, active *ChartSelection) {
	tiles := chartTreemapLayout(c, plot)
	if len(tiles) == 0 {
		r.Text(plot, "No positive values", 12, 400, r.Theme.MutedForeground, true)
		return
	}
	inks := make(map[string]color.NRGBA, len(tiles))
	for _, tile := range tiles {
		ink := chartTreemapNodeInk(&tile.Node, r.Theme)
		if ink.A == 0 {
			if inherited, ok := inks[tile.ParentKey]; ok {
				ink = inherited
			} else {
				ink = chartTreemapTopColor(c, r.Theme, tile.TopIndex)
			}
		}
		inks[tile.Key] = ink
		r.chartTreemapTile(c, tile, ink)
	}
	if active == nil {
		return
	}
	for _, tile := range tiles {
		if tile.Key == active.Key {
			radius := min(3, min(tile.Rect.W, tile.Rect.H)/2)
			r.Border(tile.Rect.Inset(-1), radius, 2, r.Theme.Foreground)
			break
		}
	}
}

func (r *Renderer) chartTreemapTile(c *ChartOptions, tile chartTreemapTile, ink color.NRGBA) {
	radius := min(3, min(tile.Rect.W, tile.Rect.H)/2)
	if tile.Branch {
		r.Fill(tile.Rect, radius, alpha(ink, .16))
		r.Border(tile.Rect, radius, 1, alpha(r.Theme.Background, .65))
		header := chartTreemapHeaderHeight(tile.Rect)
		if header <= 0 {
			return
		}
		r.Fill(Rect{tile.Rect.X, tile.Rect.Y, tile.Rect.W, header}, radius, ink)
		label := chartTreemapFit(r, tile.Label, 10.5, 600, tile.Rect.W-12)
		if label == "" {
			return
		}
		r.clip(Rect{tile.Rect.X + 5, tile.Rect.Y, max(0, tile.Rect.W-10), header}, radius, func() {
			r.Text(Rect{tile.Rect.X + 5, tile.Rect.Y, max(0, tile.Rect.W-10), header}, label, 10.5, 600, chartReadableInk(ink), false)
		})
		return
	}
	r.Fill(tile.Rect, radius, ink)
	r.Border(tile.Rect, radius, 1, alpha(r.Theme.Background, .45))
	if tile.Rect.W < 34 || tile.Rect.H < 22 {
		return
	}
	textInk := chartReadableInk(ink)
	inner := Rect{tile.Rect.X + 5, tile.Rect.Y + 4, max(0, tile.Rect.W-10), max(0, tile.Rect.H-8)}
	size := 11.
	if tile.Rect.W > 90 && tile.Rect.H > 60 {
		size = 12
	}
	label := chartTreemapFit(r, tile.Label, size, 600, inner.W)
	if label == "" {
		return
	}
	r.clip(tile.Rect.Inset(3), radius, func() {
		line := 16.
		r.Text(Rect{inner.X, inner.Y, inner.W, line}, label, size, 600, textInk, false)
		if inner.H >= 34 {
			value := chartFormat(c, tile.Value)
			r.Text(Rect{inner.X, inner.Y + line + 1, inner.W, line}, value, 10.5, 400, alpha(textInk, .82), false)
		}
	})
}

func chartTreemapFit(r *Renderer, label string, size float64, weight int, width float64) string {
	if width <= 0 {
		return ""
	}
	if w, _ := r.Measure(label, size, weight); w <= width {
		return label
	}
	runes := []rune(label)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		candidate := string(runes) + "…"
		if w, _ := r.Measure(candidate, size, weight); w <= width {
			return candidate
		}
	}
	return ""
}

type chartSquarifyItem struct {
	index int
	area  float64
}

func chartSquarifyWorst(row []chartSquarifyItem, side float64) float64 {
	if len(row) == 0 || side <= 0 {
		return math.Inf(1)
	}
	sum := 0.
	maxArea, minArea := 0., math.Inf(1)
	for _, item := range row {
		sum += item.area
		maxArea, minArea = max(maxArea, item.area), min(minArea, item.area)
	}
	if sum <= 0 || minArea <= 0 {
		return math.Inf(1)
	}
	return math.Max(side*side*maxArea/(sum*sum), sum*sum/(side*side*minArea))
}

// chartSquarify distributes weights over bounds with squarified rows. Items
// with nonpositive weights get no rectangle. The result follows the sorted
// weight order, while each rectangle keeps its input index.
func chartSquarify(weights []float64, bounds Rect) []Rect {
	rects := make([]Rect, len(weights))
	if len(weights) == 0 || bounds.W <= 0 || bounds.H <= 0 {
		return rects
	}
	total := 0.
	for _, weight := range weights {
		if weight > 0 && finite(weight) {
			total += weight
		}
	}
	if total <= 0 || !finite(total) {
		return rects
	}
	items := make([]chartSquarifyItem, 0, len(weights))
	for i, weight := range weights {
		if weight > 0 && finite(weight) {
			items = append(items, chartSquarifyItem{index: i, area: weight / total * bounds.W * bounds.H})
		}
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].area > items[j].area })
	remaining := bounds
	for start := 0; start < len(items); {
		side := math.Min(remaining.W, remaining.H)
		if side <= 0 {
			break
		}
		rowStart, rowArea := start, 0.
		worst := math.Inf(1)
		for start < len(items) {
			candidate := chartSquarifyWorst(items[rowStart:start+1], side)
			if candidate > worst {
				break
			}
			worst = candidate
			rowArea += items[start].area
			start++
		}
		if start == rowStart {
			rowArea = items[start].area
			start++
		}
		if remaining.W >= remaining.H {
			column := rowArea / remaining.H
			y := remaining.Y
			for i := rowStart; i < start; i++ {
				height := items[i].area / column
				rects[items[i].index] = Rect{remaining.X, y, column, height}
				y += height
			}
			remaining.X += column
			remaining.W -= column
		} else {
			row := rowArea / remaining.W
			x := remaining.X
			for i := rowStart; i < start; i++ {
				width := items[i].area / row
				rects[items[i].index] = Rect{x, remaining.Y, width, row}
				x += width
			}
			remaining.Y += row
			remaining.H -= row
		}
	}
	return rects
}

func cloneChartNodes(nodes []ChartNode) []ChartNode {
	if nodes == nil {
		return nil
	}
	out := make([]ChartNode, len(nodes))
	copy(out, nodes)
	for i := range out {
		out[i].Children = cloneChartNodes(out[i].Children)
	}
	return out
}
