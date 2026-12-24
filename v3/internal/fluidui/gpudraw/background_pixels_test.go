//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

var (
	pureRed  = color.NRGBA{R: 255, A: 255}
	pureBlue = color.NRGBA{B: 255, A: 255}
)

func rgba(c color.NRGBA) [4]int { return [4]int{int(c.R), int(c.G), int(c.B), int(c.A)} }

// backgroundApp is a whole window's worth of widgets, drawn in retained frames as a
// running window draws them.
type backgroundApp struct {
	canvas *surfaceCanvas
	view   *fluidui.UI
}

func newBackgroundApp(t *testing.T, size int, scale float64, root fluidui.Element) *backgroundApp {
	t.Helper()
	app := &backgroundApp{canvas: newSurfaceCanvas(t, size, scale), view: fluidui.NewUI()}
	t.Cleanup(app.view.Close)
	app.view.MeasureWidget = app.canvas.r.MeasureWidget
	if err := app.view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	app.layout(t, float64(size))
	return app
}

func (a *backgroundApp) layout(t *testing.T, size float64) {
	t.Helper()
	if err := a.view.Layout(fluidui.Rect{W: size, H: size}); err != nil {
		t.Fatal(err)
	}
}

func (a *backgroundApp) frame() FrameReport {
	a.canvas.b.BeginFrame()
	a.canvas.r.Clear()
	a.view.Draw(a.canvas.r)
	return a.canvas.b.EndFrame()
}

// A view file, through the compiler that a window uses, follows a theme change with
// nothing compiled again: colours, gradient stops and borders are theme colours to the
// end, and the retained frame sees that they changed.
func TestViewBackgroundFollowsATheme(t *testing.T) {
	light, dark := fluidui.NeutralLight(), fluidui.NeutralDark()
	if light.Primary == dark.Primary || light.Card == dark.Card || light.Muted == dark.Muted {
		t.Fatal("these themes cannot show a change")
	}
	root := &viewdoc.Node{ID: "root", Type: "column", Props: map[string]any{"gap": "0px", "padding": "0px"}, Style: map[string]string{"width": "100%", "height": "100%"}, Children: []*viewdoc.Node{
		{ID: "solid", Type: "column", Style: map[string]string{"height": "40px", "background": "var(--w-accent)"}},
		{ID: "gradient", Type: "column", Style: map[string]string{"height": "40px", "background": "linear-gradient(90deg, var(--w-surface-2), var(--w-surface-2))"}},
		{ID: "layered", Type: "column", Style: map[string]string{"height": "20px", "background": "var(--w-accent) linear-gradient(90deg, #00000000, #00000000)"}},
		{ID: "inked", Type: "column", Style: map[string]string{"height": "20px", "color": "#ff0000", "background": "var(--w-accent)"}},
	}}
	widgets, issues, err := viewdoc.BuildWidgetsWithOptions(&viewdoc.Window{ID: "w", Root: root, Width: 80, Height: 120}, "", viewdoc.RenderOptions{Theme: &light})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 0 {
		t.Fatalf("%+v", issues)
	}
	canvas := newSurfaceCanvas(t, 120, 1)
	view := fluidui.NewUI()
	defer view.Close()
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 120, H: 120}); err != nil {
		t.Fatal(err)
	}
	for _, theme := range []fluidui.Theme{light, dark, light} {
		if err := canvas.r.SetTheme(theme); err != nil {
			t.Fatal(err)
		}
		canvas.b.BeginFrame()
		canvas.r.Clear()
		view.Draw(canvas.r)
		canvas.b.EndFrame()
		for at, want := range map[[2]int]color.NRGBA{{40, 20}: theme.Primary, {40, 60}: theme.Muted, {40, 90}: theme.Primary, {40, 110}: theme.Primary} {
			if got := canvas.at(at[0], at[1]); !near(got, rgba(want), 2) {
				t.Fatalf("dark=%v at %v: got %v, want %v", theme.Dark, at, got, want)
			}
		}
	}
}

