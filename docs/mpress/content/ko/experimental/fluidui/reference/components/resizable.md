---
title: "크기 조절 가능"
description: "크기 조절 가능 패널은 사이에 드래그할 수 있는 구분선을 두고 좌우 또는 상하로 배치됩니다. 패널에는 크기 제한을 설정하거나 접기 기능을 적용할 수 있으며, 키보드로도 구분선을 조작할 수 있습니다."
slug: "experimental/fluidui/reference/components/resizable"
sourcePath: "experimental/fluidui/reference/components/resizable.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/resizable-dark.webp?theme=dark" alt="왼쪽에는 Folders, 오른쪽에는 Message가 있고 그 사이에는 그립 핸들이 달린 구분선이 있는, 나란히 배치된 두 카드" width="828" height="308">
<img src="/assets/fluidui/reference/resizable-light.webp?theme=light" alt="왼쪽에는 Folders, 오른쪽에는 Message가 있고 그 사이에는 그립 핸들이 달린 구분선이 있는, 나란히 배치된 두 카드" width="828" height="308">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func resizableExample() fluidui.Element {
	return fluidui.NewResizable(fluidui.ResizableProps{
		Options: fluidui.ResizableOptions{
			WithHandle: true,
			// Sizes are percentages, keyed by the panel's ID.
			Panels: map[string]fluidui.ResizablePanelOptions{
				"folders": {Size: 35, MinSize: 20, MaxSize: 60},
			},
		},
	},
		fluidui.NewCard(fluidui.CardProps{Title: "Folders", Description: "Drag the divider."},
			fluidui.NewText("Inbox, Sent, Drafts", fluidui.TextProps{})),
		fluidui.NewCard(fluidui.CardProps{Title: "Message", Description: "Or focus it and use the arrow keys."},
			fluidui.NewText("Hello, the new build is ready for review.", fluidui.TextProps{})).ID("message")).
		WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)})
}
```

## API

### NewResizable

```go
func NewResizable(props ResizableProps, panels ...Element) Element
```

### ResizableProps

```go
type ResizableProps struct {
	Options            ResizableOptions
	OnChange, OnCommit func([]ResizablePanelSize)
}
```

### ResizableOptions

```go
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	// contains filtered or unexported fields
}
```

ResizableOptions는 그룹의 직계 자식을 잘리는 패널로 배치합니다. Panels는 자식 ID를 키로 사용합니다. 생략된 자식은 제약 조건 없이 동일한 자동 크기를 갖습니다. 그룹이나 창의 크기가 조절되어도 크기는 백분율로 유지됩니다. 구분선은 포인터 드래그, 화살표 키(KeyboardStep%, 기본값 5), Home/End 및 Enter를 지원합니다. Enter를 누르면 앞쪽 패널을 접거나 복원합니다. Escape를 누르면 진행 중인 드래그가 취소됩니다.

### ResizablePanelOptions

```go
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}
```

ResizablePanelOptions는 1픽셀 구분선을 제외한 그룹 공간에서 차지하는 비율을 나타냅니다. Size=0은 자동을 의미하고, MaxSize=0은 100을 의미합니다. 접힌 패널은 CollapsedSize를 사용하며, 그 외에는 MinSize와 MaxSize 사이의 크기를 유지합니다.

### ResizablePanelSize

```go
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}
```

ResizablePanelSize는 Change 및 Commit 이벤트가 전달하는 복사된 \[]ResizablePanelSize의 항목 하나입니다. Change는 새 레이아웃이 적용된 후 발생하고, Commit은 포인터 또는 키보드를 사용한 크기 조절이 끝날 때 발생합니다. CancelPointer/Escape는 드래그 전의 원래 레이아웃을 복원합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewResizable`을 실행하세요.
