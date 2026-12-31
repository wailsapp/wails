//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"math"
	"testing"
	"time"
)

// TestMain verifies llvmpipe before permitting any readback.
func TestFluidUIWorkspaceGPU(t *testing.T) {
	for _, dark := range []bool{true, false} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			d, err := fluiduidemo.NewWorkspace(dark)
			if err != nil {
				t.Fatal(err)
			}
			theme := borealis.Light()
			if dark {
				theme = borealis.Dark()
			}
			b, err := New(1536, 1024, 1, "../assets/Manrope.ttf")
			if err != nil {
				t.Fatal(err)
			}
			r, err := fluidui.NewGPURenderer(uihost.Key{}, 1536, 1024, 1, theme, b)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			r.Font = "Manrope"
			d.UI.MeasureWidget = r.MeasureWidget
			for _, size := range []image.Point{{1536, 1024}, {900, 680}, {680, 420}} {
				if err = r.Resize(size.X, size.Y); err != nil {
					t.Fatal(err)
				}
				if err = d.UI.Layout(fluidui.Rect{W: float64(size.X), H: float64(size.Y)}); err != nil {
					t.Fatal(err)
				}
				var frame Recording
				paint := func() []byte {
					b.Record(&frame, false)
					r.Clear()
					d.UI.DrawPrepared(r)
					b.StopRecording()
					return textImagePixels(b.Image())
				}
				before := paint()
				if !bytes.Equal(before, paint()) {
					t.Fatal("static workspace is unstable")
				}
				saveFluidUI(t, before, size, fmt.Sprintf("workspace-%dx%d-dark-%t", size.X, size.Y, dark))
				if size.X != 1536 {
					continue
				}
				checkWorkspaceDragPixels(t, d, size, dark, theme, &frame, paint)
			}
		})
	}
}

