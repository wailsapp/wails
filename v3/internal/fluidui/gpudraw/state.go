package gpudraw

import (
	"image"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (b *Backend) Clip(bounds fluidui.Rect, radius float64, draw func()) {
	if b.recording() {
		b.recOpen(&Entry{Op: OpClip, r: bounds, f: [4]float64{radius}})
		defer b.recClose()
	}
	b.withClip(clip{box: bounds, radius: radius}, draw)
}

func (b *Backend) Outside(bounds fluidui.Rect, radius float64, draw func()) {
	if b.recording() {
		b.recOpen(&Entry{Op: OpOutside, r: bounds, f: [4]float64{radius}})
		defer b.recClose()
	}
	b.withClip(clip{box: bounds, radius: radius, outside: true}, draw)
}

func (b *Backend) ClipTransformed(bounds fluidui.Rect, radius float64, m [6]float64, draw func()) {
	if b.recording() {
		b.recOpen(&Entry{Op: OpClipTransformed, r: bounds, f: [4]float64{radius}, x: m})
		defer b.recClose()
	}
	for _, value := range m {
		if !finite(value) {
			return
		}
	}
	det := m[0]*m[3] - m[1]*m[2]
	if !finite(det) || math.Abs(det) < 1e-12 {
		return
	}
	inverse := [6]float64{m[3] / det, -m[1] / det, -m[2] / det, m[0] / det,
		(m[2]*m[5] - m[3]*m[4]) / det, (m[1]*m[4] - m[0]*m[5]) / det}
	b.withClip(clip{box: bounds, radius: radius, inverse: inverse}, draw)
}

func (b *Backend) ClipProjected(bounds fluidui.Rect, radius float64, m fluidui.ProjectiveMatrix, draw func()) {
	if b.recording() {
		b.recOpen(&Entry{Op: OpClipTransformed, r: bounds, f: [4]float64{radius}, x: m})
		defer b.recClose()
	}
	inverse, ok := m.Inverse()
	if !ok {
		return
	}
	b.withClip(clip{box: bounds, radius: radius, projectiveInverse: inverse}, draw)
}

func (b *Backend) withClip(c clip, draw func()) {
	if b.closed || draw == nil {
		return
	}
	if !validRect(c.box) {
		if c.outside {
			draw()
		}
		return
	}
	if len(b.clips) >= maxClips {
		panic("gpudraw: rounded clip nesting exceeds 16")
	}
	b.Flush()
	c.box = b.physical(c.box)
	if !finite(c.radius) {
		c.radius = 0
	}
	c.radius = math.Max(0, math.Min(c.radius*b.scale, math.Min(c.box.W, c.box.H)/2))
	b.clips = append(b.clips, c)
	defer func() { b.Flush(); b.clips = b.clips[:len(b.clips)-1] }()
	draw()
}

// clipsRect rejects geometry only when an ordinary inside clip cannot cover it.
// Keep the shader's antialiasing fringe and float32 rounding; transformed and
// outside clips need their shader evaluation. Callers still measure raw ink so
// a retained recording can reveal the geometry after scrolling.
func (b *Backend) clipsRect(x0, y0, x1, y1 float64) bool {
	for _, c := range b.clips {
		if c.outside || c.inverse != ([6]float64{}) || c.projectiveInverse != (fluidui.ProjectiveMatrix{}) {
			continue
		}
		pad := 1 + 1e-6*max(math.Abs(c.box.X), math.Abs(c.box.Y), c.box.W, c.box.H)
		if x1 < c.box.X-pad || y1 < c.box.Y-pad || x0 > c.box.X+c.box.W+pad || y0 > c.box.Y+c.box.H+pad {
			return true
		}
	}
	return false
}

// Limit is Clip that portals do not escape: what is drawn inside it, however it is clipped
// or escapes clipping, stays within bounds.
func (b *Backend) Limit(bounds fluidui.Rect, draw func()) {
	if b.closed || draw == nil || !validRect(bounds) {
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpLimit, r: bounds})
		defer b.recClose()
	}
	b.withClip(clip{box: bounds}, func() {
		previous := b.limit
		limit := b.clips[len(b.clips)-1]
		b.limit = &limit
		defer func() { b.limit = previous }()
		draw()
	})
}

// Portal temporarily escapes ancestor clipping, as native overlay menus do.
func (b *Backend) Portal(draw func()) {
	if b.closed || draw == nil {
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpPortal})
		defer b.recClose()
	}
	b.Flush()
	previous := b.clips
	b.clips = nil
	if b.limit != nil {
		b.clips = []clip{*b.limit}
	}
	b.portalDepth++
	defer func() { b.Flush(); b.clips = previous; b.portalDepth-- }()
	draw()
}

// Opacity composites a group once, preserving overlapping child alpha. The
// temporary GPU targets are reused at each nesting depth, never read back.
func (b *Backend) Opacity(alpha float64, draw func()) {
	if b.closed || draw == nil || alpha <= 0 {
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpOpacity, f: [4]float64{alpha}})
		defer b.recClose()
	}
	if math.IsNaN(alpha) || alpha >= 1 {
		draw()
		return
	}
	area := b.visibleArea()
	b.compose(fluidui.Rect{X: float64(area.Min.X) / b.scale, Y: float64(area.Min.Y) / b.scale, W: float64(area.Dx()) / b.scale, H: float64(area.Dy()) / b.scale},
		fluidui.Composition{Opacity: alpha}, draw)
}

// visibleArea is the part of the window, in its pixels, that what is drawn now can show
// in: the destination, within the clips. A group that only fades holds no more than this.
// One the size of the window is cleared and blended whole, however little is in it, and
// interfaces fade icons, rows and strips of a picture a pixel wide.
func (b *Backend) visibleArea() image.Rectangle {
	area := b.destination.Bounds().Add(b.origin)
	for _, c := range b.clips {
		if c.outside || c.inverse != ([6]float64{}) || c.projectiveInverse != (fluidui.ProjectiveMatrix{}) {
			continue
		}
		// A pixel more, for the soft edge of the clip.
		area = area.Intersect(image.Rect(int(math.Floor(c.box.X))-1, int(math.Floor(c.box.Y))-1, int(math.Ceil(c.box.X+c.box.W))+1, int(math.Ceil(c.box.Y+c.box.H))+1))
	}
	if area.Empty() { // Nothing will show, and what is drawn is still recorded.
		at := b.destination.Bounds().Min.Add(b.origin)
		return image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))}
	}
	return area
}
