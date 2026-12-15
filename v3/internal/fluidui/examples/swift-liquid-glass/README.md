# Swift + Metal Liquid Glass study

A standalone macOS example of the GPU material in this repository. AppKit hosts the window and foreground controls; Metal renders the procedural backdrop, blur, refraction, directional rim highlights, shadows, tint, and saturation. It uses neither `glassEffect` nor `NSVisualEffectView`.

The joined tool shapes and optical lens follow the [official Apple references](../../docs/liquid-glass-references.md). The backdrop and icons are original procedural/vector artwork. This is an independent visual recreation, not a pixel-exact implementation of Apple's private material.

## Build and run

Requires a Metal-capable Mac and Xcode command-line tools with the macOS SDK. The build targets macOS 13 or newer; validation was performed on macOS 26 with Swift 6.3.3, Apple Silicon.

From the repository root:

```sh
examples/swift-liquid-glass/build.sh
open artifacts/swift-liquid-glass.app
```

For a standalone copy of this folder, choose the output explicitly:

```sh
./build.sh "$PWD/build/LiquidGlass.app"
open build/LiquidGlass.app
```

No package dependencies or Xcode project are needed. `build.sh` invokes `swiftc`, copies `Shaders.metal` into the app's resources, and creates its property list. Metal compiles the shader source when the app starts.

Bounded validation can launch the executable directly:

```sh
artifacts/swift-liquid-glass.app/Contents/MacOS/LiquidGlass --frames 120
artifacts/swift-liquid-glass.app/Contents/MacOS/LiquidGlass --optics --saturation 0 --frames 120
```

`--frames 0` runs until the window closes. Other options are `--clear`, `--optics`, and `--saturation 0...3`. Invalid arguments exit with status 2; initialization, encoding, or GPU command errors exit with status 1. The live renderer performs no GPU readback.

## Container-like API

`GlassRenderer` accepts up to eight logical-point regions as one optical surface. Coordinates start at the view's top-left. Child labels and controls belong in an ordinary AppKit overlay above the Metal view, so they remain sharp.

```swift
let view = MTKView(frame: frame, device: MTLCreateSystemDefaultDevice())
view.colorPixelFormat = .bgra8Unorm
let glass = try GlassRenderer(view: view, shaderURL: shaderURL)
glass.stage = CGRect(x: 24, y: 24, width: 720, height: 440)
glass.regions = [
    GlassRegion(bounds: CGRect(x: 150, y: 130, width: 220, height: 220), radius: 110),
    GlassRegion(bounds: CGRect(x: 370, y: 130, width: 220, height: 220), radius: 110),
]
glass.style = GlassStyle(variant: .regular, saturation: 1.5)
glass.style.mergeDistance = 78
glass.style.tint = SIMD4<Float>(1, 0.18, 0.36, 0.12)
// Retain glass: MTKView.delegate is weak.
```

Regular defaults to saturation 1.5; Clear defaults to 1.3. Zero is grayscale, one preserves chroma, and the slider reaches three. The shader applies the luminance/RGB mix to straight RGB before tint and highlights, without an additional pass. These example defaults are tunable aesthetic choices, not measured Apple constants. Changing the variant in the demo resets saturation to that variant's default.

`mergeDistance` smooths nearby shapes into one outline. Spacing changes animate continuously. Pointer movement shifts the lighting; press adds illumination. `reducedTransparency` substitutes an opaque surface. The demo's fixed light canvas uses a matching light AppKit appearance. It does not implement automatic adaptation to system accessibility settings.

This small example owns its procedural background. To use application content, replace the `backdrop` pass with rendering that content into `scene`; keep the resulting texture on the GPU. A separate glass container requires another snapshot/composite boundary if it must refract previously painted content. This example shares one style across one union and does not provide arbitrary AppKit-window backdrop capture.

## GPU work

Each frame encodes five render passes in one command buffer:

1. Procedural full-resolution backdrop.
2. Four-tap downsample to half width and height.
3. Horizontal nine-tap blur.
4. Vertical nine-tap blur.
5. Full-resolution distance-field material and final composite.

Three private textures are retained until the drawable size changes. Region data and small uniforms are the only per-frame CPU uploads. The rounded-distance field blends both distance and analytic normals at joins, avoiding a second rim inside the connecting neck. Blur is sampled at refracted positions; directional highlights, shallow body magnification, rim displacement, and limited rim dispersion create thickness.

The Go renderer crops its scratch buffers around glass and chooses downsample scale in logical units. This standalone sample deliberately uses full-view scratch textures at half physical resolution for clarity. It is an algorithm example, not a claim of equal performance or pixel output between the two implementations.
