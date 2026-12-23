---
title: "Popover"
description: "Um popover é um pequeno painel que se abre ao lado de um botão e contém uma pequena quantidade de conteúdo interativo, como um formulário curto. Ele não é modal: um clique em outro lugar ou a tecla Escape o fecha."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Um popover aberto abaixo de um botão Dimensões, com o título Dimensões, uma dica em tom discreto e dois campos para largura e altura" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Um popover aberto abaixo de um botão Dimensões, com o título Dimensões, uma dica em tom discreto e dois campos para largura e altura" width="473" height="351">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover é um painel ancorado a Options.AnchorID, aberto por um botão cujo Trigger o identifica. Quando há um Title ou Description, os filhos comuns são empilhados abaixo deles com um espaçamento de 12px; os filhos posicionados com Bounds permanecem em seus lugares, medidos a partir do canto do painel.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions posiciona um pop-up em relação a uma âncora existente. Opções com valor zero mantêm o Bounds manual. Os valores padrão de Side/Align são bottom/center, e SideOffset igual a nil usa 4 pixels lógicos; um ponteiro para zero elimina o espaçamento. Start/end seguem a direção do texto da âncora. O valor padrão de Bounds.W é 288, e a altura automática envolve os filhos com 17px de preenchimento inferior. As dimensões flexíveis podem substituir esses tamanhos. O valor padrão de Parent é o pai da âncora; o posicionamento escapa das áreas de recorte de rolagem dos ancestrais.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay exibe uma caixa de diálogo ou um popover, emite OpenChange e coloca o foco no primeiro filho habilitado. Ao fechar, restaura o foco anterior. As caixas de diálogo retêm o foco do teclado.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay dispensa uma sobreposição e quaisquer sobreposições ou seletores aninhados sem ativar um controle abaixo dela.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover` com qualquer um dos nomes acima.
