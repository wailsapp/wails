---
title: "Cartão ao passar o ponteiro"
description: "Um cartão ao passar o ponteiro exibe uma prévia do destino de um link ou nome quando o ponteiro repousa sobre ele e fecha quando o ponteiro sai. Ele serve para detalhes adicionais que podem ser ignorados."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Uma linha com o texto Publicado por e um link @wails, com um cartão aberto abaixo do link, intitulado A equipe do Wails, e uma breve descrição" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Uma linha com o texto Publicado por e um link @wails, com um cartão aberto abaixo do link, intitulado A equipe do Wails, e uma breve descrição" width="399" height="230">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar na árvore de uma janela que aceite um.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions associa uma prévia não modal a um widget existente. Atrasos nil usam os valores padrão do Radix de 700 ms para abrir e 300 ms para fechar; um ponteiro para zero produz efeito imediato. SideOffset nil equivale a 4 px. Side e Align têm como padrão bottom/center. Bounds.W tem como padrão 256 px, e Bounds.H é derivado do conteúdo. Parent tem como padrão o pai da âncora, preservando a propriedade modal enquanto o próprio cartão escapa do recorte dos ancestrais. Text/Content formam um título e corpo selecionáveis. Widgets filhos arbitrários são compatíveis, mas, assim como no HoverCard do Radix, são excluídos da navegação sequencial pela tecla Tab.

Manual destina-se a um cartão solicitado por uma pessoa: o ponteiro e o foco na âncora não produzem efeito, e o cartão é aberto e fechado por OpenHoverCard e CloseHoverCard. Ele permanece não modal; portanto, um clique fora dele e a tecla Escape ainda o fecham, e o clique continua até o elemento em que ocorreu. AlignOffset move o cartão ao longo da borda da âncora.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard abre imediatamente, sem mover o foco nem interromper um gesto do ponteiro. Use eventos de ponteiro/foco e StepHoverCards para aplicar os atrasos configurados.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard fecha imediatamente. Um ponteiro/foco estacionário não reabre uma prévia fechada; sair da âncora e entrar novamente inicia um novo atraso.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard` com qualquer um dos nomes acima.
