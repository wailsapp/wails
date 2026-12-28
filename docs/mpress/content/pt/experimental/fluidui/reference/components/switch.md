---
title: "Interruptor"
description: "Um interruptor é uma configuração de ligado ou desligado que entra em vigor imediatamente, como um interruptor de luz."
slug: "experimental/fluidui/reference/components/switch"
sourcePath: "experimental/fluidui/reference/components/switch.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/switch-dark.webp?theme=dark" alt="Um interruptor com o rótulo Modo avião que está desligado, a linha O modo avião está desligado e um segundo interruptor com o rótulo Wi-Fi que está ligado" width="243" height="173">
<img src="/assets/fluidui/reference/switch-light.webp?theme=light" alt="Um interruptor com o rótulo Modo avião que está desligado, a linha O modo avião está desligado e um segundo interruptor com o rótulo Wi-Fi que está ligado" width="243" height="173">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar da árvore de uma janela que aceite esse valor.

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

SwitchProps são as propriedades de um Switch, o interruptor de uma configuração. Elas são CheckboxProps, portanto Checked, Disabled, Invalid e OnChange têm o mesmo significado; um interruptor ignora Indeterminate.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSwitch` com qualquer um dos nomes acima.
