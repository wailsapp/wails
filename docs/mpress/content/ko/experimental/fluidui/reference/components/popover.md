---
title: "팝오버"
description: "팝오버는 버튼 옆에 열리며 짧은 양식과 같은 소량의 대화형 콘텐츠를 담는 작은 패널입니다. 모달이 아니므로 다른 곳을 클릭하거나 Escape 키를 누르면 닫힙니다."
slug: "experimental/fluidui/reference/components/popover"
sourcePath: "experimental/fluidui/reference/components/popover.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/popover-dark.webp?theme=dark" alt="Dimensions 버튼 아래에 열린 팝오버로, Dimensions 제목, 흐리게 표시된 안내 문구, 너비와 높이를 입력하는 두 개의 입력 필드가 있음" width="473" height="351">
<img src="/assets/fluidui/reference/popover-light.webp?theme=light" alt="Dimensions 버튼 아래에 열린 팝오버로, Dimensions 제목, 흐리게 표시된 안내 문구, 너비와 높이를 입력하는 두 개의 입력 필드가 있음" width="473" height="351">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func popoverExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewButton("Dimensions", fluidui.ButtonProps{Variant: fluidui.Outline, Trigger: "dimensions"}).ID("open"),
		// The popover opens beside its anchor; its children stack under the title.
		fluidui.NewPopover(fluidui.PopoverProps{
			Title:       "Dimensions",
			Description: "Set the size of the layer.",
			Options:     fluidui.PopoverOptions{AnchorID: "open", Align: fluidui.PopoverStart},
		},
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Width, 100%"}),
			fluidui.NewInput(fluidui.InputProps{Placeholder: "Height, auto"})).ID("dimensions"))
}
```

## API

### NewPopover

```go
func NewPopover(props PopoverProps, children ...Element) Element
```

NewPopover는 Options.AnchorID에 고정되고 Trigger에서 이름을 지정한 버튼으로 열리는 패널입니다. Title 또는 Description이 있으면 일반 자식 요소가 그 아래에 12px 간격으로 쌓입니다. Bounds로 배치한 자식 요소는 패널 모서리를 기준으로 측정된 위치를 유지합니다.

### PopoverProps

```go
type PopoverProps struct {
	Title, Description string
	Options            PopoverOptions
	Open               bool
	OnOpenChange       func(bool)
}
```

### PopoverOptions

```go
type PopoverOptions struct {
	AnchorID          string
	Side              PopoverSide
	Align             PopoverAlign
	SideOffset        *float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
}
```

PopoverOptions는 기존 앵커를 기준으로 팝업의 위치를 지정합니다. 옵션이 모두 0이면 수동 Bounds를 유지합니다. Side/Align의 기본값은 bottom/center이고, SideOffset이 nil이면 4 논리 픽셀을 사용합니다. 0을 가리키는 포인터를 지정하면 간격이 없어집니다. Start/end는 앵커의 텍스트 방향을 따릅니다. Bounds.W의 기본값은 288이며, 높이가 자동이면 자식 요소를 감싸고 아래쪽에 17px 패딩을 둡니다. Flex 크기로 이러한 크기를 재정의할 수 있습니다. Parent의 기본값은 앵커의 부모이며, 배치된 요소는 상위 요소의 스크롤 클리핑 영역을 벗어날 수 있습니다.

### UI.OpenOverlay

```go
func (ui *UI) OpenOverlay(id string) error
```

OpenOverlay는 대화 상자 또는 팝오버를 표시하고 OpenChange를 내보낸 뒤, 활성화된 첫 번째 자식 요소에 포커스를 둡니다. 닫으면 이전 포커스가 복원됩니다. 대화 상자는 키보드 포커스가 밖으로 나가지 않도록 제한합니다.

### UI.CloseOverlay

```go
func (ui *UI) CloseOverlay(id string) error
```

CloseOverlay는 오버레이와 그 안에 중첩된 오버레이 및 선택 목록을 닫으며, 아래에 있는 컨트롤을 활성화하지 않습니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPopover`을 실행하세요.
