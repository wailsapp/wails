package fluidui

import (
	"image/color"
	"slices"
	"testing"
	"time"
)

// inkGPU is a recording backend that measures ink the way gpudraw does, within the clips, so
// that the repaint of a surface can be tested without a device.
type inkGPU struct {
	*recordingGPU
	boxes   []Rect
	has     []bool
	limits  []Rect
	fills   []Rect // the visible part of every fill, in drawing order
	cleared []Rect
	reads   bool
}

func newInkGPU(w, h int, scale float64) *inkGPU {
	return &inkGPU{recordingGPU: &recordingGPU{width: w, height: h, scale: scale, opacity: 1}}
}

func rectUnion(a, b Rect) Rect {
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	return Rect{x0, y0, max(a.X+a.W, b.X+b.W) - x0, max(a.Y+a.H, b.Y+b.H) - y0}
}

func rectIntersection(a, b Rect) Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return Rect{}
	}
	return Rect{x0, y0, x1 - x0, y1 - y0}
}

func (g *inkGPU) InkBegin() { g.boxes, g.has = append(g.boxes, Rect{}), append(g.has, false) }

func (g *inkGPU) InkEnd() Rect {
	n := len(g.boxes) - 1
	box, has := g.boxes[n], g.has[n]
	g.boxes, g.has = g.boxes[:n], g.has[:n]
	if !has {
		return Rect{}
	}
	if n > 0 {
		if g.has[n-1] {
			g.boxes[n-1] = rectUnion(g.boxes[n-1], box)
		} else {
			g.boxes[n-1], g.has[n-1] = box, true
		}
	}
	return box
}

func (g *inkGPU) Fill(b Rect, radius float64, c color.Color) {
	g.recordingGPU.Fill(b, radius, c)
	visible := b
	for _, clip := range g.recordingGPU.clips {
		visible = rectIntersection(visible, clip)
	}
	if visible.W <= 0 {
		return
	}
	g.fills = append(g.fills, visible)
	if n := len(g.boxes) - 1; n >= 0 {
		if g.has[n] {
			g.boxes[n] = rectUnion(g.boxes[n], visible)
		} else {
			g.boxes[n], g.has[n] = visible, true
		}
	}
}

func (g *inkGPU) Limit(b Rect, draw func()) {
	g.limits = append(g.limits, b)
	defer func() { g.limits = g.limits[:len(g.limits)-1] }()
	g.Clip(b, 0, draw)
}

func (g *inkGPU) ClearRegion(b Rect, _ color.Color) { g.cleared = append(g.cleared, b) }
func (g *inkGPU) ReadsTarget() bool                 { return g.reads }

type repaintFixture struct {
	u       *UI
	r       *Renderer
	g       *inkGPU
	painted []string
}

// newRepaintFixture lays out a header, a page (an embedded surface), a sidebar next to it, and a
// small badge over the page's right edge that is painted after it.
func newRepaintFixture(t *testing.T) *repaintFixture {
	t.Helper()
	f := &repaintFixture{u: NewUI(), g: newInkGPU(300, 200, 1)}
	var err error
	if f.r, err = newGPURenderer(300, 200, 1, NeutralLight(), f.g); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.r.Close)
	fill := func(name string, c color.Color) func(*Renderer, Rect) {
		return func(r *Renderer, b Rect) {
			f.painted = append(f.painted, name)
			r.Fill(b, 0, c)
		}
	}
	page := idNewEmbeddedSurface("page", EmbeddedSurfaceProps{
		Paint: func(r *Renderer, b Rect) { fill("page", color.NRGBA{R: 255, A: 255})(r, b) },
		Wheel: func(x, y, dx, dy float64) bool { return true },
	}).WithBounds(Rect{X: 0, Y: 30, W: 200, H: 170})
	if err := f.u.AddTree(
		idNewCustom("header", fill("header", color.NRGBA{G: 255, A: 255})).WithBounds(Rect{X: 0, Y: 0, W: 300, H: 30}),
		page,
		idNewCustom("side", fill("side", color.NRGBA{B: 255, A: 255})).WithBounds(Rect{X: 200, Y: 30, W: 100, H: 170}),
		idNewCustom("badge", fill("badge", color.NRGBA{R: 9, G: 9, B: 9, A: 255})).WithBounds(Rect{X: 190, Y: 40, W: 20, H: 20}),
	); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *repaintFixture) fullDraw() {
	f.painted, f.g.fills = nil, nil
	f.u.Draw(f.r)
}

