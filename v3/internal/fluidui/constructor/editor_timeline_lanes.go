//go:build !production

package constructor

import (
	"image/color"
	"math"
	"slices"
	"sort"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The lanes, one row per source of records.
const (
	laneEvents = iota
	laneActions
	laneProperties
	laneRun
	laneCount
)

const (
	laneGutter    = 76.
	laneRuler     = 20.
	laneMaxHeight = 44.
	laneMinSpan   = int64(10 * time.Microsecond)
	laneHit       = 14. // how near a click must be to a record: the nearest one within it is taken
	laneDrag      = 3.  // how far a press moves before it pans
	laneLabelFrom = 64. // a bar this wide has room for its name
	laneLabels    = 48  // names drawn in one frame, which are the costly part
	laneMark      = 2.  // the width of a record with no duration
	laneRoomRight = 1.04
)

func laneOf(kind viewtrace.Kind) int {
	switch kind {
	case viewtrace.KindEvent, viewtrace.KindComponent:
		return laneEvents
	case viewtrace.KindAction:
		return laneActions
	case viewtrace.KindProperty, viewtrace.KindControl:
		return laneProperties
	}
	return laneRun
}

var laneNames = [laneCount]string{"Events", "Actions", "Properties", "Run"}

// timelineView is the stretch of the recording on show, in the Log's nanoseconds.
type timelineView struct {
	start, span float64
	fitted      bool // the whole recording, however long it gets
	following   bool // pinned to the newest record
}

func (v *timelineView) whole(log *viewtrace.Log) (first, last float64) {
	if log == nil || log.Len() == 0 {
		return 0, float64(time.Second)
	}
	return float64(log.Item(log.Oldest()).At), float64(log.Item(log.Newest()).At)
}

// latest is the last place a view of this span can start, with the same room to the right
// of the newest record as a view that follows it.
func (v *timelineView) latest(log *viewtrace.Log) float64 {
	first, last := v.whole(log)
	return max(first, last-v.span/laneRoomRight)
}

// reach is where the recording starts and how long a stretch this view can travel over.
func (v *timelineView) reach(log *viewtrace.Log) (first, length float64) {
	first, _ = v.whole(log)
	return first, v.latest(log) + v.span - first
}

// settle keeps the view on the recording as records arrive and leave.
func (v *timelineView) settle(log *viewtrace.Log) {
	first, last := v.whole(log)
	whole := max(last-first, float64(time.Millisecond)) * laneRoomRight
	if v.fitted || v.span <= 0 || v.span >= whole {
		v.start, v.span, v.fitted = first, whole, true
		return
	}
	if v.following {
		v.start = v.latest(log)
	}
	v.start = min(max(v.start, first), v.latest(log))
}

// zoom changes the span and keeps the time at fraction of the width where it is.
func (v *timelineView) zoom(log *viewtrace.Log, factor, fraction float64) {
	v.settle(log)
	at := v.start + v.span*fraction
	v.span = max(v.span*factor, float64(laneMinSpan))
	v.start = at - v.span*fraction
	v.fitted, v.following = false, false
	v.settle(log)
	v.notePinned(log)
}

func (v *timelineView) pan(log *viewtrace.Log, nanoseconds float64) {
	v.settle(log)
	v.moveTo(log, v.start+nanoseconds)
}

// moveTo puts the left edge of the view at a time, as near as the recording allows.
func (v *timelineView) moveTo(log *viewtrace.Log, start float64) {
	v.settle(log)
	if v.fitted {
		return
	}
	v.start = start
	v.following = false
	v.settle(log)
	v.notePinned(log)
}

// atStart and atEnd report a settled view against the ends of the recording.
func (v *timelineView) atStart(log *viewtrace.Log) bool {
	first, _ := v.reach(log)
	return v.start <= first
}

func (v *timelineView) atEnd(log *viewtrace.Log) bool {
	return v.start >= v.latest(log)
}

// notePinned follows the newest record from the very end only: a view that merely has it
// in sight must be free to move away from it a few points at a time.
func (v *timelineView) notePinned(log *viewtrace.Log) {
	v.following = !v.fitted && v.atEnd(log)
}

// reveal brings a time into view, if it is not there.
func (v *timelineView) reveal(at int64, log *viewtrace.Log) {
	v.settle(log)
	time := float64(at)
	if time < v.start || time > v.start+v.span {
		v.start = time - v.span/2
		v.following = false
		v.settle(log)
	}
}

// timelineElement is the lanes: a custom paint through the public element API, which
// a person could write. It draws what the view reaches, and no more of that than a
// pixel column can show, so its cost follows the panel's width and not the recording.
type timelineElement struct {
	e             *Editor
	size          fluidui.ElementSize
	pressed       bool
	scrubbing     bool
	moved         bool
	pressX, lastX float64
	hover         uint64 // the record a click would choose, drawn ringed
}

func (l *timelineElement) Measure(fluidui.ElementConstraints) fluidui.ElementSize { return l.size }

func (l *timelineElement) Layout(size fluidui.ElementSize) { l.size = size }

func (l *timelineElement) plot() fluidui.Rect {
	return fluidui.Rect{X: laneGutter, Y: laneRuler, W: max(1, l.size.Width-laneGutter), H: max(1, l.size.Height-laneRuler)}
}

func (l *timelineElement) rowHeight() float64 {
	return min(laneMaxHeight, l.plot().H/laneCount)
}

// x is where a time falls, from the plot's left edge.
func (l *timelineElement) x(view *timelineView, at float64) float64 {
	return (at - view.start) / view.span * l.plot().W
}

func (l *timelineElement) Paint(r *fluidui.Renderer, context fluidui.CustomPaintContext) {
	t := &l.e.timeline
	theme := l.e.Theme
	b := context.Bounds
	r.Fill(b, theme.Corner(fluidui.RadiusMD), theme.Muted)
	view := t.view // Paint must not change state, and settling is only arithmetic.
	view.settle(t.log)
	plot := fluidui.Rect{X: b.X + laneGutter, Y: b.Y + laneRuler, W: l.plot().W, H: l.plot().H}
	row := l.rowHeight()
	for lane := range laneCount {
		y := plot.Y + float64(lane)*row
		r.Fill(fluidui.Rect{X: b.X, Y: y, W: b.W, H: 1}, 0, theme.Border)
		r.Text(fluidui.Rect{X: b.X + 8, Y: y + row/2 - 8, W: laneGutter - 10, H: 16}, laneNames[lane], 11, 500, theme.MutedForeground, false)
	}
	r.Fill(fluidui.Rect{X: plot.X - 1, Y: b.Y, W: 1, H: b.H}, 0, theme.Border)
	l.paintRuler(r, b, plot, &view)
	if t.log == nil || t.log.Len() == 0 {
		r.Text(fluidui.Rect{X: plot.X + 12, Y: plot.Y + 8, W: plot.W - 24, H: 18}, "Press Run to record this app, or open a saved trace.", 12, 400, theme.MutedForeground, false)
	} else {
		r.Clip(fluidui.Rect{X: plot.X, Y: b.Y, W: plot.W, H: b.H}, 0, func() {
			labels := laneLabels
			for lane := range laneCount {
				l.paintLane(r, plot, &view, lane, plot.Y+float64(lane)*row, row, &labels)
			}
			if item := t.log.Item(t.selected); item != nil {
				x := plot.X + l.x(&view, float64(item.At))
				r.Fill(fluidui.Rect{X: x - .75, Y: b.Y, W: 1.5, H: b.H}, 0, theme.Ring)
			}
			if item := t.log.Item(l.hover); item != nil && l.hover != t.selected {
				from, to := l.span(&view, item)
				y := plot.Y + float64(laneOf(item.Kind))*row
				mark := fluidui.Rect{X: plot.X + from, Y: y + row*.2, W: max(to-from, laneMark), H: row * .6}
				r.Border(mark.Inset(-3), 3, 1.5, theme.Ring)
			}
		})
	}
	if context.State.Focused {
		r.Border(b, theme.Corner(fluidui.RadiusMD), 1, theme.Ring)
	}
}

func (l *timelineElement) paintRuler(r *fluidui.Renderer, b, plot fluidui.Rect, view *timelineView) {
	theme := l.e.Theme
	step := rulerStep(view.span / plot.W * 80)
	first := math.Ceil(view.start/step) * step
	for at := first; at < view.start+view.span; at += step {
		x := plot.X + l.x(view, at)
		r.Fill(fluidui.Rect{X: x, Y: b.Y + laneRuler - 5, W: 1, H: 5}, 0, theme.Border)
		r.Text(fluidui.Rect{X: x + 3, Y: b.Y + 3, W: 76, H: 14}, timelineDuration(int64(at)), 10, 400, theme.MutedForeground, false)
	}
}

// rulerStep is the smallest of 1, 2 or 5 times a power of ten that is at least want.
func rulerStep(want float64) float64 {
	power := math.Pow(10, math.Floor(math.Log10(max(want, 1))))
	for _, multiple := range []float64{1, 2, 5, 10} {
		if multiple*power >= want {
			return multiple * power
		}
	}
	return 10 * power
}

// paintLane draws one row. Everything in a pixel column is one mark, and marks that
// touch are one fill, so a full buffer costs a few fills and not ten thousand.
func (l *timelineElement) paintLane(r *fluidui.Renderer, plot fluidui.Rect, view *timelineView, lane int, y, row float64, labels *int) {
	t := &l.e.timeline
	theme := l.e.Theme
	positions := t.lanes[lane]
	from := 0
	if lane != laneActions { // A bar can start before the view and reach into it.
		from = sort.Search(len(positions), func(i int) bool { return float64(t.log.Item(positions[i]).At) >= view.start })
	}
	end := view.start + view.span
	column, failed := math.MinInt, false
	top, height := y+row*.2, row*.6
	var run fluidui.Rect
	var runInk color.NRGBA
	tagged := math.Inf(-1) // where the last "run N" label ended
	flush := func() {
		if run.W > 0 {
			r.Fill(run, min(2, run.W/2), runInk)
			run.W = 0
		}
	}
	for _, pos := range positions[from:] {
		item := t.log.Item(pos)
		at := float64(item.At)
		if at > end {
			break
		}
		x := l.x(view, at)
		finish := at
		running := false
		if item.Kind == viewtrace.KindAction && item.Phase == viewtrace.PhaseStart {
			if close := t.log.Item(item.End); close != nil {
				finish = float64(close.At)
			} else {
				finish, running = float64(t.log.Item(t.log.Newest()).At), true
			}
		}
		if finish < view.start {
			continue
		}
		wide := l.x(view, finish) - x
		broke := t.failed(item)
		here := int(x)
		if here == column && wide < 2 && (failed || !broke) {
			continue
		}
		column, failed = here, broke
		ink := kindInk(theme, item.Kind)
		if broke {
			ink = theme.Destructive
		}
		mark := fluidui.Rect{X: plot.X + x, Y: top, W: max(wide, laneMark), H: height}
		switch {
		case running:
			flush()
			r.Border(mark, 2, 1, ink)
		case run.W > 0 && ink == runInk && mark.X <= run.X+run.W+1:
			run.W = max(run.W, mark.X+mark.W-run.X)
		default:
			flush()
			run, runInk = mark, ink
		}
		if *labels > 0 && min(wide, x+wide) >= laneLabelFrom {
			*labels--
			flush()
			// A bar reaching in from the left keeps its name in view.
			left := max(mark.X, plot.X)
			room := mark.X + wide - left
			label := theme.PrimaryForeground
			if broke {
				label = theme.DestructiveForeground
			}
			r.Text(fluidui.Rect{X: left + 5, Y: top + height/2 - 7, W: room - 8, H: 14}, clipped(item.Name, room-10), 10, 500, label, false)
		}
		if item.Kind == viewtrace.KindSession {
			r.Fill(fluidui.Rect{X: plot.X + x, Y: plot.Y, W: 1, H: plot.H}, 0, ink)
			// Runs close together would draw their labels over each other: the earlier keeps its name.
			if tag := "run " + strconv.Itoa(item.Run); x+4 >= tagged {
				r.Text(fluidui.Rect{X: plot.X + x + 4, Y: y + 2, W: 60, H: 14}, tag, 10, 500, theme.MutedForeground, false)
				tagged = x + 4 + float64(len(tag))*6 + 4
			}
		}
		if item.Kind == viewtrace.KindDropped {
			r.Fill(fluidui.Rect{X: plot.X + x, Y: plot.Y, W: 1, H: plot.H}, 0, theme.Destructive)
		}
	}
	flush()
}

// failed reports an action that ended badly, or a dropped or refused record.
func (t *timeline) failed(item *viewtrace.Item) bool {
	if end := t.timelineEnd(item); end != nil {
		return end.Error != "" || end.Panic != ""
	}
	return item.Error != "" || item.Panic != "" || item.Kind == viewtrace.KindDropped || item.Phase == viewtrace.PhaseRefused
}

// clipped shortens a label to about the width it has, to save measuring it.
func clipped(text string, width float64) string {
	const glyph = 5.6
	limit := int(width / glyph)
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	if limit < 2 {
		return ""
	}
	return string(runes[:limit-1]) + "…"
}

func (l *timelineElement) HandleEvent(context fluidui.CustomElementContext, event fluidui.CustomElementEvent) bool {
	t := &l.e.timeline
	switch event.Kind {
	case fluidui.CustomWheel:
		fraction := (event.Pointer.X - laneGutter) / l.plot().W
		if event.DeltaX != 0 && math.Abs(event.DeltaX) > math.Abs(event.DeltaY) {
			t.view.pan(t.log, event.DeltaX/l.plot().W*max(t.view.span, 1))
		} else {
			t.view.zoom(t.log, math.Pow(1.0025, event.DeltaY), min(max(fraction, 0), 1))
		}
		t.stale = true
		context.Invalidate()
		return true
	case fluidui.CustomKeyDown:
		return l.key(context, event.Key)
	case fluidui.CustomPointer:
		l.pointer(context, event.Pointer)
	case fluidui.CustomPointerLeave:
		l.hoverOver(context, 0)
	}
	return false
}

func (l *timelineElement) pointer(context fluidui.CustomElementContext, pointer fluidui.PointerEvent) {
	t := &l.e.timeline
	switch pointer.Phase {
	case fluidui.PointerPress:
		context.Focus()
		l.pressed, l.moved, l.pressX, l.lastX = true, false, pointer.X, pointer.X
		l.scrubbing = pointer.Y < laneRuler
		if l.scrubbing {
			l.scrub(pointer.X)
		}
	case fluidui.PointerMove:
		if !l.pressed {
			l.hoverOver(context, l.recordAt(pointer.X, pointer.Y))
			return
		}
		if l.scrubbing {
			l.scrub(pointer.X)
			return
		}
		if !l.moved && math.Abs(pointer.X-l.pressX) < laneDrag {
			return
		}
		l.moved = true
		t.view.pan(t.log, (l.lastX-pointer.X)/l.plot().W*t.view.span)
		l.lastX = pointer.X
		t.stale = true
	case fluidui.PointerRelease:
		if l.pressed && !l.scrubbing && !l.moved {
			if pos := l.recordAt(pointer.X, pointer.Y); pos != 0 {
				l.e.timeline.selectRecord(pos)
			}
		}
		l.pressed = false
	case fluidui.PointerCancel:
		l.pressed = false
	}
	context.Invalidate()
}

// hoverOver rings the record a click would choose, so a mark a pixel wide can be aimed
// at from beside it.
func (l *timelineElement) hoverOver(context fluidui.CustomElementContext, pos uint64) {
	if pos != l.hover {
		l.hover = pos
		context.Invalidate()
	}
}

// span is where a record is drawn across the plot: an action that has started runs
// to its end, or to the newest record while it is running.
func (l *timelineElement) span(view *timelineView, item *viewtrace.Item) (float64, float64) {
	t := &l.e.timeline
	from := l.x(view, float64(item.At))
	to := from
	if item.Kind == viewtrace.KindAction && item.Phase == viewtrace.PhaseStart {
		if close := t.log.Item(item.End); close != nil {
			to = l.x(view, float64(close.At))
		} else {
			to = l.x(view, float64(t.log.Item(t.log.Newest()).At))
		}
	}
	return from, to
}

// recordAt finds the record drawn under a point, or the nearest one beside it within
// laneHit, in the row it is in.
func (l *timelineElement) recordAt(x, y float64) uint64 {
	t := &l.e.timeline
	if t.log == nil || x < laneGutter {
		return 0
	}
	t.view.settle(t.log)
	lane := int((y - laneRuler) / l.rowHeight())
	if lane < 0 || lane >= laneCount {
		return 0
	}
	x -= laneGutter
	best, nearest := uint64(0), laneHit
	for _, pos := range t.lanes[lane] {
		from, to := l.span(&t.view, t.log.Item(pos))
		distance := max(from-x, x-to, 0)
		if distance < nearest || distance == 0 {
			best, nearest = pos, distance
		}
	}
	return best
}

// scrub selects the last record shown at or before a point of the ruler.
func (l *timelineElement) scrub(x float64) {
	t := &l.e.timeline
	if t.log == nil {
		return
	}
	t.view.settle(t.log)
	at := t.view.start + (x-laneGutter)/l.plot().W*t.view.span
	best := uint64(0)
	for _, lane := range t.lanes {
		after := sort.Search(len(lane), func(i int) bool { return float64(t.log.Item(lane[i]).At) > at })
		if after > 0 {
			best = max(best, lane[after-1])
		}
	}
	if best != 0 {
		l.e.timeline.selectRecord(best)
	}
}

// neighbour is the record shown next after or before pos, across every lane.
func (t *timeline) neighbour(pos uint64, forward bool) uint64 {
	best := uint64(0)
	for _, lane := range t.lanes {
		at, found := slices.BinarySearch(lane, pos)
		switch {
		case forward && found && at+1 < len(lane):
			at++
		case forward && found:
			continue
		case !forward:
			at--
		}
		if at < 0 || at >= len(lane) {
			continue
		}
		if best == 0 || forward && lane[at] < best || !forward && lane[at] > best {
			best = lane[at]
		}
	}
	return best
}

func (l *timelineElement) key(context fluidui.CustomElementContext, key fluidui.Key) bool {
	t := &l.e.timeline
	switch key {
	case fluidui.KeyLeft, fluidui.KeyRight:
		from := t.selected
		if from == 0 {
			from = t.seen + 1
		}
		if pos := t.neighbour(from, key == fluidui.KeyRight); pos != 0 {
			l.e.timeline.selectRecord(pos)
		}
	case fluidui.KeyHome:
		if pos := t.neighbour(0, true); pos != 0 {
			l.e.timeline.selectRecord(pos)
		}
	case fluidui.KeyEnd:
		if pos := t.neighbour(t.seen+1, false); pos != 0 {
			l.e.timeline.selectRecord(pos)
		}
	case fluidui.KeyPageUp:
		l.e.timeline.pan(-timelinePageShare)
	case fluidui.KeyPageDown:
		l.e.timeline.pan(timelinePageShare)
	case fluidui.KeyMinus, fluidui.KeyNumpadSubtract:
		l.e.timeline.zoom(timelineZoomStep)
	case fluidui.KeyEqual, fluidui.KeyNumpadAdd:
		l.e.timeline.zoom(1 / timelineZoomStep)
	default:
		return false
	}
	context.Invalidate()
	return true
}

// lastClick is the Pos of the latest click the running app recorded on a control, or on
// any control for "", and 0 for none.
func (t *timeline) lastClick(node string) uint64 {
	log := t.live
	if log == nil || log.Len() == 0 {
		return 0
	}
	for pos := log.Newest(); pos >= log.Oldest() && pos > 0; pos-- {
		item := log.Item(pos)
		if item != nil && item.Kind == viewtrace.KindEvent && item.Event == "click" && (node == "" || item.Node == node) {
			return pos
		}
	}
	return 0
}

// mark is where a record is drawn in the lanes, on the screen, if it is in view.
func (t *timeline) mark(pos uint64) (fluidui.Rect, bool) {
	e := t.e
	b, ok := e.UI.Bounds(timelineLanes)
	if !ok || t.log == nil || t.element == nil {
		return fluidui.Rect{}, false
	}
	item := t.log.Item(pos)
	if item == nil {
		return fluidui.Rect{}, false
	}
	l := t.element
	view := t.view
	view.settle(t.log)
	plot, row := l.plot(), l.rowHeight()
	x := l.x(&view, float64(item.At))
	if x < 0 || x > plot.W {
		return fluidui.Rect{}, false
	}
	y := b.Y + plot.Y + float64(laneOf(item.Kind))*row
	return fluidui.Rect{X: b.X + plot.X + x - 6, Y: y + row*.1, W: 12, H: row * .8}, true
}
