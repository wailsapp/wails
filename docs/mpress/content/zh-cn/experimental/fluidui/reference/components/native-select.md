---
title: "原生选择框"
description: "原生选择框是一种下拉控件，接收普通的选项列表，其行为与平台选择框一致。它与窗口的其余部分一起由 GPU 绘制，而非由操作系统绘制。"
slug: "experimental/fluidui/reference/components/native-select"
sourcePath: "experimental/fluidui/reference/components/native-select.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/native-select-dark.webp?theme=dark" alt="一个带有“选择语言”占位文本和 V 形图标的下拉框，位于“选择一种语言”文字上方" width="420" height="147">
<img src="/assets/fluidui/reference/native-select-light.webp?theme=light" alt="一个带有“选择语言”占位文本和 V 形图标的下拉框，位于“选择一种语言”文字上方" width="420" height="147">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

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

NativeSelectProps 通过原生 GPU 菜单提供平台风格的选择语义。它既不是由操作系统拥有的弹出菜单，也不是 HTML 选择框。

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

SelectOption 将传递给 Go 的值与其显示标签分离。

要在终端中阅读此 API，请使用上面的任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNativeSelect`。
