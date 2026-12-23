package fluidui

import "fmt"

func (m affine) values() [6]float64 {
	if m == (affine{a: 1, d: 1}) {
		return [6]float64{}
	}
	// Composition's public zero value means identity. An interpolated matrix
	// can instead collapse to the origin; keep that frame subpixel-sized.
	if m == (affine{}) {
		return [6]float64{1e-12, 0, 0, 1e-12, 0, 0}
	}
	return [6]float64{m.a, m.b, m.c, m.d, m.x, m.y}
}

// A unit rectangle describes the complete visual correspondence, including
// rotated/nonuniformly scaled parents. An axis-aligned bounding box would lose
// that information and visibly jump when crossing a transformed container.
func unitRectMatrix(b Rect) affine {
	return affine{a: b.W, d: b.H, x: b.X, y: b.Y}
}

func blendAffine(a, b affine, t float64) affine {
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	return affine{a: lerp(a.a, b.a), b: lerp(a.b, b.b), c: lerp(a.c, b.c), d: lerp(a.d, b.d), x: lerp(a.x, b.x), y: lerp(a.y, b.y), p: lerp(a.p, b.p), q: lerp(a.q, b.q), r: lerp(a.r, b.r)}
}

func (ui *UI) captureSharedMorphs(parts []ComponentMorphPart) map[string]*affine {
	result := make(map[string]*affine)
	for _, part := range parts {
		w := ui.byID[part.ID]
		moving := part.ParentCaptured && part.Parent != w.Parent
		interrupted := w.componentMorph != nil && w.componentMorph.fromScreen != nil
		if !moving && !interrupted {
			continue
		}
		b := ui.worldBounds(w)
		if b.W <= 0 || b.H <= 0 || !ui.visible(w) {
			continue
		}
		matrix := unitRectMatrix(b).then(ui.widgetMatrix(w, nil))
		result[w.ID] = &matrix
	}
	return result
}

// Correct after this widget's transform and before its new parent's transform.
// The same matrix drives GPU composition, hit testing, caret and accessibility
// geometry; there is one live control, never a screenshot standing in for it.
func (ui *UI) sharedMorphMatrix(w *Widget) affine {
	if sceneFlying(w) {
		if ui.ReducedMotion {
			return affine{a: 1, d: 1}
		}
		return ui.sceneFlyMatrix(w)
	}
	identity := affine{a: 1, d: 1}
	s := w.componentMorph
	if s == nil || s.fromScreen == nil || ui.inLayout || ui.ReducedMotion || ui.snapEffects {
		return identity
	}
	b := ui.worldBounds(w)
	if b.W <= 0 || b.H <= 0 {
		return identity
	}
	local := unitRectMatrix(b).then(ui.presentationTransform(w).matrix(b))
	parent := identity
	if !isOverlay(w) {
		parent = ui.widgetMatrix(ui.byID[w.Parent], nil)
	}
	destination := local.then(parent)
	displayed := blendAffine(*s.fromScreen, destination, clamp(s.progress.value, 0, 1))
	correction := local.inverted().then(displayed).then(parent.inverted())
	for _, v := range correction.projectiveValues() {
		if !finite(v) {
			return identity
		}
	}
	return correction
}

func sharedMorphActive(w *Widget) bool {
	return w != nil && (w.componentMorph != nil && w.componentMorph.fromScreen != nil || sceneFlying(w))
}

func (ui *UI) sharedMorphOwner(w *Widget) *Widget {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if sharedMorphActive(w) {
			return w
		}
		if isOverlay(w) {
			break
		}
		w = ui.byID[w.Parent]
	}
	return nil
}

