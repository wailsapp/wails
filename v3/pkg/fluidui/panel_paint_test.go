package fluidui_test

import (
	"fmt"
	"image"
	"image/color"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/internal/fluidui/nova"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// paintOp is one thing a panel asked the backend to draw.
type paintOp struct {
	kind   string
	bounds fluidui.Rect
	radius float64
	ink    color.NRGBA
	width  float64
	style  fluidui.SurfaceStyle
	depth  int // how many clips it is inside
}

// paintLog is a backend that writes down what it is asked to draw.
type paintLog struct {
	ops   []paintOp
	depth int
}

func (l *paintLog) add(op paintOp) {
	op.depth = l.depth
	l.ops = append(l.ops, op)
}
func (l *paintLog) nest(draw func()) {
	l.depth++
	defer func() { l.depth-- }()
	draw()
}
func (l *paintLog) Close()            {}
func (l *paintLog) Clear(color.Color) {}
func (l *paintLog) Fill(b fluidui.Rect, radius float64, c color.Color) {
	l.add(paintOp{kind: "fill", bounds: b, radius: radius, ink: inkOf(c)})
}
func (l *paintLog) Border(b fluidui.Rect, radius, width float64, c color.Color) {
	l.add(paintOp{kind: "border", bounds: b, radius: radius, width: width, ink: inkOf(c)})
}
func (l *paintLog) Clip(b fluidui.Rect, radius float64, draw func()) {
	l.add(paintOp{kind: "clip", bounds: b, radius: radius})
	l.nest(draw)
}
func (l *paintLog) Opacity(_ float64, draw func())                 { draw() }
func (l *paintLog) Outside(_ fluidui.Rect, _ float64, draw func()) { draw() }
func (l *paintLog) Portal(draw func())                             { draw() }
func (l *paintLog) Measure(s string, size float64, _ int) (float64, float64) {
	return float64(len(s)) * size / 2, size
}
func (l *paintLog) Text(b fluidui.Rect, s string, _ float64, _ int, c color.Color, _ bool, _ float64) {
	l.add(paintOp{kind: "text", bounds: b, ink: inkOf(c)})
}
func (l *paintLog) Line([][2]float64, float64, color.Color)        {}
func (l *paintLog) Polygon([][2]float64, color.Color)              {}
func (l *paintLog) Bitmap(*image.RGBA, fluidui.Rect, fluidui.Rect) {}
func (l *paintLog) Flush()                                         {}
func (l *paintLog) NewLayer(int, int) (uihost.Backend[fluidui.Rect], error) {
	return nil, fmt.Errorf("no layers")
}
func (l *paintLog) DrawLayer(uihost.Backend[fluidui.Rect], fluidui.Rect, fluidui.Rect) error {
	return nil
}
func (l *paintLog) Shadow(b fluidui.Rect, radius, blur float64, c color.Color) {
	l.add(paintOp{kind: "shadow", bounds: b, radius: radius, width: blur, ink: inkOf(c)})
}
func (l *paintLog) FillVerticalGradient(b fluidui.Rect, radius float64, top, _ color.Color) {
	l.add(paintOp{kind: "fill", bounds: b, radius: radius, ink: inkOf(top)})
}
func (l *paintLog) DrawSurface(b fluidui.Rect, style fluidui.SurfaceStyle) bool {
	l.add(paintOp{kind: "surface", bounds: b, radius: style.Radius, style: style})
	return true
}

func inkOf(c color.Color) color.NRGBA { return color.NRGBAModel.Convert(c).(color.NRGBA) }

type look struct {
	name   string
	skin   fluidui.Skin
	theme  fluidui.Theme
	family string
}

// looks are both skins in both modes, and a third skin that knows nothing of this.
func looks() []look {
	borealis, _ := skins.Lookup(skins.Borealis)
	australis, _ := skins.Lookup(skins.Australis)
	return []look{
		{"borealis/light", borealis.Skin, borealis.Light, "borealis"},
		{"borealis/dark", borealis.Skin, borealis.Dark, "borealis"},
		{"australis/light", australis.Skin, australis.Light, "australis"},
		{"australis/dark", australis.Skin, australis.Dark, "australis"},
		{"nova/light", nova.Skin(), fluidui.NeutralLight(), "nova"},
	}
}

// painted draws a tree as a window does and returns what was asked for.
func painted(t *testing.T, l look, root fluidui.Element) (*fluidui.UI, []paintOp) {
	t.Helper()
	view := fluidui.NewUI()
	t.Cleanup(view.Close)
	view.SetSkin(l.skin)
	view.ReducedMotion = true
	if err := view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if w, ok := view.Lookup("panel"); ok && w.Kind == fluidui.HoverCardKind {
		if err := view.OpenOverlay("panel"); err != nil {
			t.Fatal(err)
		}
	}
	return view, drawn(t, view, l.theme)
}

func drawn(t *testing.T, view *fluidui.UI, theme fluidui.Theme) []paintOp {
	t.Helper()
	log := &paintLog{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 900, 700, 1, theme, log)
	if err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	view.AnimationTime = 10
	view.Draw(r)
	if err := view.Layout(fluidui.Rect{W: 900, H: 700}); err != nil {
		t.Fatal(err)
	}
	log.ops = nil
	view.AnimationTime = 20
	view.Draw(r)
	return log.ops
}

func panelBounds(t *testing.T, view *fluidui.UI, id string) fluidui.Rect {
	t.Helper()
	b, ok := view.Bounds(id)
	if !ok {
		t.Fatalf("no %s", id)
	}
	return b
}

// edge lists what makes a panel's outline: its shadows, and strokes at its box.
func edge(ops []paintOp, b fluidui.Rect) []paintOp {
	var out []paintOp
	for _, op := range ops {
		switch {
		case op.kind == "shadow":
			out = append(out, op)
		case op.kind == "border" && op.bounds == b:
			out = append(out, op)
		case op.kind == "surface" && op.bounds == b && op.style.BorderWidth > 0:
			out = append(out, paintOp{kind: "border", bounds: b, radius: op.radius, width: op.style.BorderWidth, ink: op.style.Border.Color})
		}
	}
	return out
}

// boxFill finds the panel's fill: a fill of the box, or one half a pixel inside it where
// an opaque border covers the edge.
func boxFill(ops []paintOp, b fluidui.Rect) (paintOp, bool) {
	for _, op := range ops {
		if (op.kind == "fill" || op.kind == "surface") && (op.bounds == b || op.bounds == b.Inset(.5)) {
			return op, true
		}
	}
	return paintOp{}, false
}

var panels = map[string]func() fluidui.Element{
	"card": func() fluidui.Element { return fluidui.Card(fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200) },
	"dialog": func() fluidui.Element {
		return fluidui.Dialog(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Description("Words").Open()
	},
	"sheet": func() fluidui.Element {
		return fluidui.Sheet(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Open()
	},
	"alert": func() fluidui.Element {
		return fluidui.AlertDialog(fluidui.FlexRow(fluidui.Button("Hello").ID("ok").Variant(fluidui.Ghost)).ID("t")).ID("panel").Title("Title").Open()
	},
	"popover": func() fluidui.Element {
		return fluidui.Popover(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Open()
	},
	"outlined": func() fluidui.Element {
		return fluidui.FlexColumn(fluidui.Text("Hello").ID("t")).ID("panel").Variant(fluidui.Outline).Size(300, 200)
	},
	"nanoui card": func() fluidui.Element {
		return nanoui.NewCard("panel", nanoui.CardProps{}, fluidui.Text("Hello").ID("t")).Size(300, 200)
	},
	"titled card": func() fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: "Title"}, fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200)
	},
	"toolbar": func() fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Wrap: fluidui.Wrap, AlignItems: fluidui.AlignCenter, Gap: 6, Padding: fluidui.AllEdges(8)}}, fluidui.Text("Hello").ID("t")).ID("panel").Size(300, 200)
	},
	"notification": func() fluidui.Element {
		return fluidui.NewNotification(fluidui.NotificationProps{Title: "Title", Description: "Words"}).ID("panel").Size(300, 90)
	},
	"sidebar": func() fluidui.Element {
		return fluidui.NewSidebar(fluidui.SidebarOptions{Items: []fluidui.SidebarItem{{Value: "a", Text: "Hello"}}}).ID("panel")
	},
	"drawer": func() fluidui.Element {
		return fluidui.NewDrawer(fluidui.DrawerOptions{Title: "Title", Open: true, Content: []fluidui.Element{fluidui.Text("Hello").ID("t")}}).ID("panel")
	},
	"hover card": func() fluidui.Element {
		card := fluidui.HoverCard(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Open()
		card.Widget.HoverCard.AnchorID = "root"
		return card
	},
}

