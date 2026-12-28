package fluidui

import (
	"fmt"
	"image/color"

	highlight "github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/pkg/fluidui/syntax"
)

// TextSpan colours a half-open UTF-8 byte range without changing shaping.
type TextSpan struct {
	Start, End int
	Color      color.NRGBA
}

// gpuTextSpans lets a backend colour the glyphs of one complete shaped run.
type gpuTextSpans interface {
	TextSpans(Rect, string, float64, int, color.Color, []TextSpan)
}

// TextSpans preserves the full run's layout while applying ordered,
// non-overlapping byte spans. Unmarked glyphs use foreground.
func (r *Renderer) TextSpans(b Rect, text string, size float64, weight int, foreground color.Color, spans []TextSpan) {
	if r.textTint != nil {
		foreground = r.textTint
	}
	if len(spans) == 0 {
		r.Text(b, text, size, weight, foreground, false)
		return
	}
	if r.textEffect != nil {
		if gpu, ok := r.gpu.(gpuTextEffectSpans); ok {
			gpu.TextSpansWithEffect(b, text, size*r.TextScale(), weight, foreground, spans, r.textEffect)
			return
		}
	}
	if gpu, ok := r.gpu.(gpuTextSpans); ok {
		gpu.TextSpans(b, text, size*r.TextScale(), weight, foreground, spans)
		return
	}
	// Reference backends redraw a complete run through colour clips. The native
	// GPU path above shapes once and applies colours directly to cached glyphs.
	start := 0
	draw := func(a, z int, ink color.Color) {
		if a >= z {
			return
		}
		left, _ := r.Measure(text[:a], size, weight)
		right, _ := r.Measure(text[:z], size, weight)
		r.clip(Rect{b.X + left, b.Y, right - left, b.H}, 0, func() { r.Text(b, text, size, weight, ink, false) })
	}
	for _, span := range spans {
		a, z := min(max(span.Start, start), len(text)), min(max(span.End, start), len(text))
		draw(start, a, foreground)
		draw(a, z, span.Color)
		start = max(a, z)
	}
	draw(start, len(text), foreground)
}

func syntaxColor(kind highlight.Kind, theme Theme) color.NRGBA {
	// A diff's lines take the colours DiffView gives added and removed lines.
	switch kind {
	case highlight.Inserted:
		return diffInsertInk(theme)
	case highlight.Deleted:
		return theme.Destructive
	case highlight.Heading:
		return toneInk(ToneInfo, theme)
	case highlight.Section:
		return toneInk(TonePurple, theme)
	}
	light := [...]uint32{0, 0x7c3aed, 0x166534, 0x9a3412, 0x64748b, 0x475569, 0x1d4ed8, 0x075985, 0x9d174d}
	dark := [...]uint32{0, 0xc4b5fd, 0x86efac, 0xfdba74, 0x94a3b8, 0xcbd5e1, 0x93c5fd, 0x67e8f9, 0xf9a8d4}
	if kind <= 0 || int(kind) >= len(light) {
		return theme.Foreground
	}
	if theme.Dark {
		return syntaxDimmed(RGB(dark[kind]), theme)
	}
	return RGB(light[kind])
}

// syntaxDimmed keeps code's colours as bright as the theme's text, against its
// background: a theme whose text is soft has soft code too, rather than pastels that
// glare beside it. A theme with white text is as it was.
func syntaxDimmed(c color.NRGBA, theme Theme) color.NRGBA {
	fg := theme.Foreground
	level := float64(max(fg.R, fg.G, fg.B)) / 255
	if level >= .97 {
		return c
	}
	bg := theme.Background
	mix := func(from, to uint8) uint8 { return uint8(float64(from) + (float64(to)-float64(from))*level + .5) }
	return color.NRGBA{R: mix(bg.R, c.R), G: mix(bg.G, c.G), B: mix(bg.B, c.B), A: c.A}
}

type syntaxPaint struct {
	document highlight.Document
	spans    []highlight.Span
	colors   []TextSpan
}

func (p *syntaxPaint) draw(r *Renderer, b Rect, text string, size float64, weight int, foreground color.Color, spans []highlight.Span) {
	p.colors = p.colors[:0]
	for _, span := range spans {
		p.colors = append(p.colors, TextSpan{span.Start, span.End, syntaxColor(span.Kind, r.Theme)})
	}
	r.TextSpans(b, text, size, weight, foreground, p.colors)
}

func (r *Renderer) widgetSyntaxText(w *Widget, b Rect, text string, start int, size float64, weight int, fg color.Color) {
	if w.Syntax == syntax.Plain {
		r.Text(b, text, size, weight, fg, false)
		return
	}
	if w.syntaxPaint == nil {
		w.syntaxPaint = &syntaxPaint{}
	}
	p := w.syntaxPaint
	p.document.SetText(w.Text, w.Syntax)
	p.spans = p.document.AppendSpans(p.spans[:0], start, start+len(text))
	p.draw(r, b, text, size, weight, fg, p.spans)
}

// WithSyntax enables lexical highlighting on text, typography, input and
// textarea elements. Font selection remains explicit (WithFontFamily).
func (e Element) WithSyntax(language syntax.Language) Element {
	if !language.Valid() {
		e.err = fmt.Errorf("unknown syntax language %q", language)
	} else if e.Widget != nil {
		e.Widget.Syntax = language
	}
	return e
}
