package text_test

import (
	"bytes"
	"encoding/binary"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
)

// The tests put COLRv1 paint graphs into chromacheck-colr.ttf, whose one glyph is a square
// filling the em above the baseline.
const (
	colrV1Base = "\uE900"
	colrV1ID   = 1 // the glyph of colrV1Base, and the outline of the square
	colrV1Em   = 1024
)

// The palette of the test fonts.
const (
	red = iota
	blue
	white
	gray
	foreground = 0xffff
)

func be(values ...any) []byte {
	var b bytes.Buffer
	for _, v := range values {
		if raw, ok := v.([]byte); ok {
			b.Write(raw)
		} else if err := binary.Write(&b, binary.BigEndian, v); err != nil {
			panic(err)
		}
	}
	return b.Bytes()
}

func f2dot14(v float64) int16  { return int16(math.Round(v * (1 << 14))) }
func f16dot16(v float64) int32 { return int32(math.Round(v * (1 << 16))) }

func offset24(n int) []byte { return []byte{byte(n >> 16), byte(n >> 8), byte(n)} }

// paintOf is a paint with one table, a paint or a color line, after its own fields.
func paintOf(format uint8, child []byte, fields ...any) []byte {
	rest := be(fields...)
	return be(format, offset24(4+len(rest)), rest, child)
}

func solid(index int, alpha float64) []byte { return be(uint8(2), uint16(index), f2dot14(alpha)) }

func inSquare(fill []byte) []byte { return paintOf(10, fill, uint16(colrV1ID)) }

type stop struct {
	at    float64
	index int
}

func colorLine(extend uint8, stops ...stop) []byte {
	b := be(extend, uint16(len(stops)))
	for _, s := range stops {
		b = append(b, be(f2dot14(s.at), uint16(s.index), f2dot14(1))...)
	}
	return b
}

func composite(mode uint8, source, backdrop []byte) []byte {
	return be(uint8(32), offset24(8), mode, offset24(8+len(source)), source, backdrop)
}

// colrV1Font has the paint for colrV1Base, with a clip box of the em above the baseline,
// and layers for paints that use the layer list.
func colrV1Font(t *testing.T, paint []byte, layers ...[]byte) *text.GoTextFaceSource {
	t.Helper()
	return colrV1FontOf(t, paint, clipBox(colrV1Em), 0, layers...)
}

// clipBox is a ClipList with a square for colrV1Base.
func clipBox(size int) []byte {
	return be(uint8(1), uint32(1), uint16(colrV1ID), uint16(colrV1ID), offset24(12), uint8(1), int16(0), int16(0), int16(size), int16(size))
}

// colrV1FontOf has clips as its ClipList, if any, and for glyph 0 v0Layers version 0 layers,
// each the red square.
func colrV1FontOf(t *testing.T, paint, clips []byte, v0Layers int, layers ...[]byte) *text.GoTextFaceSource {
	t.Helper()
	return colrV1FontWith(t, nil, paint, clips, v0Layers, layers...)
}

// colrV1FontWith is colrV1FontOf with more tables.
func colrV1FontWith(t *testing.T, tables []opentype.Table, paint, clips []byte, v0Layers int, layers ...[]byte) *text.GoTextFaceSource {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "chromacheck-colr.ttf"))
	if err != nil {
		t.Fatal(err)
	}
	loader, err := opentype.NewLoader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	glyphs := be(uint32(1), uint16(colrV1ID), uint32(10), paint)
	list, at := be(uint32(len(layers))), 4+4*len(layers)
	for _, l := range layers {
		list = append(list, be(uint32(at))...)
		at += len(l)
	}
	list = append(list, bytes.Join(layers, nil)...)
	v0 := be(uint16(0), uint16(0), uint16(v0Layers))
	for range v0Layers {
		v0 = append(v0, be(uint16(colrV1ID), uint16(red))...)
	}
	const header = 34
	clipsAt := uint32(0)
	if clips != nil {
		clipsAt = uint32(header + len(glyphs) + len(list))
	}
	v0At := uint32(header + len(glyphs) + len(list) + len(clips))
	colr := be(uint16(1), uint16(1), v0At, v0At+6, uint16(v0Layers),
		uint32(header), uint32(header+len(glyphs)), clipsAt, uint32(0), uint32(0),
		glyphs, list, clips, v0)
	cpal := be(uint16(0), uint16(4), uint16(1), uint16(4), uint32(14), uint16(0),
		[]byte{0, 0, 255, 255, 255, 0, 0, 255, 255, 255, 255, 255, 128, 128, 128, 255}) // BGRA

	for _, tag := range loader.Tables() {
		content, err := loader.RawTable(tag)
		if err != nil {
			t.Fatal(err)
		}
		switch tag {
		case opentype.MustNewTag("COLR"):
			content = colr
		case opentype.MustNewTag("CPAL"):
			content = cpal
		}
		tables = append(tables, opentype.Table{Tag: tag, Content: content})
	}
	slices.SortFunc(tables, func(a, b opentype.Table) int { return int(int64(a.Tag) - int64(b.Tag)) })
	source, err := text.NewGoTextFaceSource(bytes.NewReader(opentype.WriteTTF(tables)))
	if err != nil {
		t.Fatal(err)
	}
	return source
}

