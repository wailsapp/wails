package fluidui_test

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A morph that takes a panel from its skin has to start from what was on screen: nothing
// in a skin says what it paints, and a part it paints reads as zero from the outside.

var aSecond = fluidui.Transition{Duration: 1, Easing: fluidui.EaseLinear}

// morphScreen draws a view frame by frame, as a window does.
type morphScreen struct {
	t    *testing.T
	view *fluidui.UI
	log  *paintLog
	r    *fluidui.Renderer
	now  float64
}

func onScreen(t *testing.T, l look, root fluidui.Element) *morphScreen {
	t.Helper()
	view := fluidui.NewUI()
	t.Cleanup(view.Close)
	view.SetSkin(l.skin)
	view.ReducedMotion = false
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if w, ok := view.Lookup("panel"); ok && w.Kind == fluidui.HoverCardKind {
		if err := view.OpenOverlay("panel"); err != nil {
			t.Fatal(err)
		}
	}
	log := &paintLog{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 900, 700, 1, l.theme, log)
	if err != nil {
		t.Fatal(err)
	}
	s := &morphScreen{t: t, view: view, log: log, r: r}
	s.frame(0)
	s.frame(10) // long after anything opening has opened
	return s
}

// frame draws the view at a time, in seconds since it started.
func (s *morphScreen) frame(at float64) []paintOp {
	s.t.Helper()
	s.now = at
	s.view.Update(time.Duration(at * float64(time.Second)))
	if err := s.view.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
		s.t.Fatal(err)
	}
	s.log.ops = nil
	s.view.Draw(s.r)
	return s.log.ops
}

// inkOfFill is a fill's colour, or the top of a skin's gradient.
func inkOfFill(op paintOp) color.NRGBA {
	if op.kind != "surface" {
		return op.ink
	}
	if g := op.style.Fill.Gradient; g != nil {
		return g.Stops[0].Color
	}
	return op.style.Fill.Color
}

func fillRadius(op paintOp, b fluidui.Rect) float64 {
	if op.bounds == b.Inset(.5) {
		return op.radius + .5 // an opaque border covers the edge of the fill
	}
	return op.radius
}

func capturedPart(t *testing.T, view *fluidui.UI, id string) (fluidui.ComponentMorph, *fluidui.ComponentMorphPart) {
	t.Helper()
	target, err := view.CaptureComponentMorph(id)
	if err != nil {
		t.Fatal(err)
	}
	return target, target.Part(id)
}

func near(a, b, within float64) bool { return math.Abs(a-b) <= within }

func TestATakenRadiusStartsAtTheSkins(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				s := onScreen(t, l, page(panel().Background(fluidui.Solid(scarlet))))
				b := panelBounds(t, s.view, "panel")
				before, ok := boxFill(s.frame(10), b)
				if !ok {
					t.Skip("no box to measure")
				}
				skin := fillRadius(before, b)
				target, part := capturedPart(t, s.view, "panel")
				part.Surface.Radius = skin + 40
				if err := s.view.MorphComponent("panel", target, aSecond); err != nil {
					t.Skip("not a panel a morph can take: ", err)
				}
				first, _ := boxFill(s.frame(10), b)
				if !near(fillRadius(first, b), skin, .5) {
					t.Fatalf("the first frame has a radius of %g, and the skin's is %g", fillRadius(first, b), skin)
				}
				middle, _ := boxFill(s.frame(10.5), b)
				if !near(fillRadius(middle, b), skin+20, 1) {
					t.Fatalf("half way the radius is %g, from %g to %g", fillRadius(middle, b), skin, skin+40)
				}
				last, _ := boxFill(s.frame(12), b)
				if fillRadius(last, b) != skin+40 {
					t.Fatalf("the radius ended at %g", fillRadius(last, b))
				}
			})
		}
	}
}

func TestATakenFillStartsAtTheSkins(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				s := onScreen(t, l, page(panel().Radius(23)))
				b := panelBounds(t, s.view, "panel")
				before, ok := boxFill(s.frame(10), b)
				if !ok {
					t.Skip("no box to measure")
				}
				target, part := capturedPart(t, s.view, "panel")
				part.Surface.Fill = fluidui.Solid(scarlet)
				if err := s.view.MorphComponent("panel", target, aSecond); err != nil {
					t.Skip("not a panel a morph can take: ", err)
				}
				first, _ := boxFill(s.frame(10), b)
				if inkOfFill(first) != inkOfFill(before) {
					t.Fatalf("the first frame's fill is %v, and the skin's is %v", inkOfFill(first), inkOfFill(before))
				}
				last, _ := boxFill(s.frame(12), b)
				if inkOfFill(last) != scarlet {
					t.Fatalf("the fill ended at %v", inkOfFill(last))
				}
			})
		}
	}
}

