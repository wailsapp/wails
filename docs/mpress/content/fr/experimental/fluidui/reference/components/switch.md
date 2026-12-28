---
title: "Interrupteur"
description: "Un interrupteur est un réglage activé ou désactivé qui prend effet immédiatement, comme un interrupteur d’éclairage."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="Un interrupteur intitulé Mode avion qui est désactivé, la ligne Le mode avion est désactivé et un deuxième interrupteur intitulé Wi-Fi qui est activé" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="Un interrupteur intitulé Mode avion qui est désactivé, la ligne Le mode avion est désactivé et un deuxième interrupteur intitulé Wi-Fi qui est activé" width="243" height="173">
</figure>

## Exemple

Voici le code qui a généré l’image ci-dessus. Il renvoie un `Element`, que vous pouvez placer partout où l’arborescence d’une fenêtre en accepte un.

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

SwitchProps représente les propriétés d’un Switch, l’interrupteur d’activation ou de désactivation d’un réglage. Il s’agit de CheckboxProps ; Checked, Disabled, Invalid et OnChange ont donc la même signification. Un interrupteur ignore Indeterminate.

Pour consulter cette API dans un terminal, exécutez `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch` avec l’un des noms ci-dessus.
