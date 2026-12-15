---
title: "Progress"
description: "A progress bar shows how far along a task is, as a fraction from 0 to 1. Change its Widget.Value as the work advances, or bind it to a number."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="Two progress bars with captions: Uploading photos at 60 percent, partly filled, and Backup complete, filled to the end" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="Two progress bars with captions: Uploading photos at 60 percent, partly filled, and Backup complete, filled to the end" width="560" height="184">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex("progress-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("upload-label", "Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress("upload", 0.6),
		fluidui.NewText("done-label", "Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress("done", 1))
}
```

## API

### NewProgress

```go
func NewProgress(id string, value float64) Element
```

NewProgress shows how far a task has got, as value from 0 (nothing) to 1 (done). Change Widget.Value as the work advances, or bind it with BindNumber.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress`, with any name above.
