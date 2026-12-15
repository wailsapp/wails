// The upstream Linux archive hides its C API. Export a small stable bridge for purego.
// This shared-library build is independent of the Go build; no Cgo is involved.
#include "../native/skia/sk_capi.h"
#include "include/core/SkTypeface.h"
#include "include/core/SkFontArguments.h"
#include "include/core/SkFont.h"
#include "include/core/SkSurfaceProps.h"
#include "include/core/SkPaint.h"
#include "include/core/SkShader.h"
#include "include/core/SkCanvas.h"
#include "include/core/SkRRect.h"
#define EXPORT extern "C" __attribute__((visibility("default")))
#include "image_bridge.h"
#include "particles_bridge.h"

EXPORT sk_surface_t* wails_sk_surface_make_raster_direct(const sk_image_info_t* info, void* pixels, size_t stride, sk_surface_props_t* props) {
    return sk_surface_make_raster_direct(info, pixels, stride, props);
}
EXPORT void wails_sk_surface_unref(sk_surface_t* surface) { sk_surface_unref(surface); }
EXPORT sk_surface_props_t* wails_sk_surfaceprops_new(uint32_t flags,sk_pixel_geometry_t geometry) {
    // Chromium 151's Linux build uses these text contrast and gamma values.
    return reinterpret_cast<sk_surface_props_t*>(new SkSurfaceProps(flags,static_cast<SkPixelGeometry>(geometry),0.2f,1.2f));
}
EXPORT void wails_sk_surfaceprops_delete(sk_surface_props_t* props) { sk_surfaceprops_delete(props); }
EXPORT sk_canvas_t* wails_sk_surface_get_canvas(sk_surface_t* surface) { return sk_surface_get_canvas(surface); }
EXPORT void wails_sk_canvas_clear(sk_canvas_t* canvas, sk_color_t color) { sk_canvas_clear(canvas, color); }
EXPORT sk_paint_t* wails_sk_paint_new() { return sk_paint_new(); }
EXPORT void wails_sk_paint_delete(sk_paint_t* paint) { sk_paint_delete(paint); }
EXPORT void wails_sk_paint_set_color(sk_paint_t* paint, sk_color_t color) { reinterpret_cast<SkPaint*>(paint)->setShader(nullptr); sk_paint_set_color(paint, color); }
EXPORT void wails_paint_color4f(sk_paint_t* p,float r,float g,float b,float a) {
    reinterpret_cast<SkPaint*>(p)->setShader(nullptr);
    reinterpret_cast<SkPaint*>(p)->setColor4f({r,g,b,a});
}
EXPORT void wails_sk_paint_set_antialias(sk_paint_t* paint, bool aa) { sk_paint_set_antialias(paint, aa); }
EXPORT void wails_sk_canvas_draw_round_rect(sk_canvas_t* canvas, const sk_rect_t* rect, float rx, float ry, const sk_paint_t* paint) {
    sk_canvas_draw_round_rect(canvas, rect, rx, ry, paint);
}

