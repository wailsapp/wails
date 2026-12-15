---
title: "Switch"
description: "A switch is an on or off setting that takes effect right away, like a light switch."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="A switch labelled Airplane mode that is off, the line Airplane mode is off, and a second switch labelled Wi-Fi that is on" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="A switch labelled Airplane mode that is off, the line Airplane mode is off, and a second switch labelled Wi-Fi that is on" width="243" height="173">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

```go
func switchExample() fluidui.Element {
	status := fluidui.NewText("airplane-status", "Airplane mode is off", fluidui.TextProps{})
	return fluidui.NewFlex("switch-example", fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex("airplane-row", fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch("airplane", fluidui.SwitchProps{
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Airplane mode is on"
					} else {
						status.Widget.Text = "Airplane mode is off"
					}
				},
			}),
			fluidui.NewLabel("airplane-label", "Airplane mode").For("airplane")),
		status,
		fluidui.NewFlex("wifi-row", fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch("wifi", fluidui.SwitchProps{Checked: true}),
			fluidui.NewLabel("wifi-label", "Wi-Fi").For("wifi")))
}
```

## API

### NewSwitch

```go
func NewSwitch(id string, props SwitchProps) Element
```

### SwitchProps

```go
type SwitchProps = CheckboxProps
```

SwitchProps are the props of a Switch, the on/off switch for a setting. They are CheckboxProps, so Checked, Disabled, Invalid and OnChange mean the same; a switch ignores Indeterminate.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`, with any name above.
