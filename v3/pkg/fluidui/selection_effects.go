package fluidui

import "image/color"

type rectTween struct{ x, y, w, h tween }

func (r *rectTween) step(b Rect, now float64, t Transition) bool {
	changed := false
	for _, v := range []struct {
		t     *tween
		value float64
	}{{&r.x, b.X}, {&r.y, b.Y}, {&r.w, b.W}, {&r.h, b.H}} {
		if v.t.step(v.value, now, t) {
			changed = true
		}
	}
	return changed
}
func (r *rectTween) bounds() Rect { return Rect{r.x.value, r.y.value, r.w.value, r.h.value} }

type selectionKey struct {
	parent, group string
	kind          Kind
	variant       Variant
}
type selectionEffect struct {
	selected *Widget
	rect     rectTween
	seen     bool
}

// selectionGroup identifies the group whose selected item shares one sliding
// highlight. Vertical tabs are excluded: the shared highlight only knows the
// horizontal underline and pill, so vertical tabs paint their own indicator.
func (ui *UI) selectionGroup(w *Widget) (selectionKey, bool) {
	if w.Kind == TabKind && w.Group != "" && tabsVertical(ui.byID[w.Group]) {
		return selectionKey{}, false
	}
	return selectionKey{w.Parent, w.Group, w.Kind, w.Variant}, w.Group != "" && !w.Multiple && (w.Kind == TabKind || w.Kind == ToggleGroupKind)
}

func (ui *UI) stepSelections() bool {
	for _, s := range ui.selections {
		s.seen = false
	}
	changed := false
	for _, w := range ui.widgets {
		key, ok := ui.selectionGroup(w)
		if !ok || !w.Checked || !ui.visible(w) || (ui.Motion == nil && w.Transition == nil) {
			continue
		}
		if ui.selections == nil {
			ui.selections = make(map[selectionKey]*selectionEffect)
		}
		s := ui.selections[key]
		if s == nil {
			s = &selectionEffect{}
			ui.selections[key] = s
			changed = true
		}
		s.selected, s.seen = w, true
		timing := ui.selectionTransition(w)
		if ui.layoutSnap {
			timing = Transition{}
		}
		if s.rect.step(w.Bounds, ui.AnimationTime, timing) {
			changed = true
		}
	}
	for key, s := range ui.selections {
		if !s.seen {
			delete(ui.selections, key)
			changed = true
		}
	}
	return changed
}

// SelectionIndicator reports the animated highlight rectangle of the tab or
// toggle-group item id belongs to, in its parent's coordinates. While the
// highlight slides it lies between the old and new items' bounds. ok is false
// when id is not a selected item of a group with an active highlight.
func (ui *UI) SelectionIndicator(id string) (Rect, bool) {
	w := ui.byID[id]
	if w == nil {
		return Rect{}, false
	}
	key, ok := ui.selectionGroup(w)
	if !ok {
		return Rect{}, false
	}
	s := ui.selections[key]
	if s == nil {
		return Rect{}, false
	}
	return s.rect.bounds(), true
}

func (ui *UI) drawSelections(r *Renderer, parent string) {
	// Widget order is deterministic, unlike ranging over the group map.
	for _, w := range ui.paintChildren(parent) {
		key, ok := ui.selectionGroup(w)
		if !ok || w.PaintControl != nil {
			// A control with its own painter owns its highlight; the shared
			// indicator is only for the built-in tab and toggle-group looks.
			continue
		}
		if skin, ok := ui.skin.(SelectionIndicatorSkin); ok && skin.OwnsSelectionIndicator(w.Kind) {
			continue
		}
		s := ui.selections[key]
		if s == nil || s.selected != w {
			continue
		}
		box := s.rect.bounds()
		world := ui.worldBounds(w)
		box.X += world.X - w.Bounds.X
		box.Y += world.Y - w.Bounds.Y
		ui.composeWidget(r, w, box.Inset(-48), 1, func() {
			if w.Kind == ToggleGroupKind {
				defer ui.applyTone(r, &Widget{Kind: ToggleGroupKind, Tone: w.Tone, AccentColor: w.AccentColor, Checked: true})()
				r.boxShape(box, r.Theme.Corner(RadiusMD), r.Theme.Muted, color.NRGBA{}, ui.toggleGroupShape(w))
			} else {
				r.tabIndicator(box, w.Variant)
			}
		})
	}
}

func (r *Renderer) tabIndicator(b Rect, variant Variant) {
	if variant == Line {
		r.Fill(Rect{b.X + 1, b.Y + b.H + 2, b.W - 2, 2}, 0, r.Theme.Foreground)
		return
	}
	radius := r.Theme.Corner(RadiusMD)
	r.smallShadow(b.pixelSnapped(), radius, !r.Theme.Dark)
	if r.Theme.Dark {
		r.box(b.pixelSnapped(), radius, alpha(r.Theme.Input, .3), r.Theme.Input)
	} else {
		r.Fill(b.pixelSnapped(), radius, r.Theme.Background)
	}
}