func TestDrawCOLRV1(t *testing.T) {
	const size = 64
	var (
		redInk, blueInk, whiteInk = color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}, color.RGBA{255, 255, 255, 255}
		purple, none              = color.RGBA{128, 0, 128, 255}, color.RGBA{}
		redToBlue                 = colorLine(0, stop{0, red}, stop{1, blue})
		half                      = f2dot14(0.5)
		mid                       = int16(colrV1Em / 2)
		leftHalf                  = paintOf(16, inSquare(solid(blue, 1)), half, f2dot14(1))
		moved                     = inSquare(solid(red, 1))
		transform                 = be(uint8(12), offset24(7), offset24(7+len(moved)), moved,
			f16dot16(0.5), int32(0), int32(0), f16dot16(0.5), f16dot16(colrV1Em/2), f16dot16(colrV1Em/2))
	)
	type want struct {
		x, y float64 // in the em, from the top left
		c    color.RGBA
	}
	everywhere := func(c color.RGBA) []want { return []want{{0.1, 0.1, c}, {0.5, 0.5, c}, {0.9, 0.9, c}} }
	leftOnly := []want{{0.25, 0.5, redInk}, {0.75, 0.5, none}}
	topRight := []want{{0.75, 0.25, redInk}, {0.25, 0.25, none}, {0.75, 0.75, none}, {0.25, 0.75, none}}

	for _, tc := range []struct {
		name   string
		paint  []byte
		layers [][]byte
		want   []want
	}{
		{name: "solid", paint: inSquare(solid(red, 1)), want: everywhere(redInk)},
		{name: "alpha", paint: inSquare(solid(red, 0.5)), want: everywhere(color.RGBA{128, 0, 0, 128})},
		{name: "too much alpha", paint: inSquare(solid(gray, 1.5)), want: everywhere(color.RGBA{128, 128, 128, 255})},
		{name: "foreground", paint: inSquare(solid(foreground, 1)), want: everywhere(whiteInk)},
		{name: "variable solid", paint: inSquare(be(uint8(3), uint16(red), f2dot14(1), uint32(0))), want: everywhere(redInk)},
		{
			name: "layers", paint: be(uint8(1), uint8(2), uint32(1)),
			layers: [][]byte{solid(white, 1), inSquare(solid(red, 1)), leftHalf},
			want:   []want{{0.25, 0.5, blueInk}, {0.75, 0.5, redInk}},
		},
		{
			name:  "linear gradient",
			paint: inSquare(paintOf(4, redToBlue, int16(0), int16(0), int16(colrV1Em), int16(0), int16(0), int16(colrV1Em))),
			want:  []want{{0.01, 0.2, redInk}, {0.5, 0.5, purple}, {0.99, 0.8, blueInk}},
		},
		{
			// p2 turns the gradient: only the part of p0-p1 across p0-p2 counts.
			name:  "linear gradient with a rotation point",
			paint: inSquare(paintOf(4, redToBlue, int16(0), int16(0), int16(colrV1Em), int16(colrV1Em), int16(0), int16(colrV1Em))),
			want:  []want{{0.01, 0.2, redInk}, {0.5, 0.1, purple}, {0.5, 0.9, purple}, {0.99, 0.8, blueInk}},
		},
		{
			name:  "repeated gradient",
			paint: inSquare(paintOf(4, colorLine(1, stop{0, red}, stop{1, blue}), int16(0), int16(0), mid, int16(0), int16(0), mid)),
			want:  []want{{0.01, 0.5, redInk}, {0.25, 0.5, purple}, {0.51, 0.5, redInk}, {0.99, 0.5, blueInk}},
		},
		{
			name:  "reflected gradient",
			paint: inSquare(paintOf(4, colorLine(2, stop{0, red}, stop{1, blue}), int16(0), int16(0), mid, int16(0), int16(0), mid)),
			want:  []want{{0.01, 0.5, redInk}, {0.5, 0.5, blueInk}, {0.99, 0.5, redInk}},
		},
		{
			name:  "radial gradient",
			paint: inSquare(paintOf(6, redToBlue, mid, mid, uint16(0), mid, mid, uint16(mid))),
			want:  []want{{0.5, 0.5, redInk}, {0.75, 0.5, purple}, {0.5, 0.25, purple}, {0.02, 0.02, blueInk}},
		},
		{
			// Counterclockwise from the right: up is a quarter, down three.
			name:  "sweep gradient",
			paint: inSquare(paintOf(8, colorLine(0, stop{0, red}, stop{0.5, red}, stop{0.5, blue}, stop{1, blue}), mid, mid, f2dot14(-1), f2dot14(1))),
			want:  []want{{0.5, 0.1, redInk}, {0.5, 0.9, blueInk}},
		},
		{
			name:  "sweep gradient with no angle",
			paint: inSquare(paintOf(8, redToBlue, mid, mid, f2dot14(0), f2dot14(0))),
			want:  []want{{0.5, 0.1, redInk}, {0.5, 0.9, blueInk}},
		},
		{
			name:  "repeated sweep gradient with no angle",
			paint: inSquare(paintOf(8, colorLine(1, stop{0, red}, stop{1, blue}), mid, mid, f2dot14(0), f2dot14(0))),
			want:  everywhere(none),
		},
		{
			// The image has a column and a row more than the clip box.
			name:  "clip box",
			paint: solid(red, 1),
			want:  []want{{0.5, 0.5, redInk}, {1, 0.5, none}, {0.5, 1, none}},
		},
		{name: "transform", paint: transform, want: topRight},
		{name: "translate", paint: paintOf(14, inSquare(solid(red, 1)), mid, mid), want: topRight},
		{name: "scale", paint: paintOf(16, inSquare(solid(red, 1)), half, f2dot14(1)), want: leftOnly},
		{name: "scale around a center", paint: paintOf(18, inSquare(solid(red, 1)), half, half, int16(colrV1Em), int16(colrV1Em)), want: topRight},
		{name: "uniform scale around a center", paint: paintOf(22, inSquare(solid(red, 1)), half, int16(colrV1Em), int16(colrV1Em)), want: topRight},
		{
			// A quarter turn to the left takes the left half to the bottom.
			name:  "rotate",
			paint: paintOf(26, paintOf(16, inSquare(solid(red, 1)), half, f2dot14(1)), half, mid, mid),
			want:  []want{{0.5, 0.75, redInk}, {0.5, 0.25, none}},
		},
		{
			// x grows with y for a negative angle, by as much at 45 degrees.
			name:  "skew",
			paint: paintOf(28, inSquare(solid(red, 1)), f2dot14(-0.25), int16(0)),
			want:  []want{{0.25, 0.25, none}, {0.75, 0.75, redInk}, {0.9, 0.25, redInk}},
		},
		{name: "source in", paint: composite(5, inSquare(solid(red, 1)), leftHalf), want: leftOnly},
		{name: "source out", paint: composite(7, inSquare(solid(red, 1)), leftHalf), want: []want{{0.25, 0.5, none}, {0.75, 0.5, redInk}}},
		{name: "multiply", paint: composite(23, inSquare(solid(red, 1)), inSquare(solid(gray, 1))), want: everywhere(color.RGBA{128, 0, 0, 255})},
		{name: "screen", paint: composite(13, inSquare(solid(red, 1)), inSquare(solid(blue, 1))), want: everywhere(color.RGBA{255, 0, 255, 255})},
		{name: "luminosity", paint: composite(27, inSquare(solid(white, 1)), inSquare(solid(red, 1))), want: everywhere(whiteInk)},
		{name: "hue of gray", paint: composite(24, inSquare(solid(gray, 1)), inSquare(solid(white, 1))), want: everywhere(whiteInk)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := colrV1Font(t, tc.paint, tc.layers...)
			glyphs := text.AppendGlyphs(nil, colrV1Base, &text.GoTextFace{Source: source, Size: size}, nil)
			if len(glyphs) != 1 || glyphs[0].Image == nil {
				t.Fatal("no image")
			}
			g := glyphs[0]
			if !g.Colored {
				t.Error("Colored must be true for a color glyph")
			}
			if supported, colored := source.GlyphSupport(g.GID); !supported || !colored {
				t.Errorf("GlyphSupport: got: %v, %v, want: true, true", supported, colored)
			}
			for _, w := range tc.want {
				b := g.Image.Bounds()
				got := g.Image.At(b.Min.X+int(w.x*size), b.Min.Y+int(w.y*size)).(color.RGBA)
				if colorDiff(got, w.c) > 8 {
					t.Errorf("at %v, %v: got: %v, want: %v", w.x, w.y, got, w.c)
				}
			}
		})
	}
}

