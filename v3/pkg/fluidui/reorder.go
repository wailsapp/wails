package fluidui

import (
	"fmt"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// ReorderOptions tunes a live reorder. Each zero value has a default.
type ReorderOptions struct {
	// Enter is how far into another item the pointer goes before that item moves,
	// as a fraction of its size along the way the pointer came. The default is .25.
	Enter float64
	// Travel is how far the pointer has to go after one swap before there can be
	// another, in logical pixels. Without it, an item larger than the one dragged would
	// be under the pointer again as soon as it moved. The default is 8.
	Travel float64
	// PassThrough names the items to go through before they move, because the middle
	// of one means something: a container that can be dropped into. Such an item moves
	// when the pointer is about to leave it on the far side.
	PassThrough func(id string) bool
	// Timing is how the items move. Nil uses a short spring. Reduced motion is followed
	// either way.
	Timing *Transition
	// Opacity is how the dragged item shows in the place it would land. Default .35.
	Opacity float64
}

// Reorder is a drag in which the items around the dragged one get out of its way before
// anything is dropped. It rearranges widgets already laid out, and nothing else: the
// application changes its own data when the drop happens, or does nothing if it doesn't.
//
// The items need not share a parent, so a grid laid out as rows of cells works: each keeps
// the place of whichever item it replaces. Other children of those parents stay put.
type Reorder struct {
	ui       *UI
	dragged  *Widget
	original []*Widget // in the order they started
	order    []*Widget // as they are now
	slots    []reorderSlot
	options  ReorderOptions
	timing   Transition
	opacity  *float64   // the dragged item's own
	from     [2]float64 // where the pointer's way is measured from
	ended    bool
}

// reorderSlot is a place in the layout, which an item takes on.
type reorderSlot struct {
	parent string
	order  int
}

// BeginReorder starts a reorder of items, given in their present order, with dragged
// being one of them. Call End when the drag ends, however it ends.
func (ui *UI) BeginReorder(dragged string, items []string, options ReorderOptions) (*Reorder, error) {
	if !slices.Contains(items, dragged) {
		return nil, fmt.Errorf("dragged widget %q is not one of the items", dragged)
	}
	r := &Reorder{ui: ui, options: options}
	for _, id := range items {
		w := ui.byID[id]
		if w == nil {
			return nil, fmt.Errorf("unknown reorder item %q", id)
		}
		if slices.Contains(r.original, w) {
			return nil, fmt.Errorf("reorder item %q is listed twice", id)
		}
		order := 0
		if w.Flex != nil {
			order = w.Flex.Order
		}
		r.original = append(r.original, w)
		r.slots = append(r.slots, reorderSlot{w.Parent, order})
	}
	r.dragged = ui.byID[dragged]
	r.order = slices.Clone(r.original)
	r.options.Enter = reorderDefault(options.Enter, .25)
	r.options.Travel = reorderDefault(options.Travel, 8)
	r.options.Opacity = reorderDefault(options.Opacity, .35)
	r.timing = reorderTiming()
	if options.Timing != nil {
		if err := validateTransition(options.Timing); err != nil {
			return nil, err
		}
		r.timing = *options.Timing
	}
	r.opacity = r.dragged.Opacity
	opacity := r.options.Opacity
	if r.opacity != nil {
		opacity *= *r.opacity
	}
	r.dragged.Opacity = &opacity
	for _, w := range r.original {
		if w.effects == nil {
			w.effects = &widgetEffects{}
		}
		// A widget that has never animated has no presented rectangle to leave from.
		w.effects.layout.step(w.Bounds, ui.AnimationTime, Transition{})
	}
	r.fromHome()
	return r, nil
}

func reorderDefault(value, fallback float64) float64 {
	if value > 0 {
		return value
	}
	return fallback
}

func reorderTiming() Transition {
	return Transition{Spring: &animations.Spring{Stiffness: 380, Damping: 34, Mass: .8, RestDelta: .001, RestSpeed: .01}}
}

// Over follows the pointer, at screen coordinates, and reports whether the items moved.
func (r *Reorder) Over(x, y float64) bool {
	if !r.live() {
		return false
	}
	p := [2]float64{x, y}
	dragged := slices.Index(r.order, r.dragged)
	rects := make([]Rect, len(r.order))
	for i, w := range r.order {
		rects[i] = r.ui.laidOutScreenBounds(w)
	}
	target := reorderTarget(rects, dragged, p, r.from, r.options.Enter, r.options.Travel, func(i int) bool {
		return r.options.PassThrough != nil && r.options.PassThrough(r.order[i].ID)
	})
	if target < 0 {
		return false
	}
	item := r.order[dragged]
	r.order = slices.Insert(slices.Delete(r.order, dragged, dragged+1), target, item)
	r.from = p
	r.arrange()
	return true
}

// Restore puts the items back while the drag goes on, as when the pointer leaves them.
func (r *Reorder) Restore() {
	if !r.live() {
		return
	}
	if r.Moved() {
		r.order = slices.Clone(r.original)
		r.arrange()
	}
	r.fromHome()
}

// fromHome measures from the dragged item's own place. Nothing says where the pointer
// was until it is over something else, which can be some way into the next item.
func (r *Reorder) fromHome() {
	home := r.ui.laidOutScreenBounds(r.dragged)
	r.from = [2]float64{home.X + home.W/2, home.Y + home.H/2}
}

// End puts the items back and finishes. An application that is dropping the item
// changes its data after this, and the items carry on from where they are.
func (r *Reorder) End() {
	if r.ended {
		return
	}
	r.Restore()
	r.ended = true
	r.dragged.Opacity = r.opacity
}

// Moved reports whether the items are in a different order from the one they started in.
func (r *Reorder) Moved() bool { return !slices.Equal(r.order, r.original) }

// Index is where the dragged item is now, counting from the first item.
func (r *Reorder) Index() int { return slices.Index(r.order, r.dragged) }

// Order is the items as they are now.
func (r *Reorder) Order() []string {
	ids := make([]string, len(r.order))
	for i, w := range r.order {
		ids[i] = w.ID
	}
	return ids
}

// live reports whether the widgets are still the ones it started with: if something
// rebuilt them, they are no longer the reorder's to move.
func (r *Reorder) live() bool {
	if r.ended {
		return false
	}
	for _, w := range r.original {
		if r.ui.byID[w.ID] != w {
			return false
		}
	}
	return true
}

// arrange gives each item the place its position in the order calls for.
func (r *Reorder) arrange() {
	ui := r.ui
	var places []int
	for i, w := range ui.widgets {
		if slices.Contains(r.order, w) {
			places = append(places, i)
		}
	}
	for i, w := range r.order {
		slot := r.slots[i]
		if w.Parent != slot.parent {
			r.carry(w, slot.parent)
			w.Parent = slot.parent
		}
		if w.Flex != nil {
			w.Flex.Order = slot.order
		}
		ui.widgets[places[i]] = w
		timing := r.timing
		w.effects.morphLayout = &timing
	}
	ui.widgetsGen++
	_ = ui.Layout(ui.Viewport)
}

// carry keeps a widget where it is on screen as it changes parent, since its bounds are
// relative to its parent.
func (r *Reorder) carry(w *Widget, parent string) {
	was, now := r.ui.parentOf(w), r.ui.byID[parent]
	if was == nil || now == nil {
		return
	}
	from, to := r.ui.laidOutWorldBounds(was), r.ui.laidOutWorldBounds(now)
	layout := &w.effects.layout
	layout.x.shift(from.X - to.X)
	layout.y.shift(from.Y - to.Y)
}

func (t *tween) shift(by float64) {
	t.from += by
	t.value += by
	t.target += by
}

// laidOutWorldBounds is where layout put a widget, whatever is animating.
func (ui *UI) laidOutWorldBounds(w *Widget) Rect {
	was := ui.inLayout
	ui.inLayout = true
	defer func() { ui.inLayout = was }()
	return ui.worldBounds(w)
}

// laidOutScreenBounds is where layout put a widget on the screen. Deciding from this
// rather than where it is showing keeps a reorder from chasing its own animation.
func (ui *UI) laidOutScreenBounds(w *Widget) Rect {
	was := ui.inLayout
	ui.inLayout = true
	defer func() { ui.inLayout = was }()
	return ui.screenBounds(w)
}

// reorderTarget chooses the item whose place the dragged one should take, or -1. An item
// moves when the pointer, heading for it, has gone enter of the way into it from the
// side nearest the dragged item: that is what makes it an early insert, and what lets
// items of different sizes settle. through asks for an item to be crossed first.
func reorderTarget(rects []Rect, dragged int, p, from [2]float64, enter, travel float64, through func(int) bool) int {
	if math.Hypot(p[0]-from[0], p[1]-from[1]) < travel {
		return -1
	}
	home := rects[dragged]
	for i, b := range rects {
		if i == dragged || b.W <= 0 || b.H <= 0 || !b.Contains(p[0], p[1]) {
			continue
		}
		axis := reorderAxis(home, b)
		start, size := b.X, b.W
		at, was, near := p[0], from[0], home.X+home.W/2
		if axis == 1 {
			start, size = b.Y, b.H
			at, was, near = p[1], from[1], home.Y+home.H/2
		}
		way := 1.
		if near > start+size/2 {
			way = -1
		}
		if (at-was)*way <= 0 {
			return -1 // heading the other way
		}
		depth := (at - start) / size
		if way < 0 {
			depth = 1 - depth
		}
		threshold := enter
		if through != nil && through(i) {
			threshold = 1 - enter
		}
		if depth >= threshold {
			return i
		}
		return -1
	}
	return -1
}

// reorderAxis is 0 for items on one line and 1 for items on different lines.
func reorderAxis(a, b Rect) int {
	overlap := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if overlap >= min(a.H, b.H)/2 {
		return 0
	}
	return 1
}
