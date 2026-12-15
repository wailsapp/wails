package fluidui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// ButtonGroupOptions joins the corners and borders of direct children. Nested
// groups are separated by eight pixels and keep their own joined children.
// Buttons remain individual Tab stops with ordinary click and keyboard events.
type ButtonGroupOptions struct {
	Vertical bool
}

// ButtonGroupSeparatorOptions defaults to a vertical separator, independently
// of its group's orientation. Set Horizontal for a separator in a vertical group.
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}

type buttonGroupState struct {
	hasNested bool
	firstID   string
}

func (ui *UI) prepareButtonGroups() {
	for _, w := range ui.widgets {
		if w.Kind != ButtonGroupKind {
			continue
		}
		state := &buttonGroupState{}
		for _, child := range ui.children(w.ID) {
			if ui.skipLayout(child) || isOverlay(child) {
				continue
			}
			if state.firstID == "" {
				state.firstID = child.ID
			}
			state.hasNested = state.hasNested || child.Kind == ButtonGroupKind
		}
		w.buttonGroup = state
	}
}

func buttonGroupVertical(w *Widget) bool {
	return w != nil && w.ButtonGroup != nil && w.ButtonGroup.Vertical
}

func buttonGroupFlexStyle(w *Widget, style *FlexStyle) {
	if w.Kind == ButtonGroupKind {
		style.Direction = Row
		if buttonGroupVertical(w) {
			style.Direction = Column
		}
		if w.buttonGroup != nil && w.buttonGroup.hasNested && style.Gap == 0 && style.RowGap == 0 && style.ColumnGap == 0 {
			style.Gap = 8
		}
	}
	if w.Kind == ButtonGroupSeparatorKind {
		style.NoShrink = true
		style.AlignSelf = AlignStretch
		if w.ButtonGroupSeparator != nil && w.ButtonGroupSeparator.Horizontal {
			if style.Width.Unit == AutoLength {
				style.Width = Percent(100)
			}
			if style.Height.Unit == AutoLength {
				style.Height = Px(1)
			}
		} else if style.Width.Unit == AutoLength {
			style.Width = Px(1)
		}
	}
	if w.parent != nil && w.parent.Kind == ButtonGroupKind {
		switch w.Kind {
		case ButtonKind, DropdownKind:
			style.NoShrink = true
		case InputKind:
			if style.Grow == 0 {
				style.Grow = 1
			}
		}
	}
}

// controlShape changes a control's corners and removes the leading border.
// Its zero value leaves the ordinary rounded rectangle unchanged. Omitting a
// border does not alter the bounds or the focus ring around those bounds.
type controlShape struct {
	SquareTopLeft, SquareTopRight       bool
	SquareBottomRight, SquareBottomLeft bool
	NoLeftBorder, NoTopBorder           bool
}

func (shape controlShape) allSquare() bool {
	return shape.SquareTopLeft && shape.SquareTopRight && shape.SquareBottomLeft && shape.SquareBottomRight
}

func (ui *UI) buttonGroupShape(w *Widget) controlShape { return ui.buttonGroupJoins(w).shape() }

// buttonGroupJoins is the sides where a button group's child meets its neighbours.
func (ui *UI) buttonGroupJoins(w *Widget) Joins {
	parent := ui.byID[w.Parent]
	if parent == nil || parent.Kind != ButtonGroupKind {
		return Joins{}
	}
	first, last := "", ""
	for _, child := range ui.children(parent.ID) {
		if ui.skipLayout(child) || isOverlay(child) {
			continue
		}
		if first == "" {
			first = child.ID
		}
		last = child.ID
	}
	notFirst, notLast := w.ID != first, w.ID != last
	if buttonGroupVertical(parent) {
		return Joins{Top: notFirst, Bottom: notLast}
	}
	return Joins{Left: notFirst, Right: notLast}
}

