package fluidui_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func clips(ops []paintOp) []paintOp {
	var out []paintOp
	for _, op := range ops {
		if op.kind == "clip" {
			out = append(out, op)
		}
	}
	return out
}

func childFill(id string) fluidui.Element {
	return fluidui.FlexColumn().ID(id).Fluid().Height(fluidui.Px(60)).Background(fluidui.Solid(scarlet))
}

// Nothing is clipped unless it is asked for, whatever the corners are.
func TestABackgroundDoesNotClip(t *testing.T) {
	for _, l := range looks() {
		_, ops := painted(t, l, page(fluidui.Card(childFill("child")).ID("panel").Size(300, 200).Background(fluidui.Solid(scarlet)).Radius(20)))
		if got := clips(ops); len(got) != 0 {
			t.Fatalf("%s: %+v", l.name, got)
		}
	}
}

// The clip is the padding box of the panel as its skin paints it, and the children are
// the only thing in it: the panel's shadow, fill and border are not.
func TestClipContentClipsChildrenToThePanel(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				view, plain := painted(t, l, page(panel()))
				b := panelBounds(t, view, "panel")
				skinFill, _ := boxFill(plain, b)
				border := 0.
				for _, op := range edge(plain, b) {
					if op.kind == "border" {
						border = max(border, op.width)
					}
				}
				_, ops := painted(t, l, page(panel().ClipContent()))
				got := clips(ops)
				if len(got) == 0 {
					t.Fatalf("no clip in %+v", ops)
				}
				// A skin that insets its fill under an opaque border says the radius of the box.
				radius := skinFill.radius
				if skinFill.bounds != b {
					radius += .5
				}
				// (a skin's heading has clips of its own)
				if !slices.ContainsFunc(got, func(clip paintOp) bool { return clip.bounds == b.Inset(border) && clip.radius == radius-border }) {
					t.Fatalf("clips %+v of %+v, radius %v, border %v", got, b, radius, border)
				}
				for _, op := range ops {
					if op.depth > 0 {
						continue
					}
					if op.kind != "shadow" && op.kind != "border" && op.kind != "fill" && op.kind != "surface" && op.kind != "text" && op.kind != "clip" {
						t.Fatalf("%+v", op)
					}
				}
				for _, op := range edge(ops, b) {
					if op.depth != 0 {
						t.Fatalf("the panel's own edge is clipped: %+v", op)
					}
				}
				if !slices.ContainsFunc(ops, func(op paintOp) bool { return op.kind == "text" && op.depth > 0 }) {
					t.Fatalf("the child is not inside: %+v", ops)
				}
			})
		}
	}
}

func TestClipContentFollowsTheApplicationsCorners(t *testing.T) {
	for _, l := range looks() {
		view, ops := painted(t, l, page(fluidui.Card(childFill("child")).ID("panel").Size(300, 200).Radius(20).Border(3, fluidui.Solid(scarlet)).ClipContent()))
		b := panelBounds(t, view, "panel")
		if got := clips(ops); len(got) != 1 || got[0].bounds != b.Inset(3) || got[0].radius != 17 {
			t.Fatalf("%s: %+v", l.name, got)
		}
		view, ops = painted(t, l, page(fluidui.FlexColumn(childFill("child")).ID("box").Size(300, 200).Radius(20).ClipContent()))
		b = panelBounds(t, view, "box")
		if got := clips(ops); len(got) != 1 || got[0].bounds != b || got[0].radius != 20 {
			t.Fatalf("%s: %+v", l.name, got)
		}
		view, ops = painted(t, l, page(fluidui.FlexColumn(childFill("child")).ID("box").Size(300, 200).ClipContent()))
		b = panelBounds(t, view, "box")
		if got := clips(ops); len(got) != 1 || got[0].bounds != b || got[0].radius != 0 {
			t.Fatalf("%s: %+v", l.name, got)
		}
	}
}

func TestClipsNest(t *testing.T) {
	l := looks()[0]
	inner := fluidui.Card(fluidui.Text("Hello").ID("deep")).ID("inner").Fluid().Height(fluidui.Px(100)).ClipContent()
	_, ops := painted(t, l, page(fluidui.Card(inner).ID("outer").Size(300, 200).ClipContent()))
	got := clips(ops)
	if len(got) != 2 || got[1].depth != 1 {
		t.Fatalf("%+v", got)
	}
	if !slices.ContainsFunc(ops, func(op paintOp) bool { return op.kind == "text" && op.depth == 2 }) {
		t.Fatalf("%+v", ops)
	}
}

