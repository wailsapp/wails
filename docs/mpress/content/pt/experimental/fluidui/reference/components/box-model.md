---
title: "Modelo de caixa"
description: "Um diagrama do modelo de caixa mostra a margem, a borda, o preenchimento e o tamanho do conteúdo de um elemento como caixas aninhadas, assim como as ferramentas de desenvolvimento de um navegador."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="Caixas aninhadas rotuladas como margem, borda e preenchimento ao redor de uma caixa de conteúdo de 320 por 96" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="Caixas aninhadas rotuladas como margem, borda e preenchimento ao redor de uma caixa de conteúdo de 320 por 96" width="817" height="352">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser inserido em qualquer lugar onde a árvore de uma janela aceite esse valor.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel desenha as caixas aninhadas de margem, borda, preenchimento e conteúdo dos valores de \*, que a aplicação atualiza no próprio local (e depois invalida o host). Quando Hover está definido, passar o ponteiro sobre um anel o informa por meio de OnHover ("margin", "border", "padding", "content" ou "").

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues representa o que um diagrama do modelo de caixa mostra: as bordas usadas — superior, direita, inferior e esquerda — e o tamanho do conteúdo. Present é false para um elemento sem caixa.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel` com qualquer um dos nomes acima.
