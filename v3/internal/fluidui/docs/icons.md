# Lucide icons

The `lucide` package contains all **1,866 canonical icons from lucide-react 1.51.0**, the version pinned by this repository's web reference. Geometry is generated from that exact package, including cubic/quadratic curves, SVG arcs, closed paths, rounded rectangles, circles, tiny dot strokes and filled details. The live renderer uses Go and GPU shaders; it needs neither a browser nor Skia.

## Go API

```go
import (
    "image/color"
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// Same default geometry/stroke as <Search size={24} />.
err := renderer.DrawIcon(
    fluidui.Rect{X: 20, Y: 20, W: 24, H: 24},
    lucide.Search,
    fluidui.IconOptions{},
)

// The stroke stays two logical pixels wide when this icon grows.
err = renderer.DrawIcon(
    fluidui.Rect{X: 60, Y: 20, W: 48, H: 48},
    lucide.Heart,
    fluidui.IconOptions{
        Color: color.NRGBA{R: 235, G: 70, B: 110, A: 255},
        StrokeWidth: 2,
        AbsoluteStrokeWidth: true,
    },
)
```

Handle returned errors in application code. Nil `Color` inherits `Theme.Foreground`; explicit transparent colours paint nothing. `StrokeWidth: 0` selects Lucide's default 2 viewBox units. Negative/nonfinite widths and invalid/empty bounds paint nothing. Size comes from bounds; non-square bounds centre an undistorted square icon. Stroke caps and joins are round. Retina scale applies to both regular and absolute strokes. Viewports above 4,096 physical pixels and renderers without a GPU `IconBackend` return errors.

`Color` supplies both stroke and `currentColor` filled details. The equivalent web reference sets **both** the Lucide `color` prop and CSS `color`; setting the prop alone does not change SVG `fill="currentColor"` in browsers. Parent `WithOpacity` fades the composed icon; a translucent `Color` follows SVG's separate-element blending instead.

For flex layout, use the decorative `IconKind` leaf (natural size 24×24):

```go
err := fluidui.Add(&fluidui.Widget{
    ID: "search-icon",
    Kind: fluidui.IconKind,
    Glyph: lucide.Search,
    Flex: &fluidui.FlexStyle{Width: fluidui.Px(20), Height: fluidui.Px(20)},
    IconOptions: fluidui.IconOptions{},
})
```

Place it in a labelled interactive parent when it represents an action. Existing string icon slots in alerts, empty states and items now accept canonical Lucide names. `lucide.Lookup("arrow-up-right")` returns `(Icon, bool)` for data-driven UIs, and `lucide.All()` iterates canonical names. Deprecated upstream aliases are excluded. `lucide.Invalid` draws nothing. Persist `icon.Name()`, since numeric IDs can change when the catalogue is regenerated.

## Icons inside components

