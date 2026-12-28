package fluidui

import "math"

// ProjectedClipBackend clips drawing to a projected rounded rectangle.
type ProjectedClipBackend interface {
	ClipProjected(Rect, float64, ProjectiveMatrix, func())
}

// TransformedClipBackend clips screen-space drawing to a transformed rounded
// rectangle. Matrix is [a,b,c,d,tx,ty], in logical pixels.
type TransformedClipBackend interface {
	ClipTransformed(Rect, float64, [6]float64, func())
}

// affine maps an untransformed painting coordinate to screen space. Matrix
// composition follows the same inner-to-outer order as nested GPU groups.
type affine struct{ a, b, c, d, x, y, p, q, r float64 }

// Root decorations such as drop highlights replay the target's transformation
// chain. Each composition remains bounded and supports nonuniform nested scales.
func (ui *UI) composeScreenWidget(r *Renderer, w *Widget, draw func()) {
	if w == nil {
		draw()
		return
	}
	parent := ui.parentOf(w)
	if isOverlay(w) {
		parent = nil
	}
	ui.composeScreenWidget(r, parent, func() { ui.composeWidget(r, w, Rect{}, 1, draw) })
}

func (r *Renderer) clipMapped(bounds Rect, radius float64, m affine, draw func()) {
	if m == (affine{a: 1, d: 1}) {
		r.clip(bounds, radius, draw)
		return
	}
	if m.projective() {
		if backend, ok := r.gpu.(ProjectedClipBackend); ok {
			backend.ClipProjected(bounds, radius, m.projectiveValues(), draw)
			return
		}
		r.clip(transformedBounds(bounds, m), radius, draw)
		return
	}
	if backend, ok := r.gpu.(TransformedClipBackend); ok {
		backend.ClipTransformed(bounds, radius, [6]float64{m.a, m.b, m.c, m.d, m.x, m.y}, draw)
		return
	}
	r.clip(transformedBounds(bounds, m), radius, draw)
}

func (m affine) point(x, y float64) (float64, float64) {
	if m.p != 0 || m.q != 0 || m.r != 0 {
		return m.projectiveValues().Point(x, y)
	}
	return m.a*x + m.c*y + m.x, m.b*x + m.d*y + m.y
}

func (m affine) then(n affine) affine {
	if m.projective() || n.projective() {
		return affineFromProjective(m.projectiveValues().Then(n.projectiveValues()))
	}
	return affine{a: n.a*m.a + n.c*m.b, b: n.b*m.a + n.d*m.b,
		c: n.a*m.c + n.c*m.d, d: n.b*m.c + n.d*m.d,
		x: n.a*m.x + n.c*m.y + n.x, y: n.b*m.x + n.d*m.y + n.y}
}

func (m affine) inverse(x, y float64) (float64, float64) {
	return m.inverted().point(x, y)
}

func (m affine) inverted() affine {
	if m.projective() {
		inv, ok := m.projectiveValues().Inverse()
		if !ok {
			return affine{x: math.Inf(1), y: math.Inf(1)}
		}
		return affineFromProjective(inv)
	}
	det := m.a*m.d - m.b*m.c
	if !finite(det) || math.Abs(det) < 1e-12 {
		return affine{x: math.Inf(1), y: math.Inf(1)}
	}
	return affine{a: m.d / det, b: -m.b / det, c: -m.c / det, d: m.a / det,
		x: (m.c*m.y - m.d*m.x) / det, y: (m.b*m.x - m.a*m.y) / det}
}

func (t Transform) matrix(bounds Rect) affine {
	if t.UsesProjection() {
		return affineFromProjective(t.ProjectiveMatrix(bounds))
	}
	sx, sy := t.scales()
	s, c := math.Sincos(t.Rotation)
	x, y := bounds.X+bounds.W*t.OriginX, bounds.Y+bounds.H*t.OriginY
	return affine{a: c * sx, b: s * sx, c: -s * sy, d: c * sy,
		x: x + t.X - c*sx*x + s*sy*y, y: y + t.Y - s*sx*x - c*sy*y}
}

func (t Transform) identity() bool {
	sx, sy := t.scales()
	return !t.UsesProjection() && t.X == 0 && t.Y == 0 && t.Rotation == 0 && sx == 1 && sy == 1
}

func (ui *UI) presentationTransform(w *Widget) Transform {
	var t Transform
	if mt, ok := ui.presentationMotion(w); ok {
		t = mt
	} else if w.effects != nil && w.effects.transform.values[0].initialized {
		t = w.effects.transform.current()
	} else if w.Transform != nil {
		t = *w.Transform
	}
	t = ui.presenceTransform(w, t)
	if w.ComponentTransition != nil {
		t = w.componentTransform(t, ui.worldBounds(w))
	}
	if w.scene != nil {
		t = ui.sceneTransform(w, t)
	}
	return t
}

