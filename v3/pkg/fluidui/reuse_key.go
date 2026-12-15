package fluidui

import (
	"fmt"
	"hash/maphash"
	"math"
	"reflect"
	"sync"
	"unsafe"
)

// Keys of what widgets draw (#314, phase 4).
//
// A backend that keeps the last frame (gpudraw) can copy what a widget and what it holds drew
// in that frame instead of drawing them again (ReuseBackend), when nothing their drawing
// depends on changed. reuseKey is a hash of all of it, or zero when it cannot be known: only
// the kinds whose drawing is known to depend on nothing else (reusableKinds) have keys, and a
// widget has none when it holds one that has none. Every other widget, a custom Paint, a skin,
// a component of its own, and any kind not listed (new components) is drawn every frame.

// ReuseBackend optionally copies what the last frame drew of a part (a widget and what it
// holds) instead of drawing it again: ReuseDraw reports whether it did; otherwise the part is
// drawn between BeginReusable and EndReusable, for the next frame to copy. A zero key is never
// copied.
type ReuseBackend interface {
	// Reusing reports whether parts are being recorded for the next frame to copy: keys are
	// computed only then.
	Reusing() bool
	ReuseDraw(id string, key uint64) bool
	BeginReusable(id string, key uint64)
	EndReusable()
}

// reusableKinds draw only from the widget (its fields and effects), its State, its bounds, the
// renderer's state and what they hold: drawControl hands them to Renderer methods, which see
// no more, or they draw their children only.
var reusableKinds = map[Kind]bool{
	LabelKind: true, TextKind: true, BadgeKind: true, SeparatorKind: true, ProgressKind: true, AlertKind: true,
	AvatarKind: true, KbdKind: true, EmptyKind: true, ItemKind: true, IconKind: true, ImageKind: true, CardKind: true,
	CheckboxKind: true, SwitchKind: true, SliderKind: true, ToggleKind: true, ToggleGroupKind: true, PaginationKind: true,
	BreadcrumbKind: true, RadioKind: true, ButtonKind: true, DropdownKind: true,
	FlexKind: true, CollapsibleKind: true, CollapsibleContentKind: true, TabsKind: true, TabsContentKind: true,
	ScrollAreaKind: true, TabsListKind: true, TabKind: true, CustomKind: true, // (custom: with a PaintKey or a pure Paint only)
}

var reuseSeed = maphash.MakeSeed()

func rmix(h, v uint64) uint64 {
	h ^= v
	h *= 0x9E3779B97F4A7C15
	return h ^ h>>29
}

func rfloat(h uint64, v float64) uint64 { return rmix(h, math.Float64bits(v)) }

func rrect(h uint64, r Rect) uint64 { return rfloat(rfloat(rfloat(rfloat(h, r.X), r.Y), r.W), r.H) }

func rbytes[T any](h uint64, v *T) uint64 {
	return rmix(h, maphash.Bytes(reuseSeed, unsafe.Slice((*byte)(unsafe.Pointer(v)), unsafe.Sizeof(*v))))
}

// reusable draws the part named id with key (see ReuseBackend), adding the renderer's state
// to the key.
func (r *Renderer) reusable(ui *UI, w *Widget, draw func()) {
	b, ok := r.gpu.(ReuseBackend)
	if !ok || !b.Reusing() || ui.elementPick != nil {
		draw()
		return
	}
	id, key := w.ID, ui.reuseKey(r, w)
	if key == 0 {
		draw()
		return
	}
	key = rbytes(key, &r.Theme)
	key = rmix(rfloat(key, r.scale), uint64(len(r.Font))<<1|boolBits(r.inTooltip))
	key = rmix(key, maphash.String(reuseSeed, r.Font+"\x00"+string(r.textFamily)+"\x00"+string(r.textDirection)))
	if key == 0 {
		key = 1
	}
	if b.ReuseDraw(id, key) {
		return
	}
	b.BeginReusable(id, key)
	defer b.EndReusable()
	draw()
}

func boolBits(v bool) uint64 {
	if v {
		return 1
	}
	return 0
}

// reuseKey is the key of what w and what it holds draw (zero: not known). Keys are kept for the
// draw (ui.reuseKeys).
func (ui *UI) reuseKey(r *Renderer, w *Widget) uint64 {
	if k, ok := ui.reuseKeys[w]; ok {
		return k
	}
	k := ui.computeReuseKey(r, w)
	if ui.reuseKeys == nil {
		ui.reuseKeys = map[*Widget]uint64{}
	}
	ui.reuseKeys[w] = k
	return k
}

