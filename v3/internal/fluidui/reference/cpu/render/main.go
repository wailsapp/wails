// render is a historical CPU raster comparison utility. It is deliberately
// outside cmd and application setup defaults; its pixels are not GPU evidence.
package main

import (
	"flag"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image/png"
	"log"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/gallery"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func main() {
	view := flag.String("view", "controls", "flex, controls, groups, selection, scroll, variety, content, media, calendar, command, sheet, alertdialog, structure, otp, inputgroup, hovercard, buttongroup, combobox, contextmenu, overlays, dialog or menus reference scene")
	backend := flag.String("backend", "skia", "skia or cairo raster backend")
	library := flag.String("skia-library", skia.DefaultLibrary(), "local Skia shared library")
	profile := flag.String("profile", string(skia.DefaultProfile()), "Skia raster profile: chromium-linux, chromium-macos or chromium-windows")
	dark := flag.Bool("dark", false, "neutral dark theme")
	output := flag.String("png", "artifacts/go-light.png", "PNG destination")
	width := flag.Int("width", 772, "logical viewport width")
	height := flag.Int("height", 636, "logical viewport height")
	scale := flag.Float64("scale", 1, "device pixel ratio")
	font := flag.String("font", "assets/Inter.ttf", "Inter font file")
	flag.Parse()
	path, err := filepath.Abs(*font)
	if err != nil {
		log.Fatal(err)
	}
	theme := fluidui.NeutralLight()
	if *dark {
		theme = fluidui.NeutralDark()
	}
	var r *fluidui.Renderer
	if *backend == "skia" {
		r, err = fluidui.NewSkiaRenderer(uihost.Key{}, int(float64(*width)**scale), int(float64(*height)**scale), *scale, theme, skia.Options{Library: *library, FontFile: path, Profile: skia.Profile(*profile)})
	} else if *backend == "cairo" {
		if *profile != string(skia.DefaultProfile()) {
			log.Fatal("--profile requires --backend skia")
		}
		if err = fluidui.RegisterFont(path); err != nil {
			log.Fatal(err)
		}
		r, err = fluidui.NewRenderer(int(float64(*width)**scale), int(float64(*height)**scale), *scale, theme)
	} else {
		log.Fatalf("unknown backend %q", *backend)
	}
	if err != nil {
		log.Fatal(err)
	}
	defer r.Close()
	app, paint, err := gallery.GalleryView(*view, theme)
	if err != nil {
		log.Fatal(err)
	}
	app.MeasureWidget = r.MeasureWidget
	if err = app.Layout(fluidui.Rect{W: float64(*width), H: float64(*height)}); err != nil {
		log.Fatal(err)
	}
	r.Clear()
	paint(r)
	app.Draw(r)
	if err = os.MkdirAll(filepath.Dir(*output), 0755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(*output)
	if err != nil {
		log.Fatal(err)
	}
	if err = png.Encode(f, r.Image()); err != nil {
		log.Fatal(err)
	}
	if err = f.Close(); err != nil {
		log.Fatal(err)
	}
}
