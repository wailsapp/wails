# Transition editor

`transitioneditor` is a native Borealis inspector for retained FluidUI layouts.
It has no dependency on the demonstration app, particular widget IDs, a browser,
or a native window host. Mount its element in your own inspector, panel, window,
or editor surface.

```go
import (
    "github.com/wailsapp/wails/v3/pkg/fluidui"
    "github.com/wailsapp/wails/v3/internal/fluidui/aurora"
    "github.com/wailsapp/wails/v3/internal/fluidui/transitioneditor"
)

inspector := transitioneditor.New("motion-inspector", transitioneditor.Options{})
// Mount the user's layout before attaching. It may use any FluidUI widget family.
if err := app.AddTree(myLayout); err != nil {
    return err
}
if err := inspector.Attach(app, myLayout.Widget.ID); err != nil {
    return err
}
// Use a scroll area: custom shader editing can be taller than a desktop panel.
panel := fluidui.NewScrollArea("motion-panel", fluidui.ScrollAreaProps{}, inspector.Element()).WithFlex(
    fluidui.FlexStyle{Width: fluidui.Px(320), NoShrink: true},
)
// Add panel to the host's inspector area with app.AddChildTree(..., panel).
_ = panel
```

An empty attachment root discovers the whole UI. The inspector excludes itself,
its descendants and its ancestors, so selecting a whole window cannot hide the
inspector needed to restore it. `Attach` reads state without adding transitions,
changing appearance, starting motion or resetting input. `Detach` releases the
application reference and leaves applied settings in place.

Call `Refresh()` after inserting, removing, replacing or reparenting widgets. It
keeps the selected widget when possible, discovers new components and reloads
settings changed outside the inspector. An ID reused for a replacement widget
gets a new reset baseline. Stale selections refuse edits until refreshed. Avoid
refreshing every frame: doing so would replace an uncommitted numeric draft.
All editor methods run on the UI update goroutine, like ordinary widget changes.

## Layout and appearance

The **Edit** selector separates **Properties** from **Transitions**. Properties
edits width/height (`auto`, pixels or percentages), flex grow, container gap,
individual padding/margin edges, background/text/border colours and radius.
Enter or leaving a field applies the change to the retained widget. Invalid
values keep the previous style. Unsupported spacing fields are disabled;
unmanaged widgets accept pixel dimensions. Flex grow and parent constraints
still determine final measured sizes.

**Reset properties** restores the attachment baseline for that element without
resetting its values, callbacks or transitions. **Copy JSON** exports its current
`ElementProperties`; `Properties(id)` returns an independent snapshot and
`SetProperty(name, value)` applies the same validation programmatically.
`SetPropertiesVisible(true)` opens this page.

Container decoration uses `Widget.Surface`; native control colours use a local
`Widget.Theme` palette. Supply `Options.Theme` to resolve the current application
palette when creating an override (the fallback is Borealis light). A local
palette remains explicit across application theme changes until reset. Custom
painters must use the widget's theme/surface to reflect styling. Properties are
session-local until the host saves them; application-owned layout callbacks may
subsequently change them. Morph capture includes flex/surface properties,
unmanaged bounds and local theme palettes, including restoration of inherited
colours. Borealis actions and input fields honour
nonzero flex padding; clearing all edges restores their built-in text insets.

Choose **Pick element**, hover over the application to see its outline, then
click the element to inspect. The picking click does not activate buttons, edit
values or move text focus. **Parent** selects its containing row or group.
Escape or **Cancel picking** keeps the previous selection. The component
dropdown remains available for keyboard selection and hidden elements.

Picking respects the attached subtree, scrolling, transforms and foreground
elements. Disabled controls and text can be selected; hidden and inert subtrees
are skipped. The inspector excludes itself. `BeginPicking()` and
`CancelPicking()` expose the same gesture to a host; detaching cancels it.

The component picker uses actual retained IDs. The two channels are independent:

- **Layout movement** edits inherited group timing or the widget's existing
  individual override. Reset restores the original override, including absence
  of one, so inherited timing remains inherited.
