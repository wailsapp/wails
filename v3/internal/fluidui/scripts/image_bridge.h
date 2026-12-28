// Shared by both CPU raster bridges. No image or Go pixel pointer survives the call.
#include "include/core/SkColorSpace.h"
#include "include/core/SkImage.h"
#include "include/core/SkPixmap.h"
#include "include/core/SkSamplingOptions.h"

EXPORT bool wails_draw_rgba(sk_canvas_t* canvas, const void* pixels, int width, int height,
                            size_t stride, const sk_rect_t* source, const sk_rect_t* destination) {
    const auto info = SkImageInfo::Make(width, height, kRGBA_8888_SkColorType,
                                      kPremul_SkAlphaType, SkColorSpace::MakeSRGB());
    const SkPixmap pixmap(info, pixels, stride);
    auto image = SkImages::RasterFromPixmap(pixmap, nullptr, nullptr);
    if (!image) return false;
    const auto src = SkRect::MakeLTRB(source->left, source->top, source->right, source->bottom);
    const auto dst = SkRect::MakeLTRB(destination->left, destination->top, destination->right, destination->bottom);
    SkPaint paint;
    paint.setAntiAlias(true);
    reinterpret_cast<SkCanvas*>(canvas)->drawImageRect(image, src, dst,
        SkSamplingOptions(SkFilterMode::kLinear), &paint, SkCanvas::kStrict_SrcRectConstraint);
    return true;
}
