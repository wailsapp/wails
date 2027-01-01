---
title: "Desenho personalizado"
description: "Um elemento personalizado desenha a si próprio: NewCustom recebe uma função que desenha com o Renderer no espaço que o layout lhe fornece. Use-o para uma forma que nenhum componente desenha. Ele não tem tamanho próprio, portanto defina um tamanho e obtenha as cores do Theme do Renderer para que acompanhe os temas claro e escuro. O Renderer é público, mas pode mudar."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Três barras com rótulos: Armazenamento, 72% usado; Memória, 35% usada; e Bateria, 90% restante. Cada uma tem uma faixa cinza arredondada preenchida com a cor de destaque até a proporção correspondente" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Três barras com rótulos: Armazenamento, 72% usado; Memória, 35% usada; e Bateria, 90% restante. Cada uma tem uma faixa cinza arredondada preenchida com a cor de destaque até a proporção correspondente" width="459" height="229">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom mantém um callback de desenho personalizado dentro do sistema normal de layout, recorte e opacidade. Os métodos de Renderer usam o backend de renderização selecionado.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom` com qualquer um dos nomes acima.
