---
title: "Área de rolagem"
description: "Uma área de rolagem fornece ao conteúdo maior que sua caixa uma janela de visualização rolável, com barras de rolagem e suporte à rolagem por roda do mouse, toque e teclado. Ela informa seu deslocamento e pode receber instruções sobre para onde rolar."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="Uma caixa contornada que mostra uma lista de versões a partir de 2.30.0, cortada na parte inferior da caixa e com uma barra de rolagem, acima de uma linha que instrui a rolar a lista" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="Uma caixa contornada que mostra uma lista de versões a partir de 2.30.0, cortada na parte inferior da caixa e com uma barra de rolagem, acima de uma linha que instrui a rolar a lista" width="828" height="345">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea começa com uma janela de visualização de 300x200; use WithBounds/WithFlex para definir seu tamanho. As dimensões do conteúdo podem ser omitidas quando forem definidas pelos elementos filhos retidos.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset é expresso em pixels lógicos do conteúdo.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions configura ScrollAreaKind. Nil seleciona movimento suave e elasticidade automática. Instant também remove a animação de mola/interpolação para reduzir o movimento; o gesto direto de puxar e a retenção explícita para atualização continuam disponíveis.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea` com qualquer um dos nomes acima.
