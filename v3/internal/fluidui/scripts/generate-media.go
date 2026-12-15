//go:build ignore

// Generate deterministic, original raster fixtures shared by Go and Chromium.
package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
)

func main() {
	if err := os.MkdirAll("assets/media", 0755); err != nil {
		panic(err)
	}
	palettes := [][4]color.NRGBA{
		{{R: 225, G: 215, B: 196, A: 255}, {R: 231, G: 174, B: 88, A: 255}, {R: 145, G: 105, B: 82, A: 255}, {R: 73, G: 79, B: 62, A: 255}},
		{{R: 217, G: 231, B: 224, A: 255}, {R: 218, G: 200, B: 140, A: 255}, {R: 124, G: 158, B: 140, A: 255}, {R: 51, G: 90, B: 78, A: 255}},
		{{R: 210, G: 216, B: 232, A: 255}, {R: 228, G: 198, B: 179, A: 255}, {R: 137, G: 146, B: 175, A: 255}, {R: 60, G: 73, B: 114, A: 255}},
	}
	names := []string{"copper", "sage", "indigo"}
	for i, p := range palettes {
		im := image.NewNRGBA(image.Rect(0, 0, 320, 180))
		for y := 0; y < 180; y++ {
			for x := 0; x < 320; x++ {
				c := p[0]
				if (x-236)*(x-236)+(y-49)*(y-49) < 25*25 {
					c = p[1]
				}
				if y > 100+(x-150)*(x-150)/700 {
					c = p[2]
				}
				if y > 138-(x-20)*(x-20)/1100 {
					c = p[3]
				}
				im.SetNRGBA(x, y, c)
			}
		}
		save("assets/media/"+names[i]+".png", im)
	}
	alpha := image.NewNRGBA(image.Rect(0, 0, 80, 80))
	for y := 8; y < 72; y++ {
		for x := 8; x < 72; x++ {
			if (x/16+y/16)%2 == 0 {
				alpha.SetNRGBA(x, y, color.NRGBA{R: 92, G: 143, B: 198, A: 128})
			} else {
				alpha.SetNRGBA(x, y, color.NRGBA{R: 199, G: 107, B: 87, A: 224})
			}
		}
	}
	save("assets/media/alpha.png", alpha)
}
func save(path string, im image.Image) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	if err = png.Encode(f, im); err != nil {
		panic(err)
	}
	if err = f.Close(); err != nil {
		panic(err)
	}
}