func (ui *UI) widgetMatrix(w, stop *Widget) affine {
	m, _ := ui.widgetProjection(w, stop)
	return m
}

// Fields are read on every query: public transforms and parent relationships
// may change between callbacks without a registry or layout revision.
func hasPresentationTransform(w *Widget) bool {
	return w.Transform != nil || w.ComponentTransition != nil || w.scene != nil || isOverlay(w) ||
		w.effects != nil && (w.effects.transform.values[0].initialized || w.effects.motion.initialized && w.effects.motion.hasTransform)
}

func (ui *UI) widgetProjection(w, stop *Widget) (affine, bool) {
	identity := affine{a: 1, d: 1}
	m := identity
	projected, transformed := false, false
	// Above a component flying between pages, the pages' own scene movement does not
	// apply: it is drawn where its flight says, as drawSharedMorphs draws it.
	defer func(suppressed bool) { ui.sceneSuppress = suppressed }(ui.sceneSuppress)
	for depth := 0; w != nil && w != stop && depth <= len(ui.widgets); depth++ {
		if hasPresentationTransform(w) {
			t := ui.presentationTransform(w)
			if !t.identity() {
				local := t.matrix(ui.worldBounds(w))
				projected = projected || local.projective()
				m = m.then(local)
				transformed = true
			}
		}
		if sharedMorphActive(w) {
			shared := ui.sharedMorphMatrix(w)
			projected = projected || shared.projective()
			m = m.then(shared)
			transformed = true
			if sceneFlying(w) {
				ui.sceneSuppress = true
			}
		} else if transformed {
			// Retain existing arithmetic after a real transform, including non-finite
			// public values; only an untouched identity accumulator skips composition.
			m = m.then(identity)
		}
		// Root portals escape ancestor transforms and clipping; their children
		// still inherit the portal transform.
		if isOverlay(w) {
			break
		}
		w = ui.parentOf(w)
	}
	return m, projected
}

func (ui *UI) inputPoint(w *Widget, x, y float64) (float64, float64) {
	if ui.projectionHidden(w) {
		return math.Inf(1), math.Inf(1)
	}
	matrix, projected := ui.widgetProjection(w, nil)
	localX, localY := matrix.inverse(x, y)
	if projected {
		px, py := localX, localY
		for current, depth := w, 0; current != nil && depth <= len(ui.widgets); current, depth = ui.parentOf(current), depth+1 {
			px, py = ui.presentationTransform(current).matrix(ui.worldBounds(current)).point(px, py)
			px, py = ui.sharedMorphMatrix(current).point(px, py)
			if !finite(px) || !finite(py) {
				return math.Inf(1), math.Inf(1)
			}
			if isOverlay(current) {
				break
			}
		}
	}
	return localX, localY
}

// UnprojectPoint maps a logical window point into the untransformed window
// coordinates used by a widget's drawing geometry. Ancestor and shared-morph
// transforms are included. Points outside the widget remain valid; missing
// widgets, culled projections and non-invertible mappings return false.
func (ui *UI) UnprojectPoint(id string, x, y float64) (float64, float64, bool) {
	w := ui.byID[id]
	if w == nil {
		return 0, 0, false
	}
	x, y = ui.inputPoint(w, x, y)
	return x, y, finite(x) && finite(y)
}

func (ui *UI) inputVector(w *Widget, x, y float64) (float64, float64) {
	m := ui.widgetMatrix(w, nil)
	if m.projective() {
		ax, ay := ui.pointerX, ui.pointerY
		if !ui.hasPointer {
			box := ui.screenBounds(w)
			ax, ay = box.X+box.W/2, box.Y+box.H/2
		}
		x0, y0 := m.inverse(ax-x, ay-y)
		x1, y1 := m.inverse(ax, ay)
		if !finite(x0) || !finite(y0) || !finite(x1) || !finite(y1) {
			return 0, 0
		}
		return x1 - x0, y1 - y0
	}
	m.x, m.y = 0, 0
	return m.inverse(x, y)
}

func (ui *UI) containsPoint(w *Widget, x, y float64) bool {
	x, y = ui.inputPoint(w, x, y)
	b := ui.worldBounds(w)
	return b.Contains(x, y) && (w.HitTest == nil || w.HitTest(x-b.X, y-b.Y))
}

