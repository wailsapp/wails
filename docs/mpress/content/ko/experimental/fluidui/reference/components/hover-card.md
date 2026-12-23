---
title: "호버 카드"
description: "호버 카드는 포인터를 링크나 이름 위에 올려 두면 해당 대상의 미리보기를 표시하고, 포인터가 벗어나면 닫힙니다. 사용자가 건너뛸 수 있는 추가 정보를 제공할 때 사용합니다."
slug: "experimental/fluidui/reference/components/hover-card"
sourcePath: "experimental/fluidui/reference/components/hover-card.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/hover-card-dark.webp?theme=dark" alt="Released by라는 문구와 @wails 링크가 한 줄에 표시되고, 링크 아래에는 The Wails team이라는 제목과 짧은 설명이 포함된 열린 카드가 표시된 모습" width="399" height="230">
<img src="/assets/fluidui/reference/hover-card-light.webp?theme=light" alt="Released by라는 문구와 @wails 링크가 한 줄에 표시되고, 링크 아래에는 The Wails team이라는 제목과 짧은 설명이 포함된 열린 카드가 표시된 모습" width="399" height="230">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func hoverCardExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
		fluidui.NewText("Released by", fluidui.TextProps{}),
		fluidui.NewButton("@wails", fluidui.ButtonProps{Variant: fluidui.Link}).ID("author"),
		// The card opens when the pointer rests on the anchor, and closes when it leaves.
		fluidui.NewHoverCard(fluidui.HoverCardProps{
			Title:       "The Wails team",
			Description: "Build desktop apps in Go with a native look. Joined March 2019.",
			Options:     fluidui.HoverCardOptions{AnchorID: "author"},
		}).ID("author-card"))
}
```

## API

### NewHoverCard

```go
func NewHoverCard(props HoverCardProps, children ...Element) Element
```

### HoverCardProps

```go
type HoverCardProps struct {
	Title, Description string
	Options            HoverCardOptions
	OnOpenChange       func(bool)
}
```

### HoverCardOptions

```go
type HoverCardOptions struct {
	AnchorID              string
	Side                  HoverCardSide
	Align                 HoverCardAlign
	SideOffset            *float64
	AlignOffset           float64
	OpenDelay, CloseDelay *time.Duration
	CollisionPadding      float64
	Manual                bool
	// contains filtered or unexported fields
}
```

HoverCardOptions는 기존 위젯에 비모달 미리보기를 연결합니다. 지연 시간이 nil이면 Radix의 기본값인 열기 700ms와 닫기 300ms를 사용하고, 0을 가리키는 포인터이면 즉시 처리합니다. SideOffset이 nil이면 4px입니다. Side와 Align의 기본값은 각각 bottom과 center입니다. Bounds.W의 기본값은 256px이고 Bounds.H는 콘텐츠에서 산출됩니다. Parent의 기본값은 앵커의 부모이므로 모달 소유 관계를 유지하면서 카드 자체는 상위 요소의 클리핑을 벗어납니다. Text/Content는 선택 가능한 제목/본문을 구성합니다. 임의의 자식 위젯도 지원하지만, Radix HoverCard와 마찬가지로 순차적인 Tab 탐색에서는 제외됩니다.

Manual은 사용자가 직접 요청하는 카드에 사용합니다. 앵커 위의 포인터와 포커스는 아무 동작도 하지 않으며, OpenHoverCard와 CloseHoverCard를 통해 열고 닫습니다. 카드는 비모달 상태를 유지하므로 카드 바깥을 누르거나 Escape를 누르면 여전히 닫히며, 바깥을 누른 동작은 해당 위치의 대상에도 그대로 전달됩니다. AlignOffset은 앵커의 가장자리를 따라 카드를 이동합니다.

### UI.OpenHoverCard

```go
func (ui *UI) OpenHoverCard(id string) error
```

OpenHoverCard는 포커스를 이동하거나 포인터 제스처를 중단하지 않고 즉시 엽니다. 구성된 지연 시간을 적용하려면 포인터/포커스 이벤트와 StepHoverCards를 사용하세요.

### UI.CloseHoverCard

```go
func (ui *UI) CloseHoverCard(id string) error
```

CloseHoverCard는 즉시 닫습니다. 포인터나 포커스가 그대로 있으면 닫힌 미리보기가 다시 열리지 않습니다. 앵커에서 벗어났다가 다시 들어오면 새로운 지연 시간이 시작됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 지정하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewHoverCard`을 실행하세요.
