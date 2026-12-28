package gpudraw

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"sort"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu/text"
	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type fontKey struct {
	size, opticalSize float64
	weight            int
	family            fluidui.FontFamily
	direction         fluidui.Direction
	source            *text.GoTextFaceSource
}

type glyphDraw struct {
	image   *gpu.Image
	bounds  fluidui.Rect
	colored bool
	italic  bool
	tint    color.Color
	motion  fluidui.Transform
	opacity float64
}

const (
	glyphAtlasSize     = 1024
	maxGlyphAtlasPages = 4
)

type glyphShelf struct{ x, y, rowHeight int }

// reserve leaves a transparent pixel around every glyph for bilinear sampling.
// It is independent of GPU resources so packing can be tested without a driver.
func (s *glyphShelf) reserve(width, height int) (image.Rectangle, bool) {
	if width <= 0 || height <= 0 || width+2 > glyphAtlasSize || height+2 > glyphAtlasSize {
		return image.Rectangle{}, false
	}
	x, y, rowHeight := s.x, s.y, s.rowHeight
	if x+width+2 > glyphAtlasSize {
		x, y, rowHeight = 0, y+rowHeight, 0
	}
	if y+height+2 > glyphAtlasSize {
		return image.Rectangle{}, false
	}
	s.x, s.y, s.rowHeight = x+width+2, y, max(rowHeight, height+2)
	return image.Rect(x+1, y+1, x+1+width, y+1+height), true
}

type glyphAtlasPage struct {
	image *gpu.Image
	shelf glyphShelf
}

type cachedGlyph struct {
	page   *gpu.Image
	source fluidui.Rect
}

// fontCache is shared by the window and its GPU layers. The text package owns
// its glyph atlas and shaping caches; we never rasterise a label or UI surface.
type fontCache struct {
	source         *text.GoTextFaceSource
	mono, monoBold *text.GoTextFaceSource
	family         fluidui.FontFamily
	direction      fluidui.Direction
	italic         bool
	faces          map[fontKey]*text.GoTextFace
	fallbackFaces  map[fontKey]*text.FallbackFace
	fallback       *fontFallback
	hinted         *hintedFonts
	glyphs         []text.LazyGlyph
	measures       map[measureKey][2]float64
	draws          []glyphDraw
	seen           map[weak.Pointer[gpu.Image]]cachedGlyph
	sweep          int
	pages          []glyphAtlasPage
}

func newFontCache(path string) (*fontCache, error) {
	return newFontCacheWithData(path, nil)
}

func newFontCacheWithData(path string, embedded []byte) (*fontCache, error) {
	source, err := primaryFontSource(path, embedded)
	if err != nil {
		return nil, err
	}
	return &fontCache{
		source:        source,
		faces:         make(map[fontKey]*text.GoTextFace),
		fallbackFaces: make(map[fontKey]*text.FallbackFace),
		seen:          make(map[weak.Pointer[gpu.Image]]cachedGlyph),
		sweep:         4096,
	}, nil
}

func primaryFontSource(path string, embedded []byte) (*text.GoTextFaceSource, error) {
	if path == "" && len(embedded) == 0 {
		return bundledSource(bundledInter)
	}
	data, err := primaryFontDataWithEmbedded(path, embedded)
	if err != nil {
		return nil, fmt.Errorf("read GPU font: %w", err)
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse GPU font: %w", err)
	}
	return source, nil
}

func primaryFontData(path string) ([]byte, error) {
	return primaryFontDataWithEmbedded(path, nil)
}

func primaryFontDataWithEmbedded(path string, embedded []byte) ([]byte, error) {
	if len(embedded) > 0 {
		return embedded, nil
	}
	if path == "" {
		return assets.Inter(), nil
	}
	return os.ReadFile(path)
}

func (f *fontCache) close() {
	if f.hinted != nil {
		f.hinted.close()
		f.hinted = nil
	}
	for _, page := range f.pages {
		page.image.Dispose()
	}
	f.pages, f.glyphs, f.draws = nil, nil, nil
	f.seen, f.faces, f.source, f.mono, f.monoBold = nil, nil, nil, nil, nil
	f.fallbackFaces, f.fallback, f.measures = nil, nil, nil
}

