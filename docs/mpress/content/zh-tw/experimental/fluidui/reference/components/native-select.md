---
title: "原生選取器"
description: "原生選取器是接受純選項清單的下拉式選單，其行為與平台選取器相同。它並非由作業系統繪製，而是與視窗其餘部分一同由 GPU 繪製的選單。"
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="一個含有「選擇語言」預留位置與 V 形圖示的下拉式方塊，位於「挑選語言」文字上方" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="一個含有「選擇語言」預留位置與 V 形圖示的下拉式方塊，位於「挑選語言」文字上方" width="420" height="147">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹中任何接受此項目的位置。

```go
func nativeSelectExample() fluidui.Element {
	status := fluidui.NewText("Pick a language", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(260)},
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{
			Placeholder: "Choose a language",
			Options: []fluidui.SelectOption{
				{Value: "go", Label: "Go"},
				{Value: "rust", Label: "Rust"},
				{Value: "ts", Label: "TypeScript"},
			},
			OnChange: func(language string) { status.Widget.Text = "Selected: " + language },
		}),
		status)
}
```

## API

### NewNativeSelect

```go
func NewNativeSelect(props NativeSelectProps) Element
```

### NativeSelectProps

```go
type NativeSelectProps struct {
	Options            []SelectOption
	Value, Placeholder string
	Disabled, Invalid  bool
	OnChange           func(string)
}
```

NativeSelectProps 透過原生 GPU 選單提供平台樣式的選取語意。它不是由作業系統擁有的快顯選單，也不是 HTML select。

### SelectOption

```go
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	Shortcut     string
	Inset        bool
}
```

SelectOption 將傳遞給 Go 的值與其顯示標籤分開。

若要在終端機中閱讀此 API，請使用上方任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect`。
