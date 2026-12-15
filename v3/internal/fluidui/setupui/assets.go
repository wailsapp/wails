package setupui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // the backdrop is a WebP

	"github.com/wailsapp/wails/v3/internal/setupwizard"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// assets are the pictures the web wizard shows, decoded once: its backdrop, its
// logos, and its glyphs in each colour they are drawn in.
type assets struct {
	backdrop             *fluidui.Bitmap
	logoWhite, logoBlack *fluidui.Bitmap
	logos                map[string]*fluidui.Bitmap // logos/<name>.svg
	glyphMu              sync.Mutex
	glyphs               map[glyphKey]*fluidui.Bitmap
}

type glyphKey struct {
	path    string
	viewBox string
	ink     color.NRGBA
}

func loadAssets() (*assets, error) {
	a := &assets{logos: map[string]*fluidui.Bitmap{}, glyphs: map[glyphKey]*fluidui.Bitmap{}}
	backdrop, err := setupwizard.FrontendAsset("digital_wales_master.webp")
	if err != nil {
		return nil, err
	}
	picture, _, err := image.Decode(bytes.NewReader(backdrop))
	if err != nil {
		return nil, fmt.Errorf("backdrop: %w", err)
	}
	if a.backdrop, err = fluidui.NewBitmap(frosted(picture)); err != nil {
		return nil, fmt.Errorf("backdrop: %w", err)
	}
	if a.logoWhite, err = svgAsset("assets/wails-logo-white-text-*.svg"); err != nil {
		return nil, err
	}
	if a.logoBlack, err = svgAsset("assets/wails-logo-black-text-*.svg"); err != nil {
		return nil, err
	}
	for _, name := range []string{"javascript", "typescript", "react", "vue", "svelte"} {
		if a.logos[name], err = svgAsset("logos/" + name + ".svg"); err != nil {
			return nil, err
		}
	}
	return a, nil
}

func svgAsset(pattern string) (*fluidui.Bitmap, error) {
	data, err := setupwizard.FrontendAsset(pattern)
	if err != nil {
		return nil, err
	}
	bitmap, err := fluidui.DecodeSVG(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", pattern, err)
	}
	return bitmap, nil
}

// logo is the Wails logo with its wordmark in the theme's text colour.
func (a *assets) logo(dark bool) *fluidui.Bitmap {
	if dark {
		return a.logoWhite
	}
	return a.logoBlack
}

// glyph is one of the brand glyphs filled with ink, as the web wizard's
// currentColor SVGs are. viewBox is the glyph's own.
func (a *assets) glyph(path, viewBox string, ink color.NRGBA) *fluidui.Bitmap {
	key := glyphKey{path, viewBox, ink}
	a.glyphMu.Lock()
	defer a.glyphMu.Unlock()
	if b, ok := a.glyphs[key]; ok {
		return b
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%s"><path fill="#%02x%02x%02x" fill-opacity="%.3f" d="%s"/></svg>`,
		viewBox, ink.R, ink.G, ink.B, float64(ink.A)/255, path)
	b, err := fluidui.DecodeSVG([]byte(svg))
	if err != nil {
		return nil
	}
	a.glyphs[key] = b
	return b
}

// The glyphs' view boxes.
const (
	box24     = "0 0 24 24"
	dockerBox = "0 0 756.26 596.9"
)

// drawBitmap draws b in bounds, keeping its shape and centred, as the web
// wizard's object-contain images are.
func drawBitmap(r *fluidui.Renderer, bounds fluidui.Rect, b *fluidui.Bitmap) {
	if b != nil {
		_ = r.DrawBitmap(bounds, b, fluidui.ImageContain, 0)
	}
}

// frosted is the backdrop as the web wizard's panels show it through
// backdrop-filter: blur(30-50px). Shrinking it to a few dozen pixels and drawing it
// back up smooths it the same way on every renderer, and costs nothing per frame.
func frosted(picture image.Image) image.Image {
	b := picture.Bounds()
	small := image.NewRGBA(image.Rect(0, 0, 48, 48*b.Dy()/b.Dx()))
	draw.BiLinear.Scale(small, small.Bounds(), picture, b, draw.Src, nil)
	large := image.NewRGBA(image.Rect(0, 0, 960, 960*b.Dy()/b.Dx()))
	draw.CatmullRom.Scale(large, large.Bounds(), small, small.Bounds(), draw.Src, nil)
	return large
}
