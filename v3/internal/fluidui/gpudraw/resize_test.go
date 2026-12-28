package gpudraw

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func resizeTestBackend(t *testing.T) *Backend {
	t.Helper()
	b, err := New(333, 257, 1.5, filepath.Join("..", "assets", "Inter.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

func TestGlyphPageGrowsWithoutRepacking(t *testing.T) {
	b := resizeTestBackend(t)
	small := gpu.NewImage(8, 12)
	defer small.Dispose()
	first := b.cacheGlyph(small)
	if first.page.Bounds().Dy() >= glyphAtlasSize {
		t.Fatal("a single small glyph allocated a full page")
	}
	b.drawTexture(first.page, first.source, fluidui.Rect{W: 8, H: 12}, color.White)
	tall := gpu.NewImage(16, 300)
	defer tall.Dispose()
	grown := b.cacheGlyph(tall)
	if grown.page == first.page || grown.page.Bounds().Dy() < 302 || b.batchImage != grown.page {
		t.Fatal("page did not grow to fit the glyph and the pending batch")
	}
	uploads := b.Stats().TextureUploads
	if hit := b.cacheGlyph(small); hit.page != grown.page || hit.source != first.source || b.Stats().TextureUploads != uploads {
		t.Fatal("page growth lost an existing glyph")
	}
}

// Image construction and command queuing are lazy: these tests inspect resource
// ownership and view bounds without RunGame, GPU execution or pixel readback.
func TestResizeRetainsCachesAndExactViewport(t *testing.T) {
	b := resizeTestBackend(t)
	fonts, shared, backing := b.text, b.shared, b.backing
	shape, texture := shared.shape, shared.texture
	width, height := b.Measure("Second", 14, 500)
	face := fonts.face(14, 14, 500)
	glyph := gpu.NewImage(8, 12)
	defer glyph.Dispose()
	cached := b.cacheGlyph(glyph)
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 2))
	b.Bitmap(pixels, fluidui.Rect{W: 2, H: 2}, fluidui.Rect{W: 2, H: 2})
	bitmap := b.bitmaps[pixels]
	b.Opacity(.5, func() { b.Opacity(.5, func() {}) })
	group := b.groups[0]
	b.Fill(fluidui.Rect{W: 20, H: 20}, 2, color.NRGBA{A: 255})
	vertices, indices := &b.vertices[0], &b.indices[0]
	vertexCapacity, indexCapacity := cap(b.vertices), cap(b.indices)
	uploads := b.Stats().TextureUploads

	for _, size := range []image.Point{{380, 300}, {340, 270}, {600, 400}, {610, 405}} {
		if err := b.Resize(size.X, size.Y); err != nil {
			t.Fatal(err)
		}
		if b.Image().Bounds() != image.Rect(0, 0, size.X, size.Y) || b.destination != b.target || b.scale != 1.5 {
			t.Fatalf("incorrect visible viewport after resize: %v", b.Image().Bounds())
		}
		if b.text != fonts || b.shared != shared || shared.shape != shape || shared.texture != texture || fonts.face(14, 14, 500) != face || b.bitmaps[pixels] != bitmap {
			t.Fatal("resize replaced reusable resources")
		}
		if gotWidth, gotHeight := b.Measure("Second", 14, 500); gotWidth != width || gotHeight != height {
			t.Fatal("resize changed logical font metrics")
		}
		if b.cacheGlyph(glyph) != cached || b.Stats().TextureUploads != uploads {
			t.Fatal("resize discarded the glyph atlas or uploaded cached coverage again")
		}
		if len(b.vertices) != 0 || len(b.indices) != 0 || cap(b.vertices) != vertexCapacity || cap(b.indices) != indexCapacity || &b.vertices[:vertexCapacity][0] != vertices || &b.indices[:indexCapacity][0] != indices {
			t.Fatal("resize retained obsolete commands or discarded geometry storage")
		}
		if size.X < 384 && (b.backing != backing || len(b.groups) != 2 || b.groups[0] != group) {
			t.Fatal("small resize reallocated a backing target")
		}
		b.Opacity(.5, func() {
			if b.destination.Bounds() != b.target.Bounds() {
				t.Fatal("opacity group did not follow the exact visible crop")
			}
		})
	}
	if backing.SubImage(image.Rect(0, 0, 1, 1)) != nil || group.SubImage(image.Rect(0, 0, 1, 1)) != nil {
		t.Fatal("grown targets leaked their old backing storage")
	}
}

func TestResizeFailuresLeaveResourcesAndCommandsIntact(t *testing.T) {
	b := resizeTestBackend(t)
	target, backing := b.target, b.backing
	b.Fill(fluidui.Rect{W: 20, H: 20}, 2, color.NRGBA{A: 255})
	for _, size := range []image.Point{{0, 200}, {-1, 200}, {200, 0}, {16385, 1}, {8192, 8192}} {
		if err := b.Resize(size.X, size.Y); err == nil {
			t.Fatalf("invalid dimensions accepted: %v", size)
		}
		if b.target != target || b.backing != backing || b.width != 333 || b.height != 257 || len(b.vertices) != 4 {
			t.Fatal("failed resize changed the existing frame")
		}
	}
	reject := func() {
		if err := b.Resize(400, 300); err == nil || b.target != target {
			t.Fatal("resize inside a drawing scope was not rejected atomically")
		}
	}
	b.Clip(fluidui.Rect{W: 100, H: 100}, 2, reject)
	b.Portal(reject)
	b.Opacity(.5, reject)
	b.Close()
	if err := b.Resize(400, 300); err == nil {
		t.Fatal("closed backend accepted resize")
	}
}

func TestResizePreservesSharedResourcesUntilLastLayerCloses(t *testing.T) {
	b := resizeTestBackend(t)
	layer, err := b.NewLayer(80, 50)
	if err != nil {
		t.Fatal(err)
	}
	child := layer.(*Backend)
	t.Cleanup(child.Close)
	fonts, shared, backing := b.text, b.shared, b.backing
	if err := b.Resize(700, 500); err != nil {
		t.Fatal(err)
	}
	if shared.refs != 2 || child.text != fonts || child.Image().Bounds() != image.Rect(0, 0, 80, 50) {
		t.Fatal("root resize changed a retained child layer")
	}
	b.Close()
	b.Close()
	if shared.refs != 1 || fonts.source == nil || backing.SubImage(image.Rect(0, 0, 1, 1)) != nil {
		t.Fatal("closing the root broke shared lifetime or leaked its target")
	}
	if err := child.Resize(90, 60); err != nil {
		t.Fatal(err)
	}
	child.Close()
	if shared.refs != 0 || fonts.source != nil || fonts.faces != nil {
		t.Fatal("last layer did not release the font cache")
	}
}
