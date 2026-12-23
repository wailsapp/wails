---
title: "Grupo de botões"
description: "Um grupo de botões reúne botões relacionados em um único controle segmentado, com separadores opcionais e rótulos de texto entre eles."
slug: "experimental/fluidui/reference/components/button-group"
sourcePath: "experimental/fluidui/reference/components/button-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/button-group-dark.webp?theme=dark" alt="Uma fileira unida de três botões secundários, Lista, Grade e Quadro, com separadores finos; um segundo grupo unido com o rótulo Zoom e dois botões somente com ícones; e uma linha com o texto Escolha um layout" width="322" height="214">
<img src="/assets/fluidui/reference/button-group-light.webp?theme=light" alt="Uma fileira unida de três botões secundários, Lista, Grade e Quadro, com separadores finos; um segundo grupo unido com o rótulo Zoom e dois botões somente com ícones; e uma linha com o texto Escolha um layout" width="322" height="214">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar
em qualquer lugar em que a árvore de uma janela aceite um.

```go
func buttonGroupExample() fluidui.Element {
	status := fluidui.NewText("Choose a layout", fluidui.TextProps{})
	pick := func(name string) func() { return func() { status.Widget.Text = name + " layout" } }
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, AlignItems: fluidui.AlignStart},
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButton("List", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("List")}),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Grid", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Grid")}).ID("grid"),
			fluidui.NewButtonGroupSeparator(fluidui.ButtonGroupSeparatorOptions{}),
			fluidui.NewButton("Board", fluidui.ButtonProps{Variant: fluidui.Secondary, OnClick: pick("Board")})),
		// A group can also hold plain text, and stack its buttons.
		fluidui.NewButtonGroup(fluidui.ButtonGroupOptions{},
			fluidui.NewButtonGroupText("Zoom"),
			fluidui.NewButton("Zoom out", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Minus}, IconOnly: true}),
			fluidui.NewButton("Zoom in", fluidui.ButtonProps{Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Plus}, IconOnly: true})).ID("zoom"),
		status)
}
```

## API

### NewButtonGroup

```go
func NewButtonGroup(options ButtonGroupOptions, children ...Element) Element
```

NewButtonGroup reúne botões relacionados em um único controle: os filhos compartilham suas bordas, e somente os cantos externos do grupo são arredondados. Cada botão continua sendo um ponto de parada da tecla Tab independente, com seus próprios eventos. Os filhos podem ser botões, controles de alternância, rótulos NewButtonGroupText e separadores NewButtonGroupSeparator; um grupo aninhado mantém suas próprias junções. Vertical os empilha.

### ButtonGroupOptions

```go
type ButtonGroupOptions struct {
	Vertical bool
}
```

ButtonGroupOptions une os cantos e as bordas dos filhos diretos. Grupos aninhados são separados por oito pixels e mantêm seus próprios filhos unidos. Os botões continuam sendo pontos de parada da tecla Tab individuais, com eventos comuns de clique e teclado.

### NewButtonGroupSeparator

```go
func NewButtonGroupSeparator(options ButtonGroupSeparatorOptions) Element
```

NewButtonGroupSeparator é uma linha fina entre os botões de um grupo, destinada a botões cuja variante não tem uma borda própria para separá-los.

### ButtonGroupSeparatorOptions

```go
type ButtonGroupSeparatorOptions struct {
	Horizontal bool
}
```

Por padrão, ButtonGroupSeparatorOptions usa um separador vertical, independentemente da orientação do grupo. Defina Horizontal para usar um separador em um grupo vertical.

### NewButtonGroupText

```go
func NewButtonGroupText(text string) Element
```

NewButtonGroupText é um rótulo dentro de um grupo de botões, como uma unidade ou uma legenda para os botões ao lado dele.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewButtonGroup` com qualquer um dos nomes acima.
