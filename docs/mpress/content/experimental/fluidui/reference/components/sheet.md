---
title: "Sheet"
description: "A sheet is a panel that slides in from one edge of the window for a secondary task, such as settings, while the page stays behind it. It is modal and closes with Escape, its close button or a click outside."
slug: "experimental/fluidui/reference/components/sheet"
sourcePath: "experimental/fluidui/reference/components/sheet.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/sheet-dark.webp?theme=dark" alt="An open sheet on the right edge titled Settings with a description, a display name input, an Email notifications switch that is on and a Save changes button, over a dimmed window" width="475" height="475">
<img src="/assets/fluidui/reference/sheet-light.webp?theme=light" alt="An open sheet on the right edge titled Settings with a description, a display name input, an Email notifications switch that is on and a Save changes button, over a dimmed window" width="475" height="475">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func sheetExample() fluidui.Element {
	return fluidui.NewFlex("sheet-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Open settings", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "settings"}),
		// The children stack under the title and scroll if they need to; a last
		// row of buttons stays at the foot.
		fluidui.NewSheet("settings", fluidui.SheetProps{
			Title:       "Settings",
			Description: "Change how the app looks and behaves.",
			Options:     fluidui.SheetOptions{Side: fluidui.SheetRight, Extent: 320},
		},
			fluidui.NewInput("display-name", fluidui.InputProps{Placeholder: "Display name"}),
			fluidui.NewFlex("notify-row", fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
				fluidui.NewSwitch("notify", fluidui.SwitchProps{Checked: true}),
				fluidui.NewText("notify-label", "Email notifications", fluidui.TextProps{})),
			fluidui.NewFlex("settings-footer", fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("save", "Save changes", fluidui.ButtonProps{CloseTarget: "settings"}))))
}
```

## API

### NewSheet

```go
func NewSheet(id string, props SheetProps, children ...Element) Element
```

NewSheet is a panel that slides in from an edge of the window. Its ordinary children are stacked under the title and description with a 16px gap, and scroll when they are taller than the room; a last child that is a row of buttons, or the child named by FooterID, is the footer at its foot. Name a scroll area as Options.ContentID to arrange the content yourself, or place children with Bounds to put them exactly.

### SheetProps

```go
type SheetProps struct {
	Title, Description string
	Options            SheetOptions
	Open, HideClose    bool
	OnOpenChange       func(bool)
}
```

### SheetOptions

```go
type SheetOptions struct {
	Side     SheetSide
	Extent   float64
	FooterID string
	// ContentID names a direct ScrollArea child that the sheet gives the room under
	// its header and above its footer. What it holds is laid out across the sheet,
	// and scrolls when it is taller than that room.
	ContentID string
	// StayOpen ignores presses outside the sheet. Escape still closes it.
	StayOpen bool
}
```

SheetOptions controls a viewport-anchored modal panel. The default Side is right. Extent is an optional width (left/right) or height (top/bottom); zero uses shadcn's responsive side width or the horizontal sheet's content height. FooterID optionally names a direct FlexKind child. Its children are arranged vertically with an 8px gap and the footer stays 16px from the sheet's edges. Text and Content provide the title and description; omit them for custom header children. Ordinary child coordinates start inside the single border.

### SheetSide

```go
type SheetSide string
```

SheetSide is the viewport edge to which a sheet attaches.

```go
const (
	SheetRight  SheetSide = "right"
	SheetLeft   SheetSide = "left"
	SheetTop    SheetSide = "top"
	SheetBottom SheetSide = "bottom"
)
```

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

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSheet`, with any name above.