// cacheGlyph copies a newly encountered glyph into a bounded GPU atlas. The
// copy stays on the GPU, and subsequent label glyphs share one batch source.
// If all pages fill up, ordinary text/v2 glyph textures remain a valid fallback.
func (b *Backend) cacheGlyph(img *gpu.Image) cachedGlyph {
	f := b.text
	key := weak.Make(img)
	if cached, ok := f.seen[key]; ok {
		if cached.page == nil {
			cached.page = img
		}
		return cached
	}
	bounds := img.Bounds()
	cached := cachedGlyph{source: fluidui.Rect{X: float64(bounds.Min.X), Y: float64(bounds.Min.Y), W: float64(bounds.Dx()), H: float64(bounds.Dy())}}
	// Count newly observed glyph coverage, not driver upload calls: text/v2
	// does not expose cache misses or internal atlas repacking.
	b.uploaded(bounds.Dx() * bounds.Dy())
	for i := 0; i < maxGlyphAtlasPages; i++ {
		if i == len(f.pages) {
			if bounds.Dx()+2 > glyphAtlasSize || bounds.Dy()+2 > glyphAtlasSize {
				break
			}
			f.pages = append(f.pages, glyphAtlasPage{})
		}
		page := &f.pages[i]
		region, ok := page.shelf.reserve(bounds.Dx(), bounds.Dy())
		if !ok {
			continue
		}
		b.ensureGlyphRows(page, region.Max.Y+1)
		op := &gpu.DrawImageOptions{}
		op.GeoM.Translate(float64(region.Min.X), float64(region.Min.Y))
		page.image.DrawImage(img, op)
		b.shared.stats.DrawCalls++
		cached.page = page.image
		cached.source.X, cached.source.Y = float64(region.Min.X), float64(region.Min.Y)
		break
	}
	// Keep no strong reference to text/v2's evictable source image.
	f.seen[key] = cached
	if cached.page == nil {
		cached.page = img
	}
	return cached
}

// A small window usually fills just a few rows. Keep the packing width
// fixed so growing the first page never changes existing glyph coordinates.
func (b *Backend) ensureGlyphRows(page *glyphAtlasPage, rows int) {
	old := page.image
	if old != nil && rows <= old.Bounds().Dy() {
		return
	}
	height := glyphAtlasSize
	if page == &b.text.pages[0] {
		height = 64
		for height < rows {
			height *= 2
		}
	}
	page.image = gpu.NewImageWithOptions(image.Rect(0, 0, glyphAtlasSize, height), &gpu.NewImageOptions{Unmanaged: true})
	if old == nil {
		return
	}
	page.image.DrawImage(old, nil)
	b.shared.stats.DrawCalls++
	for key, glyph := range b.text.seen {
		if glyph.page == old {
			glyph.page = page.image
			b.text.seen[key] = glyph
		}
	}
	if b.batchImage == old {
		b.batchImage = page.image
	}
	// Another layer can still have a pending batch using old. The engine
	// releases it when the last such reference goes away.
}

func (f *fontCache) face(size, opticalSize float64, weight int) *text.GoTextFace {
	family, direction := fluidui.SansFont, fluidui.LeftToRight
	if f.family == fluidui.MonospaceFont {
		family = fluidui.MonospaceFont
	}
	if f.direction == fluidui.RightToLeft {
		direction = fluidui.RightToLeft
	}
	source := f.source
	if f.family == fluidui.MonospaceFont {
		source = f.monoSource(weight >= 600)
	}
	return f.faceForSource(source, fontKey{size: size, opticalSize: opticalSize, weight: weight, family: family, direction: direction})
}

func (f *fontCache) faceForSource(source *text.GoTextFaceSource, key fontKey) *text.GoTextFace {
	key.source = source
	if face := f.faces[key]; face != nil {
		return face
	}
	face := &text.GoTextFace{Source: source, Size: key.size}
	if key.direction == fluidui.RightToLeft {
		face.Direction = text.DirectionRightToLeft
	}
	if source != f.mono && source != f.monoBold {
		face.SetVariation(text.Tag(0x77676874), float32(key.weight))      // wght
		face.SetVariation(text.Tag(0x6f70737a), float32(key.opticalSize)) // opsz
	} else {
		// Code shows its characters as they are: no ligature draws "->" as an
		// arrow or "---" as a dash.
		face.SetFeature(text.Tag(0x63616c74), 0) // calt
		face.SetFeature(text.Tag(0x6c696761), 0) // liga
	}
	f.faces[key] = face
	if f.hinted != nil {
		f.hinted.faces[face] = key
	}
	return face
}

