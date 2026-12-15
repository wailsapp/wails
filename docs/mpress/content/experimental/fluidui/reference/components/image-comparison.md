---
title: "Image comparison"
description: "An image comparison lays two images of the same size over each other, with a divider the user drags to reveal one or the other. It suits before and after pictures, and the divider also works with the arrow keys."
slug: "experimental/fluidui/reference/components/image-comparison"
sourcePath: "experimental/fluidui/reference/components/image-comparison.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/image-comparison-dark.webp?theme=dark" alt="A landscape drawn twice, in cool colours at the left of a vertical divider and in warm colours at the right, with Original and Graded labels in the corners and a round handle on the divider" width="828" height="364">
<img src="/assets/fluidui/reference/image-comparison-light.webp?theme=light" alt="A landscape drawn twice, in cool colours at the left of a vertical divider and in warm colours at the right, with Original and Graded labels in the corners and a round handle on the divider" width="828" height="364">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// sampleScene draws a sky, a sun and a hill, in cool or warm colours.
func sampleScene(warm bool) *fluidui.Bitmap {
	sky, sun, hill := color.NRGBA{R: 0x7f, G: 0x9c, B: 0xb8, A: 255}, color.NRGBA{R: 0xf6, G: 0xd8, B: 0xa8, A: 255}, color.NRGBA{R: 0x32, G: 0x4b, B: 0x64, A: 255}
	if warm {
		sky, sun, hill = color.NRGBA{R: 0xe1, G: 0x9a, B: 0x68, A: 255}, color.NRGBA{R: 0xff, G: 0xe4, B: 0xaa, A: 255}, color.NRGBA{R: 0x7c, G: 0x45, B: 0x40, A: 255}
	}
	img := image.NewNRGBA(image.Rect(0, 0, 320, 180))
	draw.Draw(img, img.Bounds(), image.NewUniform(sky), image.Point{}, draw.Src)
	for y := 0; y < 180; y++ {
		for x := 0; x < 320; x++ {
			dx, dy := x-238, y-48
			switch {
			case dx*dx+dy*dy < 23*23:
				img.SetNRGBA(x, y, sun)
			case y > 120+abs(x-96)/3:
				img.SetNRGBA(x, y, hill)
			}
		}
	}
	bitmap, err := fluidui.NewBitmap(img)
	if err != nil {
		panic(fmt.Sprint("sample scene: ", err))
	}
	return bitmap
}

func imageComparisonExample() fluidui.Element {
	// In an app, load photos with fluidui.LoadBitmap; here two drawings stand in for them.
	original, graded := sampleScene(false), sampleScene(true)
	return fluidui.NewImageComparison("grade", fluidui.ImageComparisonProps{
		Label:    "Colour grade",
		Before:   fluidui.ImageComparisonImage{Bitmap: original, Label: "Original"},
		After:    fluidui.ImageComparisonImage{Bitmap: graded, Label: "Graded"},
		Position: 45,
		Height:   220,
	})
}
```

## API

### NewImageComparison

```go
func NewImageComparison(id string, props ImageComparisonProps) Element
```

NewImageComparison composes two aligned bitmap views behind one slider-backed divider. Both images are clipped to the same destination rectangle, so they remain registered when the component or its images have different aspect ratios. A missing, loading or failed side shows the available image whole and disables the divider. Use Into to reach its \*ImageComparison.

### ImageComparisonProps

```go
type ImageComparisonProps struct {
	Label    string
	Before   ImageComparisonImage
	After    ImageComparisonImage
	Position float64
	Step     float64
	Fit      ImageFit
	Height   float64
	OnChange func(float64)
}
```

ImageComparisonProps configures a retained before/after image comparison. Before and After are drawn with identical geometry and the selected ImageFit.

Position is the percentage of the comparison shown by Before, clamped to \[0, 100]. The zero value starts at 0 (only the After image is shown); use 50 for an even split. It can be changed with the pointer, arrow keys, Home, End, the returned controller, or accessibility increment/decrement. Step defaults to 1 percentage point.

Fit defaults to ImageCover. Height defaults to 220 logical pixels. Label is the accessible name of the group and prefixes the divider's name. The divider is a real slider, so its accessible node exposes the 0..100 range and a formatted value such as "40% Before / 60% After".

OnChange runs on the UI goroutine whenever Position changes.

### ImageComparisonImage

```go
type ImageComparisonImage struct {
	Bitmap  *Bitmap
	Label   string
	Loading bool
	Error   string
}
```

ImageComparisonImage is one side of an image comparison. Bitmap is an application-owned immutable asset. Label names the side and defaults to "Before" or "After" according to its position.

Loading and Error describe application-owned loading state. Loading takes precedence over Bitmap; a non-empty Error takes precedence over both. When a side is not ready, the available image is shown whole and the divider is disabled rather than comparing an image with a placeholder.

### ImageFit

```go
type ImageFit string
```

ImageFit follows CSS object-fit with centered object-position.

```go
const (
	ImageFill      ImageFit = "fill"
	ImageContain   ImageFit = "contain"
	ImageCover     ImageFit = "cover"
	ImageNone      ImageFit = "none"
	ImageScaleDown ImageFit = "scale-down"
)
```

### ImageComparison

```go
type ImageComparison struct {
	// contains filtered or unexported fields
}
```

ImageComparison is a retained, focusable image comparison. Element mounts it. Change it through its methods on the UI goroutine.

Pointer: press or drag anywhere in the image to move the divider. Capture is retained when the pointer leaves the component and ends on release, cancel, focus loss, or removal. Keyboard: focus the divider and use Left/Down, Right/Up, Home or End. Assistive technologies receive the same range and increment/decrement actions as a native slider.

Geometry is derived from current bounds on every paint and input event, so the split tracks resize without cached coordinates. The generated slider ID is "\<id>::divider"; the side labels are painted rather than separate widgets.

#### Methods

```go
func (c *ImageComparison) Position() float64
```

Position returns the current Before percentage in \[0, 100].

```go
func (c *ImageComparison) Root() *Widget
```

Root returns the retained comparison group.

```go
func (c *ImageComparison) SetImages(before, after ImageComparisonImage)
```

SetImages replaces both sources and their loading or failure state. A ready pair re-enables the divider. Passing a source with a nil bitmap, Loading set, or Error set keeps the comparison in its unavailable presentation.

```go
func (c *ImageComparison) SetPosition(position float64) bool
```

SetPosition moves the divider, snapping to Step and clamping to \[0, 100]. It reports whether the position changed and calls OnChange on the UI goroutine.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewImageComparison`, with any name above.
