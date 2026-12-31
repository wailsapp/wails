// Package measure is a drawing backend that draws nothing. It measures text as the GPU
// backend does, with the same shaper and the bundled fonts, so that a test can lay a UI
// out without a GPU, a window or any native library.
//
// It is generic over the toolkit's types so that it need not import the toolkit, whose
// own tests use it: Backend[fluidui.Rect, fluidui.FontFamily, fluidui.Direction] is a
// uihost.Backend[fluidui.Rect] and has the toolkit's optional text interfaces.
package measure

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// The names the toolkit gives its monospace family and right-to-left direction.
const (
	monospace   = "monospace"
	rightToLeft = "rtl"
)

var (
	sourcesOnce          sync.Once
	sans, mono, monoBold *text.GoTextFaceSource
	sourcesErr           error
)

func sources() error {
	sourcesOnce.Do(func() {
		load := func(data []byte) *text.GoTextFaceSource {
			if sourcesErr != nil {
				return nil
			}
			source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
			if err != nil {
				sourcesErr = err
			}
			return source
		}
		inter, err := assets.Fonts.ReadFile("Inter.ttf")
		if err != nil {
			sourcesErr = err
			return
		}
		sans = load(inter)
		mono = load(assets.IoskeleyMonoTermRegular)
		monoBold = load(assets.IoskeleyMonoTermSemiBold)
	})
	return sourcesErr
}

type faceKey struct {
	size   float64
	weight int
	mono   bool
	rtl    bool
}

// fonts is shared by a backend and its layers.
type fonts struct {
	faces map[faceKey]*text.GoTextFace
}

// Backend measures text and ignores everything it is asked to draw.
type Backend[R any, F ~string, D ~string] struct {
	fonts  *fonts
	size   image.Point
	mono   bool
	rtl    bool
	italic bool
}

// New returns a backend of a size in physical pixels that measures with the toolkit's
// bundled fonts.
func New[R any, F ~string, D ~string](width, height int) (*Backend[R, F, D], error) {
	if err := sources(); err != nil {
		return nil, err
	}
	return &Backend[R, F, D]{fonts: &fonts{faces: make(map[faceKey]*text.GoTextFace)}, size: image.Pt(width, height)}, nil
}

// Size is the backend's size in physical pixels: what it was made with or last resized to.
func (b *Backend[R, F, D]) Size() image.Point { return b.size }

// face is built as the GPU backend builds it: Inter with its weight and optical size
// set, or the monospace font with ligatures off.
func (b *Backend[R, F, D]) face(size float64, weight int) *text.GoTextFace {
	key := faceKey{size: size, weight: weight, mono: b.mono, rtl: b.rtl}
	if face := b.fonts.faces[key]; face != nil {
		return face
	}
	source := sans
	if b.mono {
		source = mono
		if weight >= 600 {
			source = monoBold
		}
	}
	face := &text.GoTextFace{Source: source, Size: size}
	if b.rtl {
		face.Direction = text.DirectionRightToLeft
	}
	if b.mono {
		face.SetFeature(text.Tag(0x63616c74), 0) // calt
		face.SetFeature(text.Tag(0x6c696761), 0) // liga
	} else {
		face.SetVariation(text.Tag(0x77676874), float32(weight)) // wght
		face.SetVariation(text.Tag(0x6f70737a), float32(size))   // opsz
	}
	b.fonts.faces[key] = face
	return face
}

func validSize(size float64) bool { return size > 0 && !math.IsNaN(size) && !math.IsInf(size, 0) }

// Measure gives the width of label and the height of its line.
func (b *Backend[R, F, D]) Measure(label string, size float64, weight int) (float64, float64) {
	if !validSize(size) {
		return 0, 0
	}
	face := b.face(size, weight)
	m := face.Metrics()
	height := m.HAscent + m.HDescent
	width, _ := text.Measure(label, face, height)
	return width, height
}

// TextBaseline places the baseline in a line as the GPU backend does.
func (b *Backend[R, F, D]) TextBaseline(size float64, weight int, lineHeight float64) float64 {
	if !validSize(size) {
		return lineHeight
	}
	m := b.face(size, weight).Metrics()
	ascent, descent := math.Round(m.HAscent), math.Round(m.HDescent)
	return ascent + math.Floor((lineHeight-ascent-descent)/2)
}

func (b *Backend[R, F, D]) WithFontFamily(family F, draw func()) {
	previous := b.mono
	b.mono = string(family) == monospace
	defer func() { b.mono = previous }()
	draw()
}

func (b *Backend[R, F, D]) WithTextDirection(direction D, draw func()) {
	previous := b.rtl
	b.rtl = string(direction) == rightToLeft
	defer func() { b.rtl = previous }()
	draw()
}

func (b *Backend[R, F, D]) WithItalic(italic bool, draw func()) {
	previous := b.italic
	b.italic = italic
	defer func() { b.italic = previous }()
	draw()
}

// Resize lets a renderer change size, as a window's does.
func (b *Backend[R, F, D]) Resize(width, height int) error {
	b.size = image.Pt(width, height)
	return nil
}

func (b *Backend[R, F, D]) NewLayer(width, height int) (uihost.Backend[R], error) {
	return &Backend[R, F, D]{fonts: b.fonts, size: image.Pt(width, height)}, nil
}

func (b *Backend[R, F, D]) DrawLayer(uihost.Backend[R], R, R) error { return nil }

func (b *Backend[R, F, D]) Clip(_ R, _ float64, draw func())    { draw() }
func (b *Backend[R, F, D]) Opacity(_ float64, draw func())      { draw() }
func (b *Backend[R, F, D]) Outside(_ R, _ float64, draw func()) { draw() }
func (b *Backend[R, F, D]) Portal(draw func())                  { draw() }

func (b *Backend[R, F, D]) Close()                                                   {}
func (b *Backend[R, F, D]) Clear(color.Color)                                        {}
func (b *Backend[R, F, D]) Fill(R, float64, color.Color)                             {}
func (b *Backend[R, F, D]) Border(R, float64, float64, color.Color)                  {}
func (b *Backend[R, F, D]) Text(R, string, float64, int, color.Color, bool, float64) {}
func (b *Backend[R, F, D]) Line([][2]float64, float64, color.Color)                  {}
func (b *Backend[R, F, D]) Polygon([][2]float64, color.Color)                        {}
func (b *Backend[R, F, D]) Shadow(R, float64, float64, color.Color)                  {}
func (b *Backend[R, F, D]) Bitmap(*image.RGBA, R, R)                                 {}
func (b *Backend[R, F, D]) Flush()                                                   {}

// DrawIcon draws nothing, as the rest does: icons have no text to measure.
func (b *Backend[R, F, D]) DrawIcon(R, lucide.Icon, float64, color.NRGBA) {}