func (b *Backend) WithFontFamily(family fluidui.FontFamily, draw func()) {
	if b.text != nil && b.text.family == family { // (it changes nothing: not a scope of the recording)
		draw()
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpFontFamily, s: string(family)})
		defer b.recClose()
	}
	previous := b.text.family
	b.text.family = family
	defer func() { b.text.family = previous }()
	draw()
}

func (b *Backend) WithTextDirection(direction fluidui.Direction, draw func()) {
	if b.text != nil && b.text.direction == direction {
		draw()
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpTextDirection, s: string(direction)})
		defer b.recClose()
	}
	previous := b.text.direction
	b.text.direction = direction
	defer func() { b.text.direction = previous }()
	draw()
}

func (b *Backend) WithItalic(italic bool, draw func()) {
	if b.text != nil && b.text.italic == italic {
		draw()
		return
	}
	if b.recording() {
		b.recOpen(&Entry{Op: OpItalic, n: int(boolBit(italic))})
		defer b.recClose()
	}
	previous := b.text.italic
	b.text.italic = italic
	defer func() { b.text.italic = previous }()
	draw()
}

func validFontSize(size float64) bool {
	return size > 0 && !math.IsNaN(size) && !math.IsInf(size, 0)
}

// Measure only shapes glyphs in Go; it does not create or read GPU textures.
// Measures are kept: the same text in the same font is measured once (a list measures each of
// its rows' labels in every frame to know whether it shows them).
func (b *Backend) Measure(label string, size float64, weight int) (float64, float64) {
	if b.text == nil || !validFontSize(size) {
		return 0, 0
	}
	f := b.text
	key := measureKey{label: label, size: size, weight: weight, family: f.family, direction: f.direction, italic: f.italic}
	if m, ok := f.measures[key]; ok {
		return m[0], m[1]
	}
	face := f.textFace(size, size, weight)
	m := face.Metrics()
	height := m.HAscent + m.HDescent
	width, _ := text.Measure(label, face, height)
	if f.measures == nil {
		f.measures = make(map[measureKey][2]float64)
	} else if len(f.measures) >= textCacheLimit {
		clear(f.measures)
	}
	f.measures[key] = [2]float64{width, height}
	return width, height
}

// A scrolling table continuously introduces new labels. Keep a few screens
// of text and reuse the map buckets instead of rebuilding them as it scrolls.
const textCacheLimit = 1536

type measureKey struct {
	label     string
	size      float64
	weight    int
	family    fluidui.FontFamily
	direction fluidui.Direction
	italic    bool
}

// TextBaseline reports the baseline used by textOrigin in logical pixels.
// Layout and rendering share face metrics, including the scoped font family.
func (b *Backend) TextBaseline(size float64, weight int, lineHeight float64) float64 {
	if b.text == nil || !validFontSize(size) {
		return lineHeight
	}
	m := b.text.textFace(size, size, weight).Metrics()
	ascent, descent := math.Round(m.HAscent), math.Round(m.HDescent)
	return ascent + math.Floor((lineHeight-ascent-descent)/2)
}

// textOrigin treats bounds.H as the line height. Like Blink's inline layout,
// it rounds font metrics and floors the ascent's half-leading in logical pixels,
// then snaps the baseline before the device-scale transform. Ebitengine uses an
// integer physical glyph baseline, which is removed from the image translation.
func textOrigin(bounds fluidui.Rect, width, ascent, descent, scale float64, center bool) (float64, float64) {
	x := bounds.X
	if center {
		width = math.Ceil(width*64) / 64
		x += math.Floor((bounds.W-width)*32) / 64
	}
	logicalAscent, logicalDescent := math.Round(ascent/scale), math.Round(descent/scale)
	leading := math.Floor((bounds.H - logicalAscent - logicalDescent) / 2)
	baseline := math.Round(bounds.Y + logicalAscent + leading)
	// Snap before subtracting the glyph origin; subtracting first can turn an
	// exact half pixel into .499999... at fractional scales.
	return x, (math.Round(baseline*scale) - math.Floor(ascent)) / scale
}

// glyphDestination keeps the cached coverage on physical pixels. The glyph
// image already includes antialiasing for its shaped subpixel advance; a
// fractional texture translation would filter that coverage a second time.
func glyphDestination(bounds image.Rectangle, x, y, scale float64) fluidui.Rect {
	return fluidui.Rect{
		X: (math.Round(x*scale) + float64(bounds.Min.X)) / scale,
		Y: (math.Round(y*scale) + float64(bounds.Min.Y)) / scale,
		W: float64(bounds.Dx()) / scale,
		H: float64(bounds.Dy()) / scale,
	}
}