// PureSkin marks a skin that paints only from what it is given (the widget, its state, the
// renderer): no clock, no state of its own. What widgets draw under it can be copied from the
// last frame (ReuseBackend); under any other skin it is drawn every frame.
type PureSkin interface {
	PaintsOnlyFromArguments()
}

// registerPurePainter marks a PaintControl that paints only from its arguments (and, for a
// closure, values it captured that never change): widgets painted by it can be copied from the
// last frame like the built-in ones. A widget whose PaintControl is not registered is drawn
// every frame.
func registerPurePainter(paint func(*Renderer, *Widget, ControlState) bool) {
	if paint != nil {
		purePainters.Store(reflect.ValueOf(paint).Pointer(), true)
	}
}

var purePainters sync.Map // code pointers

// registerPurePaint marks a Paint that paints only from its bounds and the renderer (and, for
// a closure, values it captured that never change), as registerPurePainter does a
// PaintControl. A widget whose Paint is not registered and has no PaintKey is drawn every
// frame.
func registerPurePaint(paint func(*Renderer, Rect)) {
	if paint != nil {
		purePainters.Store(reflect.ValueOf(paint).Pointer(), true)
	}
}

func purePaint(paint func(*Renderer, Rect)) bool {
	if paint == nil {
		return true
	}
	_, ok := purePainters.Load(reflect.ValueOf(paint).Pointer())
	return ok
}

// drawsAsItsKind reports whether component hooks leave a widget drawn as its kind draws it
// (they lay it out, take its input, clip what it holds, or draw a drag: drawn over the tree,
// not by the widget).
func drawsAsItsKind(c *componentHooks) bool {
	return c == nil || !c.surface && c.paint == nil
}

func purePainter(paint func(*Renderer, *Widget, ControlState) bool) bool {
	if paint == nil {
		return true
	}
	_, ok := purePainters.Load(reflect.ValueOf(paint).Pointer())
	return ok
}

