# Shared controls across containers

`CaptureComponentMorph` records each element's parent as well as its layout,
surface and theme. `MorphComponent` can restore those parent relationships
inside the captured root. The controls retain their widget pointers, callbacks,
editor history, selection, focus and accessibility identities.

```go
target, err := app.CaptureComponentMorph("workspace")
if err != nil { return err }
for i := range target.Parts {
    if target.Parts[i].ID == "selection-controls" {
        target.Parts[i].Parent = "inspector"
    }
}
return app.MorphComponent("workspace", target, fluidui.Transition{
    Duration: .35, Easing: fluidui.EaseInOut,
})
```

The common root must contain both source and destination containers. Use `Order`
in the child's flex style to choose its visual position after moving. Parent
correspondence is explicit; text labels and incidental visual resemblance never
decide which control receives another control's state.

Moving controls paint in a temporary layer above ordinary panels, with menus and
dialogs remaining above them. Their own clipping survives; source and destination
ancestor clips do not cut off the journey. A move inside a dialog stays in that
dialog's layer. Input, caret placement, accessibility bounds and GPU drawing use
the same affine correction, including rotated or nonuniformly scaled parents.
The content remains live and editable throughout the move.

Interrupting a move captures its current displayed corners, so reversing does
not jump to the previous endpoint. Reduced motion applies the final structure
immediately. A viewport resize settles the transition. At rest the temporary
composition and animation state disappear.

The target graph is validated before changing parent relationships. Cycles,
missing parents, escape from the common root and invalid component parents are
errors. Move complete compound controls: generated implementation children and
tab internals and splitter/carousel panels must remain with their owners. Moving into a hidden,
disabled or inert destination clears focus using the normal focus lifecycle.

A/B state JSON includes parent correspondence. The transition editor's Save A,
Save B and Preview actions therefore work for these moves as well as property
changes. `Editor.LoadMorphJSON` validates both endpoints before replacing saved
states; it does not start a preview or change application values. Older snapshots
without `ParentCaptured` preserve current parent relationships.

Try **Shared controls** in the full gallery, or the additional example in the
**Control morphs** study. Edit the workspace name, join the inspector, reverse
midway and continue typing. This path moves retained controls; introducing new
widget kinds or converting several application values into one remains a
separate, explicit application operation.

Verification covers screen-corner continuity under transformed parents,
interrupted moves, graph rejection, preserved identity/focus, clipping and JSON
loading. Native tests type into moving controls, reverse direction and resize,
then compare retained frames with full redraws in light/dark at 1×/2×.
