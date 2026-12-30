---
title: "Carrossel"
description: "Um carrossel é uma fileira de slides que rola lateralmente ao arrastar, usar as teclas de seta ou seus botões. Ele pode ser exibido em loop, funcionar na vertical ou mostrar vários slides de uma vez."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="Um cartão intitulado Montanhas, Foto 1 de 4, em um carrossel, com um botão redondo de seta para voltar e outro para avançar, um de cada lado" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="Um cartão intitulado Montanhas, Foto 1 de 4, em um carrossel, com um botão redondo de seta para voltar e outro para avançar, um de cada lado" width="830" height="280">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar
em qualquer lugar da árvore de uma janela que aceite esse elemento.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions configura os filhos diretos de um carrossel como slides mantidos. Bounds descreve a área de exibição recortada dos slides. Os botões de navegação padrão de 32 px ficam 16 px fora dela; reserve 48 px em cada lado no layout ao redor. Gap usa 16 pixels lógicos por padrão. FlexStyle.Basis de um slide controla o tamanho de seu espaço, incluindo o intervalo; auto preenche a área de exibição. Percent(50) comporta dois slides. Index é uma posição de encaixe baseada em zero; as extremidades contidas podem combinar vários slides. Os slides mantêm o estado de seus widgets quando a navegação ou o redimensionamento os move. O arraste com o mouse usa uma mola, com estabilização baseada na velocidade. Os botões de navegação, as teclas e ScrollCarouselTo usam animação, exceto quando ReducedMotion está definido localmente ou em UI. Com movimento reduzido, o carrossel acompanha os movimentos do ponteiro e se estabiliza imediatamente. Não há reprodução automática.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState descreve o índice de encaixe atual, a quantidade de posições de encaixe e a disponibilidade de navegação. Count pode ser menor que o número de slides quando vários cabem na área de exibição. Os eventos Change do carrossel incluem esse valor após a mudança do slide selecionado.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign controla a posição de um slide em seu ponto de encaixe. Em ambas as extremidades, carrosséis sem loop mantêm o conteúdo dentro dos limites para que não haja uma margem vazia no final.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel` com qualquer um dos nomes acima.
