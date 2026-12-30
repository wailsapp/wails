---
title: "차트"
description: "차트는 숫자를 선, 영역, 막대, 원형, 도넛형, 방사형 차트 또는 트리맵으로 표시합니다. 축, 범례, 툴팁을 제공하며 사용자는 포인터나 키보드로 값을 선택할 수 있습니다."
slug: "experimental/fluidui/reference/components/chart"
sourcePath: "experimental/fluidui/reference/components/chart.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/chart-dark.webp?theme=dark" alt="6개월간의 월별 방문 수를 나타내는 막대 차트로, 각 월마다 파란색 Web 막대와 두 번째 Mobile 막대가 있고 범례와 그 아래의 선이 표시되어 있음" width="800" height="459">
<img src="/assets/fluidui/reference/chart-light.webp?theme=light" alt="6개월간의 월별 방문 수를 나타내는 막대 차트로, 각 월마다 파란색 Web 막대와 두 번째 Mobile 막대가 있고 범례와 그 아래의 선이 표시되어 있음" width="800" height="459">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하며, 창의 트리가 이를 받는 곳이면 어디에나 넣을 수 있습니다.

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

NewChart는 데이터 세트의 복사본을 소유하고 네이티브 GPU 차트 기하 도형을 렌더링합니다.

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

ChartOptions는 범주형 데이터를 설명합니다. 선, 영역 및 그룹형 막대 차트는 여러 계열을 받을 수 있습니다. 원형, 도넛형 및 방사형 차트는 음수가 아닌 하나의 계열을 받으며, Colors로 범주별 색상을 선택적으로 지정할 수 있습니다. 방사형 차트는 각 값을 Max(또는 최댓값)를 기준으로 하는 동심 진행률 호로 표시합니다. 트리맵 차트는 Labels와 Series 대신 Nodes를 사용하여 계층형 값을 중첩된 직사각형으로 채웁니다.

Min/Max로 경계를 재정의하지 않는 한 데카르트 좌표계의 정의역에는 0이 포함됩니다. 축, 범례 및 툴팁은 기본적으로 표시됩니다. 클릭하거나 키보드로 탐색하면 선택 항목이 업데이트되며, 가리키기 상태는 일시적입니다. Change에는 ChartSelection이 전달되고, Escape로 선택을 해제하면 nil이 전달됩니다. Draw 중에는 옵션과 데이터를 변경해서는 안 됩니다.

### ChartSeries

```go
type ChartSeries struct {
	Key, Label       string
	Values           []float64
	Color, DarkColor color.NRGBA
}
```

ChartSeries는 각 ChartOptions.Labels 항목에 하나의 값을 대응시킵니다. 색상을 생략하면 테마 팔레트를 사용하며, DarkColor로 다크 모드에서 Color를 선택적으로 재정의할 수 있습니다.

### ChartType

```go
type ChartType string
```

ChartType은 네이티브 차트 기하 도형을 선택합니다. 제로 값은 선 차트입니다.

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

ChartNode는 ChartTreemap 계층 구조의 직사각형 하나입니다. Key는 비어 있지 않아야 하며 트리 전체에서 고유해야 합니다. Label의 기본값은 Key입니다. 리프의 Value가 양수가 아니면 해당 값과 직사각형을 생략합니다. 브랜치의 크기는 자식 값의 합으로 정하며, 자체 Value가 더 크면 그 값으로 정하고 차이는 레이블 없는 공간으로 남깁니다. 하위 항목에서 자체 색상을 지정하지 않는 한 Color와 DarkColor는 해당 노드와 그 하위 항목의 색조를 지정합니다.

### ChartSelection

```go
type ChartSelection struct {
	Index, Series    int
	Label, SeriesKey string
	Value            float64
	Key, Path        string
}
```

ChartSelection은 화면 좌표가 아니라 실제 값을 식별합니다. 인덱스가 기준이며, 레이블과 Value는 데이터 세트에서 새로 가져옵니다. 트리맵 선택 항목에는 노드의 Key와 루트에서 노드까지의 Path도 포함됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewChart`을 실행하세요.
