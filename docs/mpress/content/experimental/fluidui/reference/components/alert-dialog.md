---
title: "Alert dialog"
description: "An alert dialog asks the user to confirm something that cannot be taken back. It is modal, ignores clicks outside it, and puts the focus on Cancel so Enter never confirms by accident."
slug: "experimental/fluidui/reference/components/alert-dialog"
sourcePath: "experimental/fluidui/reference/components/alert-dialog.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dialog-dark.webp?theme=dark" alt="An open alert dialog asking Delete this project?, with a warning that it cannot be undone and Cancel and Delete buttons, over a dimmed window with a Delete project button" width="840" height="324">
<img src="/assets/fluidui/reference/alert-dialog-light.webp?theme=light" alt="An open alert dialog asking Delete this project?, with a warning that it cannot be undone and Cancel and Delete buttons, over a dimmed window with a Delete project button" width="840" height="324">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func alertDialogExample() fluidui.Element {
	status := fluidui.NewText("delete-status", "Project kept", fluidui.TextProps{})
	return fluidui.NewFlex("alert-dialog-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("delete", "Delete project", fluidui.ButtonProps{Variant: fluidui.Destructive, Trigger: "confirm"}),
		status,
		// Cancel gets the focus first, so Enter never confirms by accident.
		fluidui.NewAlertDialog("confirm", fluidui.AlertDialogProps{
			Title:       "Delete this project?",
			Description: "This removes all 14 files and cannot be undone.",
			Options:     fluidui.AlertDialogOptions{CancelID: "cancel", FooterID: "confirm-footer"},
		},
			fluidui.NewFlex("confirm-footer", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("cancel", "Cancel", fluidui.ButtonProps{Variant: fluidui.Outline, CloseTarget: "confirm"}),
				fluidui.NewButton("confirm-delete", "Delete", fluidui.ButtonProps{Variant: fluidui.Destructive, CloseTarget: "confirm",
					OnClick: func() { status.Widget.Text = "Project deleted" }}))))
}
```

## API

### NewAlertDialog

```go
func NewAlertDialog(id string, props AlertDialogProps, children ...Element) Element
```

NewAlertDialog is a confirmation: a title, a description and buttons. Without a FooterID, a sole row is the footer, as is a last row of buttons, and buttons with no row get one. See AlertDialog.

### AlertDialogProps

```go
type AlertDialogProps struct {
	Title, Description string
	Options            AlertDialogOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### AlertDialogOptions

```go
type AlertDialogOptions struct {
	Small    bool
	CancelID string
	FooterID string
}
```

AlertDialogOptions configures a confirmation modal. CancelID identifies the enabled descendant that receives initial focus, independent of insertion order. Without an available cancel control, the modal itself receives focus. Buttons can use CloseTarget to dismiss. Outside pointer presses never dismiss it. FooterID optionally names a direct FlexKind child; its responsive arrangement matches AlertDialogFooter. Small uses shadcn's compact, centered 320px variant.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay shows a dialog or popover, emits OpenChange, and focuses its first enabled child. Closing restores the previous focus. Dialogs trap keyboard focus.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay dismisses an overlay and any nested overlays/selects without activating a control underneath it.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlertDialog`, with any name above.
