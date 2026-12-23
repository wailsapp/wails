---
title: "Direção"
description: "Um contêiner de direção define a direção de leitura de tudo o que está dentro dele. O modo da direita para a esquerda espelha linhas, preenchimento, alinhamento e texto, fazendo com que uma interface em árabe ou hebraico flua a partir da direita."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="Um formulário da direita para a esquerda: à direita, um rótulo em árabe para o nome de usuário; um campo de texto com texto de espaço reservado em árabe; e dois botões, Salvar e Cancelar em árabe, começando na borda direita" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="Um formulário da direita para a esquerda: à direita, um rótulo em árabe para o nome de usuário; um campo de texto com texto de espaço reservado em árabe; e dois botões, Salvar e Cancelar em árabe, começando na borda direita" width="807" height="200">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar em que a árvore de uma janela aceite um.

```go
func directionExample() fluidui.Element {
	return fluidui.NewDirection(fluidui.RightToLeft,
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(8)},
			fluidui.NewText("اسم المستخدم", fluidui.TextProps{}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "اكتب اسمك"}),
			// A row runs from the right, and "start" is the right edge.
			fluidui.NewFlex(fluidui.FlexStyle{Gap: 8},
				fluidui.NewButton("حفظ", fluidui.ButtonProps{}),
				fluidui.NewButton("إلغاء", fluidui.ButtonProps{Variant: fluidui.Outline}))))
}
```

## API

### NewDirection

```go
func NewDirection(direction Direction, children ...Element) Element
```

NewDirection define o fluxo visual herdado e o alinhamento lógico. Ele preserva os widgets e estilos pertencentes ao chamador; os estilos efetivos são derivados durante o layout. Contêineres de direção aninhados substituem a direção do contêiner pai.

### Direction

```go
type Direction string
```

Direction fornece o fluxo visual herdado aos componentes compatíveis. Um valor vazio herda a direção; uma raiz sem substituição usa LeftToRight. Ele também define a direção do texto e espelha os recuos lógicos de flex, o preenchimento, as margens, o fluxo das linhas e o alinhamento. Contêineres de direção aninhados substituem a direção dos seus ancestrais.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection` usando qualquer um dos nomes acima.