func (ui *UI) computeReuseKey(r *Renderer, w *Widget) uint64 {
	if w.componentMorph != nil || w.ComponentTransition != nil && w.componentProgress() != 1 || w.scene != nil {
		return 0
	}
	_, pure := ui.skin.(PureSkin)
	if !reusableKinds[w.Kind] || w.PaintKey == nil && !purePaint(w.Paint) || !purePainter(w.PaintControl) || w.PaintFrame != nil || !drawsAsItsKind(w.component) ||
		w.Loading != nil || w.Glass != nil || w.Theme != nil || w.Recolor != nil || ui.skin != nil && !pure || isOverlay(w) || isModal(w) ||
		ui.textInput != nil && ui.textInput.widget != nil && ui.textInput.widget.ID == w.ID {
		return 0
	}
	h := rbytes(maphash.String(reuseSeed, string(w.Kind)), w) // (everything the widget holds by value; strings and slices as they are)
	if ui.skin != nil {
		h = rmix(h, maphash.String(reuseSeed, fmt.Sprintf("%T", ui.skin)))
	}
	if e := w.effects; e != nil {
		h = rbytes(h, e)
	}
	if s := w.Surface; s != nil {
		h = rfloat(rfloat(h, s.Radius), s.BorderWidth)
		h = rpaint(rpaint(h, s.Fill), s.Border)
		for i := range s.Shadows {
			h = rbytes(h, &s.Shadows[i])
		}
	}
	if w.Opacity != nil {
		h = rfloat(h, *w.Opacity)
	}
	if w.PaintKey != nil {
		h = rmix(h, w.PaintKey())
	}
	// where it is, as its scroll areas' content (the backend moves it with them)
	world, scroll := ui.worldBounds(w), ui.drawnScrollTotal(w)
	world.X, world.Y = world.X+scroll.X, world.Y+scroll.Y
	h = rrect(h, world)
	matrix := ui.sharedMorphMatrix(w)
	h = rbytes(h, &matrix)
	t := ui.presentationTransform(w)
	for _, v := range [...]float64{t.X, t.Y, t.ScaleX, t.ScaleY, t.Rotation, t.OriginX, t.OriginY, t.SkewX, t.SkewY, t.RotationX, t.RotationY, t.Perspective, t.Z} {
		h = rfloat(h, v)
	}
	h = rmix(h, boolBits(t.BackfaceHidden))
	h = rfloat(h, ui.presenceAmount(w))
	h = rmix(h, boolBits(ui.hover == w.ID)|boolBits(ui.focused == w.ID)<<1|boolBits(ui.focusVisible)<<2|boolBits(ui.captured == w.ID)<<3|
		boolBits(ui.pointerPressed)<<4|boolBits(ui.enabled(w))<<5|boolBits(ui.ReducedMotion)<<6)
	if key, ok := ui.selectionGroup(w); ok {
		h = rmix(h, boolBits(ui.selections[key] != nil)+2)
	}
	if w.Trigger != "" { // (a trigger draws what it opens as open or closed)
		if owner := ui.byID[w.Trigger]; owner != nil {
			h = rmix(h, boolBits(owner.Open)+4)
		}
	}
	switch w.Kind {
	case TabKind:
		if root := ui.managedTabs(w); root != nil {
			h = rmix(h, boolBits(tabsVertical(root))+8)
		}
		if p := ui.byID[w.Parent]; p != nil {
			h = rmix(h, maphash.String(reuseSeed, string(p.Variant)))
		}
	case ButtonKind, DropdownKind:
		shape := ui.buttonGroupShape(w)
		h = rbytes(h, &shape)
	case ScrollAreaKind:
		o := ui.scrollDrawnOffset(w)
		h = rfloat(rfloat(h, o.X), o.Y)
		style := ui.scrollbarStyle(w)
		h = rbytes(h, &style)
		if style.Mode == ScrollbarsOverlay { // (its bars fade with the clock)
			h = rfloat(h, ui.AnimationTime)
			h = rmix(h, boolBits(ui.hasPointer)<<1|boolBits(ui.scrollDrag != nil))
			h = rfloat(rfloat(h, ui.pointerX), ui.pointerY)
		}
		if d := ui.scrollDrag; d != nil && d.owner == w.ID {
			h = rmix(h, 0xd7a9)
		}
	}
	// what it holds, as drawTree draws it; but a widget that changed itself since the last
	// draw cannot be copied whatever it holds: it gets a key no draw has had
	if ui.reuseOwn == nil {
		ui.reuseOwn = map[*Widget]uint64{}
	}
	if last, ok := ui.reuseOwn[w]; !ok || last != h {
		ui.reuseOwn[w] = h
		return rmix(h, ui.reuseFrame) | 1
	}
	for _, c := range ui.paintChildren(w.ID) {
		if isOverlay(c) || !ui.paintVisible(c) {
			continue
		}
		if key, ok := ui.selectionGroup(c); ok {
			if s := ui.selections[key]; s != nil && s.selected == c {
				box := s.rect.bounds()
				h = rrect(h, box)
			}
		}
		if ui.scrollClipsNode(r, c) {
			h = rmix(h, 0xc0)
			continue
		}
		k := ui.reuseKey(r, c)
		if k == 0 {
			return 0
		}
		h = rmix(h, k)
	}
	if h == 0 {
		h = 1
	}
	return h
}

func rpaint(h uint64, p Paint) uint64 {
	h = rmix(rbytes(h, &p.Color), uint64(p.Theme))
	if g := p.Gradient; g != nil {
		h = rfloat(rfloat(rfloat(rfloat(rmix(h, uint64(g.Kind)+1), g.X0), g.Y0), g.X1), g.Y1)
		for i := range g.Stops {
			stop := &g.Stops[i]
			h = rmix(rbytes(rfloat(h, stop.Offset), &stop.Color), uint64(stop.Theme))
		}
	}
	if m := p.Image; m != nil {
		h = rmix(h, uint64(uintptr(unsafe.Pointer(m.Bitmap))))
		h = rmix(rmix(h, maphash.String(reuseSeed, string(m.Fit))), uint64(m.Repeat)+1)
		h = rfloat(rfloat(rfloat(h, m.X), m.Y), m.Fade)
	}
	return h
}

// drawnScrollTotal is the sum of the offsets of the scroll areas whose content w is drawn in
// (up to an overlay: overlays are drawn outside them), as the backend sums them.
func (ui *UI) drawnScrollTotal(w *Widget) ScrollOffset {
	var total ScrollOffset
	if isOverlay(w) {
		return total
	}
	for p, depth := ui.byID[w.Parent], 0; p != nil && depth <= len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		if p.Kind == ScrollAreaKind {
			o := ui.scrollDrawnOffset(p)
			total.X, total.Y = total.X+o.X, total.Y+o.Y
		}
		if isOverlay(p) {
			break
		}
	}
	return total
}
