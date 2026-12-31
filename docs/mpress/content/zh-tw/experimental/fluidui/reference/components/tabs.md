---
title: "分頁"
description: "分頁會從一列標籤中選擇，每次顯示一個相關內容面板。方向鍵可在分頁之間移動，分頁也可以停用或帶有圖示。"
slug: "experimental/fluidui/reference/components/tabs"
sourcePath: "experimental/fluidui/reference/components/tabs.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/tabs-dark.webp?theme=dark" alt="一列包含「帳戶」、「密碼」和呈灰色的「帳單」三個分頁，其中「帳戶」分頁已選取，下方顯示其卡片，卡片內含顯示名稱欄位" width="828" height="308">
<img src="/assets/fluidui/reference/tabs-light.webp?theme=light" alt="一列包含「帳戶」、「密碼」和呈灰色的「帳單」三個分頁，其中「帳戶」分頁已選取，下方顯示其卡片，卡片內含顯示名稱欄位" width="828" height="308">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹狀結構中任何可接受此項目的位置。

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

NewTabs 會保留所有面板，因此切換分頁後編輯內容仍會保留。Value 為空時，會選取第一個已啟用的分頁。隱藏的面板不會參與版面配置和命中測試。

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

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTabs`，並使用上方任一名稱。
