package gpudraw

import (
	"fmt"
	"image"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/glyphmask"
)

// FontHinting controls pixel alignment when creating cached outline glyphs.
// Shaping, advances and GPU composition are unchanged.
type FontHinting uint8

const (
	// HintingNone uses the portable Go outline rasteriser, requiring no native
	// font library. This is the default.
	HintingNone FontHinting = iota
	// HintingLight uses FreeType's vertical hinting for cached glyph masks.
	// FreeType must be installed: libfreetype.so.6 on Linux,
	// libfreetype.6.dylib on macOS, or libfreetype-6.dll on Windows.
	// Color and bitmap glyphs retain their existing rendering path.
	HintingLight
)

const hintedGlyphLimit = 4096

type hintedKey struct {
	face  *text.GoTextFace
	gid   uint32
	phase uint8
}

type hintedGlyph struct {
	image  *gpu.Image
	bounds image.Rectangle
}

type hintedFonts struct {
	sources map[*text.GoTextFaceSource]*glyphmask.Face
	faces   map[*text.GoTextFace]fontKey
	glyphs  map[hintedKey]hintedGlyph
	order   []hintedKey
	next    int
	err     error
}

func (f *fontCache) configureHinting(options Options) error {
	switch options.Hinting {
	case HintingNone:
		return nil
	case HintingLight:
		if err := f.enableHintingWithData(options.FontFile, options.FontData); err != nil {
			return err
		}
		f.fallback.hinted = f.hinted
		return nil
	default:
		return fmt.Errorf("unknown font hinting mode %d", options.Hinting)
	}
}

func (f *fontCache) enableHinting(path string) error {
	return f.enableHintingWithData(path, nil)
}

func (f *fontCache) enableHintingWithData(path string, embedded []byte) error {
	f.hinted = &hintedFonts{sources: make(map[*text.GoTextFaceSource]*glyphmask.Face), faces: make(map[*text.GoTextFace]fontKey), glyphs: make(map[hintedKey]hintedGlyph)}
	data, err := primaryFontDataWithEmbedded(path, embedded)
	if err != nil {
		return err
	}
	for _, input := range []struct {
		source *text.GoTextFaceSource
		data   []byte
	}{
		{f.source, data}, {f.monoSource(false), assets.IoskeleyMonoTermRegular}, {f.monoSource(true), assets.IoskeleyMonoTermSemiBold},
	} {
		if err := f.hinted.add(input.source, input.data, 0); err != nil {
			return err
		}
	}
	return nil
}

func (f *hintedFonts) add(source *text.GoTextFaceSource, data []byte, index int) error {
	face, err := glyphmask.Open(data, index)
	if err != nil {
		return fmt.Errorf("open hinted font: %w", err)
	}
	f.sources[source] = face
	return nil
}

func (f *hintedFonts) close() {
	for _, source := range f.sources {
		source.Close()
	}
	for _, glyph := range f.glyphs {
		if glyph.image != nil {
			glyph.image.Dispose()
		}
	}
	f.sources, f.faces, f.glyphs, f.order = nil, nil, nil, nil
}

func (f *hintedFonts) remember(key hintedKey, glyph hintedGlyph) {
	if len(f.order) < hintedGlyphLimit {
		f.order = append(f.order, key)
	} else {
		// Drop our reference, not the GPU image: the current draw batch may
		// still hold an evicted glyph. Ebitengine releases it after the batch.
		delete(f.glyphs, f.order[f.next])
		f.order[f.next] = key
		f.next = (f.next + 1) % hintedGlyphLimit
	}
	f.glyphs[key] = glyph
}

func (f *hintedFonts) rasterize(key hintedKey, font fontKey) hintedGlyph {
	source := f.sources[key.face.Source]
	if source == nil {
		return hintedGlyph{}
	}
	values := []glyphmask.Variation{{Tag: 0x77676874, Value: float32(font.weight)}, {Tag: 0x6f70737a, Value: float32(font.opticalSize)}}
	mask, err := source.Rasterize(key.gid, font.size, values, key.phase)
	if err != nil {
		if f.err == nil {
			f.err = err
		}
		return hintedGlyph{}
	}
	if mask == nil || mask.Rect.Empty() {
		return hintedGlyph{}
	}
	return hintedGlyph{image: gpu.NewImageFromImage(mask), bounds: mask.Rect}
}

func (f *hintedFonts) imageAtX(glyph text.LazyGlyph, x float64) (*gpu.Image, image.Rectangle, bool) {
	face := glyph.GoTextFace()
	font, ok := f.faces[face]
	if !ok || glyph.Colored() {
		return nil, image.Rectangle{}, false
	}
	origin := math.Floor((glyph.OriginX+glyph.OriginOffsetX+x)*4+.5) / 4
	key := hintedKey{face: face, gid: glyph.GID, phase: uint8((origin - math.Floor(origin)) * 4)}
	cached, ok := f.glyphs[key]
	if !ok {
		cached = f.rasterize(key, font)
		f.remember(key, cached)
	}
	if cached.image == nil {
		return nil, image.Rectangle{}, false
	}
	position := image.Pt(int(math.Floor(origin)), int(math.Floor(glyph.OriginY+glyph.OriginOffsetY)))
	return cached.image, cached.bounds.Add(position), true
}

func (f *fontCache) glyphImage(glyph text.LazyGlyph, x float64) (*gpu.Image, image.Rectangle) {
	if f.hinted != nil {
		if img, bounds, ok := f.hinted.imageAtX(glyph, x); ok {
			return img, bounds
		}
	}
	return glyph.ImageAtX(x)
}

// FontHintingError reports the first glyph rasterisation error after successful
// initialisation. Affected glyphs use the portable rasteriser so text remains
// visible. Missing libraries or invalid font data fail NewWithOptions instead.
func (b *Backend) FontHintingError() error {
	if b.text == nil || b.text.hinted == nil {
		return nil
	}
	return b.text.hinted.err
}