func TestViewMissingBackgroundImageStillPaintsItsColor(t *testing.T) {
	theme := fluidui.NeutralLight()
	root := &viewdoc.Node{ID: "root", Type: "column", Style: map[string]string{"background": "#ff0000 url(gone.png)", "background-size": "cover"}}
	resolver := viewdoc.NewAssetResolver(t.TempDir())
	widgets, issues, err := viewdoc.BuildWidgetsWithOptions(&viewdoc.Window{ID: "w", Root: root, Width: 32, Height: 32}, "", viewdoc.RenderOptions{Theme: &theme, ResolveImage: resolver})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].Property != "background" || !strings.Contains(issues[0].Message, "gone.png") {
		t.Fatalf("%+v", issues)
	}
	canvas := newSurfaceCanvas(t, 32, 1)
	view := fluidui.NewUI()
	defer view.Close()
	if err := view.AddWidgets(widgets...); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 32, H: 32}); err != nil {
		t.Fatal(err)
	}
	view.Draw(canvas.r)
	if p := canvas.at(16, 16); p != rgba(pureRed) {
		t.Fatalf("%v", p)
	}
}

// Everything a backend can reuse from the last frame has to notice a new image.
func TestChangingAnImageRepaintsARetainedFrame(t *testing.T) {
	red, blue := solidBitmap(t, 4, 4, pureRed), solidBitmap(t, 4, 4, pureBlue)
	panel := fluidui.FlexColumn().ID("panel").WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)).Background(fluidui.BitmapFill(red))
	app := newBackgroundApp(t, 48, 1, fluidui.FlexColumn(panel).ID("root"))
	app.frame()
	if p := app.canvas.at(16, 16); p != rgba(pureRed) {
		t.Fatalf("first frame: %v", p)
	}
	idle := app.frame()
	w, _ := app.view.Lookup("panel")
	w.Surface.Fill = fluidui.BitmapFill(blue)
	report := app.frame()
	if p := app.canvas.at(16, 16); p != rgba(pureBlue) {
		t.Fatalf("after the change: %v (idle %+v, change %+v)", p, idle, report)
	}
	w.Surface.Fill = fluidui.BitmapFill(blue).Fit(fluidui.ImageNone).Repeat(fluidui.NoRepeat).Position(0, 0)
	app.frame()
	if p := app.canvas.at(2, 2); p != rgba(pureBlue) {
		t.Fatalf("the tile after a fit change: %v", p)
	}
	if p := app.canvas.at(30, 30); p == rgba(pureBlue) {
		t.Fatalf("past the tile after a fit change: %v", p)
	}
}

func TestIdleImageFramesUploadNothing(t *testing.T) {
	panel := fluidui.FlexColumn().ID("panel").WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)).Background(fluidui.BitmapFill(checker(t, 256)))
	app := newBackgroundApp(t, 48, 1, fluidui.FlexColumn(panel).ID("root"))
	app.frame()
	before := app.canvas.b.Stats().TextureUploads
	for range 10 {
		app.frame()
	}
	if after := app.canvas.b.Stats().TextureUploads; after != before {
		t.Fatalf("idle frames uploaded %d textures", after-before)
	}
}

func TestImageBackgroundWithOpacity(t *testing.T) {
	panel := fluidui.FlexColumn().ID("panel").WithWidth(fluidui.Px(32)).WithHeight(fluidui.Px(32)).WithOpacity(.5).
		Background(fluidui.BitmapFill(solidBitmap(t, 4, 4, pureRed)).Over(fluidui.Solid(pureBlue)))
	app := newBackgroundApp(t, 48, 1, fluidui.FlexColumn(panel).ID("root"))
	app.frame()
	// red hides the blue under it, and the whole goes half over the white window
	if p := app.canvas.at(16, 16); !near(p, [4]int{255, 128, 128, 255}, 3) {
		t.Fatalf("half opaque: %v", p)
	}
}

