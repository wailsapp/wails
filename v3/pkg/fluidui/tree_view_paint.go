package fluidui

import "math"

const (
	treeArrow    = 16. // the disclosure arrow's box
	treeIconSize = 14.
	treeBadge    = 13.
)

func (t *TreeView) paint(r *Renderer, bounds Rect) {
	start := max(0, int(math.Floor(t.root.ScrollY/t.rowHeight())))
	end := min(len(t.rows), int(math.Ceil((t.root.ScrollY+t.root.Bounds.H)/t.rowHeight())))
	for i := start; i < end; i++ {
		row := t.rows[i]
		node := t.nodes[row.id]
		b := Rect{bounds.X + 4, bounds.Y + float64(i)*t.rowHeight() + 1, max(0, bounds.W-8), t.rowHeight() - 2}
		ink := r.Theme.Foreground
		focused := row.id == t.focused && t.ui.focused == t.root.ID && t.ui.focusVisible
		selected := row.id == t.selected || t.marked[row.id]
		part := PartPaint{Kind: PartTreeRow, Bounds: b, Label: node.Text, Selected: selected, State: State{Focused: focused, Disabled: node.Disabled}}
		if t.ui.skinPart(r, &part) {
			if part.Ink.A != 0 {
				ink = part.Ink
			}
		} else {
			if selected {
				r.Fill(b, r.Theme.Corner(RadiusSM), r.Theme.Selected())
			}
			if focused {
				r.Border(b.Inset(1), r.Theme.Corner(RadiusSM), 1, r.Theme.Ring)
			}
		}
		if node.Disabled || node.Muted {
			ink = r.Theme.MutedForeground
		}
		if t.guides {
			t.paintGuides(r, b, row)
		}
		indent := float64(row.depth) * t.indent
		if t.branch(row.id) {
			points := [][2]float64{{9, 5}, {15, 12}, {9, 19}}
			if t.expanded[row.id] {
				points = [][2]float64{{5, 9}, {12, 15}, {19, 9}}
			}
			r.svgLine(b.X+indent+2, b.Y+(b.H-treeArrow)/2, treeArrow, points, ink)
		}
		left := b.X + indent + 24
		if node.Icon != 0 {
			mark := Rect{X: left, Y: b.Y + (b.H-treeIconSize)/2, W: treeIconSize, H: treeIconSize}
			_ = r.DrawIcon(mark, node.Icon, IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
			left += treeIconSize + 6
		}
		right := b.X + b.W - 4
		for _, badge := range node.Badges {
			right -= treeBadge
			mark := Rect{X: right, Y: b.Y + (b.H-treeBadge)/2, W: treeBadge, H: treeBadge}
			_ = r.DrawIcon(mark, badge, IconOptions{Color: r.Theme.MutedForeground, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
			right -= 4
		}
		text := Rect{left, b.Y, max(0, right-left-2), b.H}
		r.clip(text, 0, func() {
			r.Text(text, node.Text, t.textSize, 400, ink, false)
			if node.Detail != "" {
				width, _ := r.Measure(node.Text, t.textSize, 400)
				after := Rect{text.X + width + 8, text.Y, max(0, text.W-width-8), text.H}
				r.Text(after, node.Detail, t.textSize-1, 400, r.Theme.MutedForeground, false)
			}
		})
		if t.drop.ID == row.id && t.drop.Position != TreeDropNone {
			t.paintDrop(r, b, indent)
		}
	}
}

// paintGuides draws the line from a parent's arrow down to each of its children, and on
// past this row at every level with more siblings still to come.
func (t *TreeView) paintGuides(r *Renderer, b Rect, row treeRow) {
	ink := r.Theme.Border
	top, bottom := b.Y-1, b.Y+b.H+1
	id := row.id
	for level := row.depth - 1; level >= 0; level-- {
		parent := t.nodes[id].Parent
		siblings := t.children[parent]
		last := len(siblings) > 0 && siblings[len(siblings)-1] == id
		x := b.X + float64(level)*t.indent + 2 + treeArrow/2
		if id == row.id {
			end := bottom
			if last {
				end = b.Y + b.H/2
			}
			r.Fill(Rect{X: x, Y: top, W: 1, H: end - top}, 0, ink)
			r.Fill(Rect{X: x, Y: b.Y + b.H/2, W: t.indent - 2, H: 1}, 0, ink)
		} else if !last {
			r.Fill(Rect{X: x, Y: top, W: 1, H: bottom - top}, 0, ink)
		}
		id = parent
	}
}

func (t *TreeView) paintDrop(r *Renderer, b Rect, indent float64) {
	ink := r.Theme.Primary
	switch t.drop.Position {
	case TreeDropInside:
		r.Border(b, r.Theme.Corner(RadiusSM), 2, ink)
	case TreeDropBefore, TreeDropAfter:
		y := b.Y - 2
		if t.drop.Position == TreeDropAfter {
			y = b.Y + b.H
		}
		x := b.X + indent + 2
		r.Fill(Rect{X: x, Y: y, W: max(0, b.X+b.W-x), H: 2}, 1, ink)
		r.Fill(Rect{X: x - 3, Y: y - 2, W: 6, H: 6}, 3, ink)
	}
}
