---
title: "카드 스택"
description: "카드 스택은 한 카드를 앞에 표시하고 다음 카드들이 그 뒤로 살짝 보이게 하며, 버튼이나 키보드 또는 스와이프로 카드를 넘깁니다. 설정 단계처럼 짧은 순서에 적합합니다."
slug: "experimental/fluidui/reference/components/card-stack"
sourcePath: "experimental/fluidui/reference/components/card-stack.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/card-stack-dark.webp?theme=dark" alt="계정 만들기라는 제목과 3단계 중 1단계가 표시된 카드. 그 뒤로 카드 두 장의 가장자리가 더 보이고, 오른쪽 아래에는 이전 및 다음 화살표와 함께 1 / 3 카운터가 있음" width="833" height="345">
<img src="/assets/fluidui/reference/card-stack-light.webp?theme=light" alt="계정 만들기라는 제목과 3단계 중 1단계가 표시된 카드. 그 뒤로 카드 두 장의 가장자리가 더 보이고, 오른쪽 아래에는 이전 및 다음 화살표와 함께 1 / 3 카운터가 있음" width="833" height="345">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

```go
func cardStackExample() fluidui.Element {
	return fluidui.NewCardStack(fluidui.CardStackProps{Label: "Setup steps", Height: 200},
		fluidui.CardStackCard{Title: "Create an account", Description: "Step 1 of 3",
			Content: []fluidui.Element{fluidui.NewText("Choose a name and a password.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Verify your email", Description: "Step 2 of 3",
			Content: []fluidui.Element{fluidui.NewText("Follow the link we sent you.", fluidui.TextProps{})}},
		fluidui.CardStackCard{Title: "Invite your team", Description: "Step 3 of 3",
			Content: []fluidui.Element{fluidui.NewText("Add colleagues by email address.", fluidui.TextProps{})}})
}
```

## API

### NewCardStack

```go
func NewCardStack(props CardStackProps, cards ...CardStackCard) Element
```

NewCardStack은 유지형 flex 카드와 포커스를 받을 수 있는 스택 루트를 구성합니다. 루트는 활성 위치와 레이블을 그룹으로 노출합니다. 표시되는 각 카드는 레이블이 지정된 그룹이며, 레이블이 반복되지 않도록 제목과 설명 텍스트를 접근성 트리에서 생략합니다.

키보드: Left/Up 및 Right/Down 키로 카드 사이를 이동하고, Home/End 키로 양 끝 중 하나로 이동합니다. 포인터: 활성 카드를 가로로 드래그하면 카드가 전환되고, 활성 카드 뒤의 카드를 누르면 해당 카드가 앞으로 이동합니다. 생성된 이전 및 다음 컨트롤은 접근성 동작을 포함한 일반적인 버튼 활성화 기능을 제공합니다. 생성되는 ID는 "\<id>::card:\<index>", "\<id>::previous", "\<id>::next", "\<id>::position", "\<id>::controls" 및 "\<id>::focus-ring"입니다. 해당 \*CardStack에 접근하려면 Into를 사용하세요.

### CardStackProps

```go
type CardStackProps struct {
	Label         string
	Active        int
	Depth         int
	Height        float64
	Loop          bool
	HideControls  bool
	ReducedMotion bool
	Motion        *Transition
	OnChange      func(CardStackState)
}
```

CardStackProps는 순서가 지정된 카드 스택을 구성합니다. 활성 카드만 상호작용할 수 있으며, 주변 카드는 맥락을 제공하도록 그 뒤에 계속 표시됩니다.

Depth는 활성 카드 뒤에 표시되는 카드 수입니다. 0이면 기본값인 3을 사용하고, 음수이면 활성 카드만 표시합니다. 카드 수는 사용 가능한 개수를 넘지 않도록 제한됩니다. Height의 기본값은 논리 픽셀 240개입니다.

Loop를 사용하면 탐색이 양 끝에서 순환합니다. Loop를 사용하지 않으면 Next와 Previous가 양 끝에서 멈춥니다. Motion의 기본값은 220ms ease-out 변환이며, ReducedMotion을 사용하면 애니메이션 없이 즉시 전환됩니다. 컨트롤을 숨겨도 키보드 및 스와이프 탐색은 계속 사용할 수 있습니다.

### CardStackCard

```go
type CardStackCard struct {
	ID, Title, Description string
	Content                []Element
}
```

CardStackCard는 하나의 유지형 카드입니다. ID는 선택 사항이며, 빈 ID는 "\<stack-id>::card:\<index>"가 됩니다. Title과 Description은 Content 위에 그려지며, 카드의 접근성 레이블과 설명으로도 사용됩니다.

### CardStackState

```go
type CardStackState struct {
	Index, Count         int
	ActiveID, Title      string
	CanPrevious, CanNext bool
}
```

CardStackState는 활성 위치와 탐색 가능 여부를 나타냅니다.

### CardStack

```go
type CardStack struct {
	// contains filtered or unexported fields
}
```

#### 메서드

```go
func (s *CardStack) Active() int
```

Active는 0부터 시작하는 활성 카드 인덱스를 반환합니다.

```go
func (s *CardStack) Next() bool
```

Next는 다음 카드를 선택합니다. 위치가 변경되었는지를 반환합니다.

```go
func (s *CardStack) Previous() bool
```

Previous는 이전 카드를 선택합니다. 위치가 변경되었는지를 반환합니다.

```go
func (s *CardStack) SetActive(index int) bool
```

SetActive는 카드를 선택하고 활성 위치가 변경되었는지를 반환합니다. Loop를 사용하지 않으면 인덱스가 사용 가능한 범위로 제한됩니다.

```go
func (s *CardStack) State() CardStackState
```

State는 현재 위치와 탐색 가능 여부를 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCardStack`을 실행하세요.
