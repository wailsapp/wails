package nanoui

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

// ImageProps configures a NanoUI image presentation. Zero Fit selects
// fluidui.ImageContain so the image is fitted inside its configured bounds without
// changing its aspect ratio. Radius is a logical-pixel corner radius; zero
// leaves square corners. Nil Opacity is fully opaque.
//
// Label supplies the accessible name for a meaningful image. Without a label
// (or description) the image is treated as decorative presentation content.
type ImageProps struct {
	// Image is a decoded FluidUI bitmap. Use fluidui.DecodeBitmap or fluidui.LoadBitmap so
	// PNG, JPEG and GIF data share the native decoder and renderer.
	Image *fluidui.Bitmap
	// Fit selects the CSS-like object fit. Empty selects fluidui.ImageContain.
	Fit fluidui.ImageFit
	// Radius rounds and clips the image bounds. Negative and non-finite values
	// are treated as zero.
	Radius float64
	// Opacity is the group opacity in [0, 1]. Nil is 1. Values are clamped, and
	// NaN is treated as fully opaque.
	Opacity *float64
	// Label and Description provide accessibility semantics. A labelled image is
	// exposed as text content; an unlabelled one is marked presentation-only.
	Label, Description string
}

// NewImage creates a native NanoUI image. It reuses FluidUI's ImageKind widget,
// bitmap fitting and rounded clipping, so layout, aspect-ratio derivation and
// rendering remain owned by the shared renderer. The image never stretches
// unless ImageFill is requested explicitly.
func NewImage(id string, props ImageProps) fluidui.Element {
	e := fluidui.NewImage(fluidui.ImageProps{
		Image:  props.Image,
		Fit:    normalizedImageFit(props.Fit),
		Radius: normalizedImageRadius(props.Radius),
	}).ID(id)
	if props.Opacity != nil {
		e = e.WithOpacity(normalizedImageOpacity(*props.Opacity))
	}
	options := &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityPresentation, Description: props.Description}
	if props.Label != "" || props.Description != "" {
		options.Role = fluidui.AccessibilityText
	}
	if props.Label != "" {
		label := props.Label
		options.Label = &label
	}
	e.Widget.Accessibility = options
	return e
}

func normalizedImageFit(fit fluidui.ImageFit) fluidui.ImageFit {
	switch fit {
	case "", fluidui.ImageContain, fluidui.ImageCover, fluidui.ImageFill, fluidui.ImageNone, fluidui.ImageScaleDown:
		if fit == "" {
			return fluidui.ImageContain
		}
		return fit
	default:
		return fluidui.ImageContain
	}
}

func normalizedImageRadius(radius float64) float64 {
	if math.IsNaN(radius) || math.IsInf(radius, 0) || radius < 0 {
		return 0
	}
	return radius
}

func normalizedImageOpacity(opacity float64) float64 {
	if math.IsNaN(opacity) {
		return 1
	}
	return max(0, min(1, opacity))
}
