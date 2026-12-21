---
title: "방향"
description: "방향 컨테이너는 그 안에 있는 모든 요소의 읽기 방향을 설정합니다. 오른쪽에서 왼쪽 방향을 사용하면 행, 패딩, 정렬, 텍스트가 좌우 반전되어 아랍어나 히브리어 인터페이스가 오른쪽에서 시작해 배치됩니다."
slug: "experimental/fluidui/reference/components/direction"
sourcePath: "experimental/fluidui/reference/components/direction.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/direction-dark.webp?theme=dark" alt="오른쪽에서 왼쪽으로 배치된 양식: 오른쪽에 있는 아랍어 사용자 이름 레이블, 아랍어 자리표시자 텍스트가 있는 텍스트 필드, 오른쪽 가장자리부터 배치된 아랍어 저장 및 취소 버튼" width="807" height="200">
<img src="/assets/fluidui/reference/direction-light.webp?theme=light" alt="오른쪽에서 왼쪽으로 배치된 양식: 오른쪽에 있는 아랍어 사용자 이름 레이블, 아랍어 자리표시자 텍스트가 있는 텍스트 필드, 오른쪽 가장자리부터 배치된 아랍어 저장 및 취소 버튼" width="807" height="200">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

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

NewDirection은 상속되는 시각적 흐름과 논리적 정렬을 설정합니다. 호출자가 소유한 위젯과 스타일은 그대로 유지하며, 실제 적용되는 스타일은 레이아웃 중에 파생됩니다. 중첩된 방향 컨테이너는 상위 컨테이너의 방향을 재정의합니다.

### Direction

```go
type Direction string
```

Direction은 이를 지원하는 컴포넌트에 상속되는 시각적 흐름을 제공합니다. 빈 값은 상속을 의미하며, 재정의가 없는 루트는 LeftToRight를 사용합니다. 또한 텍스트 방향을 설정하고 논리적 flex 인셋, 패딩, 여백, 행 흐름 및 정렬을 좌우 반전합니다. 중첩된 방향 컨테이너는 상위 요소의 방향을 재정의합니다.

```go
const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDirection`을 실행하세요.