func TestGlassRefractsAnImageBackground(t *testing.T) {
	pane := fluidui.FlexColumn().ID("pane").WithWidth(fluidui.Px(40)).WithHeight(fluidui.Px(40)).WithGlass(fluidui.GlassOptions{Radius: 8})
	root := fluidui.FlexColumn(pane).ID("root").WithWidth(fluidui.Px(64)).WithHeight(fluidui.Px(64)).Background(fluidui.BitmapFill(solidBitmap(t, 4, 4, pureRed)))
	app := newBackgroundApp(t, 64, 1, root)
	app.frame()
	if p := app.canvas.at(20, 20); p[0] < 150 || p[0] <= p[1] || p[0] <= p[2] {
		t.Fatalf("glass does not show the image behind it: %v", p)
	}
	if p := app.canvas.at(56, 56); p != rgba(pureRed) {
		t.Fatalf("outside the glass: %v", p)
	}
}

func TestBackgroundsShowOnEveryKindOfContainer(t *testing.T) {
	borealis, _ := skins.Lookup(skins.Borealis)
	australis, _ := skins.Lookup(skins.Australis)
	families := map[string]fluidui.Skin{"plain": nil, "borealis": borealis.Skin, "australis": australis.Skin}
	sized := func(e fluidui.Element) fluidui.Element { return e.WithWidth(fluidui.Px(60)).WithHeight(fluidui.Px(60)) }
	for family, skin := range families {
		for name, element := range map[string]func(fluidui.Paint) fluidui.Element{
			"flex":   func(p fluidui.Paint) fluidui.Element { return sized(fluidui.FlexColumn().ID("box")).Background(p) },
			"row":    func(p fluidui.Paint) fluidui.Element { return sized(fluidui.FlexRow().ID("box")).Background(p) },
			"card":   func(p fluidui.Paint) fluidui.Element { return sized(fluidui.Card().ID("box")).Background(p) },
			"scroll": func(p fluidui.Paint) fluidui.Element { return sized(fluidui.ScrollArea().ID("box")).Background(p) },
		} {
			t.Run(fmt.Sprint(family, "/", name), func(t *testing.T) {
				app := &backgroundApp{canvas: newSurfaceCanvas(t, 80, 1), view: fluidui.NewUI()}
				t.Cleanup(app.view.Close)
				app.view.SetSkin(skin)
				app.view.MeasureWidget = app.canvas.r.MeasureWidget
				if err := app.view.AddTree(fluidui.FlexColumn(element(fluidui.BitmapFill(solidBitmap(t, 4, 4, pureRed)))).ID("root")); err != nil {
					t.Fatal(err)
				}
				app.layout(t, 80)
				app.frame()
				if p := app.canvas.at(30, 30); p != rgba(pureRed) {
					t.Fatalf("%v", p)
				}
			})
		}
	}
}

func TestBackgroundFillsAnOverlaysPanel(t *testing.T) {
	for name, element := range map[string]fluidui.Element{
		"dialog": fluidui.Dialog().ID("panel").Title("Title").Open(),
		"sheet":  fluidui.Sheet().ID("panel").Title("Title").Open(),
	} {
		t.Run(name, func(t *testing.T) {
			panel := element.Background(fluidui.Solid(pureRed))
			app := newBackgroundApp(t, 400, 1, fluidui.FlexColumn(panel).ID("root"))
			// (overlay transitions start from nothing; two frames at a late clock end them)
			app.view.ReducedMotion = true
			app.frame()
			app.view.AnimationTime = 10
			app.layout(t, 400)
			app.frame()
			w, _ := app.view.Lookup("panel")
			b := w.Bounds
			if p := app.canvas.at(int(b.X+b.W/2), int(b.Y+b.H-12)); p[0] < 200 || p[1] > 60 {
				t.Fatalf("panel at %+v: %v", b, p)
			}
		})
	}
}