// clipScene is a rounded card with a child over all of it.
func clipScene(t *testing.T, card func(fluidui.Element) fluidui.Element, wrap func(fluidui.Element) fluidui.Element) (*fluidui.UI, *int, fluidui.Rect) {
	t.Helper()
	clicks := 0
	child := fluidui.NewButton("Child", fluidui.ButtonProps{}).ID("child").OnClick(func() { clicks++ }).Fluid().Height(fluidui.Px(200))
	e := card(fluidui.FlexColumn(child).ID("panel").Size(300, 200).Radius(40).Background(fluidui.Solid(scarlet)))
	root := page(e)
	if wrap != nil {
		root = wrap(e)
	}
	view, _ := painted(t, looks()[2], root)
	return view, &clicks, panelBounds(t, view, "panel")
}

func click(view *fluidui.UI, x, y float64) {
	view.PointerMove(x, y)
	view.PointerDown(x, y)
	view.PointerUp(x, y)
}

// A click on what ClipContent cut off does not reach the child; without it, it does.
func TestAClickOnAClippedCornerMissesTheChild(t *testing.T) {
	view, clicks, b := clipScene(t, func(e fluidui.Element) fluidui.Element { return e.ClipContent() }, nil)
	click(view, b.X+3, b.Y+3)
	if *clicks != 0 {
		t.Fatal("the corner reached the child")
	}
	click(view, b.X+b.W-3, b.Y+b.H-3)
	if *clicks != 0 {
		t.Fatal("the corner reached the child")
	}
	click(view, b.X+b.W/2, b.Y+3)
	if *clicks != 1 {
		t.Fatalf("the edge did not reach the child: %d", *clicks)
	}
	view, clicks, b = clipScene(t, func(e fluidui.Element) fluidui.Element { return e }, nil)
	click(view, b.X+3, b.Y+3)
	if *clicks != 1 {
		t.Fatalf("an unclipped corner did not reach the child: %d", *clicks)
	}
}

// overlayScene is a panel that floats, with a button over all of it that plays no part
// in its size. It fails unless the button really is under the corner and the middle.
func overlayScene(t *testing.T, panel func(...fluidui.Element) fluidui.Element) (*fluidui.UI, *int, fluidui.Rect) {
	t.Helper()
	clicks := 0
	child := fluidui.NewButton("Child", fluidui.ButtonProps{}).ID("child").OnClick(func() { clicks++ }).
		WithBounds(fluidui.Rect{X: -500, Y: -500, W: 2000, H: 2000}).WithFlex(fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(-500), Top: fluidui.Px(-500), Width: fluidui.Px(2000), Height: fluidui.Px(2000)})
	view, _ := painted(t, looks()[2], page(panel(child).Radius(40).ClipContent()))
	b, c := panelBounds(t, view, "panel"), panelBounds(t, view, "child")
	if !c.Contains(b.X+b.W-3, b.Y+b.H-3) || !c.Contains(b.X+b.W/2, b.Y+b.H/2) {
		t.Fatalf("the child %+v is not over the panel %+v", c, b)
	}
	return view, &clicks, b
}

var overlays = map[string]func(...fluidui.Element) fluidui.Element{
	"dialog": func(children ...fluidui.Element) fluidui.Element {
		return fluidui.Dialog(children...).ID("panel").Open()
	},
	"popover": func(children ...fluidui.Element) fluidui.Element {
		return fluidui.Popover(children...).ID("panel").Open().Size(300, 200)
	},
	"sheet": func(children ...fluidui.Element) fluidui.Element {
		return fluidui.Sheet(children...).ID("panel").Open()
	},
}

// An overlay escapes the clips around it, but its own clip still holds.
func TestAClickOnAnOverlaysClippedCornerMissesTheChild(t *testing.T) {
	for name, panel := range overlays {
		t.Run(name, func(t *testing.T) {
			view, clicks, b := overlayScene(t, panel)
			click(view, b.X+b.W-3, b.Y+b.H-3)
			if *clicks != 0 {
				t.Fatal("the corner reached the child")
			}
		})
		t.Run(name+"/middle", func(t *testing.T) {
			view, clicks, b := overlayScene(t, panel)
			click(view, b.X+b.W/2, b.Y+b.H/2)
			if *clicks != 1 {
				t.Fatalf("the middle missed: %d", *clicks)
			}
		})
	}
}

