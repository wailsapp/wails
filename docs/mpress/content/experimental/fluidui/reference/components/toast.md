---
title: "Toast"
description: "A toast is a brief message that appears in a corner of the window, then goes away on its own. Put a NewToaster in the window, then add toasts to it from your code, with an optional action such as Undo."
slug: "experimental/fluidui/reference/components/toast"
sourcePath: "experimental/fluidui/reference/components/toast.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toast-dark.webp?theme=dark" alt="A window with Save and Fail buttons and, in its bottom right corner, two toast cards: Changes saved with Undo and Dismiss buttons, and a red Could not save" width="554" height="383">
<img src="/assets/fluidui/reference/toast-light.webp?theme=light" alt="A window with Save and Fail buttons and, in its bottom right corner, two toast cards: Changes saved with Undo and Dismiss buttons, and a red Could not save" width="554" height="383">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func toastExample() fluidui.Element {
	var toaster *fluidui.Toaster
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Changes saved", Description: "Your profile was updated.",
				ActionLabel: "Undo", OnAction: func() {}})
		}}).ID("saved"),
		fluidui.NewButton("Fail", fluidui.ButtonProps{Variant: fluidui.Destructive, OnClick: func() {
			_, _ = toaster.Add(fluidui.ToastOptions{Title: "Could not save", Description: "The server did not answer.", Variant: fluidui.Destructive})
		}}).ID("failed"),
		// Put the toaster last in the window's root, so toasts draw above everything else.
		fluidui.NewToaster(fluidui.ToasterOptions{Position: fluidui.ToastBottomRight}).ID("toaster").Into(&toaster))
}
```

## API

### NewToaster

```go
func NewToaster(options ToasterOptions) Element
```

NewToaster shows notifications in a corner of the window. Put it directly in the root, last, so toasts draw above their siblings: it takes no space there. Options.ID is replaced by id. Use Into to reach its \*Toaster, then call Add.

### ToasterOptions

```go
type ToasterOptions struct {
	ID         string
	Position   ToastPosition
	MaxVisible int
}
```

### Toaster

```go
type Toaster struct {
	// contains filtered or unexported fields
}
```

#### Methods

```go
func (t *Toaster) Add(options ToastOptions) (string, error)
```

Add queues a real notification and returns its stable ID. Timeouts pause while hovered or keyboard-focused. Queued entries only age when visible.

```go
func (t *Toaster) Dismiss(id string) error
```

```go
func (t *Toaster) KeepFootClear(height float64)
```

KeepFootClear keeps toasts in a bottom corner this far above the window's foot, for a bar the application has put there. Zero gives the foot back.

```go
func (t *Toaster) Root() *Widget
```

```go
func (t *Toaster) SetArea(area func() Rect)
```

SetArea stacks the toaster's toasts in a corner of the rectangle area returns, in the window's coordinates, instead of the window's. nil, or an empty rectangle, means the whole window.

```go
func (t *Toaster) State() []ToastState
```


### ToastOptions

```go
type ToastOptions struct {
	ID, Title, Description string
	Variant                Variant
	Duration               time.Duration
	Persistent             bool
	ActionLabel            string
	OnAction               func()
	OnDismiss              func()
	// Details is longer text the notification keeps folded under a "Show
	// details" button: a disclosure, so assistive technology hears whether
	// it is open. The button reads "Hide details" while it is.
	Details string
	// Live is how a screen reader announces the toast as it appears: polite
	// by default, assertive for a Destructive toast.
	Live AccessibilityLive
}
```

### ToastPosition

```go
type ToastPosition string
```

```go
const (
	ToastBottomRight ToastPosition = ""
	ToastBottomLeft  ToastPosition = "bottom-left"
	ToastTopRight    ToastPosition = "top-right"
	ToastTopLeft     ToastPosition = "top-left"
)
```

### UI.AddToaster

```go
func (ui *UI) AddToaster(options ToasterOptions) (*Toaster, error)
```

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToaster`, with any name above.
