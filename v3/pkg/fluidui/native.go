package fluidui

import (
	"fmt"
	"sync"
	"unsafe"
)

// All native calls go through purego. No C compiler or Cgo is required.
type cairoAPI struct {
	FontOptionsCreate      func() uintptr                                                      `symbol:"cairo_font_options_create"`
	FontOptionsDestroy     func(uintptr)                                                       `symbol:"cairo_font_options_destroy"`
	FontOptionsAntialias   func(uintptr, int32)                                                `symbol:"cairo_font_options_set_antialias"`
	FontOptionsHintMetrics func(uintptr, int32)                                                `symbol:"cairo_font_options_set_hint_metrics"`
	SetFontOptions         func(uintptr, uintptr)                                              `symbol:"cairo_set_font_options"`
	SurfaceCreate          func(int32, int32, int32) uintptr                                   `symbol:"cairo_image_surface_create"`
	SurfaceForData         func(*byte, int32, int32, int32, int32) uintptr                     `symbol:"cairo_image_surface_create_for_data"`
	SurfaceStatus          func(uintptr) int32                                                 `symbol:"cairo_surface_status"`
	SurfaceDestroy         func(uintptr)                                                       `symbol:"cairo_surface_destroy"`
	SurfaceFlush           func(uintptr)                                                       `symbol:"cairo_surface_flush"`
	SurfaceData            func(uintptr) *byte                                                 `symbol:"cairo_image_surface_get_data"`
	SurfaceStride          func(uintptr) int32                                                 `symbol:"cairo_image_surface_get_stride"`
	Create                 func(uintptr) uintptr                                               `symbol:"cairo_create"`
	Destroy                func(uintptr)                                                       `symbol:"cairo_destroy"`
	Save                   func(uintptr)                                                       `symbol:"cairo_save"`
	Restore                func(uintptr)                                                       `symbol:"cairo_restore"`
	Scale                  func(uintptr, float64, float64)                                     `symbol:"cairo_scale"`
	Translate              func(uintptr, float64, float64)                                     `symbol:"cairo_translate"`
	SourceSurface          func(uintptr, uintptr, float64, float64)                            `symbol:"cairo_set_source_surface"`
	GetSource              func(uintptr) uintptr                                               `symbol:"cairo_get_source"`
	PatternFilter          func(uintptr, int32)                                                `symbol:"cairo_pattern_set_filter"`
	PatternExtend          func(uintptr, int32)                                                `symbol:"cairo_pattern_set_extend"`
	Source                 func(uintptr, float64, float64, float64, float64)                   `symbol:"cairo_set_source_rgba"`
	Paint                  func(uintptr)                                                       `symbol:"cairo_paint"`
	NewPath                func(uintptr)                                                       `symbol:"cairo_new_path"`
	Rectangle              func(uintptr, float64, float64, float64, float64)                   `symbol:"cairo_rectangle"`
	Arc                    func(uintptr, float64, float64, float64, float64, float64)          `symbol:"cairo_arc"`
	MoveTo                 func(uintptr, float64, float64)                                     `symbol:"cairo_move_to"`
	LineTo                 func(uintptr, float64, float64)                                     `symbol:"cairo_line_to"`
	CurveTo                func(uintptr, float64, float64, float64, float64, float64, float64) `symbol:"cairo_curve_to"`
	ClosePath              func(uintptr)                                                       `symbol:"cairo_close_path"`
	Fill                   func(uintptr)                                                       `symbol:"cairo_fill"`
	Clip                   func(uintptr)                                                       `symbol:"cairo_clip"`
	FillRule               func(uintptr, int32)                                                `symbol:"cairo_set_fill_rule"`
	LineWidth              func(uintptr, float64)                                              `symbol:"cairo_set_line_width"`
	LineCap                func(uintptr, int32)                                                `symbol:"cairo_set_line_cap"`
	LineJoin               func(uintptr, int32)                                                `symbol:"cairo_set_line_join"`
	Stroke                 func(uintptr)                                                       `symbol:"cairo_stroke"`
	PushGroup              func(uintptr)                                                       `symbol:"cairo_push_group"`
	PopGroup               func(uintptr)                                                       `symbol:"cairo_pop_group_to_source"`
	PaintAlpha             func(uintptr, float64)                                              `symbol:"cairo_paint_with_alpha"`
}

// RegisterFont adds a font file to the process font configuration. Call before creating renderers.
// Keep the font file present for the duration of the application.
func RegisterFont(path string) error {
	var api struct {
		Add func(uintptr, string) int32 `symbol:"FcConfigAppFontAddFile"`
	}
	if err := bindLibrary(fontconfigLibrary, &api); err != nil {
		return err
	}
	if api.Add(0, path) == 0 {
		return fmt.Errorf("register font %q", path)
	}
	return nil
}

type pangoAPI struct {
	RoundPositions func(uintptr, int32)          `symbol:"pango_context_set_round_glyph_positions"`
	CreateFontMap  func(int32) uintptr           `symbol:"pango_cairo_font_map_new_for_font_type"`
	CreateContext  func(uintptr) uintptr         `symbol:"pango_font_map_create_context"`
	UpdateContext  func(uintptr, uintptr)        `symbol:"pango_cairo_update_context"`
	CreateLayout   func(uintptr) uintptr         `symbol:"pango_layout_new"`
	ShowLayout     func(uintptr, uintptr)        `symbol:"pango_cairo_show_layout"`
	FontCreate     func(string) uintptr          `symbol:"pango_font_description_from_string"`
	FontFree       func(uintptr)                 `symbol:"pango_font_description_free"`
	FontWeight     func(uintptr, int32)          `symbol:"pango_font_description_set_weight"`
	SetFont        func(uintptr, uintptr)        `symbol:"pango_layout_set_font_description"`
	SetText        func(uintptr, string, int32)  `symbol:"pango_layout_set_text"`
	GetSize        func(uintptr, *int32, *int32) `symbol:"pango_layout_get_size"`
	Unref          func(uintptr)                 `symbol:"g_object_unref"`
}

var native struct {
	once sync.Once
	c    cairoAPI
	p    pangoAPI
	err  error
}

func loadNative() error {
	native.once.Do(func() {
		native.err = bindLibrary(cairoLibrary, &native.c)
		if native.err == nil {
			// Each platform resolves Pango and GObject from their owning libraries.
			native.err = bindLibrary(pangoLibrary, &native.p)
		}
	})
	return native.err
}

func copySurface(surface uintptr, pixels []byte, width, height int) {
	native.c.SurfaceFlush(surface)
	stride := int(native.c.SurfaceStride(surface))
	data := unsafe.Slice(native.c.SurfaceData(surface), stride*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			s, d := y*stride+x*4, (y*width+x)*4
			// Cairo ARGB32 is premultiplied BGRA on little-endian platforms.
			pixels[d], pixels[d+1], pixels[d+2], pixels[d+3] = data[s+2], data[s+1], data[s], data[s+3]
		}
	}
}
