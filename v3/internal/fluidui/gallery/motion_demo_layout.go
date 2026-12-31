package gallery

import (
	"fmt"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

func (d *MotionDemo) add(w *Widget) {
	if d.buildError == nil {
		d.buildError = d.UI.Add(w)
	}
}

func (d *MotionDemo) row(id, parent string, style FlexStyle) {
	d.add(&Widget{ID: id, Parent: parent, Kind: FlexKind, Flex: &style})
}

func (d *MotionDemo) button(id, parent, label string, width float64, variant Variant) {
	d.add(&Widget{ID: id, Parent: parent, Kind: ButtonKind, Text: label, Variant: variant, Flex: &FlexStyle{Width: Px(width), Height: Px(36), NoShrink: true}})
}

func (d *MotionDemo) caption(id, parent, label string, height, size float64, muted bool) {
	d.add(&Widget{ID: id, Parent: parent, Kind: CustomKind, Flex: &FlexStyle{Height: Px(height), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		c := r.Theme.Foreground
		if muted {
			c = r.Theme.MutedForeground
		}
		r.Clip(b, 0, func() { r.Text(b, label, size, 500, c, false) })
	}})
}

func (d *MotionDemo) buildWorkspace() {
	d.row("motion-root", "", FlexStyle{Direction: Column})
	if root := byID(d.UI, "motion-root"); root != nil {
		Element{Widget: root}.WithBeforeLayout(func(app *UI, _ *Widget) { d.prepareWorkspace(app.Viewport) })
	}
	d.row("motion-header", "motion-root", FlexStyle{Height: Px(76), Padding: Edges{Left: 28, Right: 28}, Gap: 16, AlignItems: AlignCenter, NoShrink: true})
	d.add(&Widget{ID: "motion-brand", Parent: "motion-header", Kind: CustomKind, Flex: &FlexStyle{Grow: 1, Basis: Px(220), Height: Px(48)}, Paint: d.paintBrand})
	d.button("motion-theme", "motion-header", "Light mode", 108, Ghost)
	d.button("motion-play", "motion-header", "Pause", 92, Default)
	d.add(&Widget{ID: "motion-body", Parent: "motion-root", Kind: ScrollAreaKind, Bounds: Rect{W: 500, H: 500}, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(100)}})
	d.row("motion-workspace", "motion-body", FlexStyle{Width: Percent(100), Height: Percent(100), Padding: Edges{Top: 24, Right: 24, Bottom: 24, Left: 24}, Gap: 24})
	d.buildStudies()
	d.buildStage()
	d.buildInspector()
	d.add(&Widget{ID: "motion-footer", Parent: "motion-root", Kind: CustomKind, Flex: &FlexStyle{Height: Px(36), NoShrink: true}, Paint: d.paintFooter})
}

func (d *MotionDemo) buildStudies() {
	d.add(&Widget{ID: "motion-studies", Parent: "motion-workspace", Kind: ScrollAreaKind, Bounds: Rect{W: 180, H: 720}, DropTypes: []string{motionSceneDrag}, CanDrop: func(DragEvent) bool { return d.studyDrag != nil && !d.studyDrag.keyboard }, Flex: &FlexStyle{Width: Px(180), NoShrink: true}})
	d.row("motion-study-list", "motion-studies", FlexStyle{Direction: Column, Width: Percent(100), Padding: Edges{Right: 8, Bottom: 4}, Gap: 12})
	d.caption("motion-library-label", "motion-study-list", "YOUR MOTION STUDIES", 22, 10, true)
	d.caption("motion-library-count", "motion-study-list", "Four forms. Infinite possibilities.", 32, 11, true)
	for _, shape := range d.studyOrder {
		shape := shape
		ghostOpacity := .94
		w := &Widget{ID: "motion-" + shape, Parent: "motion-study-list", Kind: CustomKind, Draggable: true, DragType: motionSceneDrag, DragData: shape, DragWithin: "motion-studies", DragBounds: d.studyGhostBounds, DragOpacity: &ghostOpacity, DropTypes: []string{motionSceneDrag}, Tooltip: "Drag to reorder. Space picks up; arrows choose a position; Enter places; Esc cancels.", Flex: &FlexStyle{Height: Px(128), NoShrink: true}}
		w.PaintControl = func(r *Renderer, w *Widget, state ControlState) bool {
			d.paintStudy(r, w.Bounds, shape, state)
			return true
		}
		w.DragPaint = func(r *Renderer, b Rect) { d.paintStudyGhost(r, b, shape) }
		w.DragNextTarget = func(reverse bool) string { return d.nextStudyTarget(shape, reverse) }
		d.add(w)
	}
	d.add(&Widget{ID: "motion-library-hint", Parent: "motion-study-list", Kind: CustomKind, Flex: &FlexStyle{Height: Px(68), Margin: Edges{Top: 8}, NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		r.Text(Rect{b.X, b.Y, b.W, 20}, "A little room to experiment.", 11, 500, r.Theme.Foreground, false)
		r.Text(Rect{b.X, b.Y + 23, b.W, 18}, "Drag cards to rearrange.", 11, 400, r.Theme.MutedForeground, false)
		r.Text(Rect{b.X, b.Y + 41, b.W, 18}, "Click a study to explore.", 11, 400, r.Theme.MutedForeground, false)
	}})
}

