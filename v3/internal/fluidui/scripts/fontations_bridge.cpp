// C ABI adapter for the pinned Chromium Skia build. Go loads it with purego.
#include "../native/skia/sk_capi.h"
#include "include/core/SkCanvas.h"
#include "include/core/SkBlurTypes.h"
#include "include/core/SkColorSpace.h"
#include "include/core/SkData.h"
#include "include/core/SkFont.h"
#include "include/core/SkFontArguments.h"
#include "include/core/SkFontMgr.h"
#include "include/core/SkFontMetrics.h"
#include "include/core/SkMaskFilter.h"
#include "include/core/SkPaint.h"
#include "include/core/SkPathBuilder.h"
#include "include/core/SkRRect.h"
#include "include/core/SkShader.h"
#include "include/core/SkSurface.h"
#include "include/core/SkSurfaceProps.h"
#include "include/core/SkTextBlob.h"
#include "include/core/SkTypeface.h"
#include "include/ports/SkFontMgr_Fontations.h"
#include "include/ports/SkTypeface_fontations.h"
#ifdef _WIN32
#include "include/ports/SkTypeface_win.h"
#endif
#if defined(__APPLE__)
#include "include/ports/SkFontMgr_mac_ct.h"
#endif

#ifdef _WIN32
#define EXPORT extern "C" __declspec(dllexport)
#else
#define EXPORT extern "C" __attribute__((visibility("default")))
#endif
#include "image_bridge.h"
#include "particles_bridge.h"
template<typename T, typename C> static T* ptr(C* p) { return reinterpret_cast<T*>(p); }
static SkRect box(const sk_rect_t* b) { return SkRect::MakeLTRB(b->left,b->top,b->right,b->bottom); }

