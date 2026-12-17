//go:build linux || darwin || windows

package skia

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type glyphInfo struct{ Glyph, Mask, Cluster, Var1, Var2 uint32 }
type glyphPosition struct {
	XAdvance, YAdvance, XOffset, YOffset int32
	Var                                  uint32
}
type variation struct {
	Tag   uint32
	Value float32
}

// hbFeature is HarfBuzz's hb_feature_t.
type hbFeature struct {
	Tag, Value, Start, End uint32
}

// codeFeatures turn ligatures off for the code font: code shows its
// characters as they are, never "->" as an arrow or "---" as a dash.
var codeFeatures = []hbFeature{
	{Tag: 0x63616c74, Value: 0, Start: 0, End: ^uint32(0)}, // calt
	{Tag: 0x6c696761, Value: 0, Start: 0, End: ^uint32(0)}, // liga
}

func isCodeFont(key fontKey) bool {
	return strings.HasPrefix(key.File, "builtin:ioskeley-mono")
}

type runBuffer struct {
	Glyphs         *uint16
	Positions      *float32
	UTF8, Clusters uintptr
}
type fontMetrics struct {
	Flags                                                                                                                                                                           uint32
	Top, Ascent, Descent, Bottom, Leading, AverageWidth, MaximumWidth, XMin, XMax, XHeight, CapHeight, UnderlineThickness, UnderlinePosition, StrikeoutThickness, StrikeoutPosition float32
}

type hbAPI struct {
	BlobData        func(*byte, uint32, uint32, uintptr, uintptr) uintptr `symbol:"hb_blob_create"`
	BlobDestroy     func(uintptr)                                         `symbol:"hb_blob_destroy"`
	FaceNew         func(uintptr, uint32) uintptr                         `symbol:"hb_face_create"`
	FontNew         func(uintptr) uintptr                                 `symbol:"hb_font_create"`
	SubFont         func(uintptr) uintptr                                 `symbol:"hb_font_create_sub_font"`
	FuncsNew        func() uintptr                                        `symbol:"hb_font_funcs_create"`
	FuncsDestroy    func(uintptr)                                         `symbol:"hb_font_funcs_destroy"`
	FuncsAdvance    func(uintptr, uintptr, uintptr, uintptr)              `symbol:"hb_font_funcs_set_glyph_h_advance_func"`
	SetFuncs        func(uintptr, uintptr, uintptr, uintptr)              `symbol:"hb_font_set_funcs"`
	FontDestroy     func(uintptr)                                         `symbol:"hb_font_destroy"`
	FontFuncs       func(uintptr)                                         `symbol:"hb_ot_font_set_funcs"`
	FontScale       func(uintptr, int32, int32)                           `symbol:"hb_font_set_scale"`
	FontVariations  func(uintptr, *variation, uint32)                     `symbol:"hb_font_set_variations"`
	BufferNew       func() uintptr                                        `symbol:"hb_buffer_create"`
	BufferDestroy   func(uintptr)                                         `symbol:"hb_buffer_destroy"`
	BufferText      func(uintptr, string, int32, uint32, int32)           `symbol:"hb_buffer_add_utf8"`
	BufferGuess     func(uintptr)                                         `symbol:"hb_buffer_guess_segment_properties"`
	BufferDirection func(uintptr, uint32)                                 `symbol:"hb_buffer_set_direction"`
	Shape           func(uintptr, uintptr, *hbFeature, uint32)            `symbol:"hb_shape"`
	Infos           func(uintptr, *uint32) *glyphInfo                     `symbol:"hb_buffer_get_glyph_infos"`
	Positions       func(uintptr, *uint32) *glyphPosition                 `symbol:"hb_buffer_get_glyph_positions"`
}

var harfbuzz = struct {
	sync.Mutex
	api   hbAPI
	faces map[string]uintptr
}{faces: make(map[string]uintptr)}

