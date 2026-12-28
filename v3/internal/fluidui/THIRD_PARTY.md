# Third-party code and assets in FluidUI

FluidUI is MIT licensed, like the rest of Wails. It includes, or is derived from, the
work below. Each keeps its own licence, in the file named.

| What | Where | Licence | Licence file |
| --- | --- | --- | --- |
| Ebitengine v2.10.4, modified (see its README) | `gpu/` | Apache-2.0 | `gpu/LICENSE` |
| Code Ebitengine bundles (GLFW and others) | `gpu/` | Their own | `gpu/NOTICE.md` |
| go-text/typesetting, including its HarfBuzz port | `typesetting/` | Unlicense or BSD-3-Clause; HarfBuzz is MIT | `typesetting/LICENSE`, `typesetting/harfbuzz/LICENSE` |
| JBIG2 decoder | `pdf/jbig2/` | Apache-2.0 | `pdf/jbig2/LICENSE`, `pdf/jbig2/NOTICE` |
| JPEG 2000 decoder | `pdf/jpx/` | Apache-2.0 | `pdf/jpx/LICENSE`, `pdf/jpx/NOTICE` |
| Video.js | `third_party/videojs/` | Apache-2.0 | `third_party/videojs/LICENSE` |
| shadcn/ui reference data | `reference/upstream/` | MIT | `reference/upstream/LICENSE.md` |
| shadcn and Embla design data | `assets/` | MIT | `assets/shadcn-LICENSE.txt`, `assets/embla-LICENSE.txt` |
| tweakcn theme data | `assets/` | Apache-2.0 | `assets/tweakcn-LICENSE.txt` |
| Unicode data | `assets/` | Unicode License v3 | `assets/Unicode-LICENSE.txt` |
| Inter | `assets/Inter.ttf` | SIL OFL 1.1 | `assets/OFL.txt` |
| Manrope | `assets/Manrope.ttf` | SIL OFL 1.1 | `assets/Manrope-OFL.txt` |
| Ioskeley Mono | `assets/IoskeleyMonoTerm-*.ttf` | SIL OFL 1.1 | `assets/IoskeleyMono-OFL.txt` |
| Go Mono | `assets/` | BSD-3-Clause | `assets/Go-Mono-LICENSE.txt` |
| Noto Sans CJK SC (downloaded on first use, not in the repository) | `assets/cjk/` (licence and source notice only) | SIL OFL 1.1 | `assets/cjk/OFL.txt` |
| Lucide icons (and Feather) | `pkg/fluidui/lucide/` | ISC; Feather is MIT | `pkg/fluidui/lucide/LICENSE` |
| Test fonts | `gpu/text/testdata/`, `gpu/testdata/`, `typesetting/font/testdata/`, `pkg/fluidui/testdata/fonts/` | Their own | The licence file in each folder |

Paths are relative to `v3/internal/fluidui`, except `pkg/fluidui/...`, which is relative
to `v3`.