func TestATakenBorderAndShadowStartAtTheSkins(t *testing.T) {
	for _, l := range looks() {
		t.Run(l.name, func(t *testing.T) {
			s := onScreen(t, l, page(panels["card"]().Background(fluidui.Solid(scarlet))))
			b := panelBounds(t, s.view, "panel")
			var skinBorder paintOp
			var skinShadows []paintOp
			for _, op := range s.frame(10) {
				switch {
				case op.kind == "border" && op.bounds == b:
					skinBorder = op
				case op.kind == "shadow":
					skinShadows = append(skinShadows, op)
				}
			}
			target, part := capturedPart(t, s.view, "panel")
			part.Surface.BorderWidth, part.Surface.Border = 6, fluidui.Solid(color.NRGBA{B: 200, A: 255})
			part.Surface.Shadows = fluidui.Elevation(3)
			if err := s.view.MorphComponent("panel", target, aSecond); err != nil {
				t.Fatal(err)
			}
			var border paintOp
			var shadows []fluidui.BoxShadow
			for _, op := range s.frame(10) {
				if op.kind == "surface" && op.bounds == b {
					if op.style.BorderWidth > 0 {
						border = paintOp{width: op.style.BorderWidth, ink: op.style.Border.Color}
					}
					for _, shadow := range op.style.Shadows {
						if shadow.Color.A > 0 {
							shadows = append(shadows, shadow)
						}
					}
				}
			}
			if border.width != skinBorder.width || border.ink != skinBorder.ink {
				t.Fatalf("the first frame's border is %+v, and the skin's is %+v", border, skinBorder)
			}
			if len(shadows) != len(skinShadows) {
				t.Fatalf("the first frame has %d shadows, and the skin has %d", len(shadows), len(skinShadows))
			}
			// The first in a surface's list is the last a skin painted.
			for i, shadow := range shadows {
				op := skinShadows[len(skinShadows)-1-i]
				if shadow.Blur != op.width || shadow.Color != op.ink || shadow.Spread != (op.bounds.W-b.W)/2 ||
					shadow.Y != op.bounds.Y+op.bounds.H/2-b.Y-b.H/2 {
					t.Fatalf("shadow %d is %+v, and the skin painted %+v", i, shadow, op)
				}
			}
		})
	}
}

