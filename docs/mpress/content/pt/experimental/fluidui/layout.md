---
title: "Layout"
description: "Organize uma janela FluidUI: linhas e colunas, espaçamento, dimensionamento, quebra de linha, grades, rolagem e telas estreitas."
slug: "experimental/fluidui/layout"
sourcePath: "experimental/fluidui/layout.md"
---

O layout no FluidUI usa flexbox, como no CSS, mas sem folha de estilos. Você coloca os elementos em linhas e colunas e chama métodos neles para definir o espaçamento e o tamanho. Se ainda não criou uma janela, comece pelo [Início rápido](/experimental/fluidui/first-app/).

## Linhas e colunas

`fluidui.FlexRow` organiza seus filhos da esquerda para a direita, e `fluidui.FlexColumn`, de cima para baixo. Ambos aceitam qualquer quantidade de elementos, inclusive outras linhas e colunas:

```go
fluidui.FlexColumn(
	fluidui.Text("Delete this file?"),
	fluidui.FlexRow(
		fluidui.Button("Cancel").Variant(fluidui.Outline),
		fluidui.Button("Delete").Variant(fluidui.Destructive),
	).Gap(8),
).Gap(12).Padding(24)
```

O elemento mais externo preenche a janela, a menos que você defina uma largura ou altura própria para ele.

@image{light="/assets/fluidui/guides/layout-rows-columns-light.webp" dark="/assets/fluidui/guides/layout-rows-columns-dark.webp" alt="À esquerda, um FlexRow com as caixas 1, 2 e 3 lado a lado; à direita, um FlexColumn com as mesmas caixas empilhadas"}

## Espaçamento e preenchimento

`Gap` é o espaço entre os filhos. `Padding` é o espaço dentro das bordas de um elemento, e `Margin`, o espaço fora delas. Os tamanhos são expressos em pixels lógicos, portanto têm a mesma aparência em uma tela de alta densidade.

`Padding` e `Margin` aceitam um valor para todos os lados; dois valores, primeiro para as partes superior e inferior e depois para as partes esquerda e direita; ou quatro valores para as partes superior, direita, inferior e esquerda. Qualquer outra quantidade de valores é ignorada. `GapXY(row, column)` define espaçamentos diferentes para linhas e colunas.

@image{light="/assets/fluidui/guides/layout-gap-padding-light.webp" dark="/assets/fluidui/guides/layout-gap-padding-dark.webp" alt="Uma linha de três caixas dentro de um contêiner sombreado: a faixa de 24 pixels ao redor delas está marcada como Padding(24), e os espaços de 12 pixels entre elas, como Gap(12)"}

## Encadeamento de métodos e FlexStyle

Os guias encadeiam métodos. As páginas de [componentes](/experimental/fluidui/reference/components/) geralmente usam `fluidui.NewFlex` com um `fluidui.FlexStyle`. As duas formas produzem o mesmo resultado:

```go
fluidui.FlexColumn(title).Gap(12).Padding(24).Align(fluidui.AlignCenter)

fluidui.NewFlex(fluidui.FlexStyle{
	Direction:  fluidui.Column,
	Gap:        12,
	Padding:    fluidui.AllEdges(24),
	AlignItems: fluidui.AlignCenter,
}, title)
```

| Método | Campo de `FlexStyle` |
| --- | --- |
| `FlexRow`, `FlexColumn` | `Direction: fluidui.Row` ou `fluidui.Column` |
| `Gap(12)` | `Gap: 12` |
| `Padding(24)` | `Padding: fluidui.AllEdges(24)` |
| `Align(a)` | `AlignItems: a` |
| `AlignSelf(a)` | `AlignSelf: a` |
| `Justify(j)` | `Justify: j` |
| `Wrap()` | `Wrap: fluidui.Wrap` |
| `Grow(1)` | `Grow: 1` |
| `NoShrink()` | `NoShrink: true` |
| `Basis(l)`, `Width(l)`, `Height(l)` | `Basis: l`, `Width: l`, `Height: l` |

Um `FlexStyle` deixado vazio é uma linha. `WithFlex(style)` substitui todo o estilo de layout de um elemento, portanto os campos omitidos são redefinidos. Para alterar apenas uma propriedade, use o método correspondente.

## Dimensionamento

Um elemento tem o tamanho exigido por seu conteúdo, a menos que você especifique o contrário. Um tamanho é um `fluidui.Length`:

- `fluidui.Px(280)` é uma quantidade fixa de pixels lógicos.
- `fluidui.Percent(50)` corresponde à metade do elemento pai. Escreva `50`, não `0.5`.
- `fluidui.TextPx(32)` é semelhante a `Px`, mas aumenta de acordo com o tamanho de texto do sistema. Use-o para definir a altura de um controle que contém texto.