func TestPickingStopsAtAnOverlaysClippedCorner(t *testing.T) {
	for name, panel := range overlays {
		t.Run(name, func(t *testing.T) {
			view, _, b := overlayScene(t, panel)
			pick := func(x, y float64) string {
				picked := "none"
				if err := view.BeginElementPick(fluidui.ElementPickOptions{OnFinish: func(id string) { picked = id }}); err != nil {
					t.Fatal(err)
				}
				view.PointerMove(x, y)
				view.PointerDown(x, y)
				view.PointerUp(x, y)
				return picked
			}
			if got := pick(b.X+b.W-3, b.Y+b.H-3); got == "child" {
				t.Fatalf("picked %q", got)
			}
			if got := pick(b.X+b.W/2, b.Y+b.H/2); got != "child" {
				t.Fatalf("picked %q", got)
			}
		})
	}
}

func TestPickingStopsAtAClippedCorner(t *testing.T) {
	view, _, b := clipScene(t, func(e fluidui.Element) fluidui.Element { return e.ClipContent() }, nil)
	picked := ""
	pick := func(x, y float64) string {
		picked = "none"
		if err := view.BeginElementPick(fluidui.ElementPickOptions{OnFinish: func(id string) { picked = id }}); err != nil {
			t.Fatal(err)
		}
		view.PointerMove(x, y)
		view.PointerDown(x, y)
		view.PointerUp(x, y)
		return picked
	}
	if got := pick(b.X+3, b.Y+3); got == "child" {
		t.Fatalf("picked %q", got)
	}
	if got := pick(b.X+b.W/2, b.Y+b.H/2); got != "child" {
		t.Fatalf("picked %q", got)
	}
}

func TestAClippedCornerMovesWithATransform(t *testing.T) {
	const moved = 200
	view, clicks, b := clipScene(t, func(e fluidui.Element) fluidui.Element {
		return e.ClipContent().WithTransform(fluidui.Transform{X: moved, ScaleX: 1, ScaleY: 1})
	}, nil)
	if got := panelBounds(t, view, "panel"); got.X != b.X {
		t.Fatalf("%+v", got)
	}
	click(view, b.X+3, b.Y+3)
	if *clicks != 0 {
		t.Fatal("the transformed corner reached the child")
	}
	click(view, b.X+b.W/2, b.Y+b.H/2)
	if *clicks != 1 {
		t.Fatalf("the middle missed: %d", *clicks)
	}
}

func TestAClippedCornerScrollsWithItsContent(t *testing.T) {
	wrap := func(e fluidui.Element) fluidui.Element {
		spacer := fluidui.FlexColumn().ID("spacer").Fluid().Height(fluidui.Px(100)).NoShrink()
		return fluidui.FlexColumn(fluidui.ScrollArea(fluidui.FlexColumn(spacer, e, fluidui.FlexColumn().ID("tail").Fluid().Height(fluidui.Px(900)).NoShrink()).ID("content").Fluid()).ID("area").Size(320, 400).WithFlex(fluidui.FlexStyle{Width: fluidui.Px(320), Height: fluidui.Px(400)})).ID("root").Size(900, 700)
	}
	view, clicks, b := clipScene(t, func(e fluidui.Element) fluidui.Element { return e.ClipContent() }, wrap)
	if err := view.ScrollTo("area", 0, 60); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	moved := panelBounds(t, view, "panel")
	if moved.Y >= b.Y {
		t.Fatalf("nothing scrolled: %+v %+v", b, moved)
	}
	click(view, moved.X+3, moved.Y+3)
	if *clicks != 0 {
		t.Fatal("the corner reached the child")
	}
	click(view, moved.X+moved.W/2, moved.Y+moved.H/2)
	if *clicks != 1 {
		t.Fatalf("the middle missed: %d", *clicks)
	}
}

// The clip is paint and input. What a screen reader is told does not change.
func TestClipContentLeavesTheAccessibilityTreeAlone(t *testing.T) {
	view, _ := painted(t, looks()[0], page(fluidui.Card(fluidui.Button("Child").ID("child").Fluid().Height(fluidui.Px(300))).ID("panel").Size(300, 200).Radius(40)))
	before := view.AccessibilityTree()
	w, _ := view.Lookup("panel")
	w.ClipContent = true
	drawn(t, view, looks()[0].theme)
	if after := view.AccessibilityTree(); !reflect.DeepEqual(before, after) {
		t.Fatalf("%+v\n%+v", before, after)
	}
}

// A view's clip goes through the compound shell as its surface does.
func TestADialogKeepsClipContent(t *testing.T) {
	l := looks()[0]
	view, ops := painted(t, l, page(fluidui.Dialog(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Open().ClipContent()))
	w, ok := view.Lookup("panel")
	if !ok || !w.ClipContent {
		t.Fatal("the shell lost it")
	}
	if len(clips(ops)) == 0 {
		t.Fatalf("%+v", ops)
	}
}
