package fluidui

import (
	"slices"
)

// PathStep is one step of a breadcrumb trail. IDs identify logical steps and
// should be unique within the trail.
type PathStep struct{ ID, Text string }

// PathBar is the state of a trail: the application changes Items and
// Active in place, then invalidates the host. The trail keeps its end in view
// when it is longer than its width. Keyboard focus reveals the focused step.
type PathBar struct {
	Items    []PathStep
	Active   string
	OnSelect func(id string)
	edges    []float64
	left     float64
}

type pathBarView struct {
	model  *PathBar
	app    *UI
	root   *Widget
	cursor string
	items  []PathStep
	boxes  []Rect
	bounds Rect
	state  ControlState
}

// NewPathBar supplies one Tab stop. Left/Right and Home/End move the
// keyboard cursor; Enter/Space activate it through OnSelect. Each step also
// exposes native accessibility focus and activation actions.
func NewPathBar(b *PathBar) Element {
	return idNewPathBar(placeholderID(), b)
}

// idNewPathBar is NewPathBar with the ID it is given.
func idNewPathBar(id string, b *PathBar) Element {
	if b == nil {
		b = &PathBar{}
	}
	v := &pathBarView{model: b}
	e := idNewCustom(id, v.paint).WithFlex(FlexStyle{Height: TextPx(24), NoShrink: true})
	v.root = e.Widget
	e.Widget.OnPointer = v.pointer
	e.Widget.OnKey = v.key
	e.Widget.OnEvent = func(event Event) {
		if event.Type == Focus {
			v.cursor = v.initialCursor()
		}
	}
	label := "PathBar"
	e.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &label, Children: v}
	// Keep the public Paint callback callable and honour wrappers installed by
	// consumers such as the ASMR inspector, while receiving inherited state.
	e.Widget.PaintControl = func(r *Renderer, w *Widget, state ControlState) bool {
		v.state = state
		if w.Paint != nil {
			r.WithOpacity(state.DisabledOpacity(.45), func() { w.Paint(r, w.Bounds) })
		}
		return true
	}
	return e.WithTabStop(func() bool { return b.OnSelect != nil && len(b.Items) > 0 }).WithBeforeLayout(func(app *UI, w *Widget) {
		v.app, v.root = app, w
	})
}

func (v *pathBarView) paint(r *Renderer, bounds Rect) {
	v.arrange(r, bounds)
	cursor := v.cursorID()
	r.Clip(bounds, 0, func() {
		for i, c := range v.items {
			box := v.boxes[i]
			box.X += bounds.X
			box.Y += bounds.Y
			if i > 0 {
				cx, cy := box.X-breadcrumbGap/2, bounds.Y+bounds.H/2
				r.Polygon([][2]float64{{cx - 2, cy - 4}, {cx + 1, cy - 4}, {cx + 4, cy}, {cx + 1, cy + 4}, {cx - 2, cy + 4}, {cx + 1, cy}}, r.Theme.MutedForeground)
			}
			ink := r.Theme.MutedForeground
			if c.ID == v.model.Active {
				r.Fill(box, 4, mixInk(r.Theme.Primary, r.Theme.Background, .62))
				ink = r.Theme.Foreground
			}
			if v.state.Focused && c.ID == cursor {
				r.Border(box.Inset(-1), 4, 1, r.Theme.Ring)
			}
			r.Text(Rect{X: box.X + breadcrumbPadding, Y: box.Y, W: max(0, box.W-2*breadcrumbPadding), H: box.H}, c.Text, breadcrumbFontSize, 400, ink, false)
		}
	})
}

func (v *pathBarView) paintedCurrent() bool { return slices.Equal(v.items, v.model.Items) }
func (v *pathBarView) focused() bool {
	return v.app != nil && v.root != nil && v.app.Focused() == v.root.ID
}
func (v *pathBarView) initialCursor() string {
	if slices.ContainsFunc(v.model.Items, func(c PathStep) bool { return c.ID == v.model.Active }) {
		return v.model.Active
	}
	if len(v.model.Items) > 0 {
		return v.model.Items[len(v.model.Items)-1].ID
	}
	return ""
}
func (v *pathBarView) cursorID() string {
	if slices.ContainsFunc(v.model.Items, func(c PathStep) bool { return c.ID == v.cursor }) {
		return v.cursor
	}
	return v.initialCursor()
}
