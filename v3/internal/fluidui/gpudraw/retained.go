package gpudraw

import (
	"fmt"
	"image"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"

	"github.com/wailsapp/wails/v3/internal/fluidui/internal/damage"
)

// Retained frames: drawing only what changed.
//
// A frame drawn between BeginFrame and EndFrame is recorded, and compared with the frame
// before it, whose picture the target still holds: only the rectangles where the two differ
// are drawn again (ReplayRegions), with every call that reaches them, as the whole frame would
// draw them. A frame that changes much of the picture is drawn whole.
//
// Recording a frame dry and replaying all of it costs more than drawing it, so a frame after
// one that was drawn whole is drawn as it is recorded, which costs little more than drawing:
// it is expected to be whole too (a resize, a theme change, an animation of everything).
//
// The picture is the frame's only while nothing else draws on the target: a draw outside
// BeginFrame and EndFrame, a Resize or Invalidate makes the next frame whole.

// FrameReport says how EndFrame drew a frame.
type FrameReport struct {
	Whole bool // all of it was drawn
	// Regions are the rectangles of the target that changed (physical pixels), drawn again or
	// moved there by a scroll, when not Whole; none when nothing changed. A copy of the target
	// that takes only these is the frame.
	Regions []image.Rectangle
	Pixels  int    // the pixels drawn
	Why     string // why a frame was whole
	Entries int    // the calls the frame recorded
	Moved   int    // the scroll areas whose pixels were moved instead of drawn
	Copied  int    // the entries copied from the frame before instead of drawn (reuse.go)
	// Redraw: the frame was drawn on directly (Image) while it was recorded without drawing:
	// what is on the target is not the frame, and the frame is to be drawn again.
	Redraw bool
}

type retainedFrames struct {
	prev, cur           Recording
	prevItems, curItems []damage.Item
	valid               bool   // prev is what the target shows
	gen                 uint64 // b.gen when it was drawn
	size                image.Point
	drawing             bool // the frame being recorded is drawn as it is (it is expected to be whole)
	expectWhole         bool
	plan                damage.Plan
	regions             []image.Rectangle
	open                bool
	direct              bool // the target was drawn on directly during a frame: frames are no longer retained
	off                 bool
	planPrev, planCur   []damage.Item // the items as the plan compares them (planScrolls changes them)
	moves               []scrollMove
	copied              int        // entries copied this frame
	scratch             *gpu.Image // for moving pixels
}

// BeginFrame starts a retained frame: the calls up to EndFrame are recorded, and drawn by
// EndFrame where they change the picture.
func (b *Backend) BeginFrame() {
	f := &b.frames
	if b.closed || b.Recording() || f.off {
		return
	}
	if f.valid && (f.gen != b.gen || f.size != image.Pt(b.width, b.height)) {
		f.valid = false
	}
	f.drawing = !f.valid || f.expectWhole
	f.open = true
	for i := range b.groupScopes {
		b.groupScopes[i].peak = image.Point{}
	}
	f.copied = 0
	b.Record(&f.cur, !f.drawing)
}

// EndFrame ends the frame BeginFrame started and draws it: the regions where it differs from
// the frame before, or all of it.
func (b *Backend) EndFrame() FrameReport {
	f := &b.frames
	if f.off {
		return FrameReport{Whole: true, Why: "the target is drawn on directly", Pixels: b.width * b.height}
	}
	if !f.open {
		return FrameReport{}
	}
	f.open = false
	b.StopRecording()
	if f.direct { // (what was drawn directly is not in the recording: no frame can be replayed)
		f.off, f.valid = true, false
		return FrameReport{Whole: true, Why: "the target is drawn on directly", Pixels: b.width * b.height, Redraw: !f.drawing, Entries: len(f.cur.Entries)}
	}
	f.curItems = f.cur.Items(f.curItems)
	report := FrameReport{Entries: len(f.cur.Entries), Copied: f.copied}
	whole := func(why string) {
		report.Whole, report.Why, report.Pixels = true, why, b.width*b.height
	}
	expectWhole := false
	switch {
	case f.drawing && !f.valid:
		whole("no picture to draw on")
	case f.drawing:
		whole("the frame before was whole")
		// (drawn as it was recorded: whether the next one may be drawn in part is what the
		// damage would have been)
		_, partial := b.planFrame(false)
		expectWhole = !partial
	default:
		regions, ok := b.planFrame(true)
		report.Moved = len(f.moves)
		if !ok {
			b.Replay(&f.cur)
			whole(f.plan.Why)
			expectWhole = true
			break
		}
		b.ReplayRegions(&f.cur, f.curItems, regions)
		f.regions = f.regions[:0]
		for _, r := range regions {
			area := image.Rect(r.X0, r.Y0, r.X1, r.Y1)
			f.regions = append(f.regions, area)
			report.Pixels += area.Dx() * area.Dy()
		}
		// the pixels a scroll moved changed too: a copy of the target that takes only the
		// regions (the stage's frame) has to take them
		for _, m := range f.moves {
			if area := m.view.Add(m.delta).Intersect(m.view); !area.Empty() {
				f.regions = append(f.regions, area)
				report.Pixels += area.Dx() * area.Dy()
			}
		}
		report.Regions = f.regions
	}
	b.trimGroups()
	f.expectWhole = expectWhole
	f.prev, f.cur = f.cur, f.prev
	f.prevItems, f.curItems = f.curItems, f.prevItems
	f.valid, f.gen, f.size = true, b.gen, image.Pt(b.width, b.height)
	return report
}