var scarlet = color.NRGBA{R: 200, G: 10, B: 10, A: 255}

func page(child fluidui.Element) fluidui.Element {
	return fluidui.FlexColumn(child).ID("root").Size(900, 700)
}

// A background changes the fill and nothing else of any panel, in any skin, and the
// fill goes wherever that skin put its own, with its corners.
func TestBackgroundReplacesOnlyTheFillOfAPanel(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				plainView, plain := painted(t, l, page(panel()))
				view, ops := painted(t, l, page(panel().Background(fluidui.Solid(scarlet))))
				b := panelBounds(t, view, "panel")
				if plainBox := panelBounds(t, plainView, "panel"); plainBox != b {
					t.Fatalf("layout moved: %+v, %+v", plainBox, b)
				}
				skinFill, ok := boxFill(plain, b)
				if !ok {
					t.Fatalf("no fill to replace in %+v", plain)
				}
				fill, ok := boxFill(ops, b)
				if !ok || fill.kind != "surface" || fill.style.Fill.Color != scarlet {
					t.Fatalf("fill %+v in %+v", fill, ops)
				}
				if want := skinFill.radius; fill.radius != want && fill.radius != want+.5 {
					t.Fatalf("radius %v, the skin's is %v", fill.radius, want)
				}
				if want, got := edge(plain, b), edge(ops, b); !reflect.DeepEqual(want, got) {
					t.Fatalf("the edge changed:\n%+v\n%+v", want, got)
				}
			})
		}
	}
}