// trackingOffsets spaces shaping clusters, keeping ligatures and combining
// marks together. The final cluster includes trailing tracking, matching the
// existing renderer's letter-spacing width for centred labels.
func trackingOffsets(glyphs []text.LazyGlyph, tracking float64, visit func(int, float64)) float64 {
	var offset, longest float64
	for i, glyph := range glyphs {
		if i > 0 {
			previous := glyphs[i-1]
			if glyph.OriginY != previous.OriginY {
				offset = 0
			} else if glyph.StartIndexInBytes != previous.StartIndexInBytes || glyph.EndIndexInBytes != previous.EndIndexInBytes {
				offset += tracking
			}
		}
		if visit != nil {
			visit(i, offset)
		}
		longest = max(longest, glyph.OriginX+glyph.AdvanceX+offset+tracking)
	}
	return longest
}

// Text composes cached glyph textures on the GPU. Initial glyph coverage is
// generated by text/v2's small per-glyph cache; no string-sized bitmap exists.
func (b *Backend) Text(bounds fluidui.Rect, label string, size float64, weight int, tint color.Color, center bool, tracking float64) {
	if b.recording() {
		b.recCall(&Entry{Op: OpText, r: bounds, s: label, f: [4]float64{size, tracking, float64(boolBit(center))}, n: weight, c: tint})
		defer b.recEnd()
	}
	b.drawText(bounds, label, size, weight, tint, center, tracking, nil, nil)
}

// TextWithEffect draws shaped text with a per-cluster transform and opacity.
func (b *Backend) TextWithEffect(bounds fluidui.Rect, label string, size float64, weight int, tint color.Color, center bool, tracking float64, effect fluidui.TextEffect) {
	if b.recording() {
		call := &textEffectCall{source: effect}
		b.recCall(&Entry{Op: OpTextEffect, r: bounds, s: label, f: [4]float64{size, tracking, float64(boolBit(center))}, n: weight, c: tint, x: call})
		defer b.recEnd()
		defer call.keep()
		effect = call
	}
	b.drawText(bounds, label, size, weight, tint, center, tracking, nil, effect)
}

func (b *Backend) TextSpans(bounds fluidui.Rect, label string, size float64, weight int, tint color.Color, spans []fluidui.TextSpan) {
	if b.recording() {
		b.recCall(&Entry{Op: OpTextSpans, r: bounds, s: label, f: [4]float64{size}, n: weight, c: tint, x: append([]fluidui.TextSpan(nil), spans...)})
		defer b.recEnd()
	}
	b.drawText(bounds, label, size, weight, tint, false, 0, spans, nil)
}

// TextSpansWithEffect combines syntax colours with a per-cluster text effect.
func (b *Backend) TextSpansWithEffect(bounds fluidui.Rect, label string, size float64, weight int, tint color.Color, spans []fluidui.TextSpan, effect fluidui.TextEffect) {
	if b.recording() {
		call := &textEffectCall{source: effect, spans: append([]fluidui.TextSpan(nil), spans...)}
		b.recCall(&Entry{Op: OpTextEffect, r: bounds, s: label, f: [4]float64{size}, n: weight, c: tint, x: call})
		defer b.recEnd()
		defer call.keep()
		effect = call
	}
	b.drawText(bounds, label, size, weight, tint, false, 0, spans, effect)
}

// textEffectCall is what a recording keeps of a text effect. An effect reads a clock, so a
// frame recorded dry and drawn later keeps the style each cluster was given: the replay is
// what was measured, and a change of style is a change of the entry's hash.
type textEffectCall struct {
	source fluidui.TextEffect // the effect, until the call has been recorded
	spans  []fluidui.TextSpan
	styles []textUnitStyle
}

type textUnitStyle struct {
	offset    int
	transform fluidui.Transform
	opacity   float64
	styled    bool
}

// keep ends the call: from here on it answers with what it was told.
func (c *textEffectCall) keep() { c.source = nil }

