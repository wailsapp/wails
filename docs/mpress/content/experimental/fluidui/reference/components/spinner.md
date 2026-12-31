---
title: "Spinner"
description: "A spinner is a turning arc that shows something is working when you cannot say how far along it is. For known progress use a progress bar."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="A small spinner beside the text Syncing your library" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="A small spinner beside the text Syncing your library" width="289" height="84">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

NewSpinner is a turning arc for work whose length is not known. Screen readers are told of it as busy progress named "Loading", in the window's language. Set Accessibility.Label to say what is loading, or give it the AccessibilityPresentation role where something else already says so.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner`, with any name above.
