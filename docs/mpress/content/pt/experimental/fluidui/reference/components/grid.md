---
title: "Grade"
description: "Uma grade posiciona seus elementos filhos em linhas e colunas alinhadas, com faixas de tamanho fixo, fracionário ou definido pelo conteúdo. Um elemento filho pode começar em uma determinada célula e ocupar várias colunas ou linhas."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="Três cartões iguais em uma linha — Visitantes, Pedidos e Receita —, cada um com um número grande, e um quarto cartão, Resumo, com uma linha de texto, ocupando toda a largura abaixo deles" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="Três cartões iguais em uma linha — Visitantes, Pedidos e Receita —, cada um com um número grande, e um quarto cartão, Resumo, com uma linha de texto, ocupando toda a largura abaixo deles" width="828" height="387">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar da árvore de uma janela que aceite esse tipo de valor.

```go
func gridExample() fluidui.Element {
	card := func(id, title, value string) fluidui.Element {
		return fluidui.NewCard(fluidui.CardProps{Title: title}, fluidui.NewText(value, fluidui.TextProps{Size: 22, Weight: 600}).ID(id+"-value")).ID(id)
	}
	return fluidui.NewGrid(fluidui.GridStyle{
		// Three equal columns.
		Columns: []fluidui.GridTrack{fluidui.FractionTrack(1), fluidui.FractionTrack(1), fluidui.FractionTrack(1)},
	},
		card("visitors", "Visitors", "12,480"),
		card("orders", "Orders", "342"),
		card("revenue", "Revenue", "$9,120"),
		// This card starts in column one and runs to the end of the row.
		fluidui.NewCard(fluidui.CardProps{Title: "Summary"},
			fluidui.NewText("Traffic is up 8% on last week.", fluidui.TextProps{})).
			InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1})).
		WithFlex(fluidui.FlexStyle{Gap: 12})
}
```

## API

### NewGrid

```go
func NewGrid(style GridStyle, children ...Element) Element
```

### GridStyle

```go
type GridStyle struct {
	Columns, Rows       []GridTrack
	AutoColumn, AutoRow GridTrack
	JustifyItems        FlexAlign
	Dense               bool
}
```

GridStyle especifica as faixas explícitas e as faixas criadas pelo posicionamento automático. Se Columns estiver vazio, a grade começará com uma coluna. As linhas não especificadas são dimensionadas de acordo com seu conteúdo. JustifyItems alinha os elementos filhos horizontalmente; Flex.AlignItems os alinha verticalmente. Dense preenche os espaços vazios anteriores; o padrão preserva a ordem de leitura progressiva.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack descreve uma faixa fixa, dimensionada pelo conteúdo ou fracionária. Min é um limite inferior em pixels lógicos. O valor zero dimensiona a faixa de acordo com o conteúdo.

### FixedTrack

```go
func FixedTrack(pixels float64) GridTrack
```

### FractionTrack

```go
func FractionTrack(weight float64) GridTrack
```

### ContentTrack

```go
func ContentTrack() GridTrack
```

### MinTrack

```go
func MinTrack(minimum float64, track GridTrack) GridTrack
```

### GridCell

```go
type GridCell struct {
	Column, Row, ColumnSpan, RowSpan int
	JustifySelf                      FlexAlign
}
```

GridCell usa posições iniciais indexadas a partir de um; zero indica posicionamento automático. Uma extensão igual a zero corresponde a uma faixa, e -1 estende até o final do eixo explícito.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid` com qualquer um dos nomes acima.
