---
title: "Skeleton"
description: "A skeleton is a soft grey block that holds the place of content still loading, so the page does not jump when the content arrives."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="A grey circle with two grey bars of different lengths beside it, the outline of an avatar with a title and subtitle" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="A grey circle with two grey bars of different lengths beside it, the outline of an avatar with a title and subtitle" width="840" height="134">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex("skeleton-example", fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex("lines", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton("title").WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton("subtitle").WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton(id string) Element
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton`, with any name above.