func (d *MotionDemo) buildStage() {
	d.row("motion-stage", "motion-workspace", FlexStyle{Direction: Column, Grow: 1, Basis: Px(0), MinWidth: Px(240), Gap: 14})
	d.add(&Widget{ID: "motion-heading", Parent: "motion-stage", Kind: CustomKind, Flex: &FlexStyle{Height: Px(72), NoShrink: true}, Paint: d.paintHeading})
	d.add(&Widget{ID: "motion-shape", Parent: "motion-stage", Kind: SelectKind, Choice: "helix", Hidden: true, Options: []SelectOption{{Value: "helix", Label: "Double helix"}, {Value: "orbit", Label: "Orbital bloom"}, {Value: "wave", Label: "Tidal surface"}, {Value: "wails", Label: "Wails in motion"}}, Flex: &FlexStyle{Height: Px(36), NoShrink: true}})
	d.add(&Widget{ID: "motion-canvas", Parent: "motion-stage", Kind: CustomKind, Flex: &FlexStyle{Grow: 1, Basis: Px(0), MinHeight: Px(240)}, Paint: d.paintCanvas})
	d.row("motion-transport", "motion-stage", FlexStyle{Direction: Column, Height: Px(114), Padding: AllEdges(16), Gap: 8, NoShrink: true})
	d.row("motion-transport-header", "motion-transport", FlexStyle{Height: Px(28), AlignItems: AlignCenter, Gap: 12, NoShrink: true})
	d.button("motion-rewind", "motion-transport-header", "Restart", 74, Ghost)
	d.add(&Widget{ID: "motion-timecode", Parent: "motion-transport-header", Kind: CustomKind, Flex: &FlexStyle{Grow: 1, Height: Px(28)}, Paint: d.paintTimecode})
	d.add(&Widget{ID: "motion-seek", Parent: "motion-transport", Kind: SliderKind, Min: 0, Max: motionDuration, Step: .01, Value: 2, Flex: &FlexStyle{Height: Px(22), NoShrink: true}, Tooltip: "Scrub to inspect a frame"})
	d.add(&Widget{ID: "motion-ruler", Parent: "motion-transport", Kind: CustomKind, Flex: &FlexStyle{Height: Px(18), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		for i := 0; i <= 4; i++ {
			x := b.X + float64(i)*(b.W-26)/4
			r.Text(Rect{x, b.Y, 26, b.H}, fmt.Sprintf("%02ds", i*5), 10, 400, r.Theme.MutedForeground, false)
		}
	}})
}

func (d *MotionDemo) buildInspector() {
	d.add(&Widget{ID: "motion-inspector-scroll", Parent: "motion-workspace", Kind: ScrollAreaKind, Bounds: Rect{W: 252, H: 620}, Flex: &FlexStyle{Width: Px(252), NoShrink: true}})
	d.row("motion-inspector", "motion-inspector-scroll", FlexStyle{Direction: Column, Width: Percent(100), Padding: Edges{Top: 4, Left: 4, Right: 14, Bottom: 12}, Gap: 8})
	d.caption("motion-inspector-heading", "motion-inspector", "Make it yours", 28, 18, false)
	d.caption("motion-inspector-description", "motion-inspector", "Small changes. New perspectives.", 22, 11, true)
	d.caption("motion-form-label", "motion-inspector", "FORM", 28, 10, true)
	d.slider("spread", "Spread", .55, 1.5, .01, func() string { return fmt.Sprintf("%.0f%%", d.Field.Spread*100) })
	d.slider("twist", "Twist", .3, 2.2, .01, func() string { return fmt.Sprintf("%.2f", d.Field.Twist) })
	d.slider("density", "Particles", 300, 3000, 100, func() string { return motionNumber(d.Field.Count) })
	d.caption("motion-motion-label", "motion-inspector", "MOTION & CAMERA", 28, 10, true)
	d.slider("speed", "Speed", .1, 2, .05, func() string { return fmt.Sprintf("%.2f×", d.Speed) })
	d.slider("rotation", "Orbit", -180, 180, 1, func() string { return fmt.Sprintf("%.0f°", d.Field.Rotation*180/math.Pi) })
	d.slider("tilt", "Tilt", -60, 60, 1, func() string { return fmt.Sprintf("%.0f°", d.Field.Tilt*180/math.Pi) })
	d.toggle("trails", "Light trails", "Trace each particle's movement", true)
	d.toggle("grid", "Spatial grid", "A frame of reference", true)
	d.button("motion-reset", "motion-inspector", "Reset parameters", 228, Outline)
}