// shapeSlices partitions a box into nonoverlapping device-aligned quadrants.
// Each quadrant reuses the native rounded-rectangle path with its own radius;
// this retains identical Cairo/Skia antialiasing without compositing overlaps.
func (r *Renderer) shapeSlices(b Rect, radius, overflow float64, shape controlShape, draw func(float64)) {
	if shape.allSquare() {
		draw(0)
		return
	}
	if !shape.SquareTopLeft && !shape.SquareTopRight && !shape.SquareBottomLeft && !shape.SquareBottomRight {
		draw(radius)
		return
	}
	midX := math.Round((b.X+b.W/2)*r.scale) / r.scale
	midY := math.Round((b.Y+b.H/2)*r.scale) / r.scale
	outer := b.Inset(-overflow)
	for _, part := range []struct {
		clip   Rect
		square bool
	}{
		{Rect{outer.X, outer.Y, midX - outer.X, midY - outer.Y}, shape.SquareTopLeft},
		{Rect{midX, outer.Y, outer.X + outer.W - midX, midY - outer.Y}, shape.SquareTopRight},
		{Rect{midX, midY, outer.X + outer.W - midX, outer.Y + outer.H - midY}, shape.SquareBottomRight},
		{Rect{outer.X, midY, midX - outer.X, outer.Y + outer.H - midY}, shape.SquareBottomLeft},
	} {
		cornerRadius := radius
		if part.square {
			cornerRadius = 0
		}
		r.clip(part.clip, 0, func() { draw(cornerRadius) })
	}
}

func (r *Renderer) boxShape(b Rect, radius float64, bg, border color.Color, shape controlShape) {
	if shape == (controlShape{}) {
		r.box(b, radius, bg, border)
		return
	}
	paintBounds := b
	if shape.NoLeftBorder {
		paintBounds.X--
		paintBounds.W++
	}
	if shape.NoTopBorder {
		paintBounds.Y--
		paintBounds.H++
	}
	r.clip(b, 0, func() {
		r.shapeSlices(b, radius, 0, shape, func(cornerRadius float64) {
			// Blink composites the entire translucent rounded control in one
			// layer, including its square corners. Keep the same blend path in
			// every slice rather than mixing rounded and rectangular painting.
			if r.skia != nil && !shape.allSquare() && cornerRadius == 0 && paintcolor.Alpha(bg) > 0 && paintcolor.Alpha(bg) < 1 && paintcolor.Alpha(border) > 0 && paintcolor.Alpha(border) < 1 {
				r.opacity(1, func() {
					r.Fill(paintBounds, 0, bg)
					r.skiaPaint(border, func(ink uint32) { r.skia.InverseFill(skiaBox(paintBounds.Inset(1)), 0, ink) })
				})
				return
			}
			r.box(paintBounds, cornerRadius, bg, border)
		})
	})
}

func (r *Renderer) controlShapeFocus(b Rect, radius float64, s State, ring color.Color, shape controlShape, draw func()) {
	if shape == (controlShape{}) {
		r.controlFocus(b, radius, s, ring, draw)
		return
	}
	if s.Disabled || s.DisabledProgress != nil {
		opacity := s.DisabledOpacity(.5)
		s.DisabledProgress = nil
		if s.Disabled {
			s.Disabled, s.Focused, s.Hovered = false, false, false
			s.Progress = nil
		}
		r.opacity(opacity, func() { r.controlShapeFocus(b, radius, s, ring, shape, draw) })
		return
	}
	if s.focusAmount() > 0 {
		if s.Invalid {
			ring = r.Theme.Destructive
		}
		r.shapeSlices(b, radius, 4, shape, func(cornerRadius float64) {
			r.Border(b.Inset(-3), cornerRadius+3, 3, alpha(ring, s.focusAmount()))
		})
	}
	draw()
}

func (r *Renderer) shadowXsShape(b Rect, radius float64, opaque bool, shape controlShape) {
	r.shapeSlices(b, radius, 5, shape, func(cornerRadius float64) { r.shadowXs(b, cornerRadius, opaque) })
}

func (ui *UI) drawGroupedButton(r *Renderer, w *Widget, s State) {
	r.buttonWithOptions(w.Bounds, w.Text, w.Variant, s, buttonRenderOptions{Radius: r.Theme.Corner(RadiusMD), Shape: ui.buttonGroupShape(w), Icons: w.componentIcons(), FontSize: w.Size, FontWeight: w.Weight, LabelStart: w.LabelStart})
}

