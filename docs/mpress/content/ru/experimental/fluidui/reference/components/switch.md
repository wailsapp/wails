---
title: "Переключатель"
description: "Переключатель — это параметр, который можно включить или выключить и который применяется сразу же, как выключатель света."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="Выключенный переключатель с подписью «Режим полёта», строка «Режим полёта выключен» и второй, включённый переключатель с подписью «Wi-Fi»" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="Выключенный переключатель с подписью «Режим полёта», строка «Режим полёта выключен» и второй, включённый переключатель с подписью «Wi-Fi»" width="243" height="173">
</figure>

## Пример

Этот код создал изображение выше. Он возвращает `Element`, который можно поместить
в любое место дерева окна, принимающее такой элемент.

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

SwitchProps — это свойства Switch, переключателя параметра между включённым и выключенным состояниями. Они совпадают с CheckboxProps, поэтому Checked, Disabled, Invalid и OnChange имеют те же значения; переключатель игнорирует Indeterminate.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch`, указав любое из приведённых выше имён.
