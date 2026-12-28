//go:build (windows && !server) || (darwin && !ios)

package main

import (
	"fmt"
	"image/color"
	"image/png"
	"os"
)

func verifyCapture(path string) error {
	if path == "" {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return err
	}
	background, tile := false, false
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y += 8 {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x += 8 {
			pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			background = background || pixel == (color.RGBA{35, 40, 49, 255})
			tile = tile || pixel == (color.RGBA{51, 102, 153, 255})
			if background && tile {
				fmt.Printf("CAPTURE_PASS width=%d height=%d background=true shared_tile=true\n", img.Bounds().Dx(), img.Bounds().Dy())
				return nil
			}
		}
	}
	return fmt.Errorf("capture pixels differ: background=%t shared_tile=%t", background, tile)
}
