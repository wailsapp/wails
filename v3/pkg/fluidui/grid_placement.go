package fluidui

type gridItem struct {
	w                          *Widget
	column, row, columns, rows int
}

func gridSpan(span, start, explicit int) int {
	if span == -1 {
		return max(1, explicit-max(1, start)+1)
	}
	return max(1, span)
}

// Explicit cells reserve room first, even when declared after automatic cells.
// Explicit overlap is intentional; automatic items skip every occupied cell.
func (ui *UI) gridItems(w *Widget) ([]gridItem, int, int) {
	g := w.Grid
	nc, nr := max(1, len(g.Columns)), len(g.Rows)
	items := make([]gridItem, 0, len(ui.paintChildren(w.ID)))
	for _, child := range ui.paintChildren(w.ID) {
		if ui.skipLayout(child) || flexStyle(child).Position == Absolute || isOverlay(child) {
			continue
		}
		c := child.GridCell
		it := gridItem{child, c.Column - 1, c.Row - 1, gridSpan(c.ColumnSpan, c.Column, len(g.Columns)), gridSpan(c.RowSpan, c.Row, len(g.Rows))}
		nc = max(nc, max(0, it.column)+it.columns)
		nr = max(nr, max(0, it.row)+it.rows)
		items = append(items, it)
	}
	occupied := make([]gridItem, 0, len(items))
	mark := func(it gridItem) {
		occupied = append(occupied, it)
	}
	free := func(it gridItem, x, y int) bool {
		for _, other := range occupied {
			if x < other.column+other.columns && x+it.columns > other.column && y < other.row+other.rows && y+it.rows > other.row {
				return false
			}
		}
		return true
	}
	for _, it := range items {
		if it.column >= 0 && it.row >= 0 {
			mark(it)
		}
	}
	// Items constrained to a row are placed before fully automatic rows.
	for i := range items {
		it := &items[i]
		if it.row < 0 || it.column >= 0 {
			continue
		}
		x := 0
		for !free(*it, x, it.row) {
			x++
		}
		it.column = x
		nc = max(nc, x+it.columns)
		mark(*it)
	}
	cursorX, cursorY := 0, 0
	for i := range items {
		it := &items[i]
		if it.row >= 0 {
			continue
		}
		x, y := cursorX, cursorY
		if g.Dense {
			x, y = 0, 0
		}
		if it.column >= 0 {
			if it.column < x {
				y++
			}
			x = it.column
			for !free(*it, x, y) {
				y++
			}
		} else {
			for {
				if x+it.columns > nc {
					x = 0
					y++
				}
				if free(*it, x, y) {
					break
				}
				x++
			}
		}
		it.column, it.row = x, y
		mark(*it)
		cursorX, cursorY = x+it.columns, y
		nr = max(nr, y+it.rows)
	}
	return items, nc, nr
}
