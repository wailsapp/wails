package gallery

import (
	_ "embed"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// wails-logo.svg is the animated Wails logo, with its letters in currentColor so
// that they take the theme's text colour.
//
//go:embed wails-logo.svg
var wailsLogoSVG []byte

var wailsLogo = mustDecodeSVG(wailsLogoSVG)

func mustDecodeSVG(data []byte) *fluidui.Bitmap {
	bitmap, err := fluidui.DecodeSVG(data)
	if err != nil {
		panic(err)
	}
	return bitmap
}