// A glyph that contains itself must neither hang nor count as a color glyph.
func TestCOLRV1Cycle(t *testing.T) {
	source := colrV1Font(t, be(uint8(11), uint16(colrV1ID)))
	if _, colored := source.GlyphSupport(colrV1ID); colored {
		t.Error("a glyph that contains itself must not be a color glyph")
	}
	both := be(uint8(1), uint8(2), uint32(0)) // two of itself: 2^32 without a limit
	source = colrV1Font(t, both, both, both)
	if _, colored := source.GlyphSupport(colrV1ID); colored {
		t.Error("layers that contain themselves must not be a color glyph")
	}
}

// Without a clip box, the bounds are those of what is drawn, not of the base glyph.
func TestCOLRV1WithoutClipBox(t *testing.T) {
	const size = 64
	quarter := paintOf(20, inSquare(solid(red, 1)), f2dot14(0.5))
	source := colrV1FontOf(t, quarter, nil, 0)
	if supported, colored := source.GlyphSupport(colrV1ID); !supported || !colored {
		t.Fatalf("GlyphSupport: got: %v, %v, want: true, true", supported, colored)
	}
	glyphs := text.AppendGlyphs(nil, colrV1Base, &text.GoTextFace{Source: source, Size: size}, nil)
	if len(glyphs) != 1 || glyphs[0].Image == nil {
		t.Fatal("no image")
	}
	b := glyphs[0].Image.Bounds()
	if b.Dx() > size/2+2 || b.Dy() > size/2+2 {
		t.Errorf("bounds: got: %v, want about %d by %d", b, size/2, size/2)
	}
	if got := glyphs[0].Image.At(b.Min.X+size/4, b.Min.Y+size/4).(color.RGBA); got != (color.RGBA{255, 0, 0, 255}) {
		t.Errorf("got: %v, want red", got)
	}

	inside := composite(5, solid(blue, 1), inSquare(solid(red, 1)))
	if _, colored := colrV1FontOf(t, inside, nil, 0).GlyphSupport(colrV1ID); !colored {
		t.Error("a color within a square has the bounds of the square")
	}
	for name, paint := range map[string][]byte{
		"endless": solid(red, 1),
		"empty":   paintOf(20, inSquare(solid(red, 1)), f2dot14(0)),
	} {
		if _, colored := colrV1FontOf(t, paint, nil, 0).GlyphSupport(colrV1ID); colored {
			t.Errorf("%s: a glyph without bounds must not be a color glyph", name)
		}
	}
}

