---
title: "Alternância"
description: "Um botão de alternância permanece pressionado até ser pressionado novamente. Ele é adequado para uma opção de ativar ou desativar, como texto em negrito, e informa cada alteração."
slug: "experimental/fluidui/reference/components/toggle"
sourcePath: "experimental/fluidui/reference/components/toggle.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/toggle-dark.webp?theme=dark" alt="Três botões de alternância contornados em uma linha: Negrito, Itálico (pressionado) e Sublinhado somente com ícone, acima de uma linha que informa que Negrito está desativado" width="368" height="137">
<img src="/assets/fluidui/reference/toggle-light.webp?theme=light" alt="Três botões de alternância contornados em uma linha: Negrito, Itálico (pressionado) e Sublinhado somente com ícone, acima de uma linha que informa que Negrito está desativado" width="368" height="137">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse valor.

```go
func toggleExample() fluidui.Element {
	status := fluidui.NewText("Bold is off", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
			fluidui.NewToggle("Bold", fluidui.ToggleProps{
				Variant: fluidui.Outline,
				Icons:   fluidui.IconSlots{Leading: lucide.Bold},
				OnChange: func(on bool) {
					if on {
						status.Widget.Text = "Bold is on"
					} else {
						status.Widget.Text = "Bold is off"
					}
				},
			}),
			fluidui.NewToggle("Italic", fluidui.ToggleProps{Variant: fluidui.Outline, Pressed: true, Icons: fluidui.IconSlots{Leading: lucide.Italic}}),
			fluidui.NewToggle("Underline", fluidui.ToggleProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Underline}, IconOnly: true})),
		status)
}
```

## API

### NewToggle

```go
func NewToggle(text string, props ToggleProps) Element
```

### ToggleProps

```go
type ToggleProps struct {
	Pressed, Disabled bool
	Variant           Variant
	// Icons place Lucide icons before and/or after the label.
	Icons IconSlots
	// IconOnly shows the icon and not the label, on a square toggle. The label is still
	// its name: the tooltip and what a screen reader says.
	IconOnly bool
	OnChange func(bool)
}
```

### Variant

```go
type Variant string
```

Variant seleciona a aparência de um controle. Seu valor zero equivale a Default.

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

### IconSlots

```go
type IconSlots struct {
	Leading, Trailing lucide.Icon
	Options           IconOptions
	// contains filtered or unexported fields
}
```

IconSlots dispõe ícones Lucide antes e depois do texto de um componente. Essa é a maneira recomendada de inserir um ícone em um componente: os ícones são valores lucide.Icon tipados e verificados durante a compilação do código. Element.Icon(name) faz o mesmo a partir de um nome em formato de string, e NewIcon cria um ícone independente. O componente controla tamanho, espaçamento, cores de estado e opacidade quando desabilitado. Para um controle que exibe somente o ícone, defina IconOnly em ButtonProps ou ToggleProps. Options substitui a cor ou o traço dos ícones, mas não a aparência do rótulo. Ícones tipados exigem o IconBackend da GPU, assim como Renderer.DrawIcon.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewToggle` com qualquer um dos nomes acima.
