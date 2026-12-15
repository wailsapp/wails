# Liquid Glass visual references

Official Apple references inspected on 2026-10-04. These are visual targets for an independent Go/GPU implementation, not an implementation using Apple's material APIs. Linked Apple media remains hosted by Apple; the demo uses procedural backgrounds, original labels/icons, and bundled Unsplash photography for Music ([credits](../cmd/liquid-glass/photos/credits.json)).

Coordinates below are approximate observations in the source image's pixel space, not Apple layout specifications. The three scenes isolate composition, shape transitions, and optics.

## Controls: joining tool buttons

Source: [Applying Liquid Glass to custom views](https://developer.apple.com/documentation/swiftui/applying-liquid-glass-to-custom-views).

- [Joined controls image, 700 × 370](https://developer.apple.com/tutorials/images/com.apple.SwiftUI/liquid-glass-joined-view@2x.png), [dark variant](https://developer.apple.com/tutorials/images/com.apple.SwiftUI/liquid-glass-joined-view~dark@2x.png).
- [Morph animation](https://developer.apple.com/tutorials/videos/com.apple.SwiftUI/liquid-glass-morph-views.mp4), [dark variant](https://developer.apple.com/tutorials/videos/com.apple.SwiftUI/liquid-glass-morph-views~dark.mp4).

The still shows two rounded lobes joined by a smooth concave neck. Approximate circle centers are (230, 180) and (470, 180), radius 120; the overall glass occupies x=110–590, y=60–300. The neck narrows to approximately y=105–255. Black scribble and eraser symbols remain sharp inside softly scattered pink and cyan material. Thin highlights trace the perimeter; background leaves remain recognizable through the glass.

The 614 × 384 animation alternates a central circle and two separated circles. The transition temporarily forms a connecting neck, the symbols soften during movement, and pressing Toggle brightens that control. Apple's article describes shared containers that blend nearby shapes and support morphing. Reproduce a continuous joining silhouette and a single shared optical surface, without overlapping rims inside the join.

## Music: mini-player and grouped navigation

Source: [Apple introduces a delightful and elegant new software design](https://www.apple.com/newsroom/2025/06/apple-introduces-a-delightful-and-elegant-new-software-design/).

- [Music reference poster, 1306 × 734](https://www.apple.com/newsroom/videos/2025/autoplay/06/apple-introduces-a-delightful-and-elegant-new-software-design/apple-wwdc25-liquid-glass-apple-music-dynamic-tab-bars/posters/Apple-WWDC25-Liquid-Glass-Apple-Music-dynamic-tab-bars-250609.jpg.large_2x.jpg).
- [Music tab-bar animation](https://www.apple.com/newsroom/videos/2025/autoplay/06/apple-introduces-a-delightful-and-elegant-new-software-design/apple-wwdc25-liquid-glass-apple-music-dynamic-tab-bars/large_2x.mp4).

Approximate poster geometry:

| Element | Source-pixel rectangle | Visible structure |
| --- | --- | --- |
| Mini-player | (217, 220), 871 × 122 | Capsule, small cover, two text lines, play and skip |
| Navigation | (217, 362), 694 × 155 | Four evenly spaced icon/label items |
| Search | (933, 362), 155 × 155 | Separate circle, magnifier |

The selected navigation item has a thin gray inner fill and pink foreground. Album colors remain visible through the player; text passing behind navigation is strongly softened. The curved rim is bright, with displaced backdrop details and a soft shadow. Inner items share the outer material rather than receiving separate thick lenses. Apple's article specifies that scrolling down contracts tab bars and scrolling up expands them. The demo uses varied Unsplash album photographs and invented labels while preserving the controls' proportions and grouping.

## Optics: a clear lens over detailed content

Source: [Human Interface Guidelines — Materials](https://developer.apple.com/design/human-interface-guidelines/materials).

- [Clear material reference, 466 × 466](https://developer.apple.com/tutorials/images/com.apple.HIG/materials-ios-liquid-glass-clear@2x.png).
- [Regular over dark](https://developer.apple.com/tutorials/images/com.apple.HIG/materials-ios-liquid-glass-over-dark@2x.png), [regular over light](https://developer.apple.com/tutorials/images/com.apple.HIG/materials-ios-liquid-glass-over-light@2x.png).

The clear reference shows a centered circular lens, approximately 314 pixels in diameter, over bricks. Interior blocks remain recognizable but blurred; edge details are displaced. The upper-left and lower-right rim are brighter than the opposing arcs. This is a directional optical edge, not a uniform white border. A procedural brick or striped background makes those distinctions easy to inspect. Apple's HIG reserves Clear for visually rich content and discusses dimming bright backgrounds to retain foreground contrast; Regular adjusts luminosity and blur for general legibility.

## Material and interaction criteria

[Meet Liquid Glass, WWDC25](https://developer.apple.com/videos/play/wwdc2025/219/) supplies the behavioral reference: Dynamics at 1:29, Adaptivity at 6:00, Principles at 10:31.

- Refraction bends and concentrates background detail; changing blur alone does not establish the lens.
- Highlights follow shape and motion. Input produces localized illumination and flexible response.
- Expanding controls into larger surfaces increases perceived thickness, scattering, refraction, and shadow depth.
- Tint should preserve background variation and emphasize selected actions. It should not become an opaque painted panel.
- Glass occupies the floating controls/navigation layer. Nested controls use fills or transparency; avoid stacking independent glass layers.
- The described system adapts contrast and shadows to background content. Reduced motion, reduced transparency, and increased contrast require distinct behavior.

These are evaluation criteria, not a claim that every adaptive behavior is implemented.

The Go API separates the outline's corner `Radius` from optical `Thickness` and `BevelRadius`. Thickness adjusts refraction, body magnification and shadow depth; bevel radius widens the curved rim and its highlight profile. Both are artistic shader controls in logical pixels. Their defaults (11 and 9) preserve the initial recreation; they are not Apple's published physical dimensions. The demo makes them adjustable so shallow and thick material can be compared over the same background. The shader retains its distance-field approximation rather than tracing rays through a physical volume.

## Validation and limits

1. Capture deterministic demo states at 1× and 2× with fixed viewport, backdrop, shape, and animation time. Record the GPU backend and effective dimensions.
2. Compare layout proportions, silhouette, rim direction, backdrop displacement, interior blur, tint, foreground contrast, and shadow separately against the corresponding official image.
3. Compare a short motion sequence for continuity of the connecting neck, light response, and expansion. A good still image does not establish matching animation.
4. Use synthetic backdrops for measurable regression tests: straight lines expose refraction; impulses expose blur; light/dark patches expose contrast; overlapping shapes expose double compositing. Those tests establish our renderer's behavior, not Apple parity.
5. Measure GPU and CPU frame cost independently with readback disabled in the live application. Keep diagnostic image readback confined to bounded tests.

The official screenshots contain already-filtered glass, not their original unfiltered background layers. The morph video's first frame already contains a circle and Toggle capsule; inspection across the 5.902-second clip found no complete clean backing plate. Some areas become visible during movement, but persistent lens/shadow overlap prevents treating a reconstructed plate as ground truth.

Consequently, these references support qualitative comparison and approximate layout measurements. They cannot certify pixel-exact Apple parity. A quantitative parity claim would require a verified matching source backdrop, material state, scale, color space, compositing environment, and capture conditions. The demo's procedural artwork and Unsplash photographs deliberately change the input and must be described as a reference-guided recreation.

## CSS saturation cross-check

The material also uses CSS implementations as a color-processing cross-check, while the Apple examples remain the visual target. [ccl125/liquid-glass](https://github.com/ccl125/liquid-glass/blob/main/README.md) uses a 1.35 saturation matrix in its SVG filter and a 1.5 CSS fallback. [dpawlikowski/liquid-glass](https://github.com/dpawlikowski/liquid-glass) exposes a 180% backdrop saturation preset. These are independent implementations and do not establish Apple's parameter values.

The shader implements the RGB matrix described by [CSS `saturate()`](https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Values/filter-function/saturate): interpolate from weighted luminance to the sampled RGB value, allowing a multiplier above one. This acts on the refracted/blurred backdrop before material tint and highlights, and preserves the sampled alpha. It is not an HSL saturation conversion. The API permits grayscale (0), unchanged saturation (1), and stronger color up to 3; defaults are 1.5 for Regular and 1.3 for Clear. Native pixel tests compare colored and gray inputs at multiple strengths.
