---
title: "Gráfico"
description: "Um gráfico representa números como linhas, áreas, barras, gráficos de pizza, rosca e radiais ou um mapa de árvore. Ele tem eixos, legenda e dicas de ferramenta, e o usuário pode selecionar um valor com o ponteiro ou o teclado."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="Um gráfico de barras das visitas mensais ao longo de seis meses, com uma barra azul de Web e uma segunda barra de Mobile para cada mês, uma legenda e uma linha abaixo dela" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="Um gráfico de barras das visitas mensais ao longo de seis meses, com uma barra azul de Web e uma segunda barra de Mobile para cada mês, uma legenda e uma linha abaixo dela" width="800" height="459">
</figure>

## Exemplo

Este é o código que desenhou a imagem acima. Ele retorna um `Element`, que pode ser colocado
em qualquer lugar da árvore de uma janela que aceite um.

```go
func chartExample() fluidui.Element {
	status := fluidui.NewText("Choose a point or bar", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewChart(fluidui.ChartProps{
			Options: fluidui.ChartOptions{
				Type:   fluidui.ChartBar,
				Title:  "Visits per month",
				Labels: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"},
				Series: []fluidui.ChartSeries{
					{Key: "web", Label: "Web", Values: []float64{186, 305, 237, 173, 209, 314}},
					{Key: "mobile", Label: "Mobile", Values: []float64{80, 200, 120, 190, 130, 140}},
				},
			},
			OnChange: func(s fluidui.ChartSelection) {
				status.Widget.Text = fmt.Sprintf("%s, %s: %.0f", s.Label, s.SeriesKey, s.Value)
			},
		}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewChart

```go
func NewChart(props ChartProps) Element
```

NewChart mantém uma cópia do conjunto de dados e renderiza geometria de gráfico nativa na GPU.

### ChartProps

```go
type ChartProps struct {
	Options  ChartOptions
	OnChange func(ChartSelection)
	OnClear  func()
}
```

### ChartOptions

```go
type ChartOptions struct {
	Type   ChartType
	Labels []string
	Series []ChartSeries
	// Nodes is the hierarchy rendered by ChartTreemap. A branch is sized by the
	// sum of its positive children, or by its own Value when that is larger.
	// Nonpositive leaves are omitted; negative values are rejected. Colors
	// optionally supplies the top-level palette.
	Nodes                             []ChartNode
	Title, Description                string
	HideAxes, HideLegend, HideTooltip bool
	Min, Max                          *float64
	Colors                            []color.NRGBA
	ValueFormat                       func(float64) string
	Selection                         *ChartSelection

}
```

ChartOptions descreve dados categóricos. Gráficos de linhas, áreas e barras agrupadas aceitam várias séries. Gráficos de pizza, rosca e radiais aceitam uma série não negativa; Colors fornece opcionalmente uma cor por categoria. Um gráfico radial mostra cada valor como um arco de progresso concêntrico em relação a Max (ou ao maior valor). Gráficos de mapa de árvore usam Nodes em vez de Labels e Series, organizando valores hierárquicos em retângulos aninhados.

Os domínios cartesianos incluem zero, a menos que Min/Max substituam os limites. Eixos, legendas e dicas de ferramenta ficam visíveis por padrão. A seleção é atualizada por clique ou navegação pelo teclado; o estado de foco do ponteiro é temporário. Change recebe ChartSelection ou nil quando Escape limpa a seleção. As opções e os dados não devem ser alterados durante Draw.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries associa um valor a cada entrada de ChartOptions.Labels. Quando a cor é omitida, usa-se a paleta do tema; DarkColor substitui Color opcionalmente no modo escuro.

### ChartType

```go
type ChartType string
```

ChartType seleciona uma geometria de gráfico nativa. O valor zero corresponde a um gráfico de linhas.

```go
const (
	ChartLine    ChartType = "line"
	ChartArea    ChartType = "area"
	ChartBar     ChartType = "bar"
	ChartPie     ChartType = "pie"
	ChartDonut   ChartType = "donut"
	ChartRadial  ChartType = "radial"
	ChartTreemap ChartType = "treemap"
)
```

### ChartNode

```go
type ChartNode struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
	Children         []ChartNode
}
```

ChartNode é um retângulo em uma hierarquia ChartTreemap. Key não pode estar vazio e deve ser único em toda a árvore; por padrão, Label usa Key. Uma folha com Value não positivo e seu retângulo são omitidos. O tamanho de um ramo é definido pela soma de seus filhos ou pelo próprio Value quando este é maior, deixando a diferença como espaço sem rótulo. Color e DarkColor dão cor ao nó e a seus descendentes, a menos que um descendente forneça sua própria cor.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection identifica um valor real, não uma coordenada da tela. Os índices são a fonte de referência; os rótulos e Value são atualizados com base no conjunto de dados. As seleções de mapas de árvore também incluem a Key do nó e seu Path da raiz até o nó.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart` com qualquer um dos nomes acima.
