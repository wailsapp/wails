---
title: "Hold to confirm"
description: "A hold-to-confirm button guards a destructive action: the user has to press and hold it, by pointer or by Enter or Space, until a progress fill completes. Releasing early cancels."
slug: "experimental/fluidui/reference/components/hold-to-confirm"
sourcePath: "experimental/fluidui/reference/components/hold-to-confirm.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hold-to-confirm-dark.webp?theme=dark" alt="A red Delete project button above a line saying Press and hold to delete" width="263" height="137">
<img src="/assets/fluidui/reference/hold-to-confirm-light.webp?theme=light" alt="A red Delete project button above a line saying Press and hold to delete" width="263" height="137">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func holdToConfirmExample() fluidui.Element {
	status := fluidui.NewText("delete-status", "Press and hold to delete", fluidui.TextProps{})
	return fluidui.NewFlex("hold-to-confirm-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewHoldToConfirm("delete", "Delete project", fluidui.HoldToConfirmProps{
			Variant:   fluidui.Destructive,
			Duration:  1500 * time.Millisecond,
			OnConfirm: func() { status.Widget.Text = "Project deleted" },
			OnCancel:  func() { status.Widget.Text = "Released too soon, nothing deleted" },
		}),
		status)
}
```

## API

### NewHoldToConfirm

```go
func NewHoldToConfirm(id, text string, props HoldToConfirmProps) Element
```

NewHoldToConfirm creates a compact button with hold-to-confirm behaviour. The button keeps its visible text as its accessible name and adds instructions for pointer, keyboard and assistive activation.

Generated state is internal; mount Element once and call controller methods on the UI goroutine. Use Into to reach its \*HoldToConfirm.

### HoldToConfirmProps

```go
type HoldToConfirmProps struct {
	Variant     Variant
	Disabled    bool
	Duration    time.Duration
	Description string
	OnConfirm   func()
	OnCancel    func()
}
```

HoldToConfirmProps configures a destructive or high-consequence action that completes only after a sustained press.

Duration defaults to 1.5s. Zero or a negative value selects the default; a positive duration is used exactly as supplied. OnConfirm runs once per hold after the duration has elapsed. OnCancel runs once if the pointer is released or leaves the control, the matching key is released, focus moves away, or the control becomes disabled, hidden or loading before completion.

Description overrides the accessible description. The generated description explains both the hold duration and the cancellation behaviour.

### HoldToConfirm

```go
type HoldToConfirm struct {
	// contains filtered or unexported fields
}
```

HoldToConfirm is a retained action. Element mounts it; Progress and Holding expose live state for applications and tests. Pointer and keyboard presses share the same UI.AnimationTime clock, so both complete at exactly the configured duration.

Pointer: press and hold inside the control; leaving its bounds or releasing early cancels. Keyboard: focus it and hold Enter or Space; releasing the matching key cancels. Focus loss, disabling and hidden ancestors cancel too.

Visible feedback fills the button from left to right while held and shows the elapsed percentage. With UI.ReducedMotion the fill snaps to eighths instead of moving continuously, but the hold duration and completion threshold are unchanged. A short "Cancelled" state follows each cancelled hold. Assistive activation starts the same hold timer rather than bypassing it.

#### Methods

```go
func (h *HoldToConfirm) Holding() bool
```

Holding reports whether a pointer or keyboard hold is currently active.

```go
func (h *HoldToConfirm) Progress() float64
```

Progress returns the current hold fraction in \[0, 1]. It reaches one when the action confirms and returns to zero after release or cancellation.

```go
func (h *HoldToConfirm) Root() *Widget
```

Root returns the retained button widget.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoldToConfirm`, with any name above.