func TestFluidUIWorkspaceMotionGPU(t *testing.T) {
	d, err := fluiduidemo.NewWorkspace(true)
	if err != nil {
		t.Fatal(err)
	}
	b, err := New(1200, 800, 1, "../assets/Manrope.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1200, 800, 1, borealis.Dark(), b)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	r.Font = "Manrope"
	d.UI.MeasureWidget = r.MeasureWidget
	viewport := fluidui.Rect{W: 1200, H: 800}
	paint := func() []byte {
		if err := d.UI.Layout(viewport); err != nil {
			t.Fatal(err)
		}
		r.Clear()
		d.UI.DrawPrepared(r)
		return textImagePixels(b.Image())
	}
	initial := paint()
	if err := d.Workspace.Dock("properties", fluidui.DockTarget{Node: "documents", Edge: fluidui.DockLeft}); err != nil {
		t.Fatal(err)
	}
	duration := d.Workspace.AnimationDuration
	late := duration * 3 / 4 // much later and the ease moves things by less than a pixel
	var moving []byte
	for _, at := range []time.Duration{0, 45 * time.Millisecond, 90 * time.Millisecond, 180 * time.Millisecond, late} {
		if !d.UI.Update(at) {
			t.Fatalf("transition stopped asking for frames at %v of %v", at, duration)
		}
		moving = paint()
		if at == 90*time.Millisecond && bytes.Equal(initial, moving) {
			t.Fatal("mid-transition frame has no movement")
		}
		saveFluidUI(t, moving, image.Pt(1200, 800), fmt.Sprintf("workspace-motion-%03d", at.Milliseconds()))
	}
	if !d.UI.Update(duration) {
		t.Fatal("the transition's last sample was not repainted")
	}
	settled := paint()
	if bytes.Equal(moving, settled) {
		t.Fatalf("transition had already finished at %v of %v", late, duration)
	}
	// Past its duration a transition is over: no more frames, and no more change.
	for _, after := range []time.Duration{time.Second / 60, 100 * time.Millisecond, time.Second} {
		if d.UI.Update(duration + after) {
			t.Fatalf("settled workspace still requested a frame %v after the transition", after)
		}
		if !bytes.Equal(settled, paint()) {
			t.Fatal("settled transition continued changing pixels")
		}
	}
}

func checkWorkspaceDragPixels(t *testing.T, d *fluiduidemo.Demo, size image.Point, dark bool, theme fluidui.Theme, frame *Recording, paint func() []byte) {
	t.Helper()
	before := paint()
	id := "fluidui-workspace::group:" + base64.RawURLEncoding.EncodeToString([]byte("inspector")) + "::tab:properties"
	tab, _ := d.UI.Bounds(id)
	x, y := tab.X+tab.W/2, tab.Y+tab.H/2
	d.UI.PointerDown(x, y)
	d.UI.PointerMove(x-310, y+120)
	if _, active := d.UI.DragState(); !active {
		t.Fatal("drag did not start")
	}
	drag := paint()
	saveFluidUI(t, drag, size, fmt.Sprintf("workspace-drag-dark-%t", dark))
	if bytes.Equal(before, drag) {
		t.Fatal("drag is invisible")
	}
	d.UI.Update(0)
	d.UI.Update(90 * time.Millisecond)
	saveFluidUI(t, paint(), size, fmt.Sprintf("workspace-live-drag-dark-%t", dark))
	if got := ringBorders(frame, theme); len(got) != 0 {
		t.Fatalf("a destination showed before the target settled: %+v", got)
	}
	// The card goes on shrinking, so comparing whole frames says nothing about the layout.
	d.UI.Update(200 * time.Millisecond)
	saveFluidUI(t, paint(), size, fmt.Sprintf("workspace-live-settled-dark-%t", dark))
	if got := ringBorders(frame, theme); len(got) != 1 {
		t.Fatalf("a settled target showed %d destinations: %+v", len(got), got)
	}
	d.UI.KeyDown(fluidui.KeyEscape, false)
	d.UI.Update(400 * time.Millisecond)
	d.UI.PointerMove(0, 0)
	if _, active := d.UI.DragState(); active {
		t.Fatal("Escape retained capture")
	}
}

func TestFluidUIWorkspaceRightEdgeOutlineGPU(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			t.Run(fmt.Sprintf("dark=%t/scale=%g", dark, scale), func(t *testing.T) {
				checkWorkspaceRightEdgeOutlinePixels(t, dark, scale)
			})
		}
	}
}

