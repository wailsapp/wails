---
title: "Schalter"
description: "Ein Schalter ist eine Ein-/Aus-Einstellung, die sofort wirksam wird, ähnlich einem Lichtschalter."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="Ein mit „Flugmodus“ beschrifteter, ausgeschalteter Schalter, die Zeile „Flugmodus ist ausgeschaltet“ und ein zweiter, mit „WLAN“ beschrifteter, eingeschalteter Schalter" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="Ein mit „Flugmodus“ beschrifteter, ausgeschalteter Schalter, die Zeile „Flugmodus ist ausgeschaltet“ und ein zweiter, mit „WLAN“ beschrifteter, eingeschalteter Schalter" width="243" height="173">
</figure>

## Beispiel

Dies ist der Code, der die obige Abbildung erzeugt hat. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

```go
func switchExample() fluidui.Element {
	status := fluidui.NewText("Airplane mode is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch(fluidui.SwitchProps{
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Airplane mode is on"
					} else {
						status.Widget.Text = "Airplane mode is off"
					}
				},
			}).ID("airplane"),
			fluidui.NewLabel("Airplane mode").For("airplane")),
		status,
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 10, AlignItems: fluidui.AlignCenter},
			fluidui.NewSwitch(fluidui.SwitchProps{Checked: true}).ID("wifi"),
			fluidui.NewLabel("Wi-Fi").For("wifi")))
}
```

## API

### NewSwitch

```go
func NewSwitch(props SwitchProps) Element
```

### SwitchProps

```go
type SwitchProps = CheckboxProps
```

SwitchProps sind die Props eines Switch, also des Ein-/Aus-Schalters für eine Einstellung. Sie sind CheckboxProps, daher haben Checked, Disabled, Invalid und OnChange dieselbe Bedeutung; Indeterminate wird von einem Switch ignoriert.

Um diese API in einem Terminal anzuzeigen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch` mit einem beliebigen der oben genannten Namen aus.
