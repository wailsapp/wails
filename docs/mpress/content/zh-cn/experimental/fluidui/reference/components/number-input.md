---
title: "数字输入框"
description: "数字输入框可通过键盘输入、方向键或在字段上拖动来编辑数值。它可以带有单位、auto 等关键字、步长和取值限制。"
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="两个数字输入框：第一个显示 240，并带有 px 单位下拉菜单；第二个显示 0.3，并带有 s 后缀；其下方一行显示“宽度：240px”" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="两个数字输入框：第一个显示 240，并带有 px 单位下拉菜单；第二个显示 0.3，并带有 s 后缀；其下方一行显示“宽度：240px”" width="392" height="214">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput 用于编辑数字，通常带有单位。Options.ID 会替换为 id。使用 Into 可访问其\*NumberInput。

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions 用于配置数字字段及其旁边的可选单位，并将二者组合成一个控件。Units 提供下拉菜单；若只有一个固定单位，则可改用 Suffix。Keywords 表示没有数字的值（如 auto）：它们会加入下拉菜单；选中关键字后，数字部分将被禁用，直到再次选择单位。

Step 默认为1；Precision 是值可保留的最大小数位数，但绝不会少于 Step 所需的位数。Min 或 Max 为 nil 时，对应一端不设限制。值在输入或拖动时会被限制在范围内，而在赋值时不会，因此文件中超出范围的值仍会显示。

手势经过的每个值都会触发 OnChange，而 OnCommit 仅在手势结束时触发一次，因此一次 OnCommit 对应一个撤销步骤。拖动、一次键入编辑、按一次方向键以及滚轮滚动一格分别各算一个手势。在拖动期间按 Escape 会恢复原值；该恢复会通过 OnChange 报告，并像其他手势一样以 OnCommit 结束。仅键入内容不会触发任何事件，直到按 Enter 或离开该字段。

AllowEmpty 允许用户清空字段，从而得到 Empty 值；Default 则指定字段为空时步进操作的起始值。OnText 接收无法作为值解析的输入文本，例如 calc(100% - 8px)；返回 true 即接受该文本，否则字段会被标记为无效，并保留文本供用户修正。

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue 表示 NumberInput 中保存的内容：一个数字及其单位、一个没有数字的关键字（如 auto），或者在启用 AllowEmpty 时不包含任何内容。设置了 Keyword 或 Empty 为 true 时，Number 和 Unit 没有意义。

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit 表示 NumberInput 单位下拉菜单中的一个选项。Value 是 NumberValue 携带的值，也是用户在数字后输入的内容；Label 默认与其相同。Step 和 Precision 会针对该单位替换字段本身的设置：rem 的单次步进幅度小于像素。Factor 表示该单位在列表中各单位共享的任意基准下的大小，例如 px 为1，rem 为16。两个设置了 Factor 的单位可以相互转换，无论是在选择单位时，还是在输入1rem+4px 之类的数学表达式时。未设置 Factor 的单位会保持数字不变。

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit 用于为 NumberInputOptions 创建 Min 或 Max。

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput 挂载一个数字输入框并返回其控制器。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput`，并使用上方任意名称。
