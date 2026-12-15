# Manrope rendering comparison

The Google Fonts specimen and FluidUI use the same Manrope design, but loading
the correct font file does not guarantee the same rasterization.

On 2026-10-06, the live [Google Fonts specimen](https://fonts.google.com/specimen/Manrope)
used a 92px, weight-400 main sample. FluidUI's compact labels mostly use 12–15px.
To isolate rendering from size and weight, the comparison also loads FluidUI's
actual `assets/Manrope.ttf` into Chromium and renders the same seven strings at
12, 13, 15, 18, 26 and 36px, weights 400–700, identical colors and 60px line boxes.
It covers light/dark surfaces at 1×, 1.5× and 2×.

The TTF was also compared with the live site's served WOFF2 in Chromium. At 1×
light they produced identical test images; at 1× dark one symbol-edge pixel
differed. At higher densities a small region around the symbols in the final
sample differed. The alphabetic sample rows matched. There is no evidence here
of the wrong family or weight being selected.

## Findings

The portable native default uses unhinted grayscale glyph coverage. Chromium's
ordinary text in this Linux capture uses LCD subpixel antialiasing. Its composited
text path uses grayscale. Small native text therefore looks lighter and less
crisp even with the correct outline and advance widths.

Enabling the existing FreeType light-hinting option improved every tested sample
at each density in the matched-line-box comparison. At 1×, whole-frame mean RGB
error against ordinary Chromium decreased by **28.8% in light mode** and **26.5%
in dark mode**. Against Chromium's composited grayscale path, it decreased by
**69.7% and 62.3%**, respectively. These percentages describe reductions in error
on this sample set; they are not a claim of visual parity or a percentage of
correct pixels. Blank background occupies much of the frame, so absolute
whole-frame error is not a useful standalone quality score.

The improvement comes from aligning cached glyph masks to the pixel grid.
Layout, advances, Go shaping and GPU composition stay unchanged. The remaining
LCD/grayscale difference is still visible; the current option does not implement
LCD glyphs or reproduce Chromium's full text contrast treatment.

## Reproduce

```sh
node reference/manrope-font-reference.mjs artifacts/manrope
FLUIDUI_MANROPE_CAPTURE_DIR="$PWD/artifacts/manrope" \
  CGO_ENABLED=0 go test -buildvcs=false -tags gpu_pixels ./gpudraw \
  -run '^TestManropeBrowserSamples$' -count=1 -timeout=45s
CGO_ENABLED=0 go run -buildvcs=false ./cmd/fluidui-demo -hinted-text
```

The browser uses the existing software-only launch configuration. Native pixel
tests verify a software device before reading frames. The running application
uses verified hardware rendering and does not read back its framebuffer.

`-hinted-text` requires the existing optional FreeType dependency. Missing
FreeType fails initialization rather than silently substituting another mode.
Per-glyph rasterization failures remain available through
`Backend.FontHintingError`. The plain launch keeps the portable default for
applications that do not ship FreeType. Broader renderer parity is tracked in
[issue #1](https://github.com/wailsapp/wails/v3/internal/fluidui/issues/1).