func (ui *UI) screenBounds(w *Widget) Rect {
	return transformedBounds(ui.worldBounds(w), ui.widgetMatrix(w, nil))
}

func transformedBounds(b Rect, m affine) Rect {
	if m.projective() {
		return m.projectiveValues().Bounds(b)
	}
	x0, y0 := m.point(b.X, b.Y)
	x1, y1 := x0, y0
	for _, p := range [3][2]float64{{b.X + b.W, b.Y}, {b.X, b.Y + b.H}, {b.X + b.W, b.Y + b.H}} {
		x, y := m.point(p[0], p[1])
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return Rect{x0, y0, x1 - x0, y1 - y0}
}

// Capture includes shadows/overflow, but the public origin belongs to the
// widget's border box. Rebase it without changing the actual transformation.
func transformForCapture(t Transform, box, capture Rect) Transform {
	t.OriginX = (box.X + box.W*t.OriginX - capture.X) / capture.W
	t.OriginY = (box.Y + box.H*t.OriginY - capture.Y) / capture.H
	return t
}

type transformTween struct {
	values         [13]tween
	backfaceHidden bool
}

func (t *transformTween) step(target Transform, now float64, timing Transition) bool {
	sx, sy := target.scales()
	perspective := 0.
	if target.Perspective > 0 {
		perspective = 1 / target.Perspective
	}
	changed := t.backfaceHidden != target.BackfaceHidden
	t.backfaceHidden = target.BackfaceHidden
	for i, v := range [13]float64{target.X, target.Y, sx, sy, target.Rotation, target.OriginX, target.OriginY, target.SkewX, target.SkewY, target.RotationX, target.RotationY, perspective, target.Z} {
		if t.values[i].step(v, now, timing) {
			changed = true
		}
	}
	return changed
}

func (t *transformTween) current() Transform {
	// A reflected scale can cross zero while interpolating. Keep that frame
	// subpixel-sized rather than invoking the public zero-means-identity rule.
	scale := func(v float64) float64 {
		if math.Abs(v) < 1e-6 {
			return math.Copysign(1e-6, v)
		}
		return v
	}
	v := t.values
	perspective := 0.
	if v[11].value > 1e-12 {
		perspective = 1 / v[11].value
	}
	return Transform{X: v[0].value, Y: v[1].value, ScaleX: scale(v[2].value), ScaleY: scale(v[3].value), Rotation: v[4].value, OriginX: v[5].value, OriginY: v[6].value, SkewX: v[7].value, SkewY: v[8].value, RotationX: v[9].value, RotationY: v[10].value, Perspective: perspective, Z: v[12].value, BackfaceHidden: t.backfaceHidden}
}

func (ui *UI) stepTransform(w *Widget) bool {
	if w.Transform == nil && !w.effects.transform.values[0].initialized {
		return false
	}
	target := Transform{}
	if w.Transform != nil {
		target = *w.Transform
	}
	var timing Transition
	if ui.Motion != nil {
		timing = ui.Motion.Layout
	}
	if w.TransformTransition != nil {
		timing = *w.TransformTransition
	}
	if ui.ReducedMotion || validateTransition(&timing) != nil {
		timing = Transition{}
	}
	return w.effects.transform.step(target, ui.AnimationTime, timing)
}

func (m affine) projective() bool { return m.p != 0 || m.q != 0 || m.r != 0 }
func (m affine) projectiveValues() ProjectiveMatrix {
	return ProjectiveMatrix{m.a, m.c, m.x, m.b, m.d, m.y, m.p, m.q, 1 + m.r}
}
func affineFromProjective(m ProjectiveMatrix) affine {
	m = m.resolved()
	return affine{a: m[0], c: m[1], x: m[2], b: m[3], d: m[4], y: m[5], p: m[6], q: m[7], r: m[8] - 1}
}

func (ui *UI) projectionHidden(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		candidate := w.Transform != nil && w.Transform.UsesProjection()
		if w.effects != nil && w.effects.transform.values[0].initialized {
			for i := 7; i < len(w.effects.transform.values); i++ {
				candidate = candidate || w.effects.transform.values[i].value != 0
			}
		}
		if candidate {
			t := ui.presentationTransform(w)
			if t.BackfaceCulled() {
				return true
			}
			m := t.ProjectiveMatrix(ui.worldBounds(w))
			if _, ok := m.Inverse(); !ok {
				return true
			}
			b := m.Bounds(ui.worldBounds(w))
			if b.W <= 0 || b.H <= 0 {
				return true
			}
		}
		if isOverlay(w) {
			break
		}
		w = ui.parentOf(w)
	}
	return false
}