func (c *textEffectCall) TextUnitStyle(label string, byteOffset int) (fluidui.Transform, float64, bool) {
	if c.source != nil {
		transform, opacity, styled := c.source.TextUnitStyle(label, byteOffset)
		c.styles = append(c.styles, textUnitStyle{byteOffset, transform, opacity, styled})
		return transform, opacity, styled
	}
	for i := range c.styles {
		if style := &c.styles[i]; style.offset == byteOffset {
			return style.transform, style.opacity, style.styled
		}
	}
	return fluidui.Transform{}, 1, false
}

func (b *Backend) drawText(bounds fluidui.Rect, label string, size float64, weight int, tint color.Color, center bool, tracking float64, spans []fluidui.TextSpan, effect fluidui.TextEffect) {
	if b.text == nil || label == "" || paintcolor.Alpha(tint) == 0 || !validFontSize(size) || math.IsNaN(tracking) || math.IsInf(tracking, 0) {
		return
	}
	f := b.text
	if b.measuring() && effect == nil { // Dynamic glyph transforms cannot share cached ink.
		ox, oy := math.Floor(bounds.X*b.scale), math.Floor(bounds.Y*b.scale)
		key := textInkKey{label: label, size: size, tracking: tracking, w: bounds.W, h: bounds.H, fx: bounds.X*b.scale - ox, fy: bounds.Y*b.scale - oy,
			lx: bounds.X - math.Floor(bounds.X), ly: bounds.Y - math.Floor(bounds.Y),
			weight: weight, center: center, italic: f.italic, family: f.family, direction: f.direction}
		key.normalizeWidth()
		// (the ink is kept from the corner of its pixel, and measured from there whether it was
		// kept or not, so that it is the same either way)
		place := func(box inkBox) {
			if box.any {
				b.ink(float64(box.x0)+ox, float64(box.y0)+oy, float64(box.x1)+ox, float64(box.y1)+oy)
			}
		}
		if box, ok := b.textInks[key]; ok {
			place(box)
			if b.rec.dry {
				return
			}
			if box.any && b.clipsRect(float64(box.x0)+ox, float64(box.y0)+oy, float64(box.x1)+ox, float64(box.y1)+oy) {
				return
			}
			b.inkMuted = true // (drawn, and measured already)
			defer func() { b.inkMuted = false }()
			goto draw
		}
		b.measuringText, b.textBox = true, inkBox{}
		defer func() {
			b.measuringText = false
			box := b.textBox
			if box.any {
				x, y := float32(ox), float32(oy)
				box.x0, box.y0, box.x1, box.y1 = box.x0-x, box.y0-y, box.x1-x, box.y1-y
			}
			place(box)
			if b.textInks == nil {
				b.textInks = make(map[textInkKey]inkBox)
			} else if len(b.textInks) >= textCacheLimit {
				clear(b.textInks)
			}
			b.textInks[key] = box
		}()
	}
draw:
	// Optical size is a font design axis in logical pixels, independent of DPI.
	face := f.textFace(size*b.scale, size, weight)
	m := face.Metrics()
	op := text.LayoutOptions{LineSpacing: m.HAscent + m.HDescent}
	// Our glyph bounds use a left-origin physical coordinate system regardless
	// of paragraph direction; align the shaped run here, then place its logical
	// start against the requested box below.
	if f.direction == fluidui.RightToLeft {
		op.PrimaryAlign = text.AlignEnd
	}
	f.glyphs = text.AppendLazyGlyphs(f.glyphs[:0], label, face, &op)
	var width float64
	if center || f.direction == fluidui.RightToLeft {
		width = trackingOffsets(f.glyphs, tracking*b.scale, nil) / b.scale
	}
	x, y := textOrigin(bounds, width, m.HAscent, m.HDescent, b.scale, center)
	if !center && f.direction == fluidui.RightToLeft {
		x += bounds.W - width
	}
	f.draws = f.draws[:0]
	// Realize first, then draw: alternating glyph uploads and draws would flush
	// Ebitengine's atlas update batch for every newly encountered glyph.
	placeGlyph := func(index int, offset float64) {
		glyph := f.glyphs[index]
		if glyph.ImageBounds.Empty() {
			return
		}
		if len(b.clips) != 0 && effect == nil && f.hinted == nil && !f.italic {
			if positioned, ok := glyph.OutlineBoundsAtX(x*b.scale + offset); ok && b.clippedOutlineGlyph(glyphDestination(positioned, 0, y, b.scale), glyphTint(glyph.StartIndexInBytes, tint, spans)) {
				return
			}
		}
		// Include the final X position in cached coverage instead of rounding
		// centring and tracking away, or filtering the glyph a second time.
		img, positioned := f.glyphImage(glyph, x*b.scale+offset)
		if img == nil {
			return
		}
		draw := glyphDraw{
			image:   img,
			bounds:  glyphDestination(positioned, 0, y, b.scale),
			colored: glyph.Colored(),
			italic:  f.italic,
			tint:    glyphTint(glyph.StartIndexInBytes, tint, spans),
			opacity: 1,
		}
		if effect != nil {
			if transform, opacity, ok := effect.TextUnitStyle(label, glyph.StartIndexInBytes); ok {
				draw.motion = transform
				draw.opacity = clampOpacity(opacity)
			}
		}
		f.draws = append(f.draws, draw)
	}
	if tracking == 0 {
		for i := range f.glyphs {
			placeGlyph(i, 0)
		}
	} else {
		trackingOffsets(f.glyphs, tracking*b.scale, placeGlyph)
	}
	for _, glyph := range f.draws {
		if glyph.opacity <= 0 {
			continue
		}
		cached := b.cacheGlyph(glyph.image)
		c := glyph.tint
		b.glyphCurve = 0
		if glyph.colored {
			c = paintcolor.WithOpacity(color.NRGBA{255, 255, 255, 255}, float64(paintcolor.Alpha(c)))
		} else if b.smoothing == fluidui.FontSmoothingMacOS {
			b.glyphCurve = smoothingCurve(size*b.scale, c)
		}
		if glyph.opacity < 1 {
			c = paintcolor.WithOpacity(c, glyph.opacity)
		}
		switch {
		case textMotionActive(glyph.motion):
			b.drawTextureTransformed(cached.page, cached.source, glyph.bounds, c, glyph.motion, glyph.italic)
		case glyph.italic:
			b.drawItalicTexture(cached.page, cached.source, glyph.bounds, c)
		default:
			b.drawTexture(cached.page, cached.source, glyph.bounds, c)
		}
	}
	b.glyphCurve = 0
	// The shared scratch slices must not keep evicted cache images alive.
	clear(f.draws)
	clear(f.glyphs)
	if len(f.seen) >= f.sweep {
		for key := range f.seen {
			if key.Value() == nil {
				delete(f.seen, key)
			}
		}
		f.sweep = len(f.seen) + 4096
	}
}