func TestDrawSurfaceRepaintsOnlyWhatReachesTheSurface(t *testing.T) {
	f := newRepaintFixture(t)
	f.u.TrackInk(true)
	f.fullDraw()
	if !slices.Equal(f.painted, []string{"header", "page", "side", "badge"}) {
		t.Fatalf("full draw painted %v", f.painted)
	}
	if why := f.u.SurfaceBlocker(f.r, "page"); why != "" {
		t.Fatalf("a measured, idle interface should allow a repaint: %s", why)
	}
	f.painted, f.g.fills = nil, nil
	if !f.u.DrawSurface(f.r, "page") {
		t.Fatal("DrawSurface refused")
	}
	// the sidebar touches the page without overlapping it and the header lies above: neither is
	// drawn; the badge reaches over the page's edge and is drawn after it
	if !slices.Equal(f.painted, []string{"page", "badge"}) {
		t.Fatalf("repaint drew %v, want the page and the badge over it", f.painted)
	}
	region := Rect{X: 0, Y: 30, W: 200, H: 170}
	if len(f.g.cleared) != 1 || f.g.cleared[0] != region {
		t.Fatalf("cleared %v, want the page's rectangle %v", f.g.cleared, region)
	}
	for _, fill := range f.g.fills {
		if rectIntersection(fill, region) != fill {
			t.Fatalf("a fill escaped the region: %v", fill)
		}
	}
	if len(f.g.fills) != 2 || f.g.fills[1] != (Rect{X: 190, Y: 40, W: 10, H: 20}) {
		t.Fatalf("the badge was not drawn clipped to the region: %v", f.g.fills)
	}
}

func TestDrawSurfaceRegionGrowsToWholePixels(t *testing.T) {
	g := newInkGPU(300, 200, 2)
	r, err := newGPURenderer(300, 200, 2, NeutralLight(), g)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	u := NewUI()
	u.TrackInk(true)
	page := idNewEmbeddedSurface("page", EmbeddedSurfaceProps{Paint: func(r *Renderer, b Rect) { r.Fill(b, 0, color.NRGBA{A: 255}) }}).
		WithBounds(Rect{X: 10.2, Y: 20.3, W: 40.4, H: 30.1})
	if err := u.AddTree(page); err != nil {
		t.Fatal(err)
	}
	u.Draw(r)
	got := u.SurfaceRegion(r, "page")
	// at scale 2 a pixel is half a unit: 10.2*2 = 20.4 floors to 20 (10), 50.6*2 = 101.2 ceils to 102 (51)
	if want := (Rect{X: 10, Y: 20, W: 41, H: 30.5}); got != want {
		t.Fatalf("region %v, want %v", got, want)
	}
}

