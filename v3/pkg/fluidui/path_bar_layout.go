package fluidui

const breadcrumbFontSize, breadcrumbGap, breadcrumbPadding = 12, 14, 6

// Arrange from the current model on every legacy paint. Input retains a copy
// of the identities and allocation that actually produced these hit rectangles.
func (v *pathBarView) arrange(r *Renderer, bounds Rect) {
	widths := make([]float64, len(v.model.Items))
	total := 0.
	for i, c := range v.model.Items {
		width, _ := r.Measure(c.Text, breadcrumbFontSize, 400)
		widths[i] = width + 2*breadcrumbPadding
		total += widths[i]
		if i > 0 {
			total += breadcrumbGap
		}
	}
	left := v.revealOffset(total, widths, bounds.W)
	v.model.left = left
	v.model.edges = v.model.edges[:0]
	v.boxes = v.boxes[:0]
	v.bounds = bounds
	v.items = append(v.items[:0], v.model.Items...)
	x := 4 - left
	for _, width := range widths {
		v.boxes = append(v.boxes, Rect{X: x, Y: 3, W: width, H: max(0, bounds.H-6)})
		x += width
		v.model.edges = append(v.model.edges, x+breadcrumbGap/2+left)
		x += breadcrumbGap
	}
}

func (v *pathBarView) revealOffset(total float64, widths []float64, width float64) float64 {
	left := max(0., total-max(0, width-8))
	if !v.focused() {
		return left
	}
	cursor, start := v.cursorID(), 4.
	for i, c := range v.model.Items {
		if c.ID == cursor {
			left = min(left, max(0, start-4))
			return max(left, start+widths[i]-(width-4))
		}
		start += widths[i] + breadcrumbGap
	}
	return left
}
