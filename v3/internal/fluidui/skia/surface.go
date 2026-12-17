//go:build linux || darwin || windows

// Package skia provides the native raster surface used to validate a Skia renderer through purego.
package skia

import (
	"fmt"
	"image"
	"path/filepath"
	"reflect"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

// ImageInfo and Rect mirror cskia v0.142.0's C ABI, rather than C++ Skia object layouts.
type imageInfo struct {
	ColorSpace                          uintptr
	ColorType, AlphaType, Width, Height int32
}
type rect struct{ Left, Top, Right, Bottom float32 }

// Profile selects a browser's native font and raster conventions.

// DefaultProfile preserves Linux/Fontations behaviour on Unix and selects
// DirectWrite on Windows. The macOS browser profile requires an explicit choice.
// Options selects the library, the font and the raster conventions.
type Options struct {
	Library, FontFile string
	// Profile defaults to DefaultProfile().
	Profile Profile
}

// DefaultLibrary is the local Chromium Skia build for the current platform.
func DefaultLibrary() string {
	return filepath.Join("native", "skia", "chromium", LibraryName)
}

func DefaultProfile() Profile {
	if runtime.GOOS == "windows" {
		return ChromiumWindows
	}
	return ChromiumLinux
}

type api struct {
	DataCopy            func(*byte, uintptr) uintptr                                   `symbol:"sk_data_new_with_copy"`
	DataUnref           func(uintptr)                                                  `symbol:"sk_data_unref"`
	TypefaceData        func(uintptr, uintptr, int32) uintptr                          `symbol:"sk_fontmgr_create_from_data"`
	TypefaceVariations  func(uintptr, float32, float32) uintptr                        `symbol:"typeface_variations"`
	MakeSurface         func(*imageInfo, *byte, uintptr, uintptr) uintptr              `symbol:"sk_surface_make_raster_direct"`
	SurfaceProps        func(uint32, int32) uintptr                                    `symbol:"sk_surfaceprops_new"`
	SurfacePropsMacOS   func(uint32, int32) uintptr                                    `symbol:"sk_surfaceprops_new_macos" optional:"true"`
	TypefaceDataMacOS   func(uintptr, uintptr, int32) uintptr                          `symbol:"sk_fontmgr_create_from_data_macos" optional:"true"`
	SurfacePropsDelete  func(uintptr)                                                  `symbol:"sk_surfaceprops_delete"`
	SurfaceUnref        func(uintptr)                                                  `symbol:"sk_surface_unref"`
	Canvas              func(uintptr) uintptr                                          `symbol:"sk_surface_get_canvas"`
	Clear               func(uintptr, uint32)                                          `symbol:"sk_canvas_clear"`
	DrawRGBA            func(uintptr, *byte, int32, int32, uintptr, *rect, *rect) bool `symbol:"draw_rgba"`
	DrawParticles       func(uintptr, *Particle, int32)                                `symbol:"draw_particles" optional:"true"`
	PaintNew            func() uintptr                                                 `symbol:"sk_paint_new"`
	PaintDelete         func(uintptr)                                                  `symbol:"sk_paint_delete"`
	PaintColor          func(uintptr, uint32)                                          `symbol:"sk_paint_set_color"`
	PaintColorFloat     func(uintptr, float32, float32, float32, float32)              `symbol:"paint_color4f"`
	PaintAntialias      func(uintptr, bool)                                            `symbol:"sk_paint_set_antialias"`
	CSSOklch            func(float32, float32, float32, *Color)                        `symbol:"css_oklch"`
	RoundRect           func(uintptr, *rect, float32, float32, uintptr)                `symbol:"sk_canvas_draw_round_rect"`
	Translate           func(uintptr, float32, float32)                                `symbol:"sk_canvas_translate"`
	Scale               func(uintptr, float32, float32)                                `symbol:"sk_canvas_scale"`
	Save                func(uintptr) int32                                            `symbol:"sk_canvas_save"`
	Restore             func(uintptr)                                                  `symbol:"sk_canvas_restore"`
	LayerAlpha          func(uintptr, *rect, float32) int32                            `symbol:"layer_alpha"`
	CompositedAlpha     func(uintptr, float32) int32                                   `symbol:"composited_alpha"`
	PortalLayer         func(uintptr) int32                                            `symbol:"portal_layer"`
	FloatLayer          func(uintptr, *rect) int32                                     `symbol:"float_layer"`
	ClipRoundedRect     func(uintptr, *rect, float32, int32, bool)                     `symbol:"clip_rrect"`
	ClipPath            func(uintptr, uintptr, int32, bool)                            `symbol:"sk_canvas_clip_path_with_operation"`
	DrawPath            func(uintptr, uintptr, uintptr)                                `symbol:"sk_canvas_draw_path"`
	DrawBlob            func(uintptr, uintptr, float32, float32, uintptr)              `symbol:"sk_canvas_draw_text_blob"`
	Style               func(uintptr, int32)                                           `symbol:"sk_paint_set_style"`
	StrokeWidth         func(uintptr, float32)                                         `symbol:"sk_paint_set_stroke_width"`
	StrokeCap           func(uintptr, int32)                                           `symbol:"sk_paint_set_stroke_cap"`
	StrokeJoin          func(uintptr, int32)                                           `symbol:"sk_paint_set_stroke_join"`
	MaskFilter          func(uintptr, uintptr)                                         `symbol:"sk_paint_set_maskfilter"`
	BlurNew             func(int32, float32, bool) uintptr                             `symbol:"sk_maskfilter_new_blur_with_flags"`
	BlurUnref           func(uintptr)                                                  `symbol:"sk_maskfilter_unref"`
	PathFill            func(uintptr, int32)                                           `symbol:"sk_path_set_filltype"`
	PathNew             func() uintptr                                                 `symbol:"sk_path_new"`
	PathDelete          func(uintptr)                                                  `symbol:"sk_path_delete"`
	PathMove            func(uintptr, float32, float32)                                `symbol:"sk_path_move_to"`
	PathLine            func(uintptr, float32, float32)                                `symbol:"sk_path_line_to"`
	PathRoundedRect     func(uintptr, *rect, float32, float32, int32)                  `symbol:"sk_path_add_rounded_rect"`
	FontManager         func() uintptr                                                 `symbol:"sk_fontmgr_ref_default"`
	FontStyleNew        func(int32, int32, int32) uintptr                              `symbol:"sk_fontstyle_new"`
	FontStyleDelete     func(uintptr)                                                  `symbol:"sk_fontstyle_delete"`
	MatchFont           func(uintptr, string, uintptr) uintptr                         `symbol:"sk_fontmgr_match_family_style"`
	TypefaceUnref       func(uintptr)                                                  `symbol:"sk_typeface_unref"`
	FontNew             func(uintptr, float32, float32, float32) uintptr               `symbol:"sk_font_new_with_values"`
	FontDelete          func(uintptr)                                                  `symbol:"sk_font_delete"`
	FontMetrics         func(uintptr, *fontMetrics) float32                            `symbol:"sk_font_get_metrics"`
	FontSubpixel        func(uintptr, bool)                                            `symbol:"sk_font_set_subpixel"`
	FontHinting         func(uintptr, int32)                                           `symbol:"sk_font_set_hinting"`
	FontEdging          func(uintptr, int32)                                           `symbol:"font_edging"`
	FontAdvanceCallback func() uintptr                                                 `symbol:"font_advance_callback"`
	BlobBuilderNew      func() uintptr                                                 `symbol:"sk_textblob_builder_new"`
	BlobRun             func(uintptr, uintptr, int32, *rect) *runBuffer                `symbol:"sk_textblob_builder_alloc_run_pos"`
	BlobBuilderMake     func(uintptr) uintptr                                          `symbol:"sk_textblob_builder_make"`
	BlobBuilderDelete   func(uintptr)                                                  `symbol:"sk_textblob_builder_delete"`
	BlobUnref           func(uintptr)                                                  `symbol:"sk_textblob_unref"`
}

// Libraries and the font manager live for the process lifetime. Surfaces own their pixels,
// paints, font handles and text blobs, but never unload functions another surface may use.
var libraries = struct {
	sync.Mutex
	loaded map[string]*loadedLibrary
}{loaded: make(map[string]*loadedLibrary)}

type loadedLibrary struct {
	api     api
	manager uintptr
}

func loadLibrary(path string) (*loadedLibrary, error) {
	libraries.Lock()
	defer libraries.Unlock()
	if lib := libraries.loaded[path]; lib != nil {
		return lib, nil
	}
	h, err := openLibrary(path)
	if err != nil {
		return nil, err
	}
	lib := &loadedLibrary{}
	value := reflect.ValueOf(&lib.api).Elem()
	for i := 0; i < value.NumField(); i++ {
		name := "wails_" + value.Type().Field(i).Tag.Get("symbol")
		address, err := librarySymbol(h, name)
		if err != nil {
			if value.Type().Field(i).Tag.Get("optional") == "true" {
				continue
			}
			closeLibrary(h)
			return nil, err
		}
		purego.RegisterFunc(value.Field(i).Addr().Interface(), address)
	}
	lib.manager = lib.api.FontManager()
	libraries.loaded[path] = lib
	return lib, nil
}

type Surface struct {
	native, canvas, paint uintptr
	api                   api
	manager               uintptr
	pixels                *image.RGBA
	rgbaPixels            bool
	pin                   runtime.Pinner
	fonts                 map[fontKey]*font
	fontFaces             map[string]uintptr
	text                  map[textKey]*shapedText
	palette               map[uint32]Color
	grayscaleText         bool
	profile               Profile
	tracking              float64
	textDirection         uint32
}

// CSSOklch uses the same float color-conversion path as the browser baseline.
func (s *Surface) CSSOklch(l, c, h float64) Color {
	var color Color
	s.api.CSSOklch(float32(l), float32(c), float32(h), &color)
	return color
}

// SetPalette preserves unquantised CSS colours behind the renderer's byte-color
// API. Colors absent from the palette keep their supplied byte values.
func (s *Surface) SetPalette(colors map[uint32]Color) { s.palette = colors }

// ResolveColor retains a source token's CSS precision for paint opacity.
func (s *Surface) ResolveColor(argb uint32) Color {
	if c, ok := s.palette[argb]; ok {
		return c
	}
	return Color{R: float32(uint8(argb>>16)) / 255, G: float32(uint8(argb>>8)) / 255, B: float32(uint8(argb)) / 255, A: float32(uint8(argb>>24)) / 255}
}

func (s *Surface) paintColor(argb uint32) {
	if c, ok := s.palette[argb]; ok {
		s.api.PaintColorFloat(s.paint, c.R, c.G, c.B, c.A)
		return
	}
	s.api.PaintColor(s.paint, argb)
}

func New(libraryPath string, width, height int) (*Surface, error) {
	return NewWithProfile(libraryPath, width, height, "")
}

func NewWithProfile(libraryPath string, width, height int, profile Profile) (*Surface, error) {
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return nil, fmt.Errorf("invalid Skia surface size")
	}
	if profile == "" {
		profile = DefaultProfile()
	}
	if profile != ChromiumLinux && profile != ChromiumMacOS && profile != ChromiumWindows {
		return nil, fmt.Errorf("unknown Skia profile %q", profile)
	}
	if profile == ChromiumWindows && runtime.GOOS != "windows" {
		return nil, fmt.Errorf("chromium-windows requires Windows and its DirectWrite library")
	}
	if profile == ChromiumLinux && runtime.GOOS == "windows" {
		return nil, fmt.Errorf("chromium-linux requires a Fontations library on Linux or macOS; use chromium-windows on Windows")
	}
	lib, err := loadLibrary(libraryPath)
	if err != nil {
		return nil, err
	}
	api := lib.api
	if profile == ChromiumMacOS {
		if api.SurfacePropsMacOS == nil || api.TypefaceDataMacOS == nil {
			return nil, fmt.Errorf("chromium-macos requires the macOS library from scripts/build-fontations.py")
		}
		api.SurfaceProps, api.TypefaceData = api.SurfacePropsMacOS, api.TypefaceDataMacOS
	}
	return newSurface(api, lib.manager, width, height, false, profile)
}