func (ui *UI) drawGroupedSelect(r *Renderer, w *Widget, s State) {
	r.selectTriggerShape(w.Bounds, selectLabel(w), w.Choice == "", s, ui.buttonGroupShape(w), selectIcons(w))
}

func (ui *UI) drawButtonGroup(r *Renderer, w *Widget) {
	var focused *Widget
	for _, child := range ui.paintChildren(w.ID) {
		if isOverlay(child) || !ui.visible(child) {
			continue
		}
		if child.ID == ui.focused {
			focused = child
			continue
		}
		ui.drawNode(r, child)
	}
	if focused != nil {
		ui.drawNode(r, focused)
	}
}

func (ui *UI) drawButtonGroupText(r *Renderer, w *Widget) {
	shape := ui.buttonGroupShape(w)
	b := w.Bounds
	r.shadowXsShape(b, r.Theme.Corner(RadiusMD), true, shape)
	r.boxShape(b, r.Theme.Corner(RadiusMD), r.Theme.Muted, r.Theme.Border, shape)
	content := Rect{b.X + 17, b.Y, max(0, b.W-34), b.H}
	if shape.NoLeftBorder {
		content.X--
		content.W++
	}
	if shape.NoTopBorder {
		content.Y -= .5
	}
	r.Text(content, w.Text, 14, 500, r.Theme.Foreground, false)
}

func (ui *UI) drawButtonGroupSeparator(r *Renderer, w *Widget) {
	r.Fill(w.Bounds, 0, r.Theme.Input)
}

func (r *Renderer) measureButtonGroupPart(w *Widget) (float64, float64) {
	if w.Kind == ButtonGroupSeparatorKind {
		if w.ButtonGroupSeparator != nil && w.ButtonGroupSeparator.Horizontal {
			return 0, 1
		}
		return 1, 0
	}
	width, _ := r.Measure(w.Text, 14, 500)
	height := 22.
	if buttonGroupNotFirst(w) && buttonGroupVertical(w.parent) {
		height--
	}
	return width + 34 - buttonGroupLeadingBorder(w), height
}

func buttonGroupLeadingBorder(w *Widget) float64 {
	if buttonGroupNotFirst(w) && !buttonGroupVertical(w.parent) {
		return 1
	}
	return 0
}

func buttonGroupNotFirst(w *Widget) bool {
	p := w.parent
	return p != nil && p.Kind == ButtonGroupKind && p.buttonGroup != nil && p.buttonGroup.firstID != w.ID
}

func (r *Renderer) measureGroupedButton(w *Widget) (float64, float64, bool) {
	if w.parent == nil || w.parent.Kind != ButtonGroupKind {
		return 0, 0, false
	}
	if w.Kind == SelectKind {
		width, _ := r.Measure(selectLabel(w), 14, 400)
		return math.Ceil(width*64)/64 + selectIcons(w).extraWidth(selectLabel(w), 16, 8) + 50 - buttonGroupLeadingBorder(w), 36, true
	}
	if w.Kind != ButtonKind && w.Kind != DropdownKind {
		return 0, 0, false
	}
	width, _ := r.buttonContentSize(w.Text, w.componentIcons())
	if w.Variant == Outline {
		width += 2 - buttonGroupLeadingBorder(w)
	}
	return width, 36, true
}

// toggleGroupShape squares the corners where a toggle-group segment touches a
// neighbour, so only the outer ends of the group are rounded. A group laid out
// with a gap keeps every segment fully rounded.
func (ui *UI) toggleGroupShape(w *Widget) controlShape { return ui.toggleGroupJoins(w).shape() }

// toggleGroupJoins is the sides where a toggle-group item meets its neighbours.
func (ui *UI) toggleGroupJoins(w *Widget) Joins {
	group := ui.byID[w.Group]
	if group == nil || group.Flex == nil || group.Flex.Gap != 0 {
		return Joins{}
	}
	first, last := "", ""
	for _, child := range ui.children(group.ID) {
		if child.Kind != ToggleGroupKind || ui.skipLayout(child) {
			continue
		}
		if first == "" {
			first = child.ID
		}
		last = child.ID
	}
	notFirst, notLast := w.ID != first, w.ID != last
	return Joins{Left: notFirst, Right: notLast}
}
