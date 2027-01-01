package gallery

import (
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
)

type motionStudyDrag struct {
	original []string
	offsetY  float64
	keyboard bool
}

func (d *MotionDemo) handleStudyDrag(kind EventType, event DragEvent) {
	source := byID(d.UI, event.Source)
	if source == nil || source.DragType != motionSceneDrag {
		return
	}
	switch kind {
	case DragStart:
		b, _ := d.UI.Bounds(source.ID)
		// A pointer drag starts past its threshold; a keyboard drag has not moved.
		keyboard := event.X == event.StartX && event.Y == event.StartY
		d.studyDrag = &motionStudyDrag{original: slices.Clone(d.studyOrder), offsetY: event.StartY - b.Y, keyboard: keyboard}
		opacity := .18
		source.Opacity = &opacity
		d.status = "Reorder your studies. Release to place; Esc to cancel."
	case DragOver:
		d.reorderStudy(event)
	case DragEnd:
		if d.studyDrag == nil {
			return
		}
		source.Opacity = nil
		if !event.Dropped {
			d.setStudyOrder(d.studyDrag.original)
			d.status = "Reorder cancelled. Your study order is unchanged."
		} else {
			d.status = "Studies rearranged. Click a card to explore."
		}
		d.studyDrag = nil
	}
}

func (d *MotionDemo) reorderStudy(event DragEvent) {
	if d.studyDrag == nil || !event.Accepted || !d.studyViewport().Contains(event.X, event.Y) {
		return
	}
	shape, ok := event.Data.(string)
	from := slices.Index(d.studyOrder, shape)
	if !ok || from < 0 {
		return
	}
	to := 0
	if d.studyDrag.keyboard {
		// Keyboard targets are cards, so choosing one moves to its current slot.
		target := byID(d.UI, event.Target)
		if target == nil || target.DragType != motionSceneDrag {
			return
		}
		to = slices.Index(d.studyOrder, target.DragData.(string))
		if to < 0 {
			return
		}
	} else {
		ghost := d.studyGhostBounds(event)
		center := ghost.Y + ghost.H/2
		for _, other := range d.studyOrder {
			if other == shape {
				continue
			}
			b, _ := d.UI.Bounds("motion-" + other)
			if center > b.Y+b.H/2 {
				to++
			}
		}
	}
	if to == from {
		return
	}
	order := slices.Delete(slices.Clone(d.studyOrder), from, from+1)
	d.setStudyOrder(slices.Insert(order, to, shape))
}

func (d *MotionDemo) setStudyOrder(order []string) {
	d.studyOrder = slices.Clone(order)
	// Flex order moves the cards together in layout, painting, focus and hit
	// testing. The widgets retain their simulation and focus state.
	for i, shape := range order {
		byID(d.UI, "motion-"+shape).Flex.Order = i
	}
	_ = d.UI.Layout(d.UI.Viewport)
}

func (d *MotionDemo) studyViewport() Rect {
	studies, err := d.UI.InspectElement("motion-studies")
	if err != nil {
		return Rect{}
	}
	return studies.VisibleBounds
}

func (d *MotionDemo) nextStudyTarget(shape string, reverse bool) string {
	index := slices.Index(d.studyOrder, shape)
	step := 1
	if reverse {
		step = -1
	}
	next := index + step
	if index < 0 || next < 0 || next >= len(d.studyOrder) {
		return ""
	}
	return "motion-" + d.studyOrder[next]
}

func (d *MotionDemo) studyGhostBounds(event DragEvent) Rect {
	if d.studyDrag == nil {
		return Rect{}
	}
	b, _ := d.UI.Bounds(event.Source)
	view := d.studyViewport()
	// Keep the pointer's original grab offset, but lock the card to its column.
	// Raw event coordinates still determine whether dropping is allowed.
	b.X = clamp(b.X, view.X, max(view.X, view.X+view.W-b.W))
	b.Y = clamp(event.Y-d.studyDrag.offsetY, view.Y, max(view.Y, view.Y+view.H-b.H))
	return b
}

func (d *MotionDemo) paintStudyGhost(r *Renderer, b Rect, shape string) {
	r.Clip(d.studyViewport(), 0, func() {
		r.Shadow(Rect{b.X + 2, b.Y + 4, b.W - 4, b.H - 4}, 8, 4, alpha(rgb(0), .1))
		r.Shadow(Rect{b.X + 1, b.Y + 5, b.W - 2, b.H - 2}, 9, 6, alpha(rgb(0), .1))
		d.paintStudy(r, b, shape, ControlState{})
		r.Border(b, 10, 1.5, r.Theme.Primary)
	})
}
