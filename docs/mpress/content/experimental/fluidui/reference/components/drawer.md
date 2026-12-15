---
title: "Drawer"
description: "A drawer is a sheet that rises from the bottom edge and snaps between sizes. The user drags its handle, or uses the arrow keys on it, to make it taller or shorter."
slug: "experimental/fluidui/reference/components/drawer"
sourcePath: "experimental/fluidui/reference/components/drawer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/drawer-dark.webp?theme=dark" alt="An open drawer at the bottom of the window with a drag handle, the title Daily move goal, a description, a slider and a Done button, over a dimmed window, with a small tooltip above the handle" width="840" height="380">
<img src="/assets/fluidui/reference/drawer-light.webp?theme=light" alt="An open drawer at the bottom of the window with a drag handle, the title Daily move goal, a description, a slider and a Done button, over a dimmed window, with a small tooltip above the handle" width="840" height="380">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func drawerExample() fluidui.Element {
	return fluidui.NewFlex("drawer-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("open", "Set daily goal", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "goal"}),
		// A drawer rises from the bottom and snaps to the sizes in SnapPoints; drag its handle or use the arrow keys.
		fluidui.NewDrawer("goal", fluidui.DrawerOptions{
			Title:       "Daily move goal",
			Description: "Set how many calories you want to burn each day.",
			SnapPoints:  []float64{.6, .9},
			Content: []fluidui.Element{
				fluidui.NewSlider("calories", fluidui.SliderProps{Value: 350, Min: 100, Max: 800}),
			},
			Footer: []fluidui.Element{fluidui.NewButton("done", "Done", fluidui.ButtonProps{CloseTarget: "goal"})},
		}))
}
```

## API

### NewDrawer

```go
func NewDrawer(id string, options DrawerOptions) Element
```

NewDrawer is a sheet that snaps between sizes and can be dragged by its grip. Options.ID is replaced by id. Use Into to reach its \*Drawer.

### DrawerOptions

```go
type DrawerOptions struct {
	ID, Parent, Title, Description string
	Side                           SheetSide
	SnapPoints                     []float64
	InitialSnap                    int
	Open                           bool
	Content, Footer                []Element
	AnimationDuration              time.Duration
	OnEvent                        func(Event)
	OnOpenChange                   func(bool)
	OnSnapChange                   func(DrawerSnap)
}
```

DrawerOptions composes a modal Sheet with a keyboard-accessible drag handle, independently scrolling Content, and a fixed Footer. Side defaults to bottom. SnapPoints are increasing fractions of the viewport's relevant axis in (0,1]; omitted points default to 50% and 85%. InitialSnap is a zero-based index. AnimationDuration optionally eases between snaps using UI.Update's clock; zero applies changes immediately. Open/close use the existing modal lifecycle.

### Drawer

```go
type Drawer struct {
	HandleID, ContentID, BodyID, FooterID string
	// contains filtered or unexported fields
}
```

Drawer is a retained Sheet controller. Root can be an ordinary button's Trigger or CloseTarget. Dragging is restricted to HandleID, so scrolling and editing content never start a drawer gesture.

### UI.AddDrawer

```go
func (ui *UI) AddDrawer(options DrawerOptions) (*Drawer, error)
```

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay shows a dialog or popover, emits OpenChange, and focuses its first enabled child. Closing restores the previous focus. Dialogs trap keyboard focus.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDrawer`, with any name above.
