package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/componentref"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/demosurface"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/gpudevice"
	"github.com/wailsapp/wails/v3/internal/fluidui/stage"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// pagePadding is the margin around an example in its picture, and
// pictureScale its pixels per logical pixel: twice, so a picture is sharp at
// the width of the documentation's column.
const (
	pagePadding  = 24
	pictureScale = 2
)

// captureEntry draws one entry's example alone, in Borealis, at pictureScale
// pixels per logical pixel, and writes the frame to path.
func captureEntry(id string, dark bool, path string) error {
	entry, ok := componentref.Lookup(id)
	if !ok {
		return fmt.Errorf("no entry %q", id)
	}
	family, ok := skins.Lookup(skins.Borealis)
	if !ok {
		return fmt.Errorf("the Borealis skin is missing")
	}
	theme := family.Light
	if dark {
		theme = family.Dark
	}
	u := fluidui.NewUI()
	u.SetSkin(family.Skin)
	width := entry.Width
	if width == 0 {
		width = 600
	}
	// A mounted example goes into a host that fills the picture.
	var example fluidui.Element
	if entry.Mount != nil {
		if entry.Height == 0 {
			return fmt.Errorf("%s: an entry with Mount needs a Height", id)
		}
		example = fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Grow: 1}).ID("example-host")
	} else {
		example = entry.Example()
	}
	root := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(pagePadding), Width: fluidui.Px(width)},
		example).ID("reference-page")
	root.Widget.Paint = func(r *fluidui.Renderer, b fluidui.Rect) { r.Fill(b, 0, r.Theme.Background) }
	if err := u.AddTree(root); err != nil {
		return err
	}
	if entry.Mount != nil {
		if entry.Height > 0 {
			root.Widget.Flex.Height = fluidui.Px(entry.Height)
		}
		if err := entry.Mount(u, "example-host"); err != nil {
			return fmt.Errorf("%s: mount: %w", id, err)
		}
	}

	policy, err := gpudevice.Configure(false)
	if err != nil {
		return err
	}
	fontData, err := assets.Fonts.ReadFile("Inter.ttf")
	if err != nil {
		return err
	}
	// The first layout measures the example, so the picture fits it.
	surface := &demosurface.Surface{Theme: theme, Options: gpudraw.Options{FontData: fontData, SystemFonts: true}}
	renderer, err := surface.Resize(int(width), 2000, pictureScale)
	if err != nil {
		return err
	}
	renderer.Font = "Inter"
	u.SetRendererMeasurer(renderer)
	if err := u.Layout(fluidui.Rect{W: width, H: 2000}); err != nil {
		return err
	}
	height := entry.Height
	if height == 0 {
		b, ok := u.Bounds(example.Widget.ID)
		if !ok {
			return fmt.Errorf("%s: the example has no bounds", id)
		}
		height = b.Y + b.H + pagePadding
	}
	if renderer, err = surface.Resize(int(width), int(height), pictureScale); err != nil {
		return err
	}
	if err := u.Layout(fluidui.Rect{W: width, H: height}); err != nil {
		return err
	}
	if entry.Open != nil {
		if err := entry.Open(u); err != nil {
			return fmt.Errorf("%s: open: %w", id, err)
		}
	}

	game := &captureGame{Stage: &stage.Stage{UI: u, Renderer: renderer, Width: int(width), Height: int(height), OnDemand: true, FrameLimit: 240,
		GPUFrame:                func() *gpu.Image { return surface.Backend.Image() },
		ResizeRendererWithScale: surface.Resize,
		RenderScale:             pictureScale,
	}, policy: policy}
	frames := entry.Frames
	if frames == 0 {
		frames = 6
	}
	game.FrameLimit = frames + 240
	var saveErr error
	saved := false
	game.FrameObserver = func(metrics stage.FrameMetrics) {
		// Let animations that start on open, such as a dialog's, settle first.
		if saved || metrics.Draw < frames {
			return
		}
		saved = true
		game.done = true
		crop, err := pictureBounds(u, entry, surface.Backend.Image())
		if err != nil {
			saveErr = err
			return
		}
		saveErr = savePNG(surface.Backend.Image(), crop, path)
	}
	defer game.Close()
	gpu.SetWindowSize(int(width), int(height))
	gpu.SetWindowTitle("Component reference · " + entry.Name)
	gpu.SetRunnableOnUnfocused(true)
	if err := gpu.RunGameWithOptions(game, &gpu.RunGameOptions{GraphicsLibrary: policy.GraphicsLibrary(), InitUnfocused: true}); err != nil {
		return err
	}
	if !saved {
		return fmt.Errorf("%s: no frame was drawn to capture", id)
	}
	return saveErr
}

type captureGame struct {
	*stage.Stage
	policy   *gpudevice.Policy
	verified bool
	done     bool
}

func (g *captureGame) Update() error {
	if !g.verified {
		if _, err := g.policy.Verify(); err != nil {
			return err
		}
		g.verified = true
	}
	if g.done {
		return gpu.Termination
	}
	// Keep drawing, so animations that start on open reach their end.
	g.Invalidate()
	return g.Stage.Update()
}

// pictureMargin is the room left around what a picture shows, in logical pixels.
const pictureMargin = 20

// pictureBounds is the part of the frame the picture keeps, in pixels: the
// widgets the entry names, or else everything that differs from the page's
// background, with a margin around it.
func pictureBounds(u *fluidui.UI, entry componentref.Entry, frame *gpu.Image) (image.Rectangle, error) {
	full := frame.Bounds()
	margin := pictureMargin * pictureScale
	var box image.Rectangle
	if len(entry.Frame) > 0 {
		for _, id := range entry.Frame {
			b, ok := u.Bounds(id)
			if !ok {
				return full, fmt.Errorf("%s: no widget %q to frame", entry.ID, id)
			}
			box = box.Union(image.Rect(int(b.X*pictureScale), int(b.Y*pictureScale), int((b.X+b.W)*pictureScale), int((b.Y+b.H)*pictureScale)))
		}
	} else {
		pixels := image.NewRGBA(full)
		frame.ReadPixels(pixels.Pix)
		background := pixels.RGBAAt(full.Min.X+1, full.Min.Y+1)
		differs := func(c color.RGBA) bool {
			d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
			return d(c.R, background.R)+d(c.G, background.G)+d(c.B, background.B) > 12
		}
		for y := full.Min.Y; y < full.Max.Y; y++ {
			for x := full.Min.X; x < full.Max.X; x++ {
				if differs(pixels.RGBAAt(x, y)) {
					box = box.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if box.Empty() {
			return full, nil
		}
	}
	return box.Inset(-margin).Intersect(full), nil
}

func savePNG(source *gpu.Image, crop image.Rectangle, path string) error {
	pixels := image.NewRGBA(source.Bounds())
	source.ReadPixels(pixels.Pix)
	kept := image.NewRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	draw.Draw(kept, kept.Bounds(), pixels, crop.Min, draw.Src)
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(file, kept); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
