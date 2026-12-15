package fluidui

import (
	"reflect"
	"weak"

	"github.com/wailsapp/wails/v3/internal/fluidui/assets"
)

// FontFamily selects the bundled UI or monospace font. Empty inherits the
// enclosing widget's family; SansFont explicitly selects the UI font.
type FontFamily string

const (
	SansFont      FontFamily = "sans"
	MonospaceFont FontFamily = "monospace"
)

type rendererMeasurerBinding struct {
	renderer *Renderer
	callback reflect.Value
}

func (b *rendererMeasurerBinding) measure(w *Widget) (float64, float64) {
	return b.renderer.MeasureWidget(w)
}

// SetRendererMeasurer installs the renderer's leaf measurer and enables typed
// document text measurement. Direct MeasureWidget assignments remain supported.
// Passing nil clears the measurer; MeasureTextBaseline is independent.
// The caller retains renderer ownership.
func (ui *UI) SetRendererMeasurer(r *Renderer) {
	if r == nil {
		ui.MeasureWidget = nil
		ui.rendererMeasurer = weak.Pointer[rendererMeasurerBinding]{}
		return
	}
	binding := &rendererMeasurerBinding{renderer: r}
	callback := binding.measure
	binding.callback = reflect.ValueOf(callback)
	ui.MeasureWidget = callback
	ui.rendererMeasurer = weak.Make(binding)
}

// Document queries are immutable synthetic TextKind values with no parent.
// Keep both scoped callbacks even for backends that defer or decline them.
func (r *Renderer) measureDocumentText(text string, size float64, weight int, family FontFamily) (width, height float64) {
	if family == "" {
		family = SansFont
	}
	r.WithFontFamily(family, func() {
		r.WithTextDirection(LeftToRight, func() {
			width, height = r.measureTextWidget(text, size, weight)
		})
	})
	return width, height
}

// gpuTextContext is an optional extension for scoped font and paragraph-base
// selection. The native GPU backend implements it; custom backends without it
// retain their configured font and direction.
type gpuTextContext interface {
	WithFontFamily(FontFamily, func())
	WithTextDirection(Direction, func())
}

// gpuTextStyleContext exposes optional text styles implemented by a GPU text
// backend. Renderers without this extension keep their configured text face.
type gpuTextStyleContext interface {
	WithItalic(bool, func())
}

// WithFontFamily changes the font for both measurement and drawing in draw.
// It restores the previous family even when draw panics.
func (r *Renderer) WithFontFamily(family FontFamily, draw func()) {
	previous := r.textFamily
	r.textFamily = family
	defer func() { r.textFamily = previous }()
	if context, ok := r.gpu.(gpuTextContext); ok {
		context.WithFontFamily(family, draw)
		return
	}
	draw()
}

// WithItalic applies an italic slant when the active GPU text backend supports
// it. The style is scoped to draw and restored even if drawing panics.
func (r *Renderer) WithItalic(italic bool, draw func()) {
	if context, ok := r.gpu.(gpuTextStyleContext); ok {
		context.WithItalic(italic, draw)
		return
	}
	draw()
}

// WithTextDirection sets the paragraph's base direction. The GPU text engine
// still resolves mixed Unicode runs within the paragraph. Non-centered text is
// aligned to the corresponding logical start edge.
func (r *Renderer) WithTextDirection(direction Direction, draw func()) {
	previous := r.textDirection
	r.textDirection = direction
	defer func() { r.textDirection = previous }()
	if context, ok := r.gpu.(gpuTextContext); ok {
		context.WithTextDirection(direction, draw)
		return
	}
	if r.skia != nil {
		r.skia.WithTextDirection(direction == RightToLeft, draw)
		return
	}
	draw()
}

func widgetFontFamily(w *Widget) FontFamily {
	for current := w; current != nil; current = current.parent {
		if current.FontFamily != "" {
			return current.FontFamily
		}
	}
	return SansFont
}

func (r *Renderer) MeasureWidget(w *Widget) (float64, float64) {
	if r != nil {
		if scopes, ok := r.gpu.(gpuSynchronousScopes); r.gpu == nil || ok && scopes.SynchronousDrawingScopes(r.gpu) {
			return r.measureWidgetSynchronous(w)
		}
	}
	return r.measureWidgetWithText(w)
}

func (r *Renderer) measureWidgetWithText(w *Widget) (width, height float64) {
	r.withWidgetText(w, func() { width, height = r.measureWidget(w) })
	return width, height
}

func (r *Renderer) withWidgetText(w *Widget, draw func()) {
	r.WithFontFamily(widgetFontFamily(w), func() {
		r.WithTextDirection(widgetDirection(w), draw)
	})
}

func (r *Renderer) fontForText(weight int) (family, file string) {
	if r.textFamily != MonospaceFont {
		return r.Font, r.fontFile
	}
	if r.skia == nil {
		// Pango resolves the platform's real monospace family. The GPU and Skia
		// paths use the same embedded Ioskeley Mono Term faces.
		return "monospace", ""
	}
	file, data := "builtin:ioskeley-mono-term-regular", assets.IoskeleyMonoTermRegular
	if weight >= 600 {
		file, data = "builtin:ioskeley-mono-term-semibold", assets.IoskeleyMonoTermSemiBold
	}
	if err := r.skia.FontReadyData(file, data); err != nil {
		panic(err)
	}
	return "Ioskeley Mono Term", file
}
