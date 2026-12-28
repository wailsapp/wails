# Structural control morphs

`UI.MorphStructure` changes which controls exist. `MorphComponent` applies captured layout and appearance, including registered structural states. Both use the shared rendering, input, caret and accessibility geometry.

Run the Borealis gallery with `--component structural-controls` or open the morph study with `--study=morphs`. The example combines two channel sliders into a master dial and two enable switches into a mixed-state checkbox. Splitting recreates the individual controls from the application's channel model. The title field remains the same editor throughout.

## Describe the destination and correspondence

A `StructuralMorph` supplies an authored `Element` tree with the same root ID and parent. Its `Links` identify source and destination controls. A link may combine several sources or split one source into several destinations. New controls have their normal callbacks and become interactive immediately; removed controls stop receiving events immediately.

```go
next := fluidui.StructuralMorph{
    Tree: fluidui.FlexColumn(
        fluidui.NewDial(fluidui.SliderProps{OnChange: changeMaster}).ID("master"),
    ).ID("channels"),
    Links: []fluidui.MorphLink{{
        From: []string{"left", "right"},
        To:   []string{"master"},
        Transfer: func(source, destination []fluidui.MorphValue) error {
            destination[0].Value = (source[0].Value + source[1].Value) / 2
            return nil
        },
    }},
}
err := app.MorphStructure("channels", next,
    fluidui.Transition{Duration: .32, Easing: fluidui.EaseInOut})
```

Conversion is explicit. The engine does not infer whether a group should average values, preserve a range, or show a mixed value. `Transfer` receives detached scalar values, including text, choice, checked/mixed state and text selection. It may modify destination values, and may return an error to reject the whole operation. It must not change the UI or perform external side effects. Validation runs it too.

A single source preserves its complete transformed screen rectangle. Multiple visible sources use their enclosing screen rectangle, with the first visible source supplying the starting surface and palette. Hidden sources still contribute values but do not produce an animation from an arbitrary screen origin.

## Preserve identity or recreate equivalent state

`Retain: []string{"title"}` keeps an entire existing component alive. Put a same-kind leaf placeholder with that ID in the destination tree. The placeholder supplies its new parent, layout, surface, palette, opacity and transform. Its descendants, controller, callbacks, values, undo history and accessibility identity remain intact. Generated children must move with their public owner; tabs and splitters must move as whole components.

For an equivalent replacement that needs a new identity, use a one-to-one link with `PreserveState: true`. It uses `CaptureComponentState`/`RestoreComponentState`, including registered controller state and undo history. The state protocol requires compatible kinds, descendants and providers. This option cannot be combined with a value conversion. Destination providers must be fresh instances; use `Retain` to keep a live controller.

Focus remains on retained controls. For replacement, focus follows the first applicable correspondence into a focusable destination. Set `StructuralMorph.Focus` when a split needs a particular destination. Focus outside the replaced subtree stays where it was.

## Interruption, validation and motion preferences

A new structural morph starts from the currently displayed geometry, so combine/split can reverse during movement. `UI.ReducedMotion`, zero-duration transitions and snapping apply the new tree immediately. Layout and conversions are validated before committing. An invalid tree, correspondence, state restore or focus target leaves the original tree intact. The normal removal callbacks run once after a successful commit.

The scalar conversion callback does not serialise arbitrary application models or controller closures. Keep those in the application model or use the existing component-state provider protocol.


## Save structural A/B states

Register named factories after mounting the component. The root is a flex container whose identity and callbacks persist while its contents change; wrap any widget or composite in a flex container to give it this scope. Each factory returns a fresh destination tree, retained placeholders and explicit correspondence. Only the root's presentation comes from the factory; its callbacks and controller remain owned by the mounted root.

```go
err := app.RegisterStructuralStates("channels", fluidui.StructuralStates{
    Initial: "individual",
    Build: map[string]func(string) (fluidui.StructuralMorph, error){
        "individual": buildIndividualChannels,
        "master":     buildMasterChannel,
    },
    OnChange: updateCurrentMode,
})
err = app.MorphStructuralState("channels", "master", timing)
```

Builders receive the current state's name and must not change the application model. Validation calls them too. `OnChange` runs after a successful commit, so it can synchronise the application's mode and derived values.

In the morph study, select **Channel controls**, edit its properties, and **Save A**. Click **Combine channels**, edit the master state and **Save B**. **To A**, **To B** and **Preview** now rebuild the corresponding controls and apply the captured properties. Retained input values and undo history stay live. The inspector refreshes its hierarchy after a preview.

`CaptureComponentMorph` records the registered state name alongside appearance. `MorphComponent` validates the factory's complete destination and saved properties before committing them together. `LoadMorphJSON` validates both endpoints without changing the live state. Saved JSON contains names and presentation, not Go callbacks or arbitrary application models. A new application instance must register the same compatible named factories before loading it. Ordinary removal or replacement ends the registration, so an unrelated component cannot inherit an old captured pair.

Verification includes transaction failures, new-application JSON reloads, editor A/B import/preview, whole-component retained state and native retained/full rendering comparisons on Linux, Windows and macOS in both themes at 1× and 2×.
