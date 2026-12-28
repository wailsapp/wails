package atlas

import (
	"image"
	"sync/atomic"
	"weak"
)

// Preserve uploaded source pixels, not an unbounded draw-command history. GPU
// render targets are repainted by the application after the generation changes.
// The weak registry never keeps an image or its CPU pixels alive.
type browserImageState struct{ pixels []byte }

var browserGeneration atomic.Uint64

func BrowserGraphicsGeneration() uint64 { return browserGeneration.Load() }

var browserImages = map[weak.Pointer[Image]]struct{}{}

func (i *Image) rememberBrowserPixels(pixels []byte, region image.Rectangle) {
	if len(pixels) != 4*region.Dx()*region.Dy() || region.Empty() {
		return
	}
	if i.pixels == nil {
		i.pixels = make([]byte, 4*i.width*i.height)
		browserImages[weak.Make(i)] = struct{}{}
		if len(browserImages)%128 == 0 {
			for key := range browserImages {
				if key.Value() == nil {
					delete(browserImages, key)
				}
			}
		}
	}
	stride := region.Dx() * 4
	for y := 0; y < region.Dy(); y++ {
		dst := ((region.Min.Y+y)*i.width + region.Min.X) * 4
		copy(i.pixels[dst:dst+stride], pixels[y*stride:(y+1)*stride])
	}
}
func (i *Image) forgetBrowserPixels() {
	if i.pixels != nil {
		delete(browserImages, weak.Make(i))
		i.pixels = nil
	}
}

// RestoreBrowserPixels reuploads source images into their current atlas slots.
// Keeping source pixels on the public image survives internal atlas migration.
// Called between frames, after native textures and shaders have been recreated.
func RestoreBrowserPixels() {
	browserGeneration.Add(1)
	backendsM.Lock()
	defer backendsM.Unlock()
	for key := range browserImages {
		i := key.Value()
		if i == nil {
			delete(browserImages, key)
			continue
		}
		if i.backend != nil && i.pixels != nil {
			i.writePixels(i.pixels, image.Rect(0, 0, i.width, i.height))
		}
	}
}