func TestSurfaceBlockerNamesWhatStopsARepaint(t *testing.T) {
	f := newRepaintFixture(t)
	if why := f.u.SurfaceBlocker(f.r, "page"); why == "" {
		t.Fatal("nothing was drawn yet")
	}
	f.u.Draw(f.r) // (ink is not tracked)
	if why := f.u.SurfaceBlocker(f.r, "page"); why == "" {
		t.Fatal("a draw that measured no ink allowed a repaint")
	}
	f.u.TrackInk(true)
	f.fullDraw()
	if why := f.u.SurfaceBlocker(f.r, "header"); why == "" {
		t.Fatal("a widget that is no surface allowed a repaint")
	}
	cases := []struct {
		name   string
		break_ func()
		fix    func()
	}{
		{"hidden", func() { f.u.byID["page"].Hidden = true }, func() { f.u.byID["page"].Hidden = false }},
		{"moved", func() { f.u.byID["page"].Bounds.X++ }, func() { f.u.byID["page"].Bounds.X-- }},
		{"a draw read the target", func() { f.u.repaint.reads = true }, func() { f.u.repaint.reads = false }},
		{"overlay", func() { f.u.repaint.above = true }, func() { f.u.repaint.above = false }},
	}
	for _, c := range cases {
		c.break_()
		if why := f.u.SurfaceBlocker(f.r, "page"); why == "" {
			t.Errorf("%s: a repaint was allowed", c.name)
		}
		if f.u.DrawSurface(f.r, "page") {
			t.Errorf("%s: DrawSurface drew", c.name)
		}
		c.fix()
		if why := f.u.SurfaceBlocker(f.r, "page"); why != "" {
			t.Errorf("%s: still blocked after the fix: %s", c.name, why)
		}
	}
	other, err := newGPURenderer(300, 200, 2, NeutralLight(), newInkGPU(300, 200, 2))
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if why := f.u.SurfaceBlocker(other, "page"); why == "" {
		t.Error("another scale: a repaint was allowed")
	}
	// the next full draw starts over: while it is under way nothing may be repainted
	f.g.reads = true
	f.fullDraw()
	if why := f.u.SurfaceBlocker(f.r, "page"); why == "" {
		t.Error("a full draw whose backend read its target allowed a repaint")
	}
	// a backend that cannot measure
	plain, err := newGPURenderer(300, 200, 1, NeutralLight(), &recordingGPU{width: 300, height: 200, scale: 1, opacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	if why := f.u.SurfaceBlocker(plain, "page"); why == "" {
		t.Error("a backend without ink allowed a repaint")
	}
}

func TestWheelOverASurfaceIsSurfaceInput(t *testing.T) {
	f := newRepaintFixture(t)
	f.u.Wheel(50, 100, 0, 30) // over the page
	if !f.u.TakeSurfaceInput() {
		t.Fatal("a wheel the page took was not surface input")
	}
	if f.u.TakeSurfaceInput() {
		t.Fatal("surface input was not consumed")
	}
	f.u.Wheel(250, 100, 0, 30) // over the sidebar: no scroll area, nobody takes it
	if f.u.TakeSurfaceInput() {
		t.Fatal("a wheel over native widgets counted as surface input")
	}
	f.u.Wheel(50, 100, 0, 30)
	f.u.Wheel(250, 100, 0, 30)
	if f.u.TakeSurfaceInput() {
		t.Fatal("a frame with a wheel for the page and one for the interface was called surface input")
	}
}

func TestUpdateReportsASurfaceChangeApart(t *testing.T) {
	u := NewUI()
	changed := false
	page := idNewEmbeddedSurface("page", EmbeddedSurfaceProps{Update: func() bool { return changed }}).WithBounds(Rect{W: 100, H: 100})
	if err := u.AddTree(page); err != nil {
		t.Fatal(err)
	}
	if u.Update(time.Millisecond) || u.UpdateSurfaceOnly() {
		t.Fatal("nothing changed")
	}
	changed = true
	if !u.Update(2*time.Millisecond) || !u.UpdateSurfaceOnly() {
		t.Fatal("the page's change should be an update that is the surface's alone")
	}
	if err := u.AddTree(idButton("b", "b").WithBounds(Rect{X: 100, W: 50, H: 30})); err != nil {
		t.Fatal(err)
	}
	u.Update(3 * time.Millisecond)
	if !u.UpdateSurfaceOnly() {
		t.Fatal("an idle button changed the verdict")
	}
}

// The pointer, the keys and the text a surface took count as the surface's: a host that
// sees them grow knows that the interface around it did not change by them.
func TestSurfaceHitsCountWhatTheSurfaceTook(t *testing.T) {
	u := NewUI()
	var keys, texts, moves int
	page := idNewEmbeddedSurface("page", EmbeddedSurfaceProps{
		Pointer: func(e SurfacePointer) {
			if e.Phase == "move" {
				moves++
			}
		},
		Key:  func(k Key, _ Modifiers) bool { keys++; return k != KeyTab },
		Text: func(string, Modifiers) { texts++ },
	}).WithBounds(Rect{X: 0, Y: 30, W: 200, H: 100})
	button := idButton("b", "Button").WithBounds(Rect{X: 220, Y: 30, W: 60, H: 30})
	if err := u.AddTree(page, button); err != nil {
		t.Fatal(err)
	}
	hits := u.SurfaceHits()
	u.PointerMove(50, 60)
	if u.SurfaceHits() == hits || moves != 1 {
		t.Fatalf("a move over the page was not the page's (hits %d -> %d, moves %d)", hits, u.SurfaceHits(), moves)
	}
	hits = u.SurfaceHits()
	u.PointerMove(240, 40)
	if u.SurfaceHits() != hits {
		t.Fatal("a move over a button counted as the page's")
	}
	u.PointerDown(50, 60) // (focuses the page)
	u.PointerUp(50, 60)
	hits = u.SurfaceHits()
	u.KeyDown(KeyDown, false)
	if u.SurfaceHits() == hits || keys != 1 {
		t.Fatalf("a key the focused page took was not the page's (%d keys)", keys)
	}
	hits = u.SurfaceHits()
	u.TextInput("a")
	if u.SurfaceHits() == hits || texts != 1 {
		t.Fatal("text typed into the focused page was not the page's")
	}
	hits = u.SurfaceHits()
	u.KeyDown(KeyTab, false) // (the page lets Tab go: focus moves to the button)
	if u.SurfaceHits() != hits {
		t.Fatal("a key the page declined counted as the page's")
	}
	u.TextInput("b")
	if texts != 1 {
		t.Fatal("text went to the page after focus left it")
	}
}