// Preserve the full ink footprint even when clipping avoids glyph realisation.
// Hinted, coloured and transformed glyphs retain the normal quad path.
func (b *Backend) clippedOutlineGlyph(bounds fluidui.Rect, tint color.Color) bool {
	bounds = b.physical(bounds)
	x1, y1 := bounds.X+bounds.W, bounds.Y+bounds.H
	if !b.clipsRect(bounds.X, bounds.Y, x1, y1) {
		return false
	}
	if paintcolor.Alpha(tint) != 0 {
		if b.measuringText {
			b.textBox.add(bounds.X, bounds.Y, x1, y1)
		} else if b.measuring() {
			b.ink(bounds.X, bounds.Y, x1, y1)
		}
	}
	return true
}

func clampOpacity(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func textMotionActive(t fluidui.Transform) bool {
	if t.X != 0 || t.Y != 0 || t.Rotation != 0 {
		return true
	}
	if t.ScaleX != 0 && t.ScaleX != 1 || t.ScaleY != 0 && t.ScaleY != 1 {
		return true
	}
	return false
}

func glyphTint(offset int, foreground color.Color, spans []fluidui.TextSpan) color.Color {
	if len(spans) == 0 {
		return foreground
	}
	i := sort.Search(len(spans), func(i int) bool { return spans[i].End > offset })
	if i < len(spans) && spans[i].Start <= offset {
		return &spans[i].Color
	}
	return foreground
}

// textInkKey is what the ink of a text depends on: its arguments, the font state, and where
// in a pixel its box starts, physical (glyphs are placed at fractions of a pixel) and logical
// (the baseline is rounded to logical pixels: see textOrigin).
type textInkKey struct {
	label                                string
	size, tracking, w, h, fx, fy, lx, ly float64
	weight                               int
	center, italic                       bool
	family                               fluidui.FontFamily
	direction                            fluidui.Direction
}

// For left-aligned text the width of the box affects neither textOrigin
// nor glyph placement. Keep its ink reusable throughout a window resize.
func (k *textInkKey) normalizeWidth() {
	if !k.center && k.direction != fluidui.RightToLeft {
		k.w = 0
	}
}