Passe um deles para `Width`, `Height`, `MinWidth`, `MaxWidth`, `MinHeight` ou `MaxHeight`. Também há atalhos:

| Método | Função |
| --- | --- |
| `Size(48, 48)` | Define a largura e a altura em pixels |
| `Fluid()` | Largura de 100% |
| `Fill()` | Largura e altura de 100% |

@image{light="/assets/fluidui/guides/layout-sizing-light.webp" dark="/assets/fluidui/guides/layout-sizing-dark.webp" alt="Quatro barras no mesmo contêiner: uma com apenas a largura do rótulo, uma com 280 pixels de largura, uma com metade da largura do contêiner e uma que o preenche com Fluid()"}

## Expansão e redução

Em uma linha ou coluna, `Grow` distribui o espaço restante. Um elemento com `Grow(2)` recebe o dobro desse espaço em relação a um elemento com `Grow(1)`. `Basis` é o tamanho inicial de um elemento ao longo da linha ou coluna antes da distribuição do espaço.

Para criar colunas com a mesma largura, independentemente do conteúdo, faça cada uma começar sem tamanho:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("One")).Grow(1).Basis(fluidui.Px(0)),
	fluidui.Card(fluidui.Text("A much longer second card")).Grow(1).Basis(fluidui.Px(0)),
).Gap(12)
```

Quando não há espaço suficiente, os elementos encolhem. Eles podem encolher até desaparecer; portanto, defina `MinWidth` ou `MinHeight` quando isso for importante, ou chame `NoShrink` para manter um elemento em seu tamanho:

```go
fluidui.FlexRow(
	fluidui.Card(fluidui.Text("Fixed")).Width(fluidui.Px(120)).NoShrink(),
	fluidui.Card(fluidui.Text("The rest")).Grow(1),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grow-light.webp" dark="/assets/fluidui/guides/layout-grow-dark.webp" alt="Três linhas: duas caixas que crescem igualmente a partir de uma base zero; uma caixa ao lado de outra que cresce duas vezes mais rápido e acaba ficando mais larga; e uma caixa fixa de 120 pixels que não encolhe, ao lado de outra que cresce para ocupar o espaço restante"}

## Alinhamento

`Justify` posiciona os filhos ao longo da linha ou coluna. `Align` os posiciona no eixo transversal. Ambos são definidos no elemento pai.

- `Justify`: `JustifyStart`, `JustifyCenter`, `JustifyEnd`, `SpaceBetween`, `SpaceAround` e `SpaceEvenly`.
- `Align`: `AlignStretch`, `AlignStart`, `AlignCenter`, `AlignEnd` e `AlignBaseline`. Se você não definir nenhum, os filhos se estenderão pelo eixo transversal.

Cada nome está no pacote `fluidui`, como em `fluidui.SpaceBetween`. `AlignSelf` permite que um filho seja diferente dos demais, e `Center()` centraliza os filhos nos dois eixos.

@image{light="/assets/fluidui/guides/layout-justify-light.webp" dark="/assets/fluidui/guides/layout-justify-dark.webp" alt="Seis linhas de três caixas, distribuídas ao longo da linha por JustifyStart, JustifyCenter, JustifyEnd, SpaceBetween, SpaceAround e SpaceEvenly"}

@image{light="/assets/fluidui/guides/layout-align-light.webp" dark="/assets/fluidui/guides/layout-align-dark.webp" alt="Quatro linhas com três caixas de alturas diferentes, posicionadas transversalmente à linha por AlignStretch, em que preenchem a altura da linha, AlignStart, AlignCenter e AlignEnd"}

## Quebra de linha

`Wrap()` permite que uma linha continue em uma nova linha quando seus filhos não couberem. Atribua a cada filho um `Basis`, que representa a largura desejada, e `Grow(1)` para preencher sua linha.

@image{light="/assets/fluidui/guides/layout-wrap-light.webp" dark="/assets/fluidui/guides/layout-wrap-dark.webp" alt="Sete caixas em uma linha com Wrap(): quatro cabem na primeira linha e três seguem para a segunda, com as caixas de cada linha crescendo para preenchê-la"}

## Grades

Para criar linhas e colunas alinhadas entre si, use `fluidui.NewGrid`. Você especifica a largura de cada coluna, e os filhos preenchem as células em ordem:

```go
fluidui.NewGrid(fluidui.GridStyle{
	Columns: []fluidui.GridTrack{fluidui.FixedTrack(120), fluidui.FractionTrack(1)},
},
	fluidui.Text("Name"),
	fluidui.Input().Fluid(),
	fluidui.Text("Email"),
	fluidui.Input().Fluid(),
	fluidui.Button("Save").InGrid(fluidui.GridCell{Column: 1, ColumnSpan: -1}),
).Gap(12)
```

@image{light="/assets/fluidui/guides/layout-grid-light.webp" dark="/assets/fluidui/guides/layout-grid-dark.webp" alt="Um formulário representado pelo exemplo de grade: os rótulos Nome e E-mail em uma coluna de 120 pixels ao lado de campos de entrada que preenchem o espaço restante e, abaixo, um botão Salvar que abrange as duas colunas"}

`FixedTrack` é uma largura em pixels, `FractionTrack` é uma proporção do espaço restante e
`ContentTrack` tem a largura do seu conteúdo. `InGrid` posiciona um filho. A contagem das colunas começa em um, e
um `ColumnSpan` de `-1` se estende até a última coluna.

## Rolagem

Uma janela não rola por conta própria. Coloque o conteúdo que talvez não caiba em um `fluidui.ScrollArea`:

```go
fluidui.ScrollArea(
	fluidui.FlexColumn(rows...).Gap(8).Fluid(),
).Fill()
```

- Uma área de rolagem começa com 300 por 200. Defina seu tamanho com `Fill`, `Size` ou `Height`.
- Coloque uma linha ou coluna dentro dela e adicione todo o restante a esse elemento.
- O conteúdo tem apenas a largura solicitada por ele; portanto, adicione `Fluid()` para preencher a área.

Para uma lista longa de registros, use `fluidui.List`. Ele rola por conta própria e cria somente as linhas visíveis: consulte o [aplicativo de notas](/experimental/fluidui/notes-app/).

## Janelas estreitas e celulares

O mesmo layout é executado em um computador e em um celular, portanto permita que ele quebre as linhas. Este programa tem uma barra lateral ao lado de alguns cartões. Em uma janela larga, os dois ficam lado a lado. Quando não há espaço para ambos, o conteúdo é movido para baixo da barra lateral:

<!-- compile: layout -->
```go
package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"
)

// bookCard is one book in the list.
func bookCard(title, author string) fluidui.Element {
	return fluidui.Card(
		fluidui.Text(title).Weight(600),
		fluidui.Text(author).FontSize(12).Muted(),
	).Gap(4).Padding(16).Basis(fluidui.Px(180)).Grow(1)
}

func library() fluidui.Element {
	sidebar := fluidui.FlexColumn(
		fluidui.Text("Library").FontSize(20).Weight(700),
		fluidui.Button("All books").Variant(fluidui.Secondary),
		fluidui.Button("Reading now").Variant(fluidui.Ghost),
		fluidui.Button("Finished").Variant(fluidui.Ghost),
	).Gap(8).Padding(16).Basis(fluidui.Px(200)).Grow(1).
		Background(fluidui.Solid(fluidui.ColorMuted))

	content := fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.Text("All books").FontSize(24).Weight(600),
			fluidui.Button("Add book"),
		).Justify(fluidui.SpaceBetween).Align(fluidui.AlignCenter).Gap(12),
		fluidui.FlexRow(
			bookCard("Middlemarch", "George Eliot"),
			bookCard("Kindred", "Octavia E. Butler"),
			bookCard("Stoner", "John Williams"),
			bookCard("Beloved", "Toni Morrison"),
			bookCard("Orlando", "Virginia Woolf"),
		).Wrap().Gap(12),
	).Gap(16).Padding(24).Basis(fluidui.Px(400)).Grow(4)

	return fluidui.ScrollArea(
		fluidui.FlexRow(sidebar, content).Wrap().Fluid().MinHeight(fluidui.Percent(100)),
	).Fill()
}

func main() {
	app := application.New(application.Options{
		Name: "Library",
		Mac:  application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Library", Width: 900, Height: 560,
		Content: window.Content(library),
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
```

- A barra lateral solicita 200 pixels, e o conteúdo, 400. Quando a janela tem menos de 600, `Wrap` os coloca em duas linhas. Em seguida, `Grow` estende cada um por toda a largura da janela.
- Em uma janela larga, o conteúdo cresce quatro vezes mais que a barra lateral.
- Os cartões quebram da mesma forma, ficando três, dois ou um por linha.
- `MinHeight(fluidui.Percent(100))` faz com que a página tenha pelo menos a altura da janela.

Para ver o layout estreito sem redimensionar uma janela, tire uma imagem dele:

```sh
wails3 shot --width 390 --height 800
```

[Celulares e tablets](/experimental/fluidui/mobile/) explica como executá-lo em um dispositivo.

Próximo: [Estado e vinculação](/experimental/fluidui/state/).
