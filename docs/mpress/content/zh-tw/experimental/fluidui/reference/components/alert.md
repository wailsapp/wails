---
title: "警示"
description: "警示是頁面中的橫幅，透過標題、說明和圖示向讀者傳達資訊。破壞性變體用於錯誤。"
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="兩個帶框線的橫幅：「變更已儲存」及其說明，以及採用紅色破壞性樣式的「無法連線」" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="兩個帶框線的橫幅：「變更已儲存」及其說明，以及採用紅色破壞性樣式的「無法連線」" width="828" height="296">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，可放在視窗樹中任何接受此項目的位置。

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variant 用於選擇控制項的外觀。其零值等同於 Default。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`。