// Each part stays the application's, whatever else it set and in whatever order.
func TestSurfaceModifiersDoNotDependOnOrder(t *testing.T) {
	fill := fluidui.Solid(scarlet)
	edgeInk := fluidui.Solid(color.NRGBA{B: 200, A: 255})
	shadow := fluidui.BoxShadow{Y: 9, Blur: 9, Color: color.NRGBA{A: 90}}
	steps := []func(fluidui.Element) fluidui.Element{
		func(e fluidui.Element) fluidui.Element { return e.Background(fill) },
		func(e fluidui.Element) fluidui.Element { return e.Border(3, edgeInk) },
		func(e fluidui.Element) fluidui.Element { return e.Shadow(shadow) },
		func(e fluidui.Element) fluidui.Element { return e.Radius(17) },
	}
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				var first []paintOp
				for _, order := range [][]int{{0, 1, 2, 3}, {3, 2, 1, 0}, {1, 3, 0, 2}, {2, 0, 3, 1}} {
					e := panel()
					for _, step := range order {
						e = steps[step](e)
					}
					_, ops := painted(t, l, page(e))
					if first == nil {
						first = ops
					} else if !reflect.DeepEqual(first, ops) {
						t.Fatalf("order %v:\n%+v\n%+v", order, first, ops)
					}
				}
				view, ops := painted(t, l, page(steps[0](steps[1](steps[2](steps[3](panel()))))))
				b := panelBounds(t, view, "panel")
				fillOp, _ := boxFill(ops, b)
				if fillOp.kind != "surface" || fillOp.radius != 17 || fillOp.style.Fill.Color != scarlet {
					t.Fatalf("%+v", fillOp)
				}
				for _, op := range ops {
					if op.kind == "shadow" {
						t.Fatalf("the skin's shadow stayed: %+v", op)
					}
					if op.kind == "border" && op.bounds == b {
						t.Fatalf("the skin's border stayed: %+v", op)
					}
				}
				var stroked, shadowed bool
				for _, op := range ops {
					stroked = stroked || op.kind == "surface" && op.bounds == b && op.style.BorderWidth == 3 && op.radius == 17
					shadowed = shadowed || op.kind == "surface" && op.bounds == b && len(op.style.Shadows) == 1 && op.style.Shadows[0] == shadow
				}
				if !stroked || !shadowed {
					t.Fatalf("border %v, shadow %v: %+v", stroked, shadowed, ops)
				}
			})
		}
	}
}

