// One synchronous CPU raster batch. The caller keeps this POD array pinned;
// neither the array nor any of its addresses survive this call.
#include <cstddef>
#include <cstdint>
#include "include/core/SkCanvas.h"
#include "include/core/SkPaint.h"
#include "include/core/SkPath.h"

struct wails_particle {
    double x, y, radius;
    double trail[2], trail_end[2];
    uint32_t color, flags;
};
static_assert(sizeof(wails_particle) == 64);
static_assert(offsetof(wails_particle, color) == 56);
static_assert(offsetof(wails_particle, flags) == 60);

EXPORT void wails_draw_particles(sk_canvas_t* canvas, const wails_particle* particles, int count) {
    if (!particles || count <= 0 || count > 16384) return;
    auto* target = reinterpret_cast<SkCanvas*>(canvas);
    SkPaint paint;
    paint.setAntiAlias(true);
    paint.setStrokeCap(SkPaint::kRound_Cap);
    paint.setStrokeJoin(SkPaint::kRound_Join);
    const auto dot = [&](const wails_particle& p, double radius, uint32_t color) {
        const double left = p.x - radius, top = p.y - radius;
        const auto bounds = SkRect::MakeLTRB(static_cast<float>(left), static_cast<float>(top),
            static_cast<float>(left + radius * 2), static_cast<float>(top + radius * 2));
        paint.setStyle(SkPaint::kFill_Style);
        paint.setColor(color);
        target->drawRoundRect(bounds, static_cast<float>(radius), static_cast<float>(radius), paint);
    };
    for (int i = 0; i < count; ++i) {
        const auto& p = particles[i];
        if (p.flags & 1u) {
            const SkPoint points[] = {
                {static_cast<float>(p.trail_end[0]), static_cast<float>(p.trail_end[1])},
                {static_cast<float>(p.trail[0]), static_cast<float>(p.trail[1])},
                {static_cast<float>(p.x), static_cast<float>(p.y)},
            };
            const auto alpha = static_cast<uint32_t>(static_cast<double>(p.color >> 24) * .2);
            paint.setColor((p.color & 0xffffffu) | (alpha << 24));
            paint.setStyle(SkPaint::kStroke_Style);
            paint.setStrokeWidth(static_cast<float>(p.radius * 1.35));
            target->drawPath(SkPath::Polygon({points, 3}, false), paint);
        }
        if (p.flags & 2u) dot(p, p.radius * 2.8, (p.color & 0xffffffu) | (28u << 24));
        dot(p, p.radius, p.color);
    }
}