// A destination is an outline in the ring colour: faint round an empty slot, solid
// round a panel the drop would join.
func checkWorkspaceRightEdgeOutlinePixels(t *testing.T, dark bool, scale float64) {
	t.Helper()
	w := newWorkspaceDrag(t, dark, scale)
	before := w.group("workspace-group")
	x, y := before.X+before.W-20, before.Y+18
	w.pickUp("navigator-group", "navigator", x, y)
	settle, reflow := w.d.Workspace.DropSettle, w.d.Workspace.AnimationDuration

	// Passing over a target disturbs nothing.
	w.advance(settle - workspaceFrame)
	if w.group("workspace-group") != before {
		t.Fatal("the layout moved before the target settled")
	}
	if got := ringBorders(&w.frame, w.theme); len(got) != 0 {
		t.Fatalf("a destination showed before the target settled: %+v", got)
	}
	w.save(fmt.Sprintf("workspace-right-edge-dark-%t-scale-%g-settling", dark, scale), w.shot())

	// Held there, the neighbours make room around a destination that stays put.
	w.advance(settle + reflow/2)
	if w.group("workspace-group") == before {
		t.Fatal("the neighbouring panel had not started moving halfway through the reflow")
	}
	outline := w.destination(true)
	w.save(fmt.Sprintf("workspace-right-edge-dark-%t-scale-%g-moving", dark, scale), w.shot())
	w.advance(settle + reflow + 2*workspaceFrame)
	after := w.group("workspace-group")
	if after.X+after.W >= before.X+before.W {
		t.Fatal("bottom-right panel's right edge stayed anchored")
	}
	if after.X+after.W > outline.X {
		t.Fatalf("the neighboring panel overlaps the destination: panel=%+v outline=%+v", after, outline)
	}
	if got := w.destination(true); got != outline {
		t.Fatalf("the destination moved while the drag was held: %+v, then %+v", outline, got)
	}
	widget, _ := w.d.UI.Lookup(w.groupID("navigator-group"))
	if widget.Opacity == nil || *widget.Opacity != 0 {
		t.Fatal("dragged navigator painted at the outlined destination")
	}
	held := w.shot()
	w.save(fmt.Sprintf("workspace-right-edge-dark-%t-scale-%g-held", dark, scale), held)
	line, inside := w.color(held, outline.X+.5, outline.Y+outline.H/2), w.color(held, outline.X+8, outline.Y+outline.H/2)
	if colorDistance(line, inside) < 8 {
		t.Fatalf("the destination's outline did not reach the screen: line=%v inside=%v", line, inside)
	}
	w.advance(w.now + 100*time.Millisecond)
	if !bytes.Equal(held, w.shot()) {
		t.Fatal("a drag held still kept changing pixels")
	}

	w.d.UI.PointerUp(x, y)
	w.save(fmt.Sprintf("workspace-right-edge-dark-%t-scale-%g-dropped", dark, scale), w.shot())
	host, _ := w.d.UI.Bounds("fluidui-workspace")
	g, err := w.d.Workspace.Geometry(host)
	if err != nil {
		t.Fatal(err)
	}
	landed := w.group("navigator-group")
	// UI.Bounds reconstructs extents from transformed corners. Compare the
	// actual screen edges, including the border painted before release.
	if rectCorners(landed) != rectCorners(g.Nodes["navigator-group"]) {
		t.Fatalf("navigator differs from dock geometry: landed=%+v model=%+v", landed, g.Nodes["navigator-group"])
	}
	if rectCorners(landed.Inset(2)) != rectCorners(outline) {
		t.Fatalf("navigator did not land directly in its painted outline: landed=%+v outline=%+v", landed, outline)
	}

	// The card flies in over a panel that is already there, and hands over to it.
	var card fluidui.Rect
	for end := w.now + reflow + 2*workspaceFrame; w.now < end; {
		w.advance(w.now + workspaceFrame)
		if got := w.group("navigator-group"); rectCorners(got) != rectCorners(landed) {
			t.Fatalf("navigator moved away from its outline: landed=%+v now=%+v", landed, got)
		}
		if b, ok := w.card(); ok {
			card = b
		}
	}
	if math.Abs(card.X-landed.X) > 1 || math.Abs(card.Y-landed.Y) > 1 || math.Abs(card.W-landed.W) > 1 || math.Abs(card.H-landed.H) > 1 {
		t.Fatalf("the card did not arrive at the panel: card=%+v landed=%+v", card, landed)
	}
	if widget, _ = w.d.UI.Lookup(w.groupID("navigator-group")); widget.Opacity != nil {
		t.Fatalf("the panel did not take over from its card: opacity %v", *widget.Opacity)
	}
	w.checkAtRest()
}

func TestFluidUIWorkspaceAddAsTabGPU(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark=%t/scale=%g", dark, scale), func(t *testing.T) {
				checkWorkspaceAddAsTabPixels(t, dark, scale)
			})
		}
	}
}