// Retaining reports whether frames are retained: not after the target was drawn on directly.
func (b *Backend) Retaining() bool { return !b.closed && !b.frames.off }

// Invalidate makes the next frame whole.
func (b *Backend) Invalidate() { b.frames.valid = false }

// Retained returns the recording of the last frame EndFrame drew and its damage summary, for
// checks that draw it again; nil before the first.
func (b *Backend) Retained() (*Recording, []damage.Item) {
	if !b.frames.valid {
		return nil, nil
	}
	return &b.frames.prev, b.frames.prevItems
}

// VerifyFrame checks the picture of the last frame: it reads the target, draws the frame's
// recording again in full over it and reads it again, and reports the bytes that differ by more
// than a step of a channel (and where the first is), and how many differ by one step. The
// picture is the full drawing's afterwards, and it remains the retained frame's.
//
// A frame drawn twice alike can differ by a step at antialiased edges (Ebitengine moves images
// between its atlases, and the positions round differently): that is not a difference of what
// was drawn.
func (b *Backend) VerifyFrame() (x, y, n, steps int) {
	rec, _ := b.Retained()
	if rec == nil || b.closed {
		return -1, -1, 0, 0
	}
	b.Flush()
	size := b.target.Bounds().Size()
	before := make([]byte, 4*size.X*size.Y)
	b.target.ReadPixels(before)
	b.Replay(rec)
	b.Flush()
	after := make([]byte, len(before))
	b.target.ReadPixels(after)
	b.frames.gen = b.gen
	x, y = -1, -1
	for i := 0; i < len(before); i++ {
		switch d := int(before[i]) - int(after[i]); {
		case d == 0:
		case d == 1 || d == -1:
			steps++
		default:
			if n == 0 {
				x, y = (i/4)%size.X, (i/4)/size.X
			}
			n++
		}
	}
	return x, y, n, steps
}

// DescribeAt lists the entries of the last frame whose ink covers the pixel (x, y), for
// diagnostics: what a difference found there can come from.
func (b *Backend) DescribeAt(x, y int) string {
	rec, items := b.Retained()
	if rec == nil {
		return ""
	}
	var out strings.Builder
	for i := range rec.Entries {
		e := &rec.Entries[i]
		if e.Op == OpEnd || float32(x) < e.Ink[0] || float32(x) >= e.Ink[2] || float32(y) < e.Ink[1] || float32(y) >= e.Ink[3] {
			continue
		}
		fmt.Fprintf(&out, "\n  #%d %s ink %v item %+v", i, e.Op, e.Ink, items[i])
		if e.s != "" {
			fmt.Fprintf(&out, " %q", e.s)
		}
	}
	return out.String()
}

var opNames = [...]string{OpClear: "clear", OpClearRegion: "clear-region", OpFill: "fill", OpBorder: "border", OpShadow: "shadow", OpLine: "line",
	OpPolygon: "polygon", OpText: "text", OpTextSpans: "text-spans", OpTextEffect: "text-effect", OpBitmap: "bitmap", OpLayer: "layer", OpTexture: "texture",
	OpSurface: "surface", OpGradient: "gradient", OpIcon: "icon", OpGlass: "glass", OpParticles: "particles", OpVideo: "video",
	OpClip: "clip", OpOutside: "outside", OpClipTransformed: "clip-transformed", OpLimit: "limit", OpPortal: "portal",
	OpOpacity: "opacity", OpCompose: "compose", OpFontFamily: "font-family", OpTextDirection: "text-direction", OpItalic: "italic", OpScroll: "scroll", OpEnd: "end"}

func (o Op) String() string {
	if int(o) < len(opNames) && opNames[o] != "" {
		return opNames[o]
	}
	return fmt.Sprintf("op(%d)", uint8(o))
}

// planFrame plans the frame's damage against the last one; with move, it moves the pixels of
// the scroll areas that only scrolled (planScrolls).
func (b *Backend) planFrame(move bool) ([]damage.Rect, bool) {
	f := &b.frames
	f.plan.Reset(b.width, b.height)
	f.planPrev = append(f.planPrev[:0], f.prevItems...)
	f.planCur = append(f.planCur[:0], f.curItems...)
	b.planScrolls(&f.prev, &f.cur, f.planPrev, f.planCur, &f.plan, move)
	f.plan.Diff(f.planPrev, f.planCur)
	return f.plan.Regions()
}

// release disposes of the images the retained frames hold.
func (f *retainedFrames) release() {
	if f.scratch != nil {
		f.scratch.Dispose()
		f.scratch = nil
	}
	for _, rec := range [...]*Recording{&f.prev, &f.cur} {
		for i, c := range rec.copies {
			if i == 0 || c != rec.copies[i-1] {
				c.Dispose()
			}
		}
		rec.copies = nil
	}
	f.valid = false
}
