---
title: "Panorâmica e zoom"
description: "Uma tela com panorâmica e zoom é uma área ilimitada para widgets comuns. A roda do mouse ou um gesto de pinça aplica zoom em torno do ponteiro, e arrastar o fundo desloca a tela, cujo fundo pontilhado acompanha o movimento."
slug: "experimental/fluidui/reference/components/pan-zoom"
sourcePath: "experimental/fluidui/reference/components/pan-zoom.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pan-zoom-dark.webp?theme=dark" alt="Uma tela pontilhada contendo um cartão intitulado Launch poster, com uma linha de texto orientando o leitor a rolar para aplicar zoom e arrastar o fundo para deslocar a tela" width="798" height="394">
<img src="/assets/fluidui/reference/pan-zoom-light.webp?theme=light" alt="Uma tela pontilhada contendo um cartão intitulado Launch poster, com uma linha de texto orientando o leitor a rolar para aplicar zoom e arrastar o fundo para deslocar a tela" width="798" height="394">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar em que a árvore de uma janela aceite um.

```go
func panZoomExample() fluidui.Element {
	var surface *fluidui.PanZoom
	canvas := fluidui.NewPanZoom(fluidui.PanZoomOptions{
		Viewport: flow.Viewport{X: 40, Y: 30, Zoom: 1},
		MinZoom:  0.25,
		MaxZoom:  4,
	}).Into(&surface).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(260)})
	// The content is an ordinary widget tree; the viewport moves and scales it.
	poster := fluidui.NewCard(fluidui.CardProps{Layout: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(16), Width: fluidui.Px(280)}},
		fluidui.NewTypography("Launch poster", fluidui.TypographyProps{Style: fluidui.Heading4}),
		fluidui.NewText("Scroll to zoom, drag the background to pan.", fluidui.TextProps{})).ID("poster")
	poster.Widget.Transform = surface.ContentTransform()
	surface.SetContent("poster")
	return canvas.WithChildren(poster)
}
```

## API

### NewPanZoom

```go
func NewPanZoom(options PanZoomOptions) Element
```

### PanZoomOptions

```go
type PanZoomOptions struct {
	ID, Parent       string
	Bounds           Rect
	Viewport         flow.Viewport
	MinZoom, MaxZoom float64 // Default to the flow canvas's.
	Background       FlowBackground
	BackgroundGap    float64
	// Paint draws over the background and under the content, in the canvas's bounds.
	Paint func(*Renderer, Rect)
	// OnViewportChange reports every change, a gesture's or a call's.
	OnViewportChange func(flow.Viewport)
}
```

PanZoomOptions configura um PanZoom. Um Viewport com valor zero começa com zoom 1.

### UI.AddPanZoom

```go
func (ui *UI) AddPanZoom(options PanZoomOptions) (*PanZoom, error)
```

### PanZoom

```go
type PanZoom struct {
	// contains filtered or unexported fields
}
```

PanZoom é uma tela ilimitada para widgets comuns, movida e dimensionada por um flow.Viewport. Para conteúdo que consiste em uma árvore de widgets, ele desempenha o mesmo papel que Flow desempenha para seus nós: a roda do mouse ou um gesto de pinça aplica zoom em torno do ponteiro; dois dedos em um trackpad e o arraste de um espaço vazio deslocam a tela; e o fundo acompanha o movimento. Flow e PanZoom compartilham o viewport, o significado da roda, sua curva e o fundo.

Adicione o conteúdo como filho de Root e identifique-o com SetContent. Todos os métodos devem ser executados na goroutine da UI.

#### Métodos

```go
func (p *PanZoom) ContentTransform() *Transform
```

ContentTransform é a transformação que o viewport aplica ao conteúdo para uma árvore que está sendo criada e ainda não foi registrada.

```go
func (p *PanZoom) Fit(bounds flow.Rect, maxZoom, padding float64)
```

Fit centraliza um retângulo da tela, sem ultrapassar maxZoom. padding é a fração da tela que deve permanecer livre em cada lado.

```go
func (p *PanZoom) Root() *Widget
```

```go
func (p *PanZoom) SetBackground(background FlowBackground)
```

SetBackground altera o padrão. FlowBackgroundNone deixa a tela sem padrão de fundo.

```go
func (p *PanZoom) SetContent(id string)
```

SetContent identifica o filho que o viewport move.

```go
func (p *PanZoom) SetContentOrigin(x, y float64)
```

SetContentOrigin identifica o ponto do conteúdo, em seus próprios pixels, que fica no 0,0 da tela, para conteúdo que tenha algo ao redor daquilo em que o viewport está centrado.

```go
func (p *PanZoom) SetGestures(on bool)
```

SetGestures ativa ou desativa a roda e o arraste. Quando estão desativados, o conteúdo usa sua própria roda, e a tela permanece no lugar.

```go
func (p *PanZoom) SetGrab(on bool)
```

SetGrab faz com que pressionar em qualquer ponto da tela a desloque, inclusive sobre seu conteúdo: o comportamento usual ao manter a tecla Espaço pressionada. Se for desativado, encerra um arraste em andamento.

```go
func (p *PanZoom) SetViewport(view flow.Viewport)
```

SetViewport move a tela dentro dos limites de zoom.

```go
func (p *PanZoom) Viewport() flow.Viewport
```

Viewport indica onde a tela está. Um ponto nele é mapeado para as coordenadas próprias do widget por screen = point\*Zoom + (X, Y).

```go
func (p *PanZoom) ZoomAt(x, y, zoom float64)
```

ZoomAt aplica zoom mantendo no mesmo lugar o ponto em x, y nas coordenadas próprias do widget.

```go
func (p *PanZoom) ZoomBy(factor float64)
```

ZoomBy aplica zoom em torno do centro da tela.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPanZoom` com qualquer um dos nomes acima.
