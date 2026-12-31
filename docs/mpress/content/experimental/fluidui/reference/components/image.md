---
title: "Image"
description: "An image shows a bitmap or an SVG, from memory or loaded in the background from a path or a data:image URL. By default only files under the working directory can be loaded and nothing is downloaded; UI.SetImageLoader changes that. An SVG draws as a vector at any size and plays its CSS animations when it is shown, repeating those set to repeat. Fit chooses how it fills its box, and Radius rounds the corners."
slug: "experimental/fluidui/reference/components/image"
sourcePath: "experimental/fluidui/reference/components/image.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-dark.webp?theme=dark" alt="A blue, purple and teal gradient picture drawn twice with rounded corners, once as a wide 16:9 rectangle and once as a square, both cropped to fill, and beside them an SVG of a purple circle holding a white tick" width="722" height="244">
<img src="/assets/fluidui/reference/image-light.webp?theme=light" alt="A blue, purple and teal gradient picture drawn twice with rounded corners, once as a wide 16:9 rectangle and once as a square, both cropped to fill, and beside them an SVG of a purple circle holding a white tick" width="722" height="244">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func imageExample() fluidui.Element {
	// Any image.Image becomes a Bitmap. fluidui.LoadBitmap reads one from a file, and
	// ImageProps.Source loads one in the background by path or data:image URL.
	canvas := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			canvas.Set(x, y, color.NRGBA{R: uint8(40 + x/3), G: uint8(90 + y/2), B: 200, A: 255})
		}
	}
	photo, _ := fluidui.NewBitmap(canvas)
	// An SVG draws as a vector, so it stays sharp at any size.
	tick, _ := fluidui.DecodeSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">
		<circle cx="24" cy="24" r="22" fill="#6d4aff"/>
		<path d="M14 25l7 7 13-15" fill="none" stroke="#fff" stroke-width="4"/>
	</svg>`))
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(240)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: photo, Fit: fluidui.ImageCover, Radius: 12}).
			WithWidth(fluidui.Px(135)).WithHeight(fluidui.Px(135)),
		fluidui.NewImage(fluidui.ImageProps{Image: tick, Fit: fluidui.ImageContain}).
			WithWidth(fluidui.Px(72)).WithHeight(fluidui.Px(72)))
}
```

## API

### NewImage

```go
func NewImage(props ImageProps) Element
```

NewImage shows a picture: a bitmap, or an SVG, which draws as a vector and plays its CSS animations. Give it Image, or a Source to load in the background, and size it with its flex style; Fit chooses how the picture fills that box.

### ImageProps

```go
type ImageProps struct {
	Image *Bitmap
	// Source names a picture to load, off the UI thread, as Widget.ImageSource does.
	// Image shows until it has loaded, and a placeholder if there is none.
	Source string
	Fit    ImageFit
	Radius float64
}
```

ImageProps is what an image shows. An SVG (see DecodeSVG, or a Source ending in .svg or a data:image/svg+xml URL) draws as a vector at any size and plays its CSS animations from when it is first shown, as many times as each one says, or shows where they end when motion is reduced. currentColor in it is the theme's foreground.

### ImageFit

```go
type ImageFit string
```

ImageFit follows CSS object-fit with centred object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### NewBitmap

```go
func NewBitmap(source image.Image) (*Bitmap, error)
```

### LoadBitmap

```go
func LoadBitmap(path string) (*Bitmap, error)
```

### DecodeBitmap

```go
func DecodeBitmap(reader io.Reader) (*Bitmap, error)
```

DecodeBitmap supports PNG, JPEG, GIF (its first frame) and SVG (see DecodeSVG), plus formats registered by the application with image.RegisterFormat.

### DecodeSVG

```go
func DecodeSVG(data []byte) (*Bitmap, error)
```

DecodeSVG reads an SVG into a bitmap that draws as a vector at any size, and plays its CSS animations when an image shows it. Its Size is the SVG's width and height, or its viewBox's. Its Pixels are its finished picture at that size.

### Bitmap

```go
type Bitmap struct {
	// contains filtered or unexported fields
}
```

Bitmap is an immutable copy of decoded pixels. Share it across widgets and renderers; it owns no native resources and needs no Close call.

#### Methods

```go
func (b *Bitmap) Pixels() *image.RGBA
```

Pixels is the bitmap's decoded image, for a drawing backend. It is shared and must not be changed.

```go
func (b *Bitmap) Size() (width, height int)
```


To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImage`, with any name above.
