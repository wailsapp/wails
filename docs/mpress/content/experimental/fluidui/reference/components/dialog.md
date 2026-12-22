---
title: "Dialog"
description: "A dialog is a window over the application that holds the focus until it is closed. A button opens it by naming it as its Trigger, and Escape, the close button or a button naming it as its CloseTarget closes it. A press outside it closes it too, unless StayOpen is set."
slug: "experimental/fluidui/reference/components/dialog"
sourcePath: "experimental/fluidui/reference/components/dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/dialog-dark.webp?theme=dark" alt="An open dialog titled Edit profile, with a description, a text input and a Done button, over a dimmed window with the Open dialog button that opened it" width="840" height="319">
<img src="/assets/fluidui/reference/dialog-light.webp?theme=light" alt="An open dialog titled Edit profile, with a description, a text input and a Done button, over a dimmed window with the Open dialog button that opened it" width="840" height="319">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func dialogExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Open dialog", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dialog"}).ID("open"),
		fluidui.NewDialog(fluidui.DialogProps{
			Title:       "Edit profile",
			Description: "Make changes to your profile, then choose Done.",
			Options:     fluidui.DialogOptions{ContentID: "dialog-body"},
		},
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(280)},
				fluidui.NewInput(fluidui.InputProps{Placeholder: "Your name"}).ID("name"),
				fluidui.NewButton("Done", fluidui.ButtonProps{CloseTarget: "dialog"})).ID("dialog-body")).ID("dialog"))
}
```

## API

### NewDialog

```go
func NewDialog(props DialogProps, children ...Element) Element
```

NewDialog centres on the viewport. Its ordinary children form a vertical content stack with a 16px gap. ContentID selects a custom content container; FooterID keeps a named footer outside that stack, and without one a last child that is a row of buttons is the footer. ManualPosition uses children and Bounds as supplied.

The dialog is as tall as its title, content and footer, up to the window less a 16px margin. Past that the content scrolls, inside a scroll area ID::scroll that becomes Options.ContentID, and the title and footer stay put. A Height on the dialog sets its height instead.

### DialogProps

```go
type DialogProps struct {
	Title, Description string
	Options            DialogOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### DialogOptions

```go
type DialogOptions struct {
	ContentID      string
	FooterID       string
	ManualPosition bool
	// StayOpen ignores presses outside the dialog. Escape still closes it.
	StayOpen bool
}
```

DialogOptions uses shadcn's centred, viewport-relative placement. The default width is capped at 512px from the 640px breakpoint and leaves 16px side margins below it. Height encloses the header, children and optional FooterID flex child. ContentID optionally names a direct flex or scroll-area child; it fills the space between the header and footer with 24px side padding and 16px gaps. A scroll area with no Height of its own takes the height of what it holds, and the dialog grows with it up to the window less 16px margins; past that the scroll area scrolls and the header and footer stay put. A dialog's Height, MinHeight, MaxHeight or Bounds height sets its height instead. While it is open a change in its content's height eases it to its new size about its centre. Child coordinates start inside the border, as with sheets and alert dialogs. ManualPosition retains the supplied Bounds and ancestor-relative coordinates.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay shows a dialog or popover, emits OpenChange, and focuses its first enabled child. Closing restores the previous focus. Dialogs trap keyboard focus.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDialog`, with any name above.