// A glyph that a broken font describes is left to the fallbacks.
func TestCOLRV1Broken(t *testing.T) {
	manyStops := make([]stop, math.MaxUint16)
	nested := func(n int) []byte {
		paint := inSquare(solid(red, 1))
		for range n {
			paint = composite(3, inSquare(solid(red, 1)), paint)
		}
		return paint
	}
	large := func(paint []byte) []byte { // 31 times the size
		for range 5 {
			paint = paintOf(20, paint, f2dot14(1.99))
		}
		return paint
	}
	for name, source := range map[string]*text.GoTextFaceSource{
		"palette":                        colrV1Font(t, inSquare(solid(4, 1))),
		"palette of a gradient":          colrV1Font(t, inSquare(paintOf(6, colorLine(0, stop{0, red}, stop{1, 4}), int16(0), int16(0), uint16(0), int16(0), int16(0), uint16(9)))),
		"layers that overflow":           colrV1Font(t, be(uint8(1), uint8(2), uint32(math.MaxUint32)), solid(red, 1), solid(red, 1)),
		"many version 0 layers":          colrV1FontOf(t, be(uint8(11), uint16(0)), nil, 40000),
		"many stops":                     colrV1Font(t, inSquare(paintOf(6, colorLine(0, manyStops...), int16(0), int16(0), uint16(0), int16(0), int16(0), uint16(9)))),
		"large":                          colrV1FontOf(t, large(nested(0)), nil, 0),
		"many composites":                colrV1FontOf(t, nested(20), nil, 0),
		"large composites":               colrV1FontOf(t, large(nested(20)), nil, 0),
		"large clip box":                 colrV1FontOf(t, nested(0), clipBox(31*colrV1Em), 0),
		"composites in a large clip box": colrV1FontOf(t, nested(10), clipBox(31*colrV1Em), 0),
	} {
		if _, colored := source.GlyphSupport(colrV1ID); colored {
			t.Errorf("%s: must not be a color glyph", name)
		}
		// The square of the base glyph is drawn instead, in the color of the text.
		const size = 64
		glyphs := text.AppendGlyphs(nil, colrV1Base, &text.GoTextFace{Source: source, Size: size}, nil)
		if len(glyphs) != 1 || glyphs[0].Image == nil {
			t.Errorf("%s: the fallback has no image", name)
			continue
		}
		b := glyphs[0].Image.Bounds()
		if got := glyphs[0].Image.At(b.Min.X+size/2, b.Min.Y+size/2).(color.RGBA); glyphs[0].Colored || got != (color.RGBA{255, 255, 255, 255}) {
			t.Errorf("%s: the fallback: got: %v, colored %v, want white", name, got, glyphs[0].Colored)
		}
		if b.Dx() > size+2 || b.Dy() > size+2 {
			t.Errorf("%s: the bounds of the fallback: got: %v, want about %d by %d", name, b, size, size)
		}
	}
	if _, colored := colrV1FontOf(t, be(uint8(11), uint16(0)), nil, 3).GlyphSupport(colrV1ID); !colored {
		t.Error("a few version 0 layers must be a color glyph")
	}
	if _, colored := colrV1FontOf(t, nested(5), nil, 0).GlyphSupport(colrV1ID); !colored {
		t.Error("a few composites must be a color glyph")
	}
	// A clip box keeps the picture small, however large what is inside it.
	if _, colored := colrV1Font(t, large(nested(5))).GlyphSupport(colrV1ID); !colored {
		t.Error("a large paint in a clip box must be a color glyph")
	}
}

