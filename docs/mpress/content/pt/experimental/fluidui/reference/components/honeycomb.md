---
title: "Honeycomb"
description: "Um honeycomb mostra um valor por bloco em uma grade de hexágonos, coloridos do menor para o maior valor, com uma legenda e uma dica de ferramenta que identifica o bloco ao passar o ponteiro sobre ele. O usuário pode selecionar um bloco com o ponteiro ou com as teclas de seta, e Enter ou Espaço o ativa. Forneça Colors ou um ColorMap; caso contrário, ele usará as cores de gráfico do tema."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="Uma grade com título de blocos hexagonais, um por cidade, cada um mostrando seu número de pedidos e sombreado de roxo-claro a roxo-escuro de acordo com esse número, com uma legenda de 18 a 95 abaixo" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="Uma grade com título de blocos hexagonais, um por cidade, cada um mostrando seu número de pedidos e sombreado de roxo-claro a roxo-escuro de acordo com esse número, com uma legenda de 18 a 95 abaixo" width="737" height="471">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode colocar em qualquer lugar que aceite um deles na árvore de uma janela.

```go
func honeycombExample() fluidui.Element {
	orders := []fluidui.HoneycombTile{
		{Key: "lis", Label: "Lisbon", Value: 42}, {Key: "mad", Label: "Madrid", Value: 77},
		{Key: "par", Label: "Paris", Value: 95}, {Key: "ams", Label: "Amsterdam", Value: 61},
		{Key: "ber", Label: "Berlin", Value: 88}, {Key: "cph", Label: "Copenhagen", Value: 23},
		{Key: "rom", Label: "Rome", Value: 54}, {Key: "vie", Label: "Vienna", Value: 36},
		{Key: "prg", Label: "Prague", Value: 18}, {Key: "war", Label: "Warsaw", Value: 47},
		{Key: "sto", Label: "Stockholm", Value: 29}, {Key: "dub", Label: "Dublin", Value: 66},
	}
	return fluidui.NewHoneycomb(fluidui.HoneycombProps{
		Options: fluidui.HoneycombOptions{
			Title: "Orders by city",
			Tiles: orders,
			// Low to high: a sequential scale reads as more or less, where the
			// theme's chart colours, made for telling series apart, do not.
			Colors: []color.NRGBA{{R: 0x9d, G: 0x93, B: 0xe8, A: 0xff}, {R: 0x3b, G: 0x2a, B: 0xa8, A: 0xff}},
		},
	}).WithWidth(fluidui.Px(520)).WithHeight(fluidui.Px(340))
}
```

## API

### NewHoneycomb

```go
func NewHoneycomb(props HoneycombProps) Element
```

NewHoneycomb desenha os valores como um gráfico de blocos hexagonais, coloridos do menor para o maior valor, com uma legenda, uma dica de ferramenta ao passar o ponteiro e uma seleção que pode ser movida pelo teclado. Ele mantém uma cópia dos blocos.

### HoneycombProps

```go
type HoneycombProps struct {
	Options     HoneycombOptions
	Label       string
	Description string
	OnChange    func(HoneycombSelection)
	OnClear     func()
	OnActivate  func(HoneycombSelection)
}
```

HoneycombProps configura NewHoneycomb. Label e Description identificam o gráfico para tecnologias assistivas; por padrão, Label usa o título. OnChange recebe uma nova seleção; OnClear, uma seleção removida; e OnActivate, Enter ou Espaço no bloco selecionado.

### HoneycombOptions

```go
type HoneycombOptions struct {
	Tiles                               []HoneycombTile
	Title, Description                  string
	HideLegend, HideTooltip, HideValues bool
	Min, Max                            *float64
	Colors                              []color.NRGBA
	ColorMap                            func(value, min, max float64) color.NRGBA
	ValueFormat                         func(float64) string
	Selection                           *HoneycombSelection
	// contains filtered or unexported fields
}
```

HoneycombOptions descreve um gráfico de blocos hexagonais orientado por dados. Os valores são mapeados para cores usando ColorMap quando definido; caso contrário, Colors; e, se nenhum deles estiver definido, a paleta de gráficos do tema. Colors é tratado como um gradiente do menor para o maior valor, com interpolação linear. Min/Max podem, opcionalmente, substituir esse domínio de valores. A paleta padrão do tema é invertida no modo escuro para que os valores maiores permaneçam claros.

Ao passar o ponteiro sobre um bloco, seus detalhes são exibidos; o clique ou a navegação pelo teclado atualiza Selection com um evento Change. Enter/Espaço emite Commit. Se Tiles estiver vazio, um estado vazio explícito será renderizado. Options e os dados não devem ser alterados durante Draw.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile representa um valor em um layout de blocos hexagonais. Key deve ser exclusivo e não vazio; por padrão, Label usa Key. Color e DarkColor podem, opcionalmente, substituir o mapeamento de cores de valores para esse bloco. Um alfa igual a zero significa "usar o mapeamento".

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection identifica um bloco pelo índice no conjunto de dados. Key, Label e Value são atualizados a partir do conjunto de dados, portanto nunca contêm valores obsoletos da aplicação.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection retorna o bloco selecionado do honeycomb com o id especificado, não aquele sob o ponteiro, e false quando nenhum está selecionado.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection seleciona o bloco no índice index do honeycomb com o id especificado e emite Change quando a seleção é diferente. Passe -1 para limpar a seleção.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb` com qualquer um dos nomes acima.