EXPORT sk_surface_t* wails_sk_surface_make_raster_direct(const sk_image_info_t* info,void* pixels,size_t stride,sk_surface_props_t* props) {
    auto color = info->colorType == SK_COLOR_TYPE_BGRA_8888 ? kBGRA_8888_SkColorType : kRGBA_8888_SkColorType;
    auto image = SkImageInfo::Make(info->width,info->height,color,static_cast<SkAlphaType>(info->alphaType),SkColorSpace::MakeSRGB());
    return reinterpret_cast<sk_surface_t*>(SkSurfaces::WrapPixels(image,pixels,stride,ptr<SkSurfaceProps>(props)).release());
}
EXPORT void wails_sk_surface_unref(sk_surface_t* p) { ptr<SkSurface>(p)->unref(); }
EXPORT sk_surface_props_t* wails_sk_surfaceprops_new(uint32_t flags,sk_pixel_geometry_t geometry) {
#ifdef _WIN32
    // Chromium's Windows default is full contrast with sRGB coverage gamma.
    return reinterpret_cast<sk_surface_props_t*>(new SkSurfaceProps(flags,static_cast<SkPixelGeometry>(geometry),1.0f,0.0f));
#else
    return reinterpret_cast<sk_surface_props_t*>(new SkSurfaceProps(flags,static_cast<SkPixelGeometry>(geometry),.2f,1.2f));
#endif
}
#if defined(__APPLE__)
// Chromium's macOS profile uses sRGB gamma (0) and zero text contrast, rather
// than the Linux gamma/contrast above. See Chromium skia/BUILD.gn.
EXPORT sk_surface_props_t* wails_sk_surfaceprops_new_macos(uint32_t flags,sk_pixel_geometry_t geometry) {
    return reinterpret_cast<sk_surface_props_t*>(new SkSurfaceProps(flags,static_cast<SkPixelGeometry>(geometry),0.f,0.f));
}
#endif
EXPORT void wails_sk_surfaceprops_delete(sk_surface_props_t* p) { delete ptr<SkSurfaceProps>(p); }
EXPORT sk_canvas_t* wails_sk_surface_get_canvas(sk_surface_t* p) { return reinterpret_cast<sk_canvas_t*>(ptr<SkSurface>(p)->getCanvas()); }
EXPORT void wails_sk_canvas_clear(sk_canvas_t* c,sk_color_t color) { ptr<SkCanvas>(c)->clear(color); }
EXPORT sk_paint_t* wails_sk_paint_new() { return reinterpret_cast<sk_paint_t*>(new SkPaint()); }
EXPORT void wails_sk_paint_delete(sk_paint_t* p) { delete ptr<SkPaint>(p); }
EXPORT void wails_sk_paint_set_color(sk_paint_t* p,sk_color_t c) { ptr<SkPaint>(p)->setShader(nullptr); ptr<SkPaint>(p)->setColor(c); }
EXPORT void wails_paint_color4f(sk_paint_t* p,float r,float g,float b,float a) {
    ptr<SkPaint>(p)->setShader(nullptr);
    ptr<SkPaint>(p)->setColor4f({r,g,b,a});
}
EXPORT void wails_sk_paint_set_antialias(sk_paint_t* p,bool aa) { ptr<SkPaint>(p)->setAntiAlias(aa); }
EXPORT void wails_sk_canvas_draw_round_rect(sk_canvas_t* c,const sk_rect_t* r,float rx,float ry,const sk_paint_t* p) { ptr<SkCanvas>(c)->drawRoundRect(box(r),rx,ry,*ptr<const SkPaint>(p)); }
EXPORT void wails_sk_canvas_scale(sk_canvas_t* c,float x,float y) { ptr<SkCanvas>(c)->scale(x,y); }
EXPORT int wails_sk_canvas_save(sk_canvas_t* c) { return ptr<SkCanvas>(c)->save(); }
EXPORT void wails_sk_canvas_restore(sk_canvas_t* c) { ptr<SkCanvas>(c)->restore(); }
EXPORT int wails_sk_canvas_save_layer_alpha(sk_canvas_t* c,const sk_rect_t* b,uint8_t a) {
    SkRect bounds;
    if (b) bounds=box(b);
    return ptr<SkCanvas>(c)->saveLayerAlpha(b?&bounds:nullptr,a);
}
EXPORT int wails_layer_alpha(sk_canvas_t* c,const sk_rect_t* b,float a) {
    SkRect bounds; if(b) bounds=box(b);
    SkPaint paint; const SkPaint* restore=nullptr;
    if(a!=1.f) {paint.setAlphaf(a);restore=&paint;}
    SkCanvas::SaveLayerRec rec(b?&bounds:nullptr,restore,SkCanvas::kPreserveLCDText_SaveLayerFlag | SkCanvas::kInitWithPrevious_SaveLayerFlag);
    return ptr<SkCanvas>(c)->saveLayer(rec);
}
EXPORT int wails_portal_layer(sk_canvas_t* c) {
    SkCanvas::SaveLayerRec rec(nullptr,nullptr,SkCanvas::kPreserveLCDText_SaveLayerFlag);
    return ptr<SkCanvas>(c)->saveLayer(rec);
}
EXPORT int wails_float_layer(sk_canvas_t* c,const sk_rect_t* b) {
    SkRect bounds; if(b) bounds=box(b);
    SkCanvas::SaveLayerRec rec(b?&bounds:nullptr,nullptr,SkCanvas::kF16ColorType);
    return ptr<SkCanvas>(c)->saveLayer(rec);
}
EXPORT int wails_composited_alpha(sk_canvas_t* c,float a) { return ptr<SkCanvas>(c)->saveLayerAlphaf(nullptr,a); }
EXPORT void wails_sk_canvas_clip_path_with_operation(sk_canvas_t* c,const sk_path_t* p,sk_clip_op_t op,bool aa) { ptr<SkCanvas>(c)->clipPath(ptr<const SkPathBuilder>(p)->snapshot(),static_cast<SkClipOp>(op),aa); }
EXPORT void wails_sk_canvas_draw_path(sk_canvas_t* c,const sk_path_t* p,const sk_paint_t* paint) { ptr<SkCanvas>(c)->drawPath(ptr<const SkPathBuilder>(p)->snapshot(),*ptr<const SkPaint>(paint)); }
EXPORT void wails_sk_canvas_draw_text_blob(sk_canvas_t* c,sk_text_blob_t* b,float x,float y,const sk_paint_t* p) { ptr<SkCanvas>(c)->drawTextBlob(ptr<SkTextBlob>(b),x,y,*ptr<const SkPaint>(p)); }
EXPORT void wails_sk_paint_set_style(sk_paint_t* p,sk_paint_style_t v) { ptr<SkPaint>(p)->setStyle(static_cast<SkPaint::Style>(v)); }
EXPORT void wails_sk_paint_set_stroke_width(sk_paint_t* p,float v) { ptr<SkPaint>(p)->setStrokeWidth(v); }
EXPORT void wails_sk_paint_set_stroke_cap(sk_paint_t* p,sk_stroke_cap_t v) { ptr<SkPaint>(p)->setStrokeCap(static_cast<SkPaint::Cap>(v)); }
EXPORT void wails_sk_paint_set_stroke_join(sk_paint_t* p,sk_stroke_join_t v) { ptr<SkPaint>(p)->setStrokeJoin(static_cast<SkPaint::Join>(v)); }
EXPORT void wails_sk_paint_set_maskfilter(sk_paint_t* p,sk_mask_filter_t* f) { ptr<SkPaint>(p)->setMaskFilter(sk_ref_sp(ptr<SkMaskFilter>(f))); }
EXPORT sk_mask_filter_t* wails_sk_maskfilter_new_blur_with_flags(sk_blur_style_t style,float sigma,bool ctm) { return reinterpret_cast<sk_mask_filter_t*>(SkMaskFilter::MakeBlur(static_cast<SkBlurStyle>(style),sigma,ctm).release()); }
EXPORT void wails_sk_maskfilter_unref(sk_mask_filter_t* p) { ptr<SkMaskFilter>(p)->unref(); }
EXPORT sk_path_t* wails_sk_path_new() { return reinterpret_cast<sk_path_t*>(new SkPathBuilder()); }
EXPORT void wails_sk_path_delete(sk_path_t* p) { delete ptr<SkPathBuilder>(p); }
EXPORT void wails_sk_path_move_to(sk_path_t* p,float x,float y) { ptr<SkPathBuilder>(p)->moveTo(x,y); }
EXPORT void wails_sk_path_line_to(sk_path_t* p,float x,float y) { ptr<SkPathBuilder>(p)->lineTo(x,y); }
EXPORT void wails_sk_path_add_rounded_rect(sk_path_t* p,const sk_rect_t* b,float x,float y,sk_path_direction_t direction) {
    SkRRect r; r.setRectXY(box(b),x,y);
    ptr<SkPathBuilder>(p)->addRRect(r,static_cast<SkPathDirection>(direction));
}
EXPORT sk_font_mgr_t* wails_sk_fontmgr_ref_default() {
#ifdef _WIN32
    // Match Chromium's native rasterization for Windows web fonts.
    return reinterpret_cast<sk_font_mgr_t*>(SkFontMgr_New_DirectWrite().release());
#else
    return reinterpret_cast<sk_font_mgr_t*>(SkFontMgr_New_Fontations_Empty().release());
#endif
}
EXPORT sk_font_style_t* wails_sk_fontstyle_new(int weight,int width,sk_font_style_slant_t slant) { return reinterpret_cast<sk_font_style_t*>(new SkFontStyle(weight,width,static_cast<SkFontStyle::Slant>(slant))); }
EXPORT void wails_sk_fontstyle_delete(sk_font_style_t* p) { delete ptr<SkFontStyle>(p); }
EXPORT sk_typeface_t* wails_sk_fontmgr_match_family_style(sk_font_mgr_t* m,const char* name,sk_font_style_t* s) { return reinterpret_cast<sk_typeface_t*>(ptr<SkFontMgr>(m)->matchFamilyStyle(name,*ptr<SkFontStyle>(s)).release()); }
EXPORT void wails_sk_typeface_unref(sk_typeface_t* p) { ptr<SkTypeface>(p)->unref(); }
EXPORT sk_data_t* wails_sk_data_new_with_copy(const void* p,size_t n) { return reinterpret_cast<sk_data_t*>(SkData::MakeWithCopy(p,n).release()); }
EXPORT void wails_sk_data_unref(const sk_data_t* p) { ptr<const SkData>(p)->unref(); }
EXPORT sk_typeface_t* wails_sk_fontmgr_create_from_data(sk_font_mgr_t* manager,sk_data_t* d,int index) {
#ifdef _WIN32
    return reinterpret_cast<sk_typeface_t*>(ptr<SkFontMgr>(manager)->makeFromData(sk_ref_sp(ptr<SkData>(d)),index).release());
#else
    SkFontArguments args; args.setCollectionIndex(index);
    return reinterpret_cast<sk_typeface_t*>(SkTypeface_Make_Fontations(sk_ref_sp(ptr<SkData>(d)),args).release());
#endif
}
#if defined(__APPLE__)
// Blink's WebFontTypefaceFactory uses the platform manager for ordinary and
// variable webfonts on Apple; Linux uses Fontations. Keep both profiles.
EXPORT sk_typeface_t* wails_sk_fontmgr_create_from_data_macos(sk_font_mgr_t*,sk_data_t* d,int index) {
    static auto manager = SkFontMgr_New_CoreText(nullptr);
    return reinterpret_cast<sk_typeface_t*>(manager->makeFromData(sk_ref_sp(ptr<SkData>(d)),index).release());
}
#endif
EXPORT sk_typeface_t* wails_typeface_variations(sk_typeface_t* face,float weight,float opticalSize) {
    SkFontArguments::VariationPosition::Coordinate coordinates[]={{SkSetFourByteTag('w','g','h','t'),weight},{SkSetFourByteTag('o','p','s','z'),opticalSize}};
    SkFontArguments args; args.setVariationDesignPosition({coordinates,2});
    return reinterpret_cast<sk_typeface_t*>(ptr<SkTypeface>(face)->makeClone(args).release());
}
EXPORT sk_font_t* wails_sk_font_new_with_values(sk_typeface_t* t,float size,float x,float skew) { return reinterpret_cast<sk_font_t*>(new SkFont(sk_ref_sp(ptr<SkTypeface>(t)),size,x,skew)); }
EXPORT void wails_sk_font_delete(sk_font_t* p) { delete ptr<SkFont>(p); }
EXPORT float wails_sk_font_get_metrics(const sk_font_t* p,sk_font_metrics_t* m) {
    static_assert(sizeof(SkFontMetrics)==sizeof(sk_font_metrics_t));
    return ptr<const SkFont>(p)->getMetrics(reinterpret_cast<SkFontMetrics*>(m));
}
EXPORT void wails_sk_font_set_subpixel(sk_font_t* p,bool v) { ptr<SkFont>(p)->setSubpixel(v); }
EXPORT void wails_sk_font_set_hinting(sk_font_t* p,sk_font_hinting_t v) { ptr<SkFont>(p)->setHinting(static_cast<SkFontHinting>(v)); }
EXPORT void wails_font_edging(sk_font_t* p,int v) { ptr<SkFont>(p)->setEdging(static_cast<SkFont::Edging>(v)); }
static int32_t glyph_advance(void*,void* font_data,uint32_t glyph,void*) { return static_cast<int32_t>(reinterpret_cast<SkFont*>(font_data)->getWidth(static_cast<SkGlyphID>(glyph))*65536.0f); }
EXPORT uintptr_t wails_font_advance_callback() { return reinterpret_cast<uintptr_t>(&glyph_advance); }
EXPORT sk_text_blob_builder_t* wails_sk_textblob_builder_new() { return reinterpret_cast<sk_text_blob_builder_t*>(new SkTextBlobBuilder()); }
EXPORT const sk_text_blob_builder_run_buffer_t* wails_sk_textblob_builder_alloc_run_pos(sk_text_blob_builder_t* b,const sk_font_t* f,int n,const sk_rect_t* r) {
    static_assert(sizeof(SkTextBlobBuilder::RunBuffer)==sizeof(sk_text_blob_builder_run_buffer_t));
    SkRect bounds; if(r) bounds=box(r);
    return reinterpret_cast<const sk_text_blob_builder_run_buffer_t*>(&ptr<SkTextBlobBuilder>(b)->allocRunPos(*ptr<const SkFont>(f),n,r?&bounds:nullptr));
}
EXPORT sk_text_blob_t* wails_sk_textblob_builder_make(sk_text_blob_builder_t* p) { return reinterpret_cast<sk_text_blob_t*>(ptr<SkTextBlobBuilder>(p)->make().release()); }
EXPORT void wails_sk_textblob_builder_delete(sk_text_blob_builder_t* p) { delete ptr<SkTextBlobBuilder>(p); }
EXPORT void wails_sk_textblob_unref(const sk_text_blob_t* p) { ptr<const SkTextBlob>(p)->unref(); }
EXPORT void wails_sk_path_set_filltype(sk_path_t* p,int fill) { ptr<SkPathBuilder>(p)->setFillType(static_cast<SkPathFillType>(fill)); }

EXPORT void wails_clip_rrect(sk_canvas_t* c,const sk_rect_t* b,float radius,int op,bool aa) {
    SkRRect r; r.setRectXY(SkRect::MakeLTRB(b->left,b->top,b->right,b->bottom),radius,radius);
    reinterpret_cast<SkCanvas*>(c)->clipRRect(r,static_cast<SkClipOp>(op),aa);
}

#include "css_color.h"

EXPORT void wails_sk_canvas_translate(sk_canvas_t* c,float x,float y) { ptr<SkCanvas>(c)->translate(x,y); }
