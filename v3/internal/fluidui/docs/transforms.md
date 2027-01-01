# Spatial controls

Run `CGO_ENABLED=0 go run ./cmd/fluidui-demo --component projection` to try the live Borealis panel. Tilt it on either axis, skew it, flip it, and edit its controls. The gallery's animations gate also controls transform transitions.

```go
panel.Widget.Transform = &fluidui.Transform{
    RotationX: -.12,
    RotationY: .4,
    Perspective: 700,
    OriginX: .5, OriginY: .5,
    BackfaceHidden: true,
}
panel.Widget.TransformTransition = &fluidui.Transition{Duration: .24}
```

Angles use radians. Translation and perspective distance use logical pixels. `Rotation` is the existing Z rotation; `RotationX` and `RotationY` tilt the plane. `SkewX` and `SkewY` shear its axes. `Z` moves towards the camera. Zero `Perspective` means orthographic projection, and zero scales retain their existing identity meaning.

The order is scale, skew, X rotation, Y rotation, Z rotation, perspective, then translation. The normalised origin belongs to the widget's border box, including when a larger surface captures shadows. Nested groups flatten into their parent's plane. This is a UI composition model. It does not introduce a depth-sorted 3D scene, lighting engine or arbitrary meshes.

## Shared geometry

A planar homography maps the source controls to the screen. The GPU samples through its inverse, so texture coordinates remain perspective-correct across the whole plane rather than stretching separately across two triangles. Nested rounded clips use the same inverse. Source areas behind the camera plane are clipped before their screen bounds are reported.

Pointer input inverts the same mapping. Drag and scroll deltas resolve around the current pointer. Caret/IME rectangles, accessibility text boxes, the inspector and drag decorations use projected bounds. Back-facing hidden planes are unavailable for interaction and accessibility as well as painting; set `BackfaceHidden` to false to show their mirrored contents. Overlay portals retain their existing rule of escaping ancestor transformations.

Native system webviews cannot be warped into the GPU composition. Their native surfaces and hit regions are hidden while they or their ancestors use projected transforms, or while a shared-control morph supplies a projective correction.

## Motion and saved states

`TransformTransition` uses the existing interruptible timing and reduced-motion gate. Perspective interpolates inverse distance. Switching from orthographic to perspective does not sweep the camera through the control. A/B morph snapshots capture the transform, validate it on load and restore its values without aliasing the saved state. Older snapshots that do not capture transforms leave them unchanged.

Retained draw recordings hash the full projection and backface policy. Projected groups keep bounded source captures and repaint only when their retained geometry or contents change; they do not render into a screen-sized CPU bitmap. Existing composition surface limits also apply to source captures and nested overflow. Scroll pixel-copy optimisation is disabled inside projected groups because moving source rows is not a constant screen translation.

`ProjectiveMatrix` exposes the shared row-major mapping, inversion, composition and clipped bounds for host integrations. Its zero value is identity. Singular mappings have no inverse; `Point` returns positive infinity for points on or behind the camera plane. Hosts should intersect projected bounds with their own viewport before exposing native surfaces.

Collection hit testing uses the same inverse presentation mapping as ordinary
widgets. Virtual-list rows, grid cards and tree disclosures remain selectable
under ancestor rotations, perspective and shared morphs; scrollbar hit testing
uses the corresponding untransformed viewport geometry.

Custom row callbacks still receive logical window coordinates. When comparing
those points with untransformed drawing rectangles such as `VirtualList.RowBounds`,
use `UI.UnprojectPoint(widgetID, x, y)`. It returns the untransformed window point
and a validity flag. The mapping includes ancestor and shared-morph transforms;
unknown widgets, hidden backfaces and non-invertible projections return false.
It does not itself test occlusion or whether the point lies inside the widget.

The collection regression suite verifies translated, rotated, perspective and
nested surfaces, occlusion, scrollbar exclusion, hover exit and projected table
cell editing. Native acceptance covers 48 collection-selection frames plus 32
full-gallery resize frames per platform in light/dark at 1×/2×. Linux and
Windows use their explicit software test policies; macOS uses hardware Metal.