func structuralPair(t *testing.T, l look, from, to fluidui.Element) *morphScreen {
	t.Helper()
	s := onScreen(t, l, fluidui.FlexColumn(fluidui.FlexColumn(from).ID("scene")).ID("root").Size(900, 700))
	if err := s.view.MorphStructure("scene", fluidui.StructuralMorph{
		Tree: fluidui.FlexColumn(to).ID("scene"), Retain: []string{"panel"},
	}, aSecond); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAStructuralMorphToABackgroundStartsAtTheSkin(t *testing.T) {
	for _, l := range looks() {
		t.Run(l.name, func(t *testing.T) {
			plain := fluidui.Card(fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200)
			s := onScreen(t, l, fluidui.FlexColumn(fluidui.FlexColumn(plain).ID("scene")).ID("root").Size(900, 700))
			b := panelBounds(t, s.view, "panel")
			before, _ := boxFill(s.frame(10), b)
			target := fluidui.Card().ID("panel").Size(300, 200).Background(fluidui.Solid(scarlet))
			if err := s.view.MorphStructure("scene", fluidui.StructuralMorph{Tree: fluidui.FlexColumn(target).ID("scene"), Retain: []string{"panel"}}, aSecond); err != nil {
				t.Fatal(err)
			}
			first, _ := boxFill(s.frame(10), b)
			if inkOfFill(first) != inkOfFill(before) {
				t.Fatalf("the first frame's fill is %v, and the skin's is %v", inkOfFill(first), inkOfFill(before))
			}
			if last, _ := boxFill(s.frame(12), b); inkOfFill(last) != scarlet {
				t.Fatalf("the fill ended at %v", inkOfFill(last))
			}
		})
	}
}

func TestAStructuralMorphThroughALinkStartsAtTheSkin(t *testing.T) {
	l := looks()[0]
	plain := fluidui.Card(fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200)
	s := onScreen(t, l, fluidui.FlexColumn(fluidui.FlexColumn(plain).ID("scene")).ID("root").Size(900, 700))
	b := panelBounds(t, s.view, "panel")
	before, _ := boxFill(s.frame(10), b)
	next := fluidui.Card().ID("next").Size(300, 200).Background(fluidui.Solid(scarlet))
	if err := s.view.MorphStructure("scene", fluidui.StructuralMorph{Tree: fluidui.FlexColumn(next).ID("scene"), Links: []fluidui.MorphLink{{From: []string{"panel"}, To: []string{"next"}}}}, aSecond); err != nil {
		t.Fatal(err)
	}
	first, _ := boxFill(s.frame(10), b)
	if inkOfFill(first) != inkOfFill(before) {
		t.Fatalf("the first frame's fill is %v, and the skin's is %v", inkOfFill(first), inkOfFill(before))
	}
}

func TestAPanelGoingBackToItsSkinDoesNotFlash(t *testing.T) {
	for _, l := range looks() {
		t.Run(l.name, func(t *testing.T) {
			s := structuralPair(t, l, fluidui.Card().ID("panel").Size(300, 200).Background(fluidui.Solid(scarlet)), fluidui.Card().ID("panel").Size(300, 200))
			b := panelBounds(t, s.view, "panel")
			first, ok := boxFill(s.frame(10), b)
			if !ok || inkOfFill(first) != scarlet {
				t.Fatalf("the first frame's fill is %+v, and scarlet was on screen", first)
			}
			skin := func() color.NRGBA {
				plain := onScreen(t, l, fluidui.FlexColumn(fluidui.FlexColumn(fluidui.Card().ID("panel").Size(300, 200)).ID("scene")).ID("root").Size(900, 700))
				fill, _ := boxFill(plain.frame(10), panelBounds(t, plain.view, "panel"))
				return inkOfFill(fill)
			}()
			middle, _ := boxFill(s.frame(10.5), b)
			mid := inkOfFill(middle)
			if mid.A < 250 || mid == scarlet || mid == skin {
				t.Fatalf("half way the fill is %v, on the way from scarlet to %v", mid, skin)
			}
			if late, _ := boxFill(s.frame(10.99), b); !near(float64(inkOfFill(late).R), float64(skin.R), 3) {
				t.Fatalf("near the end the fill is %v, and the skin's is %v", inkOfFill(late), skin)
			}
			if last, _ := boxFill(s.frame(12), b); inkOfFill(last) != skin {
				t.Fatalf("the fill ended at %v, and the skin's is %v", inkOfFill(last), skin)
			}
		})
	}
}

func TestAWholeSurfaceGoingBackToTheSkinDrawsOnce(t *testing.T) {
	l := looks()[0]
	whole := fluidui.SurfaceStyle{Radius: 4, Fill: fluidui.Solid(scarlet)}
	s := structuralPair(t, l, fluidui.Card().ID("panel").Size(300, 200).WithSurface(whole), fluidui.Card().ID("panel").Size(300, 200))
	b := panelBounds(t, s.view, "panel")
	fills := 0
	for _, op := range s.frame(10.1) {
		if op.bounds == b && (op.kind == "fill" || op.kind == "surface" && op.style.Fill.Color.A > 0) {
			fills++
		}
	}
	if fills != 1 {
		t.Fatalf("%d fills of one box", fills)
	}
}

func TestAMorphBackToABaseGivesThePartsBackToTheSkin(t *testing.T) {
	l := looks()[0]
	s := onScreen(t, l, page(panels["card"]().Radius(23)))
	b := panelBounds(t, s.view, "panel")
	skin, _ := boxFill(s.frame(10), b)
	base, _ := capturedPart(t, s.view, "panel")
	red, part := capturedPart(t, s.view, "panel")
	part.Surface.Fill = fluidui.Solid(scarlet)
	if err := s.view.MorphComponent("panel", red, aSecond); err != nil {
		t.Fatal(err)
	}
	s.frame(10)
	if fill, _ := boxFill(s.frame(12), b); inkOfFill(fill) != scarlet {
		t.Fatalf("the fill is %v", inkOfFill(fill))
	}
	if err := s.view.MorphComponent("panel", base, aSecond); err != nil {
		t.Fatal(err)
	}
	s.frame(12)
	s.frame(12.5)
	if fill, _ := boxFill(s.frame(14), b); inkOfFill(fill) != inkOfFill(skin) || fillRadius(fill, b) != 23 {
		t.Fatalf("ended at %v with a radius of %g, and started at %v", inkOfFill(fill), fillRadius(fill, b), inkOfFill(skin))
	}
}

func TestAnInterruptedMorphOfAPanelStartsFromWhereItWas(t *testing.T) {
	l := looks()[0]
	s := onScreen(t, l, page(panels["card"]().Radius(23)))
	b := panelBounds(t, s.view, "panel")
	skin, _ := boxFill(s.frame(10), b)
	red, part := capturedPart(t, s.view, "panel")
	part.Surface.Fill = fluidui.Solid(scarlet)
	if err := s.view.MorphComponent("panel", red, aSecond); err != nil {
		t.Fatal(err)
	}
	s.frame(10)
	middle, _ := boxFill(s.frame(10.5), b)
	other, part := capturedPart(t, s.view, "panel")
	part.Surface.Radius = 60
	if err := s.view.MorphComponent("panel", other, aSecond); err != nil {
		t.Fatal(err)
	}
	next, _ := boxFill(s.frame(10.5), b)
	if inkOfFill(next) != inkOfFill(middle) || inkOfFill(next) == inkOfFill(skin) {
		t.Fatalf("the fill jumped from %v to %v", inkOfFill(middle), inkOfFill(next))
	}
}

func TestReducedMotionGoesStraightToTheTarget(t *testing.T) {
	l := looks()[0]
	t.Run("component", func(t *testing.T) {
		s := onScreen(t, l, page(panels["card"]().Radius(23)))
		b := panelBounds(t, s.view, "panel")
		s.view.ReducedMotion = true
		red, part := capturedPart(t, s.view, "panel")
		part.Surface.Fill = fluidui.Solid(scarlet)
		if err := s.view.MorphComponent("panel", red, aSecond); err != nil {
			t.Fatal(err)
		}
		if fill, _ := boxFill(s.frame(10), b); inkOfFill(fill) != scarlet {
			t.Fatalf("the first frame's fill is %v", inkOfFill(fill))
		}
	})
	t.Run("structural", func(t *testing.T) {
		plain := fluidui.Card().ID("panel").Size(300, 200)
		s := onScreen(t, l, fluidui.FlexColumn(fluidui.FlexColumn(plain).ID("scene")).ID("root").Size(900, 700))
		b := panelBounds(t, s.view, "panel")
		s.view.ReducedMotion = true
		target := fluidui.Card().ID("panel").Size(300, 200).Background(fluidui.Solid(scarlet))
		if err := s.view.MorphStructure("scene", fluidui.StructuralMorph{Tree: fluidui.FlexColumn(target).ID("scene"), Retain: []string{"panel"}}, aSecond); err != nil {
			t.Fatal(err)
		}
		if fill, _ := boxFill(s.frame(10), b); inkOfFill(fill) != scarlet {
			t.Fatalf("the first frame's fill is %v", inkOfFill(fill))
		}
	})
}

// WithPresence works on the elements that are built late, as on any other.
func TestACompoundOverlayKeepsItsPresence(t *testing.T) {
	for name, overlay := range map[string]fluidui.Element{
		"dialog":  fluidui.Dialog().ID("panel"),
		"sheet":   fluidui.Sheet().ID("panel"),
		"popover": fluidui.Popover().ID("panel"),
		"alert":   fluidui.AlertDialog().ID("panel"),
	} {
		t.Run(name, func(t *testing.T) {
			view := fluidui.NewUI()
			t.Cleanup(view.Close)
			if err := view.AddTree(page(overlay.WithPresence(aSecond))); err != nil {
				t.Fatal(err)
			}
			w, ok := view.Lookup("panel")
			if !ok || w.Presence == nil || w.Presence.Duration != 1 {
				t.Fatalf("%+v", w)
			}
		})
	}
}
