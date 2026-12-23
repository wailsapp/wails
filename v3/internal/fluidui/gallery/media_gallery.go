package gallery

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	. "github.com/wailsapp/wails/v3/pkg/fluidui"
	"sync"
)

var galleryImages = sync.OnceValue(func() []*Bitmap {
	var result []*Bitmap
	for _, name := range []string{"copper", "sage", "indigo", "alpha"} {
		data, err := assets.Media.ReadFile("media/" + name + ".png")
		if err != nil {
			panic(err)
		}
		bitmap, err := DecodeBitmap(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		result = append(result, bitmap)
	}
	return result
})

// MediaGallery exercises the same raster fixtures in native and browser views.
func MediaGallery(theme Theme) (*UI, func(*Renderer)) {
	app := NewUI()
	images := galleryImages()
	for i, size := range []float64{24, 32, 40} {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("image-avatar-%d", i), Kind: AvatarKind, Text: "AL", Image: images[i], ImageFit: ImageCover, Bounds: Rect{32 + float64(i)*56, 108 - size/2, size, size}})
	}
	galleryAdd(app, &Widget{ID: "image-fallback", Kind: AvatarKind, Text: "GO", Bounds: Rect{200, 92, 32, 32}})
	galleryAdd(app, &Widget{ID: "image-alpha", Kind: ImageKind, Image: images[3], Bounds: Rect{260, 76, 64, 64}})
	for i, fit := range []ImageFit{ImageContain, ImageCover, ImageFill} {
		x := 32 + float64(i)*112
		galleryAdd(app, &Widget{ID: fmt.Sprintf("fit-%d", i), Kind: ImageKind, Image: images[0], ImageFit: fit, ImageRadius: 6, Bounds: Rect{x, 174, 96, 80}})
		galleryAdd(app, &Widget{ID: fmt.Sprintf("fit-label-%d", i), Kind: LabelKind, Text: []string{"Contain", "Cover", "Fill"}[i], Bounds: Rect{x, 258, 96, 22}})
	}
	galleryAdd(app, &Widget{ID: "aspect-container", Kind: FlexKind, Bounds: Rect{400, 92, 320, 180}, Flex: &FlexStyle{Width: Px(320), Height: Px(180), Direction: Column, AlignItems: AlignStart}})
	galleryAdd(app, &Widget{ID: "aspect-image", Kind: ImageKind, Parent: "aspect-container", Image: images[1], ImageFit: ImageCover, ImageRadius: 6, Flex: &FlexStyle{Width: Percent(100), AspectRatio: 16. / 9, NoShrink: true}})
	galleryAdd(app, &Widget{ID: "media-carousel", Kind: CarouselKind, Bounds: Rect{80, 318, 272, 153}})
	for i, bitmap := range images[:3] {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("media-slide-%d", i), Kind: ImageKind, Parent: "media-carousel", Image: bitmap, ImageRadius: 6, ImageFit: ImageCover})
	}
	galleryAdd(app, &Widget{ID: "vertical-carousel", Kind: CarouselKind, Bounds: Rect{508, 350, 112, 64}, Carousel: &CarouselOptions{Vertical: true, Loop: true, Index: 1}})
	for i, bitmap := range images[:3] {
		galleryAdd(app, &Widget{ID: fmt.Sprintf("vertical-slide-%d", i), Kind: ImageKind, Parent: "vertical-carousel", Image: bitmap, ImageRadius: 6, ImageFit: ImageCover})
	}
	status := "Arrow keys, buttons or a pointer swipe change slides."
	app.OnEvent = func(e Event) {
		if state, ok := e.Value.(CarouselState); e.Type == Change && ok {
			status = fmt.Sprintf("Selected slide %d of %d.", state.Index+1, state.Count)
		}
	}
	return app, func(r *Renderer) {
		r.Text(Rect{32, 24, 708, 28}, "Australis · Images and carousels", 22, 600, r.Theme.Foreground, false)
		r.Label(Rect{32, 62, 340, 22}, "Image avatars and transparency")
		r.Label(Rect{32, 146, 340, 22}, "Image fitting")
		r.Label(Rect{400, 62, 340, 22}, "Aspect ratio · 16:9")
		r.Label(Rect{32, 286, 340, 22}, "Horizontal carousel")
		r.Label(Rect{400, 286, 340, 22}, "Vertical carousel")
		galleryFooter(r, status)
	}
}