- **Appearance** configures fade, slide, scale, blur, wipe, iris, dissolve,
  pixelate, ripple or a custom shader. Only relevant parameters are shown.
  Replay, Show and Hide work through the shared component transition engine.
  Reset restores the original appearance configuration, or clears it when none
  existed before attachment.

Both channels offer timed easing and spring parameters. Switching between timing
modes retains per-component tuning. Unchanged commits and blur events do not
apply settings twice. The Animations switch uses the attached UI's shared
`ReducedMotion` gate; external gate changes are reflected during updates.

`SetTarget(id)`, `SetChannel(LayoutChannel|AppearanceChannel)`, `Targets()`,
`Selected()`, `Settings(id)` and `ComponentSettings(id)` expose the same controls
programmatically. Returned settings are independent snapshots. `Code()` exports
Go using the selected component's actual ID, including spring and shader values.
Copy Go uses the host's clipboard callback or the attached UI's clipboard.

## Component morphs

Pick an element and open **Properties**. Edit its first appearance and choose
**Save A**, then edit its second appearance and choose **Save B**. Saved buttons
become **Update A** / **Update B**, so further editing does not silently replace
an endpoint. Invalid property drafts must be fixed before saving.

**Preview** alternates between the saved states; **To A** and **To B** choose a
direction explicitly. All three animate from the currently displayed state,
including when interrupted. **Morph · ms** adjusts the duration without leaving
Properties. An unconfigured layout previews at 400 ms; configured springs remain
editable under Transitions. The global Animations switch snaps to the endpoint.
The property fields show the preview destination, ready for more editing.
Displaced neighbours use the same timing so resizing an element does not make
adjacent controls jump into its animated bounds.

The same controls remain available on the Transitions page. They morph the
retained subtree using its edited timing. Captured
states include geometry, surface shape/colors/shadows, opacity and local theme
colours/radius. Nil local palettes restore inheritance. Text editing,
callbacks and control identity remain in the application. Morphs do not insert,
remove or substitute components. The engine rejects incompatible snapshots.

Each selected element keeps its own pair for the editor session. Use **Copy
states** to save both endpoints outside the session; the host owns disk storage.
`MorphStates(id)` returns independent copies of a complete captured pair.
`MorphJSON(id)` exports a `MorphConfiguration` containing both endpoints and the
current layout timing; **Copy states** copies the same JSON. Your application
owns saving and loading this data. **Copy Go** in the layout channel exports only
timing, not the captured states. A complete captured pair takes precedence over
an optional host Replay callback.

```go
// Save the inspector's captures using your application's storage.
data, err := inspector.MorphJSON("project-details")
if err != nil {
    return err
}
// After loading that data, the same subtree IDs and kinds must exist.
var saved transitioneditor.MorphConfiguration
if err := json.Unmarshal(data, &saved); err != nil { // import "encoding/json"
    return err
}
if err := app.MorphComponent(saved.B.Root, saved.B, saved.Timing); err != nil {
    return err
}
// Use saved.A in the same way to return to the first state.
```

## Custom shaders

Select Custom shader, edit its source and choose **Apply shader**. Source must
provide this Kage function:

```go
func Transition(uv vec2, progress float, params vec4, color vec4) vec4 {
    return color * progress
}
```

The four parameter fields map to `params`. Coordinates span the component's
capture, and input/output colors are premultiplied. Applying calls the attached
UI's shader validator before changing the working transition. A rejected draft
stays editable while the last valid shader continues rendering. Unapplied shader
drafts survive timing edits and component selection changes.

A GPU host must provide `UI.TransitionShaderValidator`; the native FluidUI host
wires it to its GPU backend. The editor supplies source and parameters, not a
second shader compiler or rendering loop.

## Optional host integration

`Options.Targets` and the existing `OnChange`, `OnReplay`, `OnAnimations` and
`OnCopy` callbacks also support an inspector controlled entirely by a host.
`OnCopy` receives either Go settings or morph JSON, according to the copy action.
`OnEffectChange` observes appearance changes. With an attachment, timing and
appearance edits are applied directly before these callbacks run. Applications
may use callbacks to request a frame in another window or persist settings.
An `OnReplay` callback can demonstrate an application-specific layout action
when no complete morph pair has been captured.
