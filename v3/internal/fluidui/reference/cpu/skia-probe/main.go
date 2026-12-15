// skia-probe is a historical CPU raster geometry comparison, not a GPU test.
package main

import (
	"flag"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

func main() {
	library := flag.String("library", filepath.Join("native", "skia", "chromium", skia.LibraryName), "local Skia shared library")
	flag.Parse()
	s, err := skia.New(*library, 772, 636)
	if err != nil {
		log.Fatal(err)
	}
	defer s.Close()
	s.Clear(0xffffffff)
	s.RoundedRect(32, 80, 108, 36, 8, 0xff171717)
	actual := s.Image()
	f, err := os.Open("artifacts/browser-light.png")
	if err != nil {
		log.Fatal(err)
	}
	expected, err := png.Decode(f)
	f.Close()
	if err != nil {
		log.Fatal(err)
	}
	pixels, different := 0, 0
	for y := 80; y < 116; y++ {
		for x := 32; x < 140; x++ {
			// This probe checks geometry and antialiasing. Font and component coverage are separate work.
			if x >= 44 && x < 128 && y >= 87 && y < 110 {
				continue
			}
			pixels++
			a := color.NRGBAModel.Convert(actual.At(x, y))
			b := color.NRGBAModel.Convert(expected.At(x, y))
			if a != b {
				different++
			}
		}
	}
	out, err := os.Create("artifacts/skia-probe.png")
	if err != nil {
		log.Fatal(err)
	}
	if err = png.Encode(out, actual); err != nil {
		log.Fatal(err)
	}
	out.Close()
	fmt.Printf("Skia rounded button: %d/%d geometry pixels differ from browser\n", different, pixels)
}