EXPORT void wails_sk_canvas_scale(sk_canvas_t* c, float x, float y) { sk_canvas_scale(c,x,y); }
EXPORT int wails_sk_canvas_save(sk_canvas_t* c) { return sk_canvas_save(c); }
EXPORT void wails_sk_canvas_restore(sk_canvas_t* c) { sk_canvas_restore(c); }
EXPORT int wails_sk_canvas_save_layer_alpha(sk_canvas_t* c,const sk_rect_t* b,uint8_t a) { return sk_canvas_save_layer_alpha(c,b,a); }
EXPORT int wails_layer_alpha(sk_canvas_t* c,const sk_rect_t* b,float a) {
    SkRect bounds; if(b)bounds=SkRect::MakeLTRB(b->left,b->top,b->right,b->bottom);
    SkPaint paint; const SkPaint* restore=nullptr;
    if(a!=1.f) {paint.setAlphaf(a);restore=&paint;}
    SkCanvas::SaveLayerRec rec(b?&bounds:nullptr,restore,SkCanvas::kPreserveLCDText_SaveLayerFlag | SkCanvas::kInitWithPrevious_SaveLayerFlag);
    return reinterpret_cast<SkCanvas*>(c)->saveLayer(rec);
}
EXPORT int wails_portal_layer(sk_canvas_t* c) {
    SkCanvas::SaveLayerRec rec(nullptr,nullptr,SkCanvas::kPreserveLCDText_SaveLayerFlag);
    return reinterpret_cast<SkCanvas*>(c)->saveLayer(rec);
}
EXPORT int wails_float_layer(sk_canvas_t* c,const sk_rect_t* b) {
    SkRect bounds; if(b) bounds=SkRect::MakeLTRB(b->left,b->top,b->right,b->bottom);
    SkCanvas::SaveLayerRec rec(b?&bounds:nullptr,nullptr,SkCanvas::kF16ColorType);
    return reinterpret_cast<SkCanvas*>(c)->saveLayer(rec);
}
EXPORT int wails_composited_alpha(sk_canvas_t* c,float a) { return reinterpret_cast<SkCanvas*>(c)->saveLayerAlphaf(nullptr,a); }
EXPORT void wails_sk_canvas_clip_path_with_operation(sk_canvas_t* c,const sk_path_t* p,sk_clip_op_t op,bool aa) { sk_canvas_clip_path_with_operation(c,p,op,aa); }
EXPORT void wails_sk_canvas_draw_path(sk_canvas_t* c,const sk_path_t* p,const sk_paint_t* paint) { sk_canvas_draw_path(c,p,paint); }
EXPORT void wails_sk_canvas_draw_text_blob(sk_canvas_t* c,sk_text_blob_t* blob,float x,float y,const sk_paint_t* p) { sk_canvas_draw_text_blob(c,blob,x,y,p); }
EXPORT void wails_sk_paint_set_style(sk_paint_t* p,sk_paint_style_t v) { sk_paint_set_style(p,v); }
EXPORT void wails_sk_paint_set_stroke_width(sk_paint_t* p,float v) { sk_paint_set_stroke_width(p,v); }
EXPORT void wails_sk_paint_set_stroke_cap(sk_paint_t* p,sk_stroke_cap_t v) { sk_paint_set_stroke_cap(p,v); }
EXPORT void wails_sk_paint_set_stroke_join(sk_paint_t* p,sk_stroke_join_t v) { sk_paint_set_stroke_join(p,v); }
EXPORT void wails_sk_paint_set_maskfilter(sk_paint_t* p,sk_mask_filter_t* f) { sk_paint_set_maskfilter(p,f); }
EXPORT sk_mask_filter_t* wails_sk_maskfilter_new_blur_with_flags(sk_blur_style_t style,float sigma,bool ctm) { return sk_maskfilter_new_blur_with_flags(style,sigma,ctm); }
EXPORT void wails_sk_maskfilter_unref(sk_mask_filter_t* f) { sk_maskfilter_unref(f); }
EXPORT sk_path_t* wails_sk_path_new() { return sk_path_new(); }
EXPORT void wails_sk_path_delete(sk_path_t* p) { sk_path_delete(p); }
EXPORT void wails_sk_path_move_to(sk_path_t* p,float x,float y) { sk_path_move_to(p,x,y); }
EXPORT void wails_sk_path_line_to(sk_path_t* p,float x,float y) { sk_path_line_to(p,x,y); }
EXPORT void wails_sk_path_add_rounded_rect(sk_path_t* p,const sk_rect_t* b,float x,float y,sk_path_direction_t dir) { sk_path_add_rounded_rect(p,b,x,y,dir); }
EXPORT sk_font_mgr_t* wails_sk_fontmgr_ref_default() { return sk_fontmgr_ref_default(); }
EXPORT sk_font_style_t* wails_sk_fontstyle_new(int weight,int width,sk_font_style_slant_t slant) { return sk_fontstyle_new(weight,width,slant); }
EXPORT void wails_sk_fontstyle_delete(sk_font_style_t* style) { sk_fontstyle_delete(style); }
EXPORT sk_typeface_t* wails_sk_fontmgr_match_family_style(sk_font_mgr_t* m,const char* name,sk_font_style_t* style) { return sk_fontmgr_match_family_style(m,name,style); }
EXPORT void wails_sk_typeface_unref(sk_typeface_t* t) { sk_typeface_unref(t); }
EXPORT sk_data_t* wails_sk_data_new_with_copy(const void* p,size_t n) { return sk_data_new_with_copy(p,n); }
EXPORT void wails_sk_data_unref(const sk_data_t* d) { sk_data_unref(d); }
EXPORT sk_typeface_t* wails_sk_fontmgr_create_from_data(sk_font_mgr_t* m,sk_data_t* d,int i) { return sk_fontmgr_create_from_data(m,d,i); }
EXPORT sk_typeface_t* wails_typeface_variations(sk_typeface_t* face,float weight,float opticalSize) {
    SkFontArguments::VariationPosition::Coordinate coordinates[]={{SkSetFourByteTag('w','g','h','t'),weight},{SkSetFourByteTag('o','p','s','z'),opticalSize}};
    SkFontArguments args;
    args.setVariationDesignPosition({coordinates,2});
    return reinterpret_cast<sk_typeface_t*>(reinterpret_cast<SkTypeface*>(face)->makeClone(args).release());
}
EXPORT sk_font_t* wails_sk_font_new_with_values(sk_typeface_t* t,float size,float x,float skew) { return sk_font_new_with_values(t,size,x,skew); }
EXPORT void wails_sk_font_delete(sk_font_t* f) { sk_font_delete(f); }
EXPORT float wails_sk_font_get_metrics(const sk_font_t* f,sk_font_metrics_t* m) { return sk_font_get_metrics(f,m); }
EXPORT void wails_sk_font_set_subpixel(sk_font_t* f,bool v) { sk_font_set_subpixel(f,v); }
EXPORT void wails_sk_font_set_hinting(sk_font_t* f,sk_font_hinting_t v) { sk_font_set_hinting(f,v); }
EXPORT void wails_font_edging(sk_font_t* f,int v) { reinterpret_cast<SkFont*>(f)->setEdging(static_cast<SkFont::Edging>(v)); }
// HarfBuzz's horizontal-advance callback ABI uses opaque font/data pointers and
// returns 16.16 fixed-point positions. Keep the callback native, without a Go
// pointer or a callback across the Go/native boundary.
static int32_t glyph_advance(void*,void* font_data,uint32_t glyph,void*) {
    return static_cast<int32_t>(reinterpret_cast<SkFont*>(font_data)->getWidth(static_cast<SkGlyphID>(glyph))*65536.0f);
}
EXPORT uintptr_t wails_font_advance_callback() { return reinterpret_cast<uintptr_t>(&glyph_advance); }
EXPORT sk_text_blob_builder_t* wails_sk_textblob_builder_new() { return sk_textblob_builder_new(); }
EXPORT const sk_text_blob_builder_run_buffer_t* wails_sk_textblob_builder_alloc_run_pos(sk_text_blob_builder_t* b,const sk_font_t* f,int n,const sk_rect_t* r) { return sk_textblob_builder_alloc_run_pos(b,f,n,r); }
EXPORT sk_text_blob_t* wails_sk_textblob_builder_make(sk_text_blob_builder_t* b) { return sk_textblob_builder_make(b); }
EXPORT void wails_sk_textblob_builder_delete(sk_text_blob_builder_t* b) { sk_textblob_builder_delete(b); }
EXPORT void wails_sk_textblob_unref(const sk_text_blob_t* b) { sk_textblob_unref(b); }
EXPORT void wails_sk_path_set_filltype(sk_path_t* p,sk_path_fill_type_t fill) { sk_path_set_filltype(p,fill); }

EXPORT void wails_clip_rrect(sk_canvas_t* c,const sk_rect_t* b,float radius,int op,bool aa) {
    SkRRect r; r.setRectXY(SkRect::MakeLTRB(b->left,b->top,b->right,b->bottom),radius,radius);
    reinterpret_cast<SkCanvas*>(c)->clipRRect(r,static_cast<SkClipOp>(op),aa);
}

#include "css_color.h"

EXPORT void wails_sk_canvas_translate(sk_canvas_t* c,float x,float y) { sk_canvas_translate(c,x,y); }
