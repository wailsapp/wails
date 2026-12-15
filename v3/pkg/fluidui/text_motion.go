package fluidui

import "image/color"

// TextEffect supplies a per-glyph display transform and opacity while text is
// painted. It is renderer-neutral: adapters that support it apply the style to
// shaped glyph clusters; other backends paint the ordinary text.
//
// Byte offsets come from the shaper's clusters, so combining marks, flags and
// joined emoji move as one unit. A label is split into animation units by the
// effect implementation, not by the backend.
type TextEffect interface {
	// TextUnitStyle returns the transform and opacity for the cluster starting
	// at byteOffset in label. ok false leaves the cluster unchanged.
	TextUnitStyle(label string, byteOffset int) (Transform, float64, bool)
}

// gpuTextEffect is the optional backend extension that draws text with a
// TextEffect. Implementations must still paint correctly when effect is nil.
type gpuTextEffect interface {
	TextWithEffect(Rect, string, float64, int, color.Color, bool, float64, TextEffect)
}

// gpuTextEffectSpans extends gpuTextEffect to syntax-colored runs.
type gpuTextEffectSpans interface {
	TextSpansWithEffect(Rect, string, float64, int, color.Color, []TextSpan, TextEffect)
}