Australis composes SVG children inside controls: [buttons](https://ui.shadcn.com/docs/components/radix/button) and [badges](https://ui.shadcn.com/docs/components/radix/badge) support `data-icon="inline-start"` / `"inline-end"`; [input groups](https://ui.shadcn.com/docs/components/radix/input-group) place icons or buttons in addons. The Go retained UI expresses those positions with typed slots:

```go
fluidui.Add(&fluidui.Widget{
    ID: "download",
    Bounds: fluidui.Rect{X: 20, Y: 20, W: 140, H: 36},
    Kind: fluidui.ButtonKind,
    Text: "Download",
    Icons: fluidui.IconSlots{Leading: lucide.Download},
})
fluidui.Add(&fluidui.Widget{
    ID: "continue",
    Bounds: fluidui.Rect{X: 170, Y: 20, W: 140, H: 36},
    Kind: fluidui.ButtonKind,
    Text: "Continue",
    Variant: fluidui.Outline,
    Icons: fluidui.IconSlots{Trailing: lucide.ArrowRight},
})
fluidui.Add(&fluidui.Widget{
    ID: "play",
    Bounds: fluidui.Rect{X: 320, Y: 20, W: 36, H: 36},
    Kind: fluidui.ButtonKind,
    Tooltip: "Play", // also appears on keyboard focus
    Icons: fluidui.IconSlots{Leading: lucide.Play},
})
```

An empty label gives an icon-only control. Natural button size is 36×36 with one icon; explicit bounds or flex dimensions override it. Icon-and-text buttons measure both together, use the upstream 16px icon / 8px gap / 12px horizontal padding, and centre them as a group. Badges use 12px icons with 4px gaps; tabs use 16px with 6px gaps. Input-group button sizes keep their existing 14/16px icons and 4/6px gaps. Long labels clip before the end icon. Icons inherit theme, hover/selected/destructive colours, ancestor clipping and disabled opacity. `Icons.Options` can override colour or stroke without changing the label.

| Component | Slots |
| --- | --- |
| Button, dropdown trigger, joined button, toggle, toggle-group item, tab, badge, breadcrumb, pagination link | Leading and trailing; either can be icon-only |
| Accordion trigger | Leading/trailing label icons, separate disclosure arrow |
| Input-group text and button | Leading/trailing; put these inside an addon to choose the input's start/end/block position |
| Alert, empty state, item | Leading media icon; trailing is unused |
| `SelectOption` (select, dropdown, context menu) | `Icons` beside its label; checkmarks, submenu arrows and shortcuts keep their own space |
| `CommandItem`, `ComboboxOption` | `Icons` beside the result text; command shortcuts keep their own space |
| Select trigger | Selected option's icons, overridden by explicit widget icons |

Legacy `Widget.Icon` and `CommandItem.Icon` strings remain supported as leading icons. Typed `Icons.Leading` wins over the legacy string; `CommandItem.PaintIcon` wins over either leading icon. Standalone `IconKind` still uses `Glyph` and `IconOptions`. Native OS accessibility exposure is separate from these visual slots; a tooltip is not an OS accessibility label.

For immediate drawing, `ButtonWithIcons`, `BadgeWithIcons`, `ToggleWithIcons`, `TabTriggerWithIcons`, `BreadcrumbWithIcons`, `AccordionTriggerWithIcons`, `AlertWithIcons`, `EmptyWithIcons`, `ItemWithIcons` and `SelectItemWithIcons` accept `IconSlots` as their final argument. Original text-only renderer method signatures are unchanged:

```go
renderer.ButtonWithIcons(bounds, "Download", fluidui.Default,
    fluidui.State{}, fluidui.IconSlots{Leading: lucide.Download})
```

Typed component icons require `IconBackend`; like an `IconKind` widget, they panic on an unsupported renderer rather than substitute a different glyph. The default GPU gallery demonstrates these slots with light/dark themes, disabled controls, a favourite toggle, badges, an input-group copy action, joined buttons and menu actions:

```bash
CGO_ENABLED=0 go run ./cmd/gallery
FLUIDUI_NATIVE_TESTS=1 CGO_ENABLED=0 go test ./stage -run TestComponentIcons -count=1
```

The responsive `flex` gallery now requires the GPU renderer. Fixed CPU reference scenes remain available via `-view controls`, `-view groups`, etc. Native component tests render both themes at 1×/2× and narrow/wide viewports, check disabled icon opacity from GPU pixels, and ensure icon-only controls do not upload CPU raster images. They complement the full Lucide browser geometry matrix below; they do not claim pixel identity for every component state.

## GPU implementation

On first use, normalised vector paths are stroked on the GPU with Ebitengine. Small icons use 4× coverage supersampling plus a GPU resolve; very thin strokes use a dedicated hairline coverage shader to approximate Chromium's CPU rasterisation. CPU work prepares geometry only. There is no CPU icon bitmap, per-frame SVG parsing, or production GPU readback.

A per-backend LRU cache holds at most 256 GPU tiles and 16 MiB of RGBA coverage. Size, stroke width, fractional physical position and alpha identify a tile; RGB changes reuse it. Integer placement reuses coverage across translations. Layers own independent caches so evictions cannot invalidate another layer's pending commands. Warm icons submit a textured quad through the existing clipping/compositing pipeline. Larger temporary tiles are released after submission. Renderer close releases tiles and shaders.

Lucide rendering uses a GPU backend implementing `fluidui.IconBackend`, or Cairo on the CPU renderer that `wails3 shot` uses; the port adds no C bridge, Cgo, or Skia rendering path. Existing `uihost.Backend` implementations remain source compatible. The repository's older CPU reference backends do not implement `DrawIcon` and receive an explicit error.

## Run and compare

```bash
CGO_ENABLED=0 go run ./examples/lucide
# One real GPU capture, then exit:
CGO_ENABLED=0 go run ./examples/lucide --capture /absolute/path/icons.png

npm ci --prefix reference
node reference/capture-lucide.mjs artifacts/lucide
FLUIDUI_NATIVE_TESTS=1 FLUIDUI_LUCIDE_REFERENCE="$PWD/artifacts/lucide" \
  CGO_ENABLED=0 go test ./stage -run TestLucide -v -count=1
# Repeat with EBITENGINE_GRAPHICS_LIBRARY=opengl to test the alternate backend.
```

The browser harness renders actual `lucide-react` components independently of the generated Go catalogue. Nested SVG viewport coordinates preserve fractional positions, matching a canvas API; CSS layout may separately snap standalone SVG element boxes. Tests compare all icons at 24px plus representative 12/16/20/24/32/48px icons, 1.5/2/3-width strokes, absolute strokes, translucent colours, light/dark backgrounds and fractional offsets, at 1×/1.25×/2× density: **7,056 cases**. Native tests also cover cache reuse, zero CPU texture uploads, ancestor clipping, opacity layers and eviction.

**Rasterisation is not byte-identical to Chrome.** Geometry and stroke semantics match; antialiasing differs, especially for one-pixel curved hairlines. The regression metric divides absolute RGB error by the browser icon's painted contrast, so empty atlas background cannot hide errors. Its per-icon limits are 15% for strokes at least two physical pixels wide and 25% below that. See generated `differences.json` for every case, rather than interpreting a whole-page similarity score as exact pixel equality.

## Regeneration and licences

```bash
npm ci --prefix reference
node reference/generate-lucide.mjs
CGO_ENABLED=0 go test ./lucide
```

The generator validates the installed version against the exact dependency pin, rejects unsupported SVG attributes, normalises paths with pinned `svgpath`, copies the complete upstream licence, and writes deterministic Go source. Node is only a development dependency. Update the pin and review the full browser matrix when upgrading.

Redistribute `pkg/fluidui/lucide/LICENSE` with the library/icons: it includes Lucide's ISC terms and the MIT notice for Feather-derived icons. GPU hairline subdivision and coverage conventions were informed by Skia's `SkScan_Hairline.cpp` and `SkScan_Antihair.cpp`, revision `14c2431eaed7c0a097d197caa3669cda996c63b7`; retain `gpudraw/SKIA-LICENSE` for that adaptation.