func checkWorkspaceAddAsTabPixels(t *testing.T, dark bool, scale float64) {
	t.Helper()
	w := newWorkspaceDrag(t, dark, scale)
	untouched := w.shot()
	target, neighbor := w.group("documents"), w.group("workspace-group")
	x, y := target.X+target.W/2, target.Y+target.H/2
	w.pickUp("navigator-group", "navigator", x, y)
	settle, reflow := w.d.Workspace.DropSettle, w.d.Workspace.AnimationDuration

	w.advance(settle - workspaceFrame)
	if got := ringBorders(&w.frame, w.theme); len(got) != 0 || w.labels("Add as tab") != 0 {
		t.Fatalf("a destination showed before the target settled: %+v", got)
	}
	w.advance(settle + reflow + 2*workspaceFrame)
	if moved := w.group("workspace-group"); moved.X >= neighbor.X {
		t.Fatalf("the neighbouring panel did not take over the vacated slot: %+v, then %+v", neighbor, moved)
	}
	outline := w.destination(false)
	if rectCorners(outline) != rectCorners(target.Inset(1)) {
		t.Fatalf("the outline is not round the panel it would join: outline=%+v panel=%+v", outline, target)
	}
	if got := w.labels("Add as tab"); got != 1 {
		t.Fatalf("expected one Add as tab label, got %d", got)
	}
	held := w.shot()
	w.save(fmt.Sprintf("workspace-add-as-tab-dark-%t-scale-%g-held", dark, scale), held)
	// Left of the pointer, the card is not in the way of the panel it dims.
	px, py := target.X+target.W/8, target.Y+target.H/2
	if colorDistance(w.color(held, px, py), w.color(untouched, px, py)) < 8 {
		t.Fatal("the panel the drop would join was not dimmed")
	}

	w.d.UI.PointerUp(x, y)
	tab, _ := w.d.UI.Lookup(w.d.Workspace.PanelTabID("navigator"))
	if tab.Group != w.groupID("documents") {
		t.Fatalf("navigator landed in %q, not the panel that was outlined", tab.Group)
	}
	w.advance(w.now + reflow + 2*workspaceFrame)
	if landed := w.group("documents"); rectCorners(landed.Inset(1)) != rectCorners(outline) {
		t.Fatalf("the joined panel moved from its outline: landed=%+v outline=%+v", landed, outline)
	}
	w.checkAtRest()
}

// workspaceDrag is the demo workspace on the real renderer, with the host's clock
// and a recording of the frame last drawn.
type workspaceDrag struct {
	t       *testing.T
	d       *fluiduidemo.Demo
	b       *Backend
	r       *fluidui.Renderer
	theme   fluidui.Theme
	frame   Recording
	shadows map[fluidui.Rect]bool // the workspace's own, before any drag
	pixels  image.Point
	scale   float64
	now     time.Duration
}

const workspaceFrame = time.Second / 60

func newWorkspaceDrag(t *testing.T, dark bool, scale float64) *workspaceDrag {
	t.Helper()
	d, err := fluiduidemo.NewWorkspace(dark)
	if err != nil {
		t.Fatal(err)
	}
	pixels := image.Pt(int(1200*scale), int(800*scale))
	b, err := New(pixels.X, pixels.Y, scale, "../assets/Manrope.ttf")
	if err != nil {
		t.Fatal(err)
	}
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, pixels.X, pixels.Y, scale, theme, b)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Close() })
	r.Font = "Manrope"
	d.UI.MeasureWidget = r.MeasureWidget
	w := &workspaceDrag{t: t, d: d, b: b, r: r, theme: theme, pixels: pixels, scale: scale, shadows: map[fluidui.Rect]bool{}}
	w.draw()
	for _, entry := range w.frame.Entries {
		if entry.Op == OpShadow {
			w.shadows[entry.r] = true
		}
	}
	return w
}

func (w *workspaceDrag) draw() {
	w.t.Helper()
	if err := w.d.UI.Layout(fluidui.Rect{W: 1200, H: 800}); err != nil {
		w.t.Fatal(err)
	}
	w.b.Record(&w.frame, false)
	w.r.Clear()
	w.d.UI.DrawPrepared(w.r)
	w.b.StopRecording()
}

// shot draws the current state and reads it back.
func (w *workspaceDrag) shot() []byte {
	w.t.Helper()
	w.draw()
	return textImagePixels(w.b.Image())
}