func (d *MotionDemo) slider(id, label string, low, high, step float64, value func() string) {
	d.row("motion-"+id+"-row", "motion-inspector", FlexStyle{Direction: Column, Gap: 4, Height: Px(59), NoShrink: true})
	d.add(&Widget{ID: "motion-" + id + "-label", Parent: "motion-" + id + "-row", Kind: CustomKind, Flex: &FlexStyle{Height: Px(22), NoShrink: true}, Paint: func(r *Renderer, b Rect) {
		r.Text(b, label, 12, 500, r.Theme.Foreground, false)
		text := value()
		w, _ := r.Measure(text, 11, 500)
		r.Text(Rect{b.X + b.W - w, b.Y, w, b.H}, text, 11, 500, r.Theme.MutedForeground, false)
	}})
	d.add(&Widget{ID: "motion-" + id, Parent: "motion-" + id + "-row", Kind: SliderKind, Min: low, Max: high, Step: step, Flex: &FlexStyle{Height: Px(24), NoShrink: true}, Tooltip: "Arrow keys adjust " + label})
}

func (d *MotionDemo) toggle(id, label, description string, checked bool) {
	d.row("motion-"+id+"-row", "motion-inspector", FlexStyle{Gap: 12, Height: Px(48), AlignItems: AlignCenter, NoShrink: true})
	d.add(&Widget{ID: "motion-" + id + "-label", Parent: "motion-" + id + "-row", Kind: CustomKind, Flex: &FlexStyle{Grow: 1, Height: Px(42)}, Paint: func(r *Renderer, b Rect) {
		r.Text(Rect{b.X, b.Y, b.W, 22}, label, 12, 500, r.Theme.Foreground, false)
		r.Text(Rect{b.X, b.Y + 22, b.W, 16}, description, 10, 400, r.Theme.MutedForeground, false)
	}})
	d.add(&Widget{ID: "motion-" + id, Parent: "motion-" + id + "-row", Kind: SwitchKind, Checked: checked, Flex: &FlexStyle{Width: Px(32), Height: Px(18.390625), NoShrink: true}})
}

// Layout keeps the canvas prominent on desktop and stacks the inspector below
// it in a genuinely scrollable workspace on narrow or short windows.
func (d *MotionDemo) Layout(view Rect) error {
	if !finite(view.W) || !finite(view.H) || view.W < 1 || view.H < 1 {
		return fmt.Errorf("invalid motion workspace viewport")
	}
	return d.UI.Layout(view)
}

func (d *MotionDemo) prepareWorkspace(view Rect) {
	stacked := view.W < 1050
	if stacked && d.studyDrag != nil {
		d.UI.CancelDrag()
	}
	byID(d.UI, "motion-studies").Hidden = stacked
	// The outer workspace can overflow in short windows. Keep the library's
	// own scrollport visible so a constrained drag can reach every card.
	byID(d.UI, "motion-studies").Flex.Height = Px(max(128, view.H-160))
	byID(d.UI, "motion-shape").Hidden = !stacked
	workspace, stage := byID(d.UI, "motion-workspace").Flex, byID(d.UI, "motion-stage").Flex
	inspector := byID(d.UI, "motion-inspector-scroll").Flex
	workspace.Direction, workspace.Height, workspace.Gap = Row, Px(max(680, view.H-112)), 24
	workspace.Padding = AllEdges(24)
	stage.Grow, stage.Basis, stage.Height = 1, Px(0), Length{}
	inspector.Width, inspector.Height = Px(252), Length{}
	if stacked {
		workspace.Direction, workspace.Height, workspace.Gap = Column, Length{}, 24
		workspace.Padding = AllEdges(16)
		stage.Grow, stage.Basis, stage.Height = 0, Length{}, Px(650)
		inspector.Width, inspector.Height = Percent(100), Px(738)
	}
	if view.W < 500 {
		byID(d.UI, "motion-header").Flex.Padding = Edges{Left: 16, Right: 16}
		byID(d.UI, "motion-header").Flex.Gap = 8
		byID(d.UI, "motion-theme").Flex.Width = Px(88)
		byID(d.UI, "motion-play").Flex.Width = Px(72)
	} else {
		byID(d.UI, "motion-header").Flex.Padding = Edges{Left: 28, Right: 28}
		byID(d.UI, "motion-header").Flex.Gap = 16
		byID(d.UI, "motion-theme").Flex.Width = Px(108)
		byID(d.UI, "motion-play").Flex.Width = Px(92)
	}
}
