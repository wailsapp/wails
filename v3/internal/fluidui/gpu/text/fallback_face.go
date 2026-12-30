// Copyright 2026 The fluidui Authors
// SPDX-License-Identifier: Apache-2.0

package text

import (
	"fmt"
	"io"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/vector"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/bidi"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/language"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/segmenter"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/shaping"
)

// NewGoTextFaceSourceAt loads only the selected font from a TTF/OTF collection.
// This avoids decoding every CJK face when one fallback face is required.
func NewGoTextFaceSourceAt(reader io.Reader, index int) (*GoTextFaceSource, error) {
	resource, err := toFontResource(reader)
	if err != nil {
		return nil, err
	}
	loaders, err := opentype.NewLoaders(resource)
	if err != nil {
		return nil, err
	}
	if index < 0 || index >= len(loaders) {
		return nil, fmt.Errorf("text: font collection index %d outside %d faces", index, len(loaders))
	}
	parsed, err := font.NewFont(loaders[index])
	if err != nil {
		return nil, err
	}
	return newGoTextFaceSource(font.NewFace(parsed), loaders[index]), nil
}

// NewGoTextFaceSourceFromFont shares immutable font tables while creating an
// independent mutable face, shaping state and glyph caches. The caller must not
// modify parsed or its tables after passing it to this function.
func NewGoTextFaceSourceFromFont(parsed *font.Font) (*GoTextFaceSource, error) {
	if parsed == nil {
		return nil, fmt.Errorf("text: cannot create a source from a nil font")
	}
	var axes []VariationAxis
	for _, axis := range parsed.AppendVariationAxes(nil) {
		axes = append(axes, VariationAxis{
			Tag: Tag(axis.Tag), Min: axis.Minimum, Default: axis.Default, Max: axis.Maximum,
		})
	}
	return newGoTextFaceSourceWithAxes(font.NewFace(parsed), axes), nil
}

// GlyphSupport reports formats this renderer can draw without realizing a GPU
// image. Unsupported COLRv1-only glyphs must not win over a usable fallback.
func (g *GoTextFaceSource) GlyphSupport(gid uint32) (renderable, colored bool) {
	g.shapeMu.Lock()
	defer g.shapeMu.Unlock()
	switch data := g.f.GlyphData(font.GID(gid)).(type) {
	case font.GlyphOutline:
		return len(data.Segments) > 0, false
	case font.GlyphSVG:
		return len(data.Source) > 0 || len(data.Outline.Segments) > 0, len(data.Source) > 0
	case font.GlyphBitmap:
		return len(data.Data) > 0, data.Format != font.BlackAndWhite && data.Format != font.BlackAndWhiteByteAligned
	case font.GlyphColor:
		if _, ok := data.Paint.(tables.PaintColrLayersResolved); ok {
			return true, true
		}
		if g.colrV1Tree(font.GID(gid), data.Paint) != nil {
			return true, true
		}
		if svg, ok := g.f.GlyphDataSVG(font.GID(gid)); ok && len(svg.Source) > 0 {
			return true, true
		}
		if outline, ok := g.f.GlyphDataOutline(font.GID(gid)); ok {
			return len(outline.Segments) > 0, false
		}
	}
	return false, false
}

// FallbackFace keeps grapheme clusters together while retaining paragraph
// script/bidi context and the primary font's line metrics. Faces and resolver
// configuration must remain immutable, and calls belong to one UI goroutine.
type FallbackFace struct {
	primary *GoTextFace
	resolve func([]rune) *GoTextFace
	lines   *cache[string, *fallbackLine]
}

var _ Face = (*FallbackFace)(nil)

type fallbackRun struct {
	face  *GoTextFace
	value goTextOutputCacheValue
}

type fallbackLine struct {
	primary bool
	runs    []fallbackRun
	value   goTextOutputCacheValue
}

type fallbackInput struct {
	input shaping.Input
	face  *GoTextFace
}

// NewFallbackFace uses resolve to choose one font for each extended grapheme.
// A nil result uses primary. Resolver results must have a non-nil Source and
// the primary's horizontal direction. Configure faces before constructing f.
func NewFallbackFace(primary *GoTextFace, resolve func([]rune) *GoTextFace) (*FallbackFace, error) {
	if primary == nil || primary.Source == nil || !primary.direction().isHorizontal() {
		return nil, fmt.Errorf("text: fallback requires a horizontal primary face")
	}
	return &FallbackFace{primary: primary, resolve: resolve, lines: newTextCache[string, *fallbackLine](512)}, nil
}

func (f *FallbackFace) Metrics() Metrics     { return f.primary.Metrics() }
func (f *FallbackFace) direction() Direction { return f.primary.direction() }
func (f *FallbackFace) private()             {}
func (f *FallbackFace) hasGlyph(r rune) bool {
	if f.primary.hasGlyph(r) {
		return true
	}
	if f.resolve != nil {
		if face := f.resolve([]rune{r}); face != nil {
			return face.hasGlyph(r)
		}
	}
	return false
}

func (f *FallbackFace) line(value string) *fallbackLine {
	return f.lines.getOrCreate(value, func() (*fallbackLine, bool) {
		return f.shape(value), true
	})
}

