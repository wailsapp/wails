// Command backgrounds puts a colour, a gradient and an image on containers, from Go on
// the left of the window and from a view file on the right. The switch at the top
// changes the theme, and everything that names a theme colour follows it.
//
// From v3:
//
//	go run ./internal/fluidui/examples/backgrounds
//	go run ./internal/fluidui/examples/backgrounds -dark
package main

import (
	"embed"
	"flag"
	"image"
	"image/color"
	"io/fs"
	"log"
	"math"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

//go:embed views
var files embed.FS

func main() {
	dark := flag.Bool("dark", false, "start in the dark theme")
	flag.Parse()

	photo, err := fluidui.NewBitmap(largePhoto())
	if err != nil {
		log.Fatal(err)
	}
	bindings := view.NewBindings()
	bindings.Slot("demo.panels", func() fluidui.Element { return panels(photo) })
	folder, err := fs.Sub(files, "views")
	if err != nil {
		log.Fatal(err)
	}
	page, err := view.LoadView(folder, "main.view.json", bindings)
	if err != nil {
		log.Fatal(err)
	}
	if *dark {
		page.SetAppearance(view.AppearanceDark)
	}

	app := application.New(application.Options{
		Name: "Backgrounds",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Content: view.Content(page, view.OnError(func(err error) { log.Print(err) })),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// panels is the Go half of the window.
func panels(photo *fluidui.Bitmap) fluidui.Element {
	label := func(id, text string) fluidui.Element { return fluidui.Text(text).ID(id).FontSize(13).Weight(600) }
	box := func(id, text string) fluidui.Element {
		return fluidui.FlexColumn(label(id+"-label", text)).ID(id).Size(200, 72).Padding(8)
	}
	return fluidui.FlexColumn(
		box("solid", "Solid theme colour").Background(fluidui.Solid(fluidui.ColorMuted)).Radius(12),
		box("linear", "LinearFill at 135").Background(fluidui.LinearFill(135, fluidui.ColorPrimary, fluidui.RGB(0x7c3aed), fluidui.ColorCard)).Radius(12),
		box("radial", "RadialFill").Background(fluidui.RadialFill(fluidui.RGB(0xfde68a), fluidui.Stop(.6, fluidui.RGB(0xf97316)), fluidui.ColorBackground)).Border(1, fluidui.Solid(fluidui.ColorBorder)),
		box("photo", "A 3000px bitmap").Radius(16).Background(fluidui.BitmapFill(photo)).Shadow(fluidui.Elevation(2)...).Border(2, fluidui.Solid(fluidui.ColorPrimary)),
		fluidui.Card(label("card-label", "A card with a tile")).ID("card").Size(200, 72).Radius(12).
			Background(fluidui.TileFill(dots()).Over(fluidui.Solid(fluidui.ColorCard))),
		fluidui.FlexColumn(
			fluidui.FlexColumn(label("glass-label", "Glass over an image")).ID("glass").Size(180, 52).Padding(8).WithGlass(fluidui.GlassOptions{Radius: 12}),
		).ID("under-glass").Size(200, 72).Padding(10).Radius(12).Background(fluidui.BitmapFill(photo).Position(.8, .5)),
	).ID("go").Gap(8)
}

// largePhoto makes a bitmap far larger than anything it is shown in, with fine lines
// that alias if it is drawn without reducing it.
func largePhoto() image.Image {
	const width, height = 3000, 2000
	pixels := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			t := float64(y) / height
			stripe := 18 * math.Sin(float64(x+y)*1.3)
			pixels.Set(x, y, color.RGBA{uint8(40 + 170*t + stripe), uint8(60 + 60*t + stripe), uint8(150 - 60*t + stripe), 255})
		}
	}
	return pixels
}

func dots() *fluidui.Bitmap {
	pixels := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := range 16 {
		for x := range 16 {
			coverage := max(0, min(1, 3-math.Hypot(float64(x)-7.5, float64(y)-7.5)))
			pixels.SetNRGBA(x, y, color.NRGBA{R: 124, G: 58, B: 237, A: uint8(coverage * 180)})
		}
	}
	bitmap, err := fluidui.NewBitmap(pixels)
	if err != nil {
		log.Fatal(err)
	}
	return bitmap
}