func TestOnePartLeavesTheOthersToTheSkin(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				view, plain := painted(t, l, page(panel()))
				b := panelBounds(t, view, "panel")
				skinFill, _ := boxFill(plain, b)

				_, ops := painted(t, l, page(panel().Radius(23)))
				fill, _ := boxFill(ops, b)
				if fill.radius != 23 || fill.kind != "surface" {
					t.Fatalf("radius: %+v", fill)
				}
				if skinFill.kind == "fill" && fill.style.Fill.Gradient == nil && fill.style.Fill.Color != skinFill.ink {
					t.Fatalf("the fill changed: %+v, %+v", fill, skinFill)
				}

				_, ops = painted(t, l, page(panel().Border(4, fluidui.Solid(scarlet))))
				if fill, _ := boxFill(ops, b); fill.radius != skinFill.radius && fill.radius != skinFill.radius+.5 {
					t.Fatalf("border moved the corners: %+v, %+v", fill, skinFill)
				}
				stroked := false
				for _, op := range ops {
					stroked = stroked || op.kind == "surface" && op.bounds == b && op.style.BorderWidth == 4
				}
				if !stroked {
					t.Fatalf("no border: %+v", ops)
				}
			})
		}
	}
}

// What the application set stays through a change of theme, and what it left to the skin
// comes from the new theme, with nothing built again.
func TestAPanelFollowsALiveThemeChange(t *testing.T) {
	for _, pair := range [][2]look{{looks()[0], looks()[1]}, {looks()[2], looks()[3]}} {
		light, dark := pair[0], pair[1]
		for name, panel := range panels {
			t.Run(light.family+"/"+name, func(t *testing.T) {
				view, ops := painted(t, light, page(panel().Background(fluidui.Solid(fluidui.ColorMuted))))
				b := panelBounds(t, view, "panel")
				if fill, _ := boxFill(ops, b); fill.style.Fill.Color != light.theme.Muted {
					t.Fatalf("%+v", fill)
				}
				_, plain := painted(t, dark, page(panel()))
				after := drawn(t, view, dark.theme)
				if fill, _ := boxFill(after, b); fill.style.Fill.Color != dark.theme.Muted {
					t.Fatalf("%+v", fill)
				}
				if want, got := edge(plain, b), edge(after, b); !reflect.DeepEqual(want, got) {
					t.Fatalf("the edge is not the dark theme's:\n%+v\n%+v", want, got)
				}
			})
		}
	}
}

// A skin may snap its box to pixels, and it is still the box.
func TestATabListOnFractionalBoundsTakesItsBackground(t *testing.T) {
	for _, l := range looks()[:4] {
		t.Run(l.name, func(t *testing.T) {
			tabs := fluidui.NewTabs(fluidui.TabsProps{Items: []fluidui.TabItem{{Value: "a", Text: "One"}}}).ID("tabs").Fluid()
			root := fluidui.FlexColumn(tabs).ID("root").Size(900, 700).Padding(10.3)
			view := fluidui.NewUI()
			t.Cleanup(view.Close)
			view.SetSkin(l.skin)
			view.ReducedMotion = true
			if err := view.AddTree(root); err != nil {
				t.Fatal(err)
			}
			w, ok := view.Lookup("tabs::list")
			if !ok {
				t.Fatal("no list")
			}
			w.Surface, w.SurfaceParts = &fluidui.SurfaceStyle{Fill: fluidui.Solid(scarlet)}, fluidui.SurfaceFill
			ops := drawn(t, view, l.theme)
			b := panelBounds(t, view, "tabs::list")
			if b.X == float64(int(b.X)) {
				t.Fatalf("the bounds are whole: %+v", b)
			}
			painted := 0
			for _, op := range ops {
				if op.kind == "surface" && op.style.Fill.Color == scarlet {
					painted++
				}
				if op.kind == "fill" && op.bounds == b.Inset(0) {
					t.Fatalf("the skin's fill stayed: %+v", op)
				}
			}
			if painted != 1 {
				t.Fatalf("painted %d times: %+v", painted, ops)
			}
		})
	}
}

