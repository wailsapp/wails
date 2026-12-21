---
title: "카드"
description: "카드는 관련 콘텐츠를 하나로 묶는 테두리 패널입니다. 제목, 설명 또는 액션이 있으면 가는 구분선 위에 헤더가 표시되고, 나머지 모든 요소는 그 아래에 배치됩니다."
slug: "experimental/fluidui/reference/components/card"
sourcePath: "experimental/fluidui/reference/components/card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/card-dark.webp?theme=dark" alt="Team plan이라는 제목, 오른쪽의 Popular 배지, 설명, 가격, 좌석 관련 문구 및 Choose plan 버튼이 있는 카드" width="588" height="324">
<img src="/assets/fluidui/reference/card-light.webp?theme=light" alt="Team plan이라는 제목, 오른쪽의 Popular 배지, 설명, 가격, 좌석 관련 문구 및 Choose plan 버튼이 있는 카드" width="588" height="324">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func cardExample() fluidui.Element {
	return fluidui.NewCard(fluidui.CardProps{
		Title: "Team plan", Description: "Everything your team needs to ship.",
		Actions: []fluidui.Element{fluidui.NewBadge("Popular", fluidui.Secondary)}},
		fluidui.NewText("$24 per seat each month", fluidui.TextProps{Weight: 600}),
		fluidui.NewText("Up to 20 seats, 100 GB of shared storage.", fluidui.TextProps{}),
		fluidui.NewButton("Choose plan", fluidui.ButtonProps{})).ID("plan").
		WithWidth(fluidui.Px(380))
}
```

## API

### NewCard

```go
func NewCard(props CardProps, children ...Element) Element
```

NewCard는 컨테이너이며, 자식 요소는 레이아웃과 상호작용에 참여합니다.

### CardProps

```go
type CardProps struct {
	Title, Description string
	Actions            []Element
	Layout             *FlexStyle
}
```

CardProps는 카드의 헤더와 콘텐츠 레이아웃을 제어합니다.

Title, Description 또는 Actions가 있으면 카드에 헤더가 표시됩니다. 헤더에는 제목, 그 아래의 흐린 텍스트로 표시되는 설명, 끝부분의 액션이 있으며, 모두 가는 구분선 위에 배치됩니다. 이때 Layout이 nil이면 콘텐츠를 16px 패딩과 8px 간격을 둔 열로 배치합니다. 헤더가 없으면 24px 패딩과 16px 간격을 둔 열로 배치합니다. 레이아웃을 지정하면 작성된 그대로 사용합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용해 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCard`을 실행하세요.
