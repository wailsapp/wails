---
title: "Dica de ferramenta"
description: "Uma dica de ferramenta é uma breve orientação exibida ao lado de um controle quando o ponteiro permanece sobre ele ou quando ele recebe o foco do teclado. Qualquer elemento pode ter uma dica com WithTooltip, e WithTooltipOptions define seu lado, alinhamento e largura."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="Um botão Salvar com uma pequena dica abaixo dele, alinhada à sua borda esquerda, com o texto Salvar o documento (Ctrl+S), ao lado de um botão Compartilhar" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="Um botão Salvar com uma pequena dica abaixo dele, alinhada à sua borda esquerda, com o texto Salvar o documento (Ctrl+S), ao lado de um botão Compartilhar" width="313" height="151">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir
em qualquer lugar da árvore de uma janela que aceite esse tipo.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip adiciona uma dica de ferramenta ao widget raiz do elemento.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions configura o posicionamento, o atraso e o comportamento ao passar o ponteiro de WithTooltip.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions controla uma dica de ferramenta anexada. Os valores padrão correspondem aos do Australis: parte superior, centro, deslocamento lateral zero e detecção de colisões com a viewport ativada. A seta de 10px medida é adicionada a SideOffset. Início/fim seguem a direção do texto do acionador. Valores positivos explícitos de largura e altura de TooltipBounds preservam o posicionamento manual.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming configura todas as dicas de ferramenta anexadas em uma interface. O valor padrão de OpenDelay é zero (Australis). NewUI usa um SkipDelay de 300ms: após uma dica de ferramenta ser fechada, passar o ponteiro sobre outro acionador dentro desse intervalo a abre imediatamente. Zero desativa esse comportamento. O foco do teclado sempre abre a dica imediatamente. Durações negativas são tratadas como zero.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip` com qualquer um dos nomes acima.