func (w *workspaceDrag) save(name string, pixels []byte) {
	w.t.Helper()
	saveFluidUI(w.t, pixels, w.pixels, name)
}

func (w *workspaceDrag) groupID(id string) string {
	return "fluidui-workspace::group:" + base64.RawURLEncoding.EncodeToString([]byte(id))
}

func (w *workspaceDrag) group(id string) fluidui.Rect {
	b, _ := w.d.UI.Bounds(w.groupID(id))
	return b
}

// pickUp presses a tab and carries it to a point, and paints the frame that
// captures the card, without which the layout never makes room.
func (w *workspaceDrag) pickUp(group, panel string, x, y float64) {
	w.t.Helper()
	tab, _ := w.d.UI.Bounds(w.groupID(group) + "::tab:" + panel)
	w.d.UI.PointerDown(tab.X+tab.W/2, tab.Y+tab.H/2)
	w.d.UI.PointerMove(x, y)
	w.draw()
}

// advance runs frames at 60 Hz up to a time on the UI's clock. The timers of a drag
// run from the frame they are noticed on, so that a single jump would not do.
func (w *workspaceDrag) advance(to time.Duration) {
	w.t.Helper()
	for w.now < to {
		w.now = min(w.now+workspaceFrame, to)
		w.d.UI.Update(w.now)
		w.draw()
	}
}

// ringBorders are the outlines in a frame in the ring colour, at any opacity.
func ringBorders(frame *Recording, theme fluidui.Theme) []Entry {
	var found []Entry
	for _, entry := range frame.Entries {
		if entry.Op != OpBorder {
			continue
		}
		if base, _ := paintcolor.Base(entry.c); base == color.Color(theme.Ring) {
			found = append(found, entry)
		}
	}
	return found
}

// destination is the one outline a drag shows, faint or solid.
func (w *workspaceDrag) destination(faint bool) fluidui.Rect {
	w.t.Helper()
	found := ringBorders(&w.frame, w.theme)
	if len(found) != 1 {
		w.t.Fatalf("expected one painted destination outline, got %d: %+v", len(found), found)
	}
	if _, opacity := paintcolor.Base(found[0].c); (opacity < 1) != faint || found[0].r.W <= 0 || found[0].r.H <= 0 {
		w.t.Fatalf("unexpected destination outline: %+v", found[0])
	}
	return found[0].r
}

func (w *workspaceDrag) labels(text string) int {
	count := 0
	for _, entry := range w.frame.Entries {
		if entry.Op == OpText && entry.s == text {
			count++
		}
	}
	return count
}

// card is where a panel's card is, by its shadow, whose blur is ui's dockCardBlur.
func (w *workspaceDrag) card() (fluidui.Rect, bool) {
	for _, entry := range w.frame.Entries {
		if entry.Op == OpShadow && entry.f[1] == 24 && !w.shadows[entry.r] {
			return entry.r, true
		}
	}
	return fluidui.Rect{}, false
}

// color reads the pixel at a logical point.
func (w *workspaceDrag) color(pixels []byte, x, y float64) [3]int {
	at := (int(y*w.scale)*w.pixels.X + int(x*w.scale)) * 4
	return [3]int{int(pixels[at]), int(pixels[at+1]), int(pixels[at+2])}
}

func colorDistance(a, b [3]int) int {
	return max(abs(a[0]-b[0]), abs(a[1]-b[1]), abs(a[2]-b[2]))
}

// checkAtRest proves that a finished drag asks for no more frames and changes no more
// pixels.
func (w *workspaceDrag) checkAtRest() {
	w.t.Helper()
	settled := w.shot()
	for _, after := range []time.Duration{workspaceFrame, time.Second} {
		if w.d.UI.Update(w.now + after) {
			w.t.Fatalf("workspace still requested a frame %v after the drop had finished", after)
		}
		if !bytes.Equal(settled, w.shot()) {
			w.t.Fatal("pixels kept changing after the drop had finished")
		}
	}
}