func (s *Surface) Profile() Profile { return s.profile }

// NewSibling creates an independent RGBA raster surface using the same loaded
// library. Its pixels can be sampled directly by DrawSurface without copying or
// converting channels. The caller owns the sibling and must close it.
func (s *Surface) NewSibling(width, height int) (*Surface, error) {
	if s == nil || s.native == 0 {
		return nil, fmt.Errorf("Skia sibling requires an open surface")
	}
	return newSurface(s.api, s.manager, width, height, true, s.profile)
}

func newSurface(api api, manager uintptr, width, height int, rgba bool, profile Profile) (*Surface, error) {
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return nil, fmt.Errorf("invalid Skia surface size")
	}
	s := &Surface{api: api, manager: manager, pixels: image.NewRGBA(image.Rect(0, 0, width, height)), rgbaPixels: rgba, fonts: make(map[fontKey]*font), text: make(map[textKey]*shapedText)}
	s.profile = profile
	s.grayscaleText = profile == ChromiumMacOS
	s.fontFaces = make(map[string]uintptr)
	s.pin.Pin(&s.pixels.Pix[0])
	// The gallery is an opaque RGB-horizontal surface, matching the captured
	// browser's LCD text rasterisation. Transparent layers use greyscale AA.
	info := imageInfo{ColorType: 6, AlphaType: 1, Width: int32(width), Height: int32(height)}
	geometry := int32(1)
	if profile == ChromiumMacOS {
		geometry = 0
	}
	if rgba {
		info.ColorType, info.AlphaType = 4, 2 // RGBA_8888, premultiplied alpha.
		geometry = 0                          // Layers can be translucent, so their text uses greyscale AA.
	}
	props := s.api.SurfaceProps(0, geometry)
	s.native = s.api.MakeSurface(&info, &s.pixels.Pix[0], uintptr(s.pixels.Stride), props)
	s.api.SurfacePropsDelete(props)
	if s.native == 0 {
		s.pin.Unpin()
		return nil, fmt.Errorf("Skia surface creation failed")
	}
	s.canvas = s.api.Canvas(s.native)
	s.paint = s.api.PaintNew()
	s.api.PaintAntialias(s.paint, true)
	return s, nil
}

