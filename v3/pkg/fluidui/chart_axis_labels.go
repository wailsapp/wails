package fluidui

import "math"

// chartLabelGap is the least space between two x-axis labels.
const chartLabelGap = 8

// chartTitleClearance is the space between a chart's title (or
// description) and its plot when it has axes, so the top tick's label,
// centred on the top gridline, doesn't touch the title.
const chartTitleClearance = 10

// chartXLabelStride is how many x-axis labels to step between drawn ones,
// and the width each drawn label may take. Every label is drawn
// when the widest fits its slot (the bar's share of the plot, or the step
// between two points) with chartLabelGap to spare; labels thin out only
// when they would overlap. The box is the space between two drawn labels,
// so a drawn label is centred under its bar or point and never clipped by
// its neighbour.
func (r *Renderer) chartXLabelStride(c *ChartOptions, plot Rect) (int, float64) {
	n := len(c.Labels)
	if n == 0 || plot.W <= 0 {
		return 1, 0
	}
	slot := plot.W / float64(n)
	if c.Type != ChartBar && n > 1 {
		slot = plot.W / float64(n-1)
	}
	widest := 0.
	for _, label := range c.Labels {
		width, _ := r.Measure(label, 11, 400)
		widest = max(widest, width)
	}
	stride := max(1, int(math.Ceil((widest+chartLabelGap)/max(1, slot))))
	return stride, slot * float64(stride)
}