func fontFace(path string) (uintptr, error) {
	harfbuzz.Lock()
	face := harfbuzz.faces[path]
	harfbuzz.Unlock()
	if face != 0 {
		return face, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	return fontFaceData(path, data)
}

// loadHarfBuzz runs while harfbuzz's mutex is held.
func loadHarfBuzz() error {
	if harfbuzz.api.FontNew == nil {
		h, err := openHarfbuzzLibrary()
		if err != nil {
			return err
		}
		var api hbAPI
		v := reflect.ValueOf(&api).Elem()
		for i := 0; i < v.NumField(); i++ {
			p, err := librarySymbol(h, v.Type().Field(i).Tag.Get("symbol"))
			if err != nil {
				closeLibrary(h)
				return err
			}
			purego.RegisterFunc(v.Field(i).Addr().Interface(), p)
		}
		harfbuzz.api = api
	}
	return nil
}

func fontFaceData(key string, data []byte) (uintptr, error) {
	harfbuzz.Lock()
	defer harfbuzz.Unlock()
	if face := harfbuzz.faces[key]; face != 0 {
		return face, nil
	}
	if len(data) == 0 {
		return 0, fmt.Errorf("empty font data")
	}
	if err := loadHarfBuzz(); err != nil {
		return 0, err
	}
	// HB_MEMORY_MODE_DUPLICATE copies the Go bytes before returning.
	blob := harfbuzz.api.BlobData(&data[0], uint32(len(data)), 0, 0, 0)
	if blob == 0 {
		return 0, fmt.Errorf("load HarfBuzz embedded font %q", key)
	}
	face := harfbuzz.api.FaceNew(blob, 0)
	harfbuzz.api.BlobDestroy(blob)
	harfbuzz.faces[key] = face
	return face, nil
}

type fontKey struct {
	Family, File string
	Size         float64
	Weight       int
	Grayscale    bool
}
type textKey struct {
	Font      fontKey
	Text      string
	Tracking  float64
	Direction uint32
}
type font struct {
	native, hb uintptr
	metrics    fontMetrics
}
type shapedText struct {
	blob  uintptr
	width float64
	font  *font
}

func (s *Surface) FontReady(file string) error {
	if s.fontFaces[file] != 0 {
		return nil
	}
	bytes, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return s.FontReadyData(file, bytes)
}

// FontReadyData registers immutable embedded font bytes without a temporary
// file. The caller must use a stable, unique key for each font's bytes.
func (s *Surface) FontReadyData(key string, bytes []byte) error {
	if s.fontFaces[key] != 0 {
		return nil
	}
	if len(bytes) == 0 {
		return fmt.Errorf("empty font file")
	}
	if _, err := fontFaceData(key, bytes); err != nil {
		return err
	}
	data := s.api.DataCopy(&bytes[0], uintptr(len(bytes)))
	face := s.api.TypefaceData(s.manager, data, 0)
	s.api.DataUnref(data)
	if face == 0 {
		return fmt.Errorf("Skia could not load font %q", key)
	}
	s.fontFaces[key] = face
	return nil
}

func (s *Surface) getFont(key fontKey) *font {
	if f := s.fonts[key]; f != nil {
		return f
	}
	typeface := s.api.TypefaceVariations(s.fontFaces[key.File], float32(key.Weight), float32(key.Size))
	f := &font{native: s.api.FontNew(typeface, float32(key.Size), 1, 0)}
	s.api.TypefaceUnref(typeface)
	s.api.FontSubpixel(f.native, true)
	s.api.FontHinting(f.native, 1)
	edging := int32(2)
	if key.Grayscale {
		edging = 1
	}
	s.api.FontEdging(f.native, edging)
	s.api.FontMetrics(f.native, &f.metrics)
	face, _ := fontFace(key.File) // FontReady validates the font file before this surface is exposed.
	f.hb = harfbuzz.api.FontNew(face)
	harfbuzz.api.FontFuncs(f.hb)
	units := int32(math.Round(key.Size * 65536))
	harfbuzz.api.FontScale(f.hb, units, units)
	vars := []variation{{Tag: 0x77676874, Value: float32(key.Weight)}, {Tag: 0x6f70737a, Value: float32(key.Size)}}
	harfbuzz.api.FontVariations(f.hb, &vars[0], uint32(len(vars)))
	// Chromium shapes using Skia's glyph advances, rather than reading hmtx
	// directly. Inherit OpenType glyph lookup and override only those advances.
	parent := f.hb
	f.hb = harfbuzz.api.SubFont(parent)
	harfbuzz.api.FontDestroy(parent)
	funcs := harfbuzz.api.FuncsNew()
	harfbuzz.api.FuncsAdvance(funcs, s.api.FontAdvanceCallback(), 0, 0)
	harfbuzz.api.SetFuncs(f.hb, funcs, f.native, 0)
	harfbuzz.api.FuncsDestroy(funcs)
	s.fonts[key] = f
	return f
}

func (s *Surface) shape(key textKey) *shapedText {
	if text := s.text[key]; text != nil {
		return text
	}
	if len(s.text) >= 512 {
		s.clearText()
	}
	f := s.getFont(key.Font)
	result := &shapedText{font: f}
	if key.Text != "" {
		buffer := harfbuzz.api.BufferNew()
		defer harfbuzz.api.BufferDestroy(buffer)
		harfbuzz.api.BufferText(buffer, key.Text, int32(len(key.Text)), 0, -1)
		if key.Direction != 0 {
			harfbuzz.api.BufferDirection(buffer, key.Direction)
		}
		harfbuzz.api.BufferGuess(buffer)
		if isCodeFont(key.Font) {
			harfbuzz.api.Shape(f.hb, buffer, &codeFeatures[0], uint32(len(codeFeatures)))
		} else {
			harfbuzz.api.Shape(f.hb, buffer, nil, 0)
		}
		var count uint32
		infos := harfbuzz.api.Infos(buffer, &count)
		positions := harfbuzz.api.Positions(buffer, &count)
		if count > 0 {
			builder := s.api.BlobBuilderNew()
			defer s.api.BlobBuilderDelete(builder)
			run := s.api.BlobRun(builder, f.native, int32(count), nil)
			glyphs := unsafe.Slice(run.Glyphs, count)
			points := unsafe.Slice(run.Positions, count*2)
			info := unsafe.Slice(infos, count)
			pos := unsafe.Slice(positions, count)
			x, y := float64(0), float64(0)
			for i, p := range pos {
				glyphs[i] = uint16(info[i].Glyph)
				points[i*2] = float32(x + float64(p.XOffset)/65536)
				points[i*2+1] = float32(y - float64(p.YOffset)/65536)
				x += float64(p.XAdvance) / 65536
				if i == len(pos)-1 || info[i+1].Cluster != info[i].Cluster {
					x += key.Tracking
				}
				y -= float64(p.YAdvance) / 65536
			}
			result.width = x
			result.blob = s.api.BlobBuilderMake(builder)
		}
	}
	s.text[key] = result
	return result
}

func (s *Surface) clearText() {
	for key, text := range s.text {
		if text.blob != 0 {
			s.api.BlobUnref(text.blob)
		}
		delete(s.text, key)
	}
}

func (s *Surface) MeasureText(family, file, text string, size float64, weight int) (float64, float64) {
	t := s.shape(textKey{Font: fontKey{Family: family, File: file, Size: size, Weight: weight}, Text: text, Direction: s.textDirection})
	return t.width, float64(t.font.metrics.Descent - t.font.metrics.Ascent)
}

func (s *Surface) Text(b Box, family, file, text string, size float64, weight int, argb uint32, center bool) {
	t := s.shape(textKey{Font: fontKey{Family: family, File: file, Size: size, Weight: weight, Grayscale: s.grayscaleText}, Text: text, Tracking: s.tracking, Direction: s.textDirection})
	if t.blob == 0 {
		return
	}
	x := b.X
	if center {
		// Blink rounds text widths up to a LayoutUnit and floors the flex offset.
		width := math.Ceil(t.width*64) / 64
		x += math.Floor((b.W-width)*32) / 64
	}
	m := t.font.metrics
	y := b.Y + b.H/2 - float64(m.Ascent+m.Descent)/2
	// Blink snaps the layout baseline before applying the device-scale matrix.
	// Snapping only after scaling moves odd-height line boxes at higher density.
	y = math.Round(y)
	s.paintColor(argb)
	s.api.Style(s.paint, 0)
	s.api.DrawBlob(s.canvas, t.blob, float32(x), float32(y), s.paint)
}

// WithGrayscale selects greyscale glyph coverage without changing layer
// compositing. The text cache includes this mode in its font key.
func (s *Surface) WithGrayscale(draw func()) {
	previous := s.grayscaleText
	s.grayscaleText = true
	defer func() { s.grayscaleText = previous }()
	draw()
}

func (s *Surface) WithTracking(spacing float64, draw func()) {
	previous := s.tracking
	s.tracking = spacing
	defer func() { s.tracking = previous }()
	draw()
}

func (s *Surface) WithTextDirection(rightToLeft bool, draw func()) {
	previous := s.textDirection
	if rightToLeft {
		s.textDirection = 5 // HB_DIRECTION_RTL
	} else {
		s.textDirection = 4 // HB_DIRECTION_LTR
	}
	defer func() { s.textDirection = previous }()
	draw()
}
