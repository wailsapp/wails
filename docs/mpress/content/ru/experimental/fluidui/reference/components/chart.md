---
title: "Диаграмма"
description: "Диаграмма отображает числа в виде линейного графика, диаграммы с областями, столбчатой, круговой, кольцевой или радиальной диаграммы либо древовидной карты. Она содержит оси, легенду и всплывающие подсказки, а пользователь может выбрать значение с помощью указателя или клавиатуры."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="Столбчатая диаграмма посещений по месяцам за шесть месяцев: для каждого месяца показаны синий столбец Web и второй столбец Mobile, а также легенда и линия под ней" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="Столбчатая диаграмма посещений по месяцам за шесть месяцев: для каждого месяца показаны синий столбец Web и второй столбец Mobile, а также легенда и линия под ней" width="800" height="459">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой объект.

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

NewChart хранит собственную копию набора данных и отрисовывает нативную геометрию диаграммы с помощью GPU.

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

ChartOptions описывает категориальные данные. Линейные диаграммы, диаграммы с областями и сгруппированные столбчатые диаграммы принимают несколько рядов данных. Круговые, кольцевые и радиальные диаграммы принимают один ряд неотрицательных значений; Colors позволяет при необходимости задать цвет для каждой категории. Радиальная диаграмма показывает каждое значение в виде концентрической дуги прогресса относительно Max (или наибольшего значения). Древовидные карты используют Nodes вместо Labels и Series, размещая иерархические значения во вложенных прямоугольниках.

Декартовы диапазоны включают ноль, если Min или Max не переопределяют их границы. По умолчанию отображаются оси, легенды и всплывающие подсказки. Выбор обновляется при щелчке или навигации с клавиатуры; наведение носит временный характер. В Change передаётся ChartSelection или nil, когда нажатие Escape снимает выбор. Во время Draw нельзя изменять параметры и данные.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries сопоставляет одно значение каждому элементу ChartOptions.Labels. Если цвет не указан, используется палитра темы; DarkColor позволяет при необходимости переопределить Color в тёмном режиме.

### ChartType

```go
type ChartType string
```

ChartType выбирает нативную геометрию диаграммы. Нулевое значение соответствует линейной диаграмме.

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

ChartNode представляет один прямоугольник в иерархии ChartTreemap. Значение Key не должно быть пустым и должно быть уникальным во всём дереве; по умолчанию Label совпадает с Key. Лист с неположительным Value и соответствующий ему прямоугольник не отображаются. Размер ветви определяется суммой значений её дочерних узлов или её собственным Value, если оно больше; разница остаётся пространством без метки. Color и DarkColor задают оттенок узла и его потомков, если потомок не задаёт собственный цвет.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection определяет фактическое значение, а не координату на экране. Индексы являются определяющими; метки и Value обновляются из набора данных. Выбранные элементы древовидной карты также содержат Key узла и его Path от корня до узла.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart`, указав любое из приведённых выше имён.
