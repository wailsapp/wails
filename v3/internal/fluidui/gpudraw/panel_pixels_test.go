//go:build gpu_pixels

package gpudraw

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

var (
	panelGreen = color.NRGBA{R: 30, G: 200, B: 90, A: 255}
	panelFill  = fluidui.LinearFill(135, color.NRGBA{R: 240, G: 120, B: 40, A: 255}, color.NRGBA{R: 120, G: 40, B: 220, A: 255})
)

// panelPhoto is a picture with no flat part, so that a crop or a lost corner shows.
func panelPhoto(t *testing.T) *fluidui.Bitmap {
	t.Helper()
	pixels := image.NewNRGBA(image.Rect(0, 0, 256, 256))
	for y := range 256 {
		for x := range 256 {
			wave := uint8(127 + 120*math.Sin(float64(x+y)/18))
			pixels.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: wave, B: uint8(255 - y), A: 255})
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		t.Fatal(err)
	}
	return bitmap
}

func panelApp(t *testing.T, family skins.Family, theme fluidui.Theme, size int, root fluidui.Element) *backgroundApp {
	t.Helper()
	app := &backgroundApp{canvas: newSurfaceCanvas(t, size, 2), view: fluidui.NewUI()}
	t.Cleanup(app.view.Close)
	app.canvas.r.Theme = theme
	app.view.SetSkin(family.Skin)
	app.view.ReducedMotion = true
	app.view.MeasureWidget = app.canvas.r.MeasureWidget
	if err := app.view.AddTree(root); err != nil {
		t.Fatal(err)
	}
	app.layout(t, float64(size))
	app.frame()
	app.view.AnimationTime = 10
	app.layout(t, float64(size))
	app.frame()
	return app
}

