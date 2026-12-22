---
title: "허니컴"
description: "허니컴은 육각형 그리드에서 타일마다 하나의 값을 표시하며, 낮은 값부터 높은 값까지 색으로 구분하고 범례와 포인터를 올렸을 때 타일 이름을 보여 주는 툴팁을 제공합니다. 사용자는 포인터나 화살표 키로 타일을 선택할 수 있으며, Enter 또는 Space 키로 활성화할 수 있습니다. Colors나 ColorMap을 지정하지 않으면 테마의 차트 색상을 사용합니다."
slug: "experimental/fluidui/reference/components/honeycomb"
sourcePath: "experimental/fluidui/reference/components/honeycomb.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/honeycomb-dark.webp?theme=dark" alt="도시별로 하나씩 배치된 제목 있는 육각형 타일 그리드. 각 타일에는 해당 도시의 주문 수가 표시되고 그 수에 따라 연한 보라색부터 진한 보라색까지 음영이 적용되며, 아래에는 18부터 95까지의 범례가 표시됨" width="737" height="471">
<img src="/assets/fluidui/reference/honeycomb-light.webp?theme=light" alt="도시별로 하나씩 배치된 제목 있는 육각형 타일 그리드. 각 타일에는 해당 도시의 주문 수가 표시되고 그 수에 따라 연한 보라색부터 진한 보라색까지 음영이 적용되며, 아래에는 18부터 95까지의 범례가 표시됨" width="737" height="471">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하므로, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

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

NewHoneycomb은 값을 육각형 타일 차트로 그려 낮은 값부터 높은 값까지 색으로 구분하고, 범례와 포인터를 올렸을 때 표시되는 툴팁 및 키보드로 이동할 수 있는 선택 항목을 제공합니다. 타일의 복사본은 NewHoneycomb이 소유합니다.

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

HoneycombProps는 NewHoneycomb을 구성합니다. Label과 Description은 보조 기술에서 사용할 차트 이름을 지정하며, Label의 기본값은 제목입니다. OnChange는 새 선택을, OnClear는 선택 해제를, OnActivate는 선택한 타일에서 Enter 또는 Space 키를 누른 동작을 수신합니다.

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
	Hover                               *HoneycombSelection
}
```

HoneycombOptions는 데이터 기반 육각형 타일 차트를 정의합니다. ColorMap이 설정되어 있으면 이를 사용하여 값을 색상에 매핑하고, 그렇지 않으면 Colors를, 이마저 없으면 테마의 차트 팔레트를 사용합니다. Colors는 선형 보간을 사용하는 낮은 값부터 높은 값까지의 그라데이션으로 처리됩니다. Min/Max를 사용하면 해당 값 범위를 선택적으로 재정의할 수 있습니다. 기본 테마 팔레트는 큰 값이 계속 밝게 표시되도록 다크 모드에서 순서가 반전됩니다.

포인터를 올리면 임시 세부 정보가 표시됩니다. 클릭하거나 키보드로 이동하면 Change 이벤트와 함께 Selection이 업데이트됩니다. Enter/Space는 Commit을 발생시킵니다. Tiles가 비어 있으면 명시적인 빈 상태를 렌더링합니다. Draw 중에는 옵션과 데이터를 변경해서는 안 됩니다.

### HoneycombTile

```go
type HoneycombTile struct {
	Key, Label       string
	Value            float64
	Color, DarkColor color.NRGBA
}
```

HoneycombTile은 육각형 타일 레이아웃의 값 하나를 나타냅니다. Key는 고유해야 하며 비어 있으면 안 됩니다. Label의 기본값은 Key입니다. Color와 DarkColor를 사용하면 이 타일의 값-색상 매핑을 선택적으로 재정의할 수 있습니다. 알파 값이 0이면 "매핑 사용"을 의미합니다.

### HoneycombSelection

```go
type HoneycombSelection struct {
	Index      int
	Key, Label string
	Value      float64
}
```

HoneycombSelection은 데이터 세트 인덱스로 타일 하나를 식별합니다. Key, Label, Value는 데이터 세트에서 새로 가져오므로 오래된 애플리케이션 값을 포함하지 않습니다.

### UI.HoneycombSelection

```go
func (ui *UI) HoneycombSelection(id string) (HoneycombSelection, bool)
```

HoneycombSelection은 포인터 아래의 타일이 아니라 id로 지정한 허니컴에서 선택된 타일을 반환하며, 선택된 타일이 없으면 false를 반환합니다.

### UI.SetHoneycombSelection

```go
func (ui *UI) SetHoneycombSelection(id string, index int) error
```

SetHoneycombSelection은 id로 지정한 허니컴에서 index 위치의 타일을 선택하며, 기존 선택과 다르면 Change를 발생시킵니다. 선택을 해제하려면 -1을 전달합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoneycomb`을 실행하세요.
