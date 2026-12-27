package fluidui

import (
	"fmt"
	"math"
	"os"
	"sync"
)

// Height-free flex measurement. One Layout walk measures a flex container at
// many available heights that all give the same answer: a column measures
// each row at an unbounded height, then again at the row's own height when
// it places it, and a scroll area's content is measured at the area's height
// and again unbounded. A 200-row table measured each row several times, most
// of them at the same width.
//
// A flex container's natural size depends on the height it is offered only
// through its items: a percentage height, minimum, maximum or basis resolves
// against it, an aspect ratio (an image's own included) transfers it, a
// column that wraps breaks its lines by it, and a grid, a component's own
// measure hook or a scroll area sized to its content may read it. With none
// of those anywhere in its subtree every height gives the answer an
// unbounded height gives, so measuredFlex measures it once, at +Inf, and
// every other height reads that answer:
//
//   - a row's items are measured at its height and kept within pixel limits;
//   - a column's natural height is summed before its items grow or shrink,
//     and an item that is height-free reports the same width at any height.
//
// The answer is decided once per Layout walk, while the tree and its styles
// stand still, as the walk's flex measure cache already relies on.
// Measurements outside a walk measure at the height they are asked.
//
// FLUIDUI_VERIFY_HEIGHT_FREE=1 measures every height-free container at the
// height it was offered as well and panics when the two answers differ.

// verifyHeightFree is FLUIDUI_VERIFY_HEIGHT_FREE, for tests.
var verifyHeightFree = os.Getenv("FLUIDUI_VERIFY_HEIGHT_FREE") == "1"

// heightBound turns height-free measurement off, for tests comparing the
// two. Never set outside tests.
var heightBound bool

// heightFreeState is what one walk decided about a widget.
type heightFreeState struct {
	// sized: the widget's whole size is the same at every available height.
	sized bool
	// own: its content's natural size is (a flex container's items).
	own bool
}

var heightFreeMaps = sync.Pool{New: func() any { return make(map[*Widget]heightFreeState) }}

// beginHeightFree starts the walk's answers and returns what ends them,
// restoring an enclosing walk's.
func (ui *UI) beginHeightFree() func() {
	previous := ui.heightFree
	if heightBound || ui.sizingContent {
		ui.heightFree = nil
		return func() { ui.heightFree = previous }
	}
	ui.heightFree = heightFreeMaps.Get().(map[*Widget]heightFreeState)
	return func() {
		if len(ui.heightFree) <= 4096 {
			clear(ui.heightFree)
			heightFreeMaps.Put(ui.heightFree)
		}
		ui.heightFree = previous
	}
}

// flexMeasureHeight is the height measuredFlex measures flex container w at
// when offered height: +Inf when no height can change the answer.
func (ui *UI) flexMeasureHeight(w *Widget, height float64) float64 {
	if ui.heightFree == nil || !finite(height) || ui.sizingContent {
		return height
	}
	if ui.heightFreeOf(w).own {
		return math.Inf(1)
	}
	return height
}

func (ui *UI) heightFreeOf(w *Widget) heightFreeState {
	if state, ok := ui.heightFree[w]; ok {
		return state
	}
	// A cycle (never in a valid tree) answers no while it is being decided.
	ui.heightFree[w] = heightFreeState{}
	s := flexStyle(w)
	own := true
	switch { // in naturalSize's order: a measure hook answers before the flex engine
	case w.component != nil && w.component.measure != nil:
		own = false
	case w.Grid != nil:
		own = false
	case isFlexContainer(w):
		own = horizontal(s.Direction) || s.Wrap == NoWrap
		for _, child := range ui.children(w.ID) {
			if !own {
				break
			}
			own = ui.heightFreeOf(child).sized
		}
	case w.Kind == ScrollAreaKind && ui.sizingContent:
		own = false
	}
	sized := own && s.AspectRatio == 0 && !percentLength(s.Height) && !percentLength(s.MinHeight) &&
		!percentLength(s.MaxHeight) && !percentLength(s.Basis)
	state := heightFreeState{sized: sized, own: own}
	ui.heightFree[w] = state
	return state
}

func percentLength(l Length) bool { return l.Unit == PercentLength }

// verifyHeightFreeMeasure panics when w measures differently at the height
// it was offered than at the unbounded height it was measured at.
func (ui *UI) verifyHeightFreeMeasure(w *Widget, width, offered, x, y float64) {
	saved, cache := ui.heightFree, ui.flexMeasureCache
	ui.heightFree, ui.flexMeasureCache = nil, make(map[flexMeasureKey]ElementSize)
	defer func() { ui.heightFree, ui.flexMeasureCache = saved, cache }()
	if bx, by := ui.intrinsicFlex(w, width, offered); bx != x || by != y {
		panic(fmt.Sprintf("height-free measurement: %s (%s) measures %v×%v unbounded but %v×%v at %v×%v", w.ID, w.Kind, x, y, bx, by, width, offered))
	}
}