// Glass has never had a surface in its panel, and it does not now.
func TestGlassLeavesThePanelAlone(t *testing.T) {
	l := looks()[2]
	glass := fluidui.GlassOptions{}
	view, plain := painted(t, l, page(fluidui.Card().ID("panel").Size(300, 200).WithGlass(glass)))
	b := panelBounds(t, view, "panel")
	_, ops := painted(t, l, page(fluidui.Card().ID("panel").Size(300, 200).WithGlass(glass).Background(fluidui.Solid(scarlet))))
	for _, op := range ops {
		if op.kind == "surface" && op.bounds == b && op.style.Fill.Color == scarlet {
			t.Fatalf("a surface under glass: %+v", op)
		}
	}
	if len(plain) != len(ops) {
		t.Fatalf("%d calls, %d with a background", len(plain), len(ops))
	}
}

// A Sheet's one lit edge is not its box, so a background leaves it there.
func TestASheetKeepsItsEdge(t *testing.T) {
	l := looks()[2]
	_, ops := painted(t, l, page(fluidui.Sheet(fluidui.Text("Hello").ID("t")).ID("panel").Title("Title").Open().Background(fluidui.Solid(scarlet))))
	if !slices.ContainsFunc(ops, func(op paintOp) bool {
		return op.kind == "fill" && op.ink == l.theme.Border && min(op.bounds.W, op.bounds.H) == 1
	}) {
		t.Fatalf("%+v", ops)
	}
}

// WithSurface is still the whole panel, and a part set after it is a part of that.
func TestAWholeSurfaceStaysWhole(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				style := fluidui.SurfaceStyle{Radius: 5, Fill: fluidui.Solid(scarlet)}
				view, ops := painted(t, l, page(panel().WithSurface(style).Border(2, fluidui.Solid(color.NRGBA{A: 255}))))
				b := panelBounds(t, view, "panel")
				if len(edge(ops, b)) != 1 || edge(ops, b)[0].width != 2 {
					t.Fatalf("%+v", edge(ops, b))
				}
				if fill, _ := boxFill(ops, b); fill.radius != 5 {
					t.Fatalf("%+v", fill)
				}
			})
		}
	}
}

// A container with no panel paints what it was given and nothing else.
func TestAPlainContainerIsAsItWas(t *testing.T) {
	for _, l := range looks() {
		view, ops := painted(t, l, page(fluidui.FlexColumn().ID("box").Size(100, 100).Background(fluidui.Solid(scarlet))))
		b := panelBounds(t, view, "box")
		fill, _ := boxFill(ops, b)
		if fill.kind != "surface" || fill.radius != 0 || fill.style.BorderWidth != 0 || len(fill.style.Shadows) != 0 {
			t.Fatalf("%s: %+v", l.name, fill)
		}
		if len(edge(ops, b)) != 0 {
			t.Fatalf("%s: %+v", l.name, ops)
		}
	}
}

// Paint on a container is its own decoration unless it says it is the panel.
func TestAPaintThatIsNotAPanelStaysOverTheBackground(t *testing.T) {
	l := looks()[0]
	e := fluidui.FlexColumn().ID("box").Size(100, 100).Background(fluidui.Solid(scarlet))
	e.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 3, color.NRGBA{G: 100, A: 40}) }
	view, ops := painted(t, l, page(e))
	b := panelBounds(t, view, "box")
	var kinds []string
	for _, op := range ops {
		if op.bounds == b {
			kinds = append(kinds, op.kind)
		}
	}
	if !slices.Equal(kinds, []string{"surface", "fill"}) {
		t.Fatalf("%v", kinds)
	}
}

// ClipContent alone paints the panel itself exactly as it was.
func TestAnUntouchedPanelDrawsExactlyAsBefore(t *testing.T) {
	for _, l := range looks() {
		for name, panel := range panels {
			t.Run(l.name+"/"+name, func(t *testing.T) {
				view, plain := painted(t, l, page(panel()))
				b := panelBounds(t, view, "panel")
				_, clipped := painted(t, l, page(panel().ClipContent()))
				if want, got := edge(plain, b), edge(clipped, b); !reflect.DeepEqual(want, got) {
					t.Fatalf("the edge changed:\n%+v\n%+v", want, got)
				}
				want, _ := boxFill(plain, b)
				got, _ := boxFill(clipped, b)
				if !reflect.DeepEqual(want, got) {
					t.Fatalf("the fill changed:\n%+v\n%+v", want, got)
				}
			})
		}
	}
}
