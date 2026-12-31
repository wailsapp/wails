package fluidui

func (ui *UI) layoutGroup(w *Widget) *Transition {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.LayoutGroup != nil {
			return w.LayoutGroup
		}
		if isOverlay(w) {
			break
		}
		w = ui.parentOf(w)
	}
	return nil
}

func (ui *UI) layoutTransition(w *Widget) Transition {
	return ui.layoutTransitionInGroup(w, ui.layoutGroup(w))
}

func (ui *UI) layoutTransitionInGroup(w *Widget, group *Transition) Transition {
	// Carousel track positions already own their presentation (spring, drag or
	// immediate jump). Tweening slide bounds would lag both drawing and hits.
	if parent := ui.parentOf(w); parent != nil && parent.Kind == CarouselKind && !ui.carouselControl(w) {
		return Transition{}
	}
	// A resizable textarea follows its grip exactly; tweening its height
	// would trail the pointer and keep moving after release.
	if w.Kind == TextareaKind && w.AllowResize {
		return Transition{}
	}
	var timing Transition
	if ui.snapEffects {
		return Transition{}
	}
	if ui.Motion != nil {
		timing = ui.Motion.Layout
	}
	if group != nil {
		timing = *group
	}
	if w.LayoutTransition != nil {
		timing = *w.LayoutTransition
	}
	if w.effects != nil && w.effects.morphLayout != nil {
		timing = *w.effects.morphLayout
	}
	if w.componentMorph != nil {
		timing = w.componentMorph.timing
	}
	if ui.ReducedMotion || ui.layoutSnap || isOverlay(w) && !ui.dialogResizes(w) || validateTransition(&timing) != nil {
		return Transition{}
	}
	return timing
}

// dialogResizes is an open dialog whose content has changed height: it eases to its
// new size with the content's own layout timing, so its footer and contents, which
// move with that timing too, stay with it. Both edges move together about the
// centre. One that has just opened is put straight where it goes.
func (ui *UI) dialogResizes(w *Widget) bool {
	return w.Kind == DialogKind && isModalPanel(w) && w.Open && w.effects != nil && w.effects.laidOpen
}

// SnapLayout makes the next layout effects pass jump to the new bounds instead
// of tweening. Call it each frame while something drives layout continuously
// (a sliding sidebar, a dragged grip): a tween chasing a moving target lags
// behind it, so descendants would only settle once the motion stops.
func (ui *UI) SnapLayout() { ui.snapEffects = true }

// Layout writes target bounds. Presentation owns a separate rectangle, so
// intermediate animation frames never feed their sizes back into flex layout.
func (ui *UI) stepLayoutEffects() bool {
	changed := false
	for _, w := range ui.widgets {
		if w.PresentationBounds != nil {
			if ui.stepComponentMorph(w) {
				changed = true
			}
			continue
		}
		group := ui.layoutGroup(w)
		if w.effects == nil && ui.Motion == nil && w.LayoutTransition == nil && group == nil && w.componentMorph == nil {
			continue
		}
		if w.effects == nil {
			w.effects = &widgetEffects{}
		}
		e := w.effects
		timing := ui.layoutTransitionInGroup(w, group)
		e.laidOpen = w.Open
		if w.Kind == CollapsibleContentKind || w.Kind == AccordionKind {
			expanded := w.Checked
			if w.Kind == CollapsibleContentKind {
				expanded = !ui.collapsedContent(w)
			}
			if e.expansion.step(boolFloat(expanded), ui.AnimationTime, timing) {
				changed = true
			}
			if w.Kind == CollapsibleContentKind {
				if ui.stepComponentMorph(w) {
					changed = true
				}
				continue
			}
		}
		// Groups can close a pane all the way to zero without removing its
		// retained controls. Ordinary hidden/unlaid widgets keep their history.
		if (w.Bounds.W <= 0 || w.Bounds.H <= 0) && (group == nil && w.componentMorph == nil || w.Hidden || w.Bounds.W < 0 || w.Bounds.H < 0) {
			if ui.stepComponentMorph(w) {
				changed = true
			}
			continue
		}
		if e.layout.step(w.Bounds, ui.AnimationTime, timing) {
			changed = true
		}
		if e.morphLayout != nil && !e.layout.x.pending() && !e.layout.y.pending() && !e.layout.w.pending() && !e.layout.h.pending() {
			e.morphLayout = nil
		}
		if ui.stepComponentMorph(w) {
			changed = true
		}
	}
	// Selection highlights share resized control geometry. Leaving their old
	// rectangle alive would keep repainting after the viewport has settled.
	if ui.layoutSnap && ui.stepSelections() {
		changed = true
	}
	ui.snapEffects = false
	return changed
}

func (ui *UI) drawAccordion(r *Renderer, w *Widget, s State) {
	r.AccordionTriggerWithIcons(w.Bounds, w.Text, s, w.componentIcons())
	amount := boolFloat(w.Checked)
	if w.effects != nil && w.effects.expansion.initialized {
		amount = w.effects.expansion.value
	}
	if amount > 0 {
		panel := Rect{w.Bounds.X, w.Bounds.Y + w.Bounds.H, w.Bounds.W, 64 * amount}
		if !ui.skinPart(r, &PartPaint{Kind: PartAccordionContent, Bounds: panel, Label: w.Content}) {
			r.AccordionContent(panel, w.Content)
		}
	}
}

func (ui *UI) presentationBounds(w *Widget) Rect {
	if w.PresentationBounds != nil && !ui.inLayout {
		return w.PresentationBounds()
	}
	if w.effects == nil || ui.inLayout {
		return w.Bounds
	}
	if w.Kind == CollapsibleContentKind && w.effects.expansion.initialized {
		b := w.Bounds
		b.H *= w.effects.expansion.value
		return b
	}
	if w.effects.layout.x.initialized {
		return w.effects.layout.bounds()
	}
	return w.Bounds
}

func (ui *UI) drawFlexContent(r *Renderer, w *Widget) {
	b := ui.worldBounds(w)
	draw := func() {
		if w.Variant == Outline && ui.skinsPanel(w) {
			ui.drawPanel(r, w, b, func() { ui.paintCard(r, b) })
		}
		ui.drawPressable(r, w, b)
		ui.drawTree(r, w.ID)
	}
	if w.Kind == CollapsibleContentKind {
		r.clip(b, 0, draw)
	} else {
		draw()
	}
}