// Printable ASCII and the ellipsis form individual grapheme clusters when
// the entire line consists of these characters. Check the whole line first
// so combining marks and emoji sequences still go through the segmenter.
func simpleClusters(runes []rune) bool {
	for _, r := range runes {
		if (r < ' ' || r > '~') && r != '…' {
			return false
		}
	}
	return true
}

func (f *FallbackFace) clusterFaces(runes []rune) []*GoTextFace {
	if f.resolve == nil {
		return nil
	}
	var faces []*GoTextFace
	assign := func(offset int, cluster []rune) {
		face := f.resolve(cluster)
		if face == nil || face == f.primary {
			return
		}
		if faces == nil {
			faces = make([]*GoTextFace, len(runes))
			for i := range faces {
				faces[i] = f.primary
			}
		}
		for i := range cluster {
			faces[offset+i] = face
		}
	}
	if simpleClusters(runes) {
		for i := range runes {
			assign(i, runes[i:i+1])
		}
	} else {
		var clusters segmenter.Segmenter
		clusters.Init(runes)
		for it := clusters.GraphemeIterator(); it.Next(); {
			cluster := it.Grapheme()
			assign(cluster.Offset, cluster.Text)
		}
	}
	return faces
}

// No per-line state is used when the primary face covers every cluster.
var primaryLine = fallbackLine{primary: true}

func (f *FallbackFace) shape(value string) *fallbackLine {
	runes := []rune(value)
	faces := f.clusterFaces(runes)
	if faces == nil {
		return &primaryLine
	}
	inputs := f.splitInputs(runes, faces)
	line := &fallbackLine{}
	for _, i := range appendL2VisualOrder(nil, fallbackLevels(runes, inputs, f.primary.Direction)) {
		run := inputs[i]
		out := run.shape()
		line.runs = append(line.runs, fallbackRun{face: run.face, value: goTextOutputCacheValue{outputs: []shaping.Output{out}, width: out.Advance}})
		line.value.outputs = append(line.value.outputs, out)
		line.value.width += out.Advance
	}
	return line
}

func (f *FallbackFace) splitInputs(runes []rune, faces []*GoTextFace) []fallbackInput {
	input := shaping.Input{
		Text: runes, RunEnd: len(runes), Direction: f.primary.diDirection(),
		Face: f.primary.Source.f, Size: float64ToFixed26_6(f.primary.Size),
		Script: f.primary.gScript(), Language: language.Language(f.primary.Language.String()),
	}
	var seg shaping.Segmenter
	var inputs []fallbackInput
	for _, in := range seg.Split(input, &singleFontmap{face: f.primary.Source.f}) {
		for start := in.RunStart; start < in.RunEnd; {
			end := start + 1
			for end < in.RunEnd && faces[end] == faces[start] {
				end++
			}
			next := in
			next.RunStart, next.RunEnd = start, end
			inputs = append(inputs, fallbackInput{input: next, face: faces[start]})
			start = end
		}
	}
	return inputs
}

func fallbackLevels(runes []rune, inputs []fallbackInput, direction Direction) []bidi.Level {
	var paragraph bidi.Paragraph
	baseDirection := bidi.LeftToRight
	if direction == DirectionRightToLeft {
		baseDirection = bidi.RightToLeft
	}
	br := paragraph.Segment(runes, baseDirection)
	levels := make([]bidi.Level, len(inputs))
	for i, in := range inputs {
		for j := 0; j < br.NumRuns(); j++ {
			run := br.Run(j)
			if in.input.RunStart >= run.Start && in.input.RunStart < run.End {
				levels[i] = run.Level
				break
			}
		}
	}
	return levels
}

func (r fallbackInput) shape() shaping.Output {
	face, in := r.face, r.input
	source := face.Source
	in.Face, in.FontFeatures, in.Size = source.f, face.features, float64ToFixed26_6(face.Size)
	source.shapeMu.Lock()
	defer source.shapeMu.Unlock()
	source.applyFaceState(face)
	return source.shaper.ShapePrecise(in)
}

func (f *FallbackFace) advanceAt(value string, index int) float64 {
	line := f.line(value)
	if line.primary {
		return f.primary.advanceAt(value, index)
	}
	return fixed26_6ToFloat64(line.value.advanceAt(value, index))
}

func (f *FallbackFace) appendLazyGlyphsForLine(dst []LazyGlyph, value string, indexOffset int, x, y float64, keep func(float64, float64) bool) []LazyGlyph {
	line := f.line(value)
	if line.primary {
		return f.primary.appendLazyGlyphsForLine(dst, value, indexOffset, x, y, keep)
	}
	for i := range line.runs {
		run := &line.runs[i]
		gs := run.value.ensureGlyphs(run.face.Source, value, run.face)
		dst = run.face.appendLazyGlyphsForGlyphs(dst, gs, indexOffset, x, y, keep)
		x += fixed26_6ToFloat64(run.value.outputs[0].Advance)
	}
	return dst
}

func (f *FallbackFace) appendVectorPathForLine(path *vector.Path, value string, x, y float64) {
	line := f.line(value)
	if line.primary {
		f.primary.appendVectorPathForLine(path, value, x, y)
		return
	}
	for i := range line.runs {
		run := &line.runs[i]
		gs := run.value.ensureGlyphs(run.face.Source, value, run.face)
		run.face.appendVectorPathForGlyphs(path, gs, x, y)
		x += fixed26_6ToFloat64(run.value.outputs[0].Advance)
	}
}
