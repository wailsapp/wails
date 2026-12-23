---
title: "그리드"
description: "그리드는 자식 요소를 줄과 칸이 맞는 행과 열에 배치하며, 트랙은 고정 크기, 비율, 내용 크기 중에서 고를 수 있습니다. 자식은 지정한 셀에서 시작해 여러 열이나 행에 걸칠 수 있습니다."
slug: "experimental/fluidui/reference/components/grid"
sourcePath: "experimental/fluidui/reference/components/grid.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/grid-dark.webp?theme=dark" alt="한 줄에 같은 크기의 카드 셋, 곧 Visitors, Orders, Revenue가 각각 큰 숫자와 함께 놓여 있고, 그 아래에 텍스트 한 줄이 든 넷째 카드 Summary가 전체 너비에 걸쳐 있는 모습" width="828" height="387">
<img src="/assets/fluidui/reference/grid-light.webp?theme=light" alt="한 줄에 같은 크기의 카드 셋, 곧 Visitors, Orders, Revenue가 각각 큰 숫자와 함께 놓여 있고, 그 아래에 텍스트 한 줄이 든 넷째 카드 Summary가 전체 너비에 걸쳐 있는 모습" width="828" height="387">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`를 반환하며, 창의 트리에서 요소를 받는 곳이라면 어디에나 넣을 수 있습니다.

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

GridStyle은 명시적 트랙과 자동 배치로 만들어지는 트랙을 지정합니다. Columns가 비어 있으면 하나의 열로 시작합니다. 빠진 행은 내용에 맞춰 크기가 정해집니다. JustifyItems는 자식을 가로로 정렬하고, Flex.AlignItems는 세로로 정렬합니다. Dense는 앞쪽의 빈 칸을 채우며, 기본값은 앞으로 읽는 순서를 유지합니다.

### GridTrack

```go
type GridTrack struct {
	Kind       GridTrackKind
	Value, Min float64
}
```

GridTrack은 고정 크기, 내용 크기 또는 비율 트랙을 설명합니다. Min은 논리 픽셀 단위의 하한입니다. 영값은 내용에 맞춰 크기가 정해집니다.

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

GridCell은 시작 위치를 하나부터 세며, 영은 자동 배치를 뜻합니다. 걸침이 영이면 트랙 하나를 뜻하고, -1은 명시적 축의 끝까지 확장합니다.

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 넣어 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewGrid`을 실행하세요.
