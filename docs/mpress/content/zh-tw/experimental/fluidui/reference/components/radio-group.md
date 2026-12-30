---
title: "單選按鈕群組"
description: "單選按鈕群組提供多個選項，且只能選取其中一個。方向鍵可在選項之間移動，也可以停用個別選項。"
slug: "experimental/fluidui/reference/components/radio-group"
sourcePath: "experimental/fluidui/reference/components/radio-group.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/radio-group-dark.webp?theme=dark" alt="四個單選選項：Starter（已選取）、Pro、Team，以及呈灰色的 Enterprise；下方顯示「方案：Starter」" width="178" height="262">
<img src="/assets/fluidui/reference/radio-group-light.webp?theme=light" alt="四個單選選項：Starter（已選取）、Pro、Team，以及呈灰色的 Enterprise；下方顯示「方案：Starter」" width="178" height="262">
</figure>

## 範例

以下程式碼繪製了上圖。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func radioGroupExample() fluidui.Element {
	status := fluidui.NewText("Plan: Starter", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRadioGroup(fluidui.RadioGroupProps{
			Value: "starter",
			Options: []fluidui.Choice{
				{Value: "starter", Text: "Starter"},
				{Value: "pro", Text: "Pro"},
				{Value: "team", Text: "Team"},
				{Value: "enterprise", Text: "Enterprise", Disabled: true},
			},
			OnChange: func(plan string) { status.Widget.Text = "Plan: " + plan },
		}).ID("plan"),
		status)
}
```

## API

### NewRadioGroup

```go
func NewRadioGroup(props RadioGroupProps) Element
```

NewRadioGroup 會為每個選項提供單選控制項及易讀標籤。群組狀態和鍵盤導覽沿用現有的單選互動模型。

### RadioGroupProps

```go
type RadioGroupProps struct {
	Options  []Choice
	Value    string
	Disabled bool
	OnChange func(string)
}
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice 描述保留式選取群組中的一個值。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRadioGroup`。