// Moving controls paint above ordinary panels until arrival, so neither the
// old nor the new scroll clip cuts the journey in half. Their own clips remain.
// Menus and dialogs retain their higher portal layer.
func (ui *UI) drawSharedMorphs(r *Renderer, overlay string) {
	if !ui.hasSharedMorphs() {
		return
	}
	// The half of a scene's pair coming in draws over the half leaving, so it fades in
	// on top rather than being covered until the end.
	order := ui.paintOrder()
	for _, arriving := range []bool{false, true} {
		for _, w := range order {
			if sharedMorphActive(w) && ui.paintVisible(w) && ui.sharedMorphOverlay(w) == overlay && sceneArriving(w) == arriving {
				// A component flying between pages leaves the pages' own scene behind.
				ui.sceneSuppress = sceneFlying(w)
				ui.composeSharedAncestors(r, ui.byID[w.Parent], func() { ui.drawNode(r, w) })
				ui.sceneSuppress = false
			}
		}
	}
}

func (ui *UI) hasSharedMorphs() bool {
	for _, w := range ui.widgets {
		if sharedMorphActive(w) {
			return true
		}
	}
	return false
}

func (ui *UI) validateMorphParents(root string, parts []ComponentMorphPart) error {
	parents := make(map[string]string, len(parts))
	changed := false
	for _, part := range parts {
		w := ui.byID[part.ID]
		parents[w.ID] = w.Parent
		if !part.ParentCaptured {
			continue
		}
		parents[w.ID] = part.Parent
		if w.Parent == part.Parent {
			continue
		}
		changed = true
		if w.ID == root || ui.generatedEditChild(w) || isOverlay(w) {
			return fmt.Errorf("morph cannot reparent root, portal or generated child %q", w.ID)
		}
		// Splitter and carousel topology has additional controller-owned state.
		// Move their complete owner, rather than detaching implementation panels.
		for _, id := range []string{w.Parent, part.Parent} {
			if p := ui.byID[id]; p != nil && (p.Kind == ResizableKind || p.Kind == CarouselKind) {
				return fmt.Errorf("morph %q must move its splitter/carousel owner", w.ID)
			}
		}
		probe := *w
		probe.Parent = part.Parent
		if err := ui.validateParent(&probe); err != nil {
			return err
		}
		if err := ui.validateMorphComponentParent(&probe); err != nil {
			return err
		}
	}
	if !changed {
		return nil
	}
	return validateMorphParentGraph(root, parents)
}

func validateMorphParentGraph(root string, parents map[string]string) error {
	for id := range parents {
		current := id
		for depth := 0; current != root; depth++ {
			parent, exists := parents[current]
			if !exists || depth >= len(parents) {
				return fmt.Errorf("morph parent graph for %q leaves root %q or contains a cycle", id, root)
			}
			current = parent
		}
	}
	return nil
}

func (ui *UI) validateMorphComponentParent(w *Widget) error {
	switch w.Kind {
	case TabsListKind, TabsContentKind, TabKind:
		return fmt.Errorf("morph %q must move its tabs owner", w.ID)
	case InputGroupKind, InputGroupAddonKind, InputGroupTextKind, InputGroupButtonKind:
		return ui.validateInputGroup(w)
	}
	return nil
}

func (ui *UI) composeSharedAncestors(r *Renderer, w *Widget, draw func()) {
	if w == nil {
		draw()
		return
	}
	parent := ui.byID[w.Parent]
	if isOverlay(w) {
		parent = nil
	}
	opacity := ui.presenceAmount(w) * ui.componentOpacity(w)
	if amount, ok := ui.motionOpacity(w); ok {
		opacity *= amount
	}
	ui.composeSharedAncestors(r, parent, func() { ui.composeWidget(r, w, Rect{}, opacity, draw) })
}

func (ui *UI) sharedMorphOverlay(w *Widget) string {
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth <= len(ui.widgets); p, depth = ui.byID[p.Parent], depth+1 {
		if isOverlay(p) {
			return p.ID
		}
	}
	return ""
}

func (ui *UI) elevateSharedMorphs(order []*Widget) []*Widget {
	if !ui.hasSharedMorphs() {
		return order
	}
	normal := make([]*Widget, 0, len(order))
	var elevated []*Widget
	for _, w := range order {
		if ui.sharedMorphOwner(w) != nil {
			elevated = append(elevated, w)
		} else {
			normal = append(normal, w)
		}
	}
	return append(normal, elevated...)
}