// keepPicture writes the frame where PANEL_PICTURES says, for a person to look at.
func keepPicture(t *testing.T, app *backgroundApp, name string) {
	t.Helper()
	folder := os.Getenv("PANEL_PICTURES")
	if folder == "" {
		return
	}
	size := app.canvas.size
	pixels := textImagePixels(app.canvas.b.Image())
	picture := image.NewRGBA(image.Rect(0, 0, size, size))
	copy(picture.Pix, pixels)
	file, err := os.Create(filepath.Join(folder, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := png.Encode(file, picture); err != nil {
		t.Fatal(err)
	}
}

// bleed is a child that fills the width of its panel from the top, to the corners.
func bleed(id string, fill fluidui.Paint) fluidui.Element {
	return fluidui.FlexColumn().ID(id).Fluid().Height(fluidui.Px(70)).NoShrink().Background(fill)
}

func panelCard(id string, fill fluidui.Paint, child fluidui.Paint, clip bool) fluidui.Element {
	layout := fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(190), Height: fluidui.Px(130), NoShrink: true}
	return fluidui.NewCard(fluidui.CardProps{Layout: &layout}, bleed(id+"-top", child), fluidui.Text("Hello").ID(id+"-text")).ID(id).Background(fill).ClipContent(clip)
}

func families(t *testing.T) []struct {
	name   string
	family skins.Family
	theme  fluidui.Theme
} {
	t.Helper()
	borealis, _ := skins.Lookup(skins.Borealis)
	australis, _ := skins.Lookup(skins.Australis)
	return []struct {
		name   string
		family skins.Family
		theme  fluidui.Theme
	}{{"borealis-light", borealis, borealis.Light}, {"borealis-dark", borealis, borealis.Dark}, {"australis-light", australis, australis.Light}, {"australis-dark", australis, australis.Dark}}
}

// physical reads a logical point of a 2x canvas, a little inside the pixel asked for.
func (a *backgroundApp) physical(x, y float64) [4]int { return a.canvas.at(int(x*2)+1, int(y*2)+1) }

func TestPanelsWithBackgroundAndClip(t *testing.T) {
	photo := panelPhoto(t)
	green := fluidui.Solid(panelGreen)
	image := fluidui.BitmapFill(photo)
	for _, look := range families(t) {
		t.Run(look.name, func(t *testing.T) {
			root := fluidui.FlexColumn(
				fluidui.FlexRow(panelCard("a", panelFill, green, false), panelCard("b", panelFill, green, true), panelCard("c", image, green, false)).ID("first").Gap(24),
				fluidui.FlexRow(panelCard("d", image, green, true), panelCard("e", panelFill, image, false), panelCard("f", panelFill, image, true)).ID("second").Gap(24),
				fluidui.FlexRow(
					fluidui.Card(bleed("g-top", green)).ID("g").Size(190, 130).Padding(0).Background(panelFill).Radius(28).Border(4, fluidui.Solid(fluidui.ColorPrimary)).Shadow(fluidui.Elevation(3)...).ClipContent(),
					fluidui.FlexColumn(bleed("h-top", image)).ID("h").Size(190, 130).Radius(28).Border(4, fluidui.Solid(fluidui.ColorPrimary)).ClipContent(),
					fluidui.Card(fluidui.Card(bleed("i-top", green)).ID("i-inner").Fluid().Grow(1).Padding(0).Radius(40).ClipContent()).ID("i").Size(190, 130).Padding(10).Radius(20).ClipContent(),
				).ID("third").
					Gap(24),
			).ID("root").
				Size(700, 560).Padding(32).Gap(32).Background(fluidui.Solid(fluidui.ColorBackground))
			app := panelApp(t, look.family, look.theme, 700, root)
			keepPicture(t, app, "cards-"+look.name)

			bounds := func(id string) fluidui.Rect {
				b, ok := app.view.Bounds(id)
				if !ok {
					t.Fatalf("no %s", id)
				}
				return b
			}
			background := app.physical(4, 4)
			// The corner: the child's without the clip, the page's with it.
			a, b := bounds("a"), bounds("b")
			if p := app.physical(a.X+1, a.Y+1); !near(p, rgba(panelGreen), 12) {
				t.Fatalf("an unclipped child stopped at the corner: %v", p)
			}
			if p := app.physical(b.X+1, b.Y+1); !near(p, background, 30) {
				t.Fatalf("a clipped corner shows %v, the page is %v", p, background)
			}
			// The border stays on top of a child beside it.
			if p := app.physical(b.X, b.Y+30); near(p, rgba(panelGreen), 60) {
				t.Fatalf("the child is over the border: %v", p)
			}
			// The child stays inside it, right up to the border.
			if p := app.physical(b.X+2, b.Y+30); !near(p, rgba(panelGreen), 12) {
				t.Fatalf("the child stops short of the border: %v", p)
			}
			// Below the child, the fill goes to the skin's corners.
			if p := app.physical(b.X+b.W/2, b.Y+b.H-20); near(p, background, 30) {
				t.Fatalf("no fill: %v", p)
			}
		})
	}
}

func TestDialogsWithBackgroundAndClip(t *testing.T) {
	photo := panelPhoto(t)
	image := fluidui.BitmapFill(photo)
	for _, look := range families(t) {
		for _, fill := range []struct {
			name  string
			paint fluidui.Paint
		}{{"gradient", panelFill}, {"image", image}} {
			for _, clip := range []bool{false, true} {
				name := fmt.Sprintf("dialog-%s-%s-clip-%v", look.name, fill.name, clip)
				t.Run(name, func(t *testing.T) {
					build := func(paint *fluidui.Paint) fluidui.Element {
						// A child wider than the panel, down past its bottom corners.
						foot := fluidui.FlexColumn().ID("foot").Size(700, 90).NoShrink().Margin(40, 0, -60, -60).Background(fluidui.Solid(panelGreen))
						panel := fluidui.Dialog(foot).ID("panel").Title("Title").Description("Some words").Open().ClipContent(clip)
						if paint != nil {
							panel = panel.Background(*paint)
						}
						return fluidui.FlexColumn(panel).ID("root").Size(520, 520)
					}
					app := panelApp(t, look.family, look.theme, 520, build(&fill.paint))
					keepPicture(t, app, name)
					w, _ := app.view.Lookup("panel")
					b := w.Bounds
					// The panel's own shadow is the skin's, background or not. It is in the
					// picture only with the clip on: otherwise the child covers it.
					shadow := app.physical(b.X+b.W/2, b.Y+b.H+4)
					plain := panelApp(t, look.family, look.theme, 520, build(nil))
					if want := plain.physical(b.X+b.W/2, b.Y+b.H+4); !near(shadow, want, 2) {
						t.Fatalf("the shadow changed: %v, %v", shadow, want)
					}
					// (A black shadow on a dark scrim moves a pixel by a level at most, so it can
					// be measured only in light themes. TestClipContentClipsChildrenToThePanel
					// has the dark ones, as calls.)
					if far := app.physical(b.X+b.W/2, b.Y+b.H+60); clip && !look.theme.Dark && near(shadow, far, 2) {
						t.Fatalf("no shadow outside the clip: %v, %v", shadow, far)
					}
					corner := app.physical(b.X+1, b.Y+b.H-2)
					if green := near(corner, rgba(panelGreen), 12); green == clip {
						t.Fatalf("clip %v: the corner is %v", clip, corner)
					}
					if p := app.physical(b.X+b.W/2, b.Y+b.H-3); !near(p, rgba(panelGreen), 12) {
						t.Fatalf("the child stops short of the edge: %v", p)
					}
					if p := app.physical(b.X+b.W/2, b.Y+b.H+2); near(p, rgba(panelGreen), 60) != !clip {
						t.Fatalf("clip %v: below the panel is %v", clip, p)
					}
				})
			}
		}
	}
}

// A retained frame moves what is in a scroll area. What it shows has to be what a whole
// drawing shows, with rounded clips in the content and one inside another.
func TestClippedContentScrollsInARetainedFrame(t *testing.T) {
	photo := panelPhoto(t)
	for _, look := range families(t) {
		t.Run(look.name, func(t *testing.T) {
			tree := func() fluidui.Element {
				nested := fluidui.Card(bleed("n-top", fluidui.BitmapFill(photo))).ID("n").Fluid().Height(fluidui.Px(90)).Padding(0).Radius(30).ClipContent()
				rows := []fluidui.Element{}
				for i := range 6 {
					id := fmt.Sprint("c", i)
					card := panelCard(id, panelFill, fluidui.Solid(panelGreen), true)
					if i == 2 {
						card = fluidui.Card(nested).ID(id).Size(190, 130).Padding(8).Background(panelFill).ClipContent()
					}
					rows = append(rows, card)
				}
				content := fluidui.FlexColumn(rows...).ID("content").Fluid().Gap(16).Padding(12)
				return fluidui.FlexColumn(fluidui.ScrollArea(content).ID("area").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(300)})).ID("root").Size(320, 320).Background(fluidui.Solid(fluidui.ColorBackground))
			}
			retained := panelApp(t, look.family, look.theme, 320, tree())
			for _, offset := range []float64{20, 55, 90, 140, 200} {
				if err := retained.view.ScrollTo("area", 0, offset); err != nil {
					t.Fatal(err)
				}
				retained.layout(t, 320)
				retained.frame()
				retained.view.AnimationTime += 10
			}
			keepPicture(t, retained, "scrolled-"+look.name)
			whole := panelApp(t, look.family, look.theme, 320, tree())
			if err := whole.view.ScrollTo("area", 0, 200); err != nil {
				t.Fatal(err)
			}
			whole.layout(t, 320)
			whole.frame()
			differ := 0
			for y := 0; y < retained.canvas.size; y += 3 {
				for x := 0; x < retained.canvas.size; x += 3 {
					if !near(retained.canvas.at(x, y), whole.canvas.at(x, y), 4) {
						differ++
					}
				}
			}
			if differ != 0 {
				t.Fatalf("%d sampled pixels differ from a whole drawing", differ)
			}
		})
	}
}

// Scaled and turned, a clip stays on the box it belongs to.
func TestAClipTurnsWithItsElement(t *testing.T) {
	for _, look := range families(t) {
		t.Run(look.name, func(t *testing.T) {
			turned := panelCard("a", panelFill, fluidui.Solid(panelGreen), true).WithTransform(fluidui.Transform{ScaleX: .8, ScaleY: .8, Rotation: 18, OriginX: .5, OriginY: .5})
			shadowed := fluidui.FlexColumn(bleed("b-top", fluidui.Solid(panelGreen))).ID("b").Size(190, 130).Radius(30).Background(panelFill).Shadow(fluidui.Elevation(3)...).ClipContent().WithOpacity(.6)
			root := fluidui.FlexRow(turned, shadowed).ID("root").Size(520, 300).Padding(50).Gap(40).Background(fluidui.Solid(fluidui.ColorBackground))
			app := panelApp(t, look.family, look.theme, 520, root)
			keepPicture(t, app, "turned-"+look.name)
		})
	}
}
