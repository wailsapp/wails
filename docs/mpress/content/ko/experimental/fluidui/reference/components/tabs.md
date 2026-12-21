---
title: "탭"
description: "탭은 레이블 행에서 선택한 관련 콘텐츠 패널 하나를 한 번에 표시합니다. 화살표 키로 탭 사이를 이동할 수 있으며, 탭을 비활성화하거나 탭에 아이콘을 표시할 수 있습니다."
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="Account, Password, 흐리게 표시된 Billing로 구성된 세 개의 탭 행. Account 탭이 선택되어 있고, 그 아래 카드에는 표시 이름 필드가 있음" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="Account, Password, 흐리게 표시된 Billing로 구성된 세 개의 탭 행. Account 탭이 선택되어 있고, 그 아래 카드에는 표시 이름 필드가 있음" width="828" height="308">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

```go
func tabsExample() fluidui.Element {
	return fluidui.NewTabs(fluidui.TabsProps{
		Value: "account",
		Items: []fluidui.TabItem{
			{Value: "account", Text: "Account", Children: []fluidui.Element{
				fluidui.NewCard(fluidui.CardProps{Title: "Account", Description: "Change how you appear to others."},
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Display name"}))}},
			{Value: "password", Text: "Password", Children: []fluidui.Element{
				fluidui.NewText("Change your password here.", fluidui.TextProps{})}},
			{Value: "billing", Text: "Billing", Disabled: true},
		},
	})
}
```

## API

### NewTabs

```go
func NewTabs(props TabsProps) Element
```

NewTabs는 모든 패널을 유지하므로 탭을 전환해도 편집 내용이 보존됩니다. Value가 비어 있으면 활성화된 첫 번째 탭을 선택합니다. 숨겨진 패널은 레이아웃과 히트 테스트에서 제외됩니다.

### TabsProps

```go
type TabsProps struct {
	Items          []TabItem
	Value          string
	Variant        Variant
	OnChange       func(string)
	Orientation    TabsOrientation
	ActivationMode TabsActivationMode
	// Toolbar sits in the tab strip after the tabs, as an IDE's tool windows have
	// theirs: buttons for what the tabs show.
	Toolbar []Element
}
```

### TabItem

```go
type TabItem struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the tab label.
	Icons    IconSlots
	Children []Element
}
```

### TabsOrientation

```go
type TabsOrientation string
```

```go
const (
	TabsHorizontal TabsOrientation = "horizontal"
	TabsVertical   TabsOrientation = "vertical"
)
```

### TabsActivationMode

```go
type TabsActivationMode string
```

```go
const (
	TabsAutomatic TabsActivationMode = "automatic"
	TabsManual    TabsActivationMode = "manual"
)
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs`을 실행하세요.
