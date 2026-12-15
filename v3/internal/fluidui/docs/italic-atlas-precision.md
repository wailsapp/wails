# Italic atlas precision (#105)

Issue: <https://github.com/taliesin-ai/aurora/issues/105>. This resolves the
independent italic-atlas control retained by `agui-vts`, separately from the
earlier positioned-text reference correction in [manifest.json](../artifacts/text-pixel-oracle/manifest.json).

The original [diagnostic](../artifacts/text-pixel-oracle/independent-atlas.go.txt), SHA-256
`56be833ac3a2bfea1b05b1c9928cce1694929bccc124d8aff8dba1e1e7b7c70c`,
is preserved. `TestVTSIndependentItalicAtlas` keeps its text, warmups, hint-cache
reset, four scales, two themes, two directions, geometry and zero tolerance.
Against production base `a87459528db59898df3e758708c252b70e4b5ad0`, all 16
cases reproduce the recorded one-channel differences.

The original glyph masks, atlas copies, glyph IDs and positioned bounds are
identical in all 16 cases; only the atlas rectangles move. Duplicating one mask
at two locations in a single texture also reproduces the difference, without
fonts or separate texture allocations. This establishes atlas-dependent
sampling precision rather than a clipping or reference error.

Filtered texture vertices now interpolate coordinates relative to an integer
source anchor. The shader reconstructs the integer texture location separately
from the bilinear fraction. Fractional crops are preserved. Exact nearest copies
keep their existing path. The existing vertex kernel has a filtered sibling:
SSE2 on amd64, portable Go elsewhere and under `purego`. It writes each vertex
once rather than overwriting its custom fields in a second loop.

## Validation

On Linux's test-only llvmpipe device, the final source passes strict comparisons:

- All original 16 italic-atlas cases and 16 source-mask/copy controls.
- Two same-texture italic cases; 96 texture cases covering both themes, 1x/2x,
  subimages, fractional crops, scaling, shear, rotation and source/destination
  reflection; eight positive/negative original-bounds cases; one mixed
  nearest/filtered batch checked against flushed draws and independent CPU pixels.
- The independent existing bilinear-filter oracle, 768 positioned-text cases,
  256 clipped-outline cases, fractional-paint, text-motion and composition tests.
- Recorded-frame replay, retained layer snapshots, retained scroll pixels and
  retained shape edges beside sampled atlas textures.
- Full `gpudraw` unit tests; selected and `purego` vertex layout, randomized exact
  output, unaligned-buffer and memory-guard tests; `go vet ./gpudraw ./stage`.

The old group-opacity clip comparison fails identically on baseline and initial
candidate. Issue [#107](https://github.com/taliesin-ai/aurora/issues/107) proves
and corrects that independent oracle; the final GPU run includes its unchanged
production renderer and strict corrected comparison. The ordinary whole
`stage` unit invocation encounters its existing ungated menu GPU test before
RunGame starts; retained acceptance above uses the native test harness.

Two synchronized ABBA CPU-paint checks use warm glyphs, no timed GPU submissions
or uploads, and the same 200-label and full Borealis gallery fixtures. Both
show approximately 4% more italic painting CPU time (about 20 microseconds per
200-label draw). Text allocations remain 29,604 B / 601 allocations per draw;
gallery allocations remain 14,420. Gallery timings vary between runs, so they
establish neither improvement nor non-regression. These checks measure CPU
painting, not frame rate, resizing or GPU cost. The avoidable second vertex
write loop was removed before the final measurements. Raw logs and binaries
remain outside the repository.

The final runtime also passes 20 selected suites on Mac M2 Pro Metal and Windows
software Direct3D 11, including the original 16 cases, texture controls, maintained
text references, and vertex layout, randomized output and memory-boundary tests.
Mac exercises the portable Go writer; Windows exercises SSE2. The binaries combine
the frozen runtime with local main's corrected clip reference from #107.
The [platform manifest](../artifacts/italic-atlas-105/manifest.json) records source,
binary, font and log hashes. These fixtures do not establish browser or spoken
screen-reader acceptance, complete font coverage, or a frame-rate improvement.