// The SVG table draws a broken glyph within the clip box. When it has no document for the
// glyph, the outline does, within its own bounds.
func TestCOLRV1BrokenWithSVG(t *testing.T) {
	const size = 64
	for name, tc := range map[string]struct {
		id      string
		colored bool
		want    int
	}{
		"usable":     {"glyph1", true, 2 * size},
		"of another": {"glyph2", false, size},
	} {
		doc := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><g id="` + tc.id + `"><path d="M0,0h1024v-1024h-1024z"/></g><g id="glyph3"/></svg>`)
		svg := be(uint16(0), uint32(10), uint32(0), uint16(1), uint16(colrV1ID), uint16(colrV1ID), uint32(14), uint32(len(doc)), doc)
		source := colrV1FontWith(t, []opentype.Table{{Tag: opentype.MustNewTag("SVG "), Content: svg}},
			inSquare(solid(4, 1)), clipBox(2*colrV1Em), 0)
		glyphs := text.AppendGlyphs(nil, colrV1Base, &text.GoTextFace{Source: source, Size: size}, nil)
		if len(glyphs) != 1 || glyphs[0].Image == nil {
			t.Errorf("%s: no image", name)
			continue
		}
		b := glyphs[0].Image.Bounds()
		if glyphs[0].Colored != tc.colored || b.Dx() < tc.want || b.Dx() > tc.want+2 || b.Dy() < tc.want || b.Dy() > tc.want+2 {
			t.Errorf("%s: got: colored %v, %v, want: %v, about %d by %d", name, glyphs[0].Colored, b, tc.colored, tc.want, tc.want)
		}
		if got := glyphs[0].Image.At(b.Min.X+size/2, b.Max.Y-size/2).(color.RGBA); got.A != 255 {
			t.Errorf("%s: got: %v, want an opaque color", name, got)
		}
	}
}