func (s *Surface) Clear(argb uint32) { s.api.Clear(s.canvas, argb) }
func (s *Surface) RoundedRect(x, y, width, height, radius float32, argb uint32) {
	b := rect{x, y, x + width, y + height}
	s.paintColor(argb)
	s.api.Style(s.paint, 0)
	s.api.RoundRect(s.canvas, &b, radius, radius, s.paint)
}

// Image copies the surface so the caller owns its returned pixels independently of Close.
func (s *Surface) Image() *image.RGBA {
	out := image.NewRGBA(s.pixels.Bounds())
	copy(out.Pix, s.pixels.Pix)
	if !s.rgbaPixels {
		// The native surface uses BGRA; image.RGBA uses RGBA.
		for i := 0; i < len(out.Pix); i += 4 {
			out.Pix[i], out.Pix[i+2] = out.Pix[i+2], out.Pix[i]
		}
	}
	return out
}

func (s *Surface) Close() {
	if s.native == 0 {
		return
	}
	s.api.PaintDelete(s.paint)
	s.clearText()
	for _, f := range s.fonts {
		s.api.FontDelete(f.native)
		harfbuzz.api.FontDestroy(f.hb)
	}
	for _, face := range s.fontFaces {
		s.api.TypefaceUnref(face)
	}
	s.api.SurfaceUnref(s.native)
	s.pin.Unpin()
	s.native = 0
}
