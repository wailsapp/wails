---
title: "时间选择器"
description: "时间选择器可通过方向键或键入内容，逐字段编辑一天中的时间。其精度可以是小时、分钟或秒。"
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="一个显示07:30的时间字段，其中包含小时和分钟片段；其下方一行显示“闹钟时间：07:30”" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="一个显示07:30的时间字段，其中包含小时和分钟片段；其下方一行显示“闹钟时间：07:30”" width="302" height="137">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可放在窗口树中任何接受该类型的位置。

```go
func timePickerExample() fluidui.Element {
	status := fluidui.NewText("Alarm at 07:30", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewTimePicker(fluidui.TimePickerProps{
			Options: fluidui.TimePickerOptions{Value: fluidui.TimeOfDay{Hour: 7, Minute: 30}},
			OnChange: func(t fluidui.TimeOfDay) {
				status.Widget.Text = fmt.Sprintf("Alarm at %02d:%02d", t.Hour, t.Minute)
			},
		}),
		status)
}
```

## API

### NewTimePicker

```go
func NewTimePicker(props TimePickerProps) Element
```

### TimePickerProps

```go
type TimePickerProps struct {
	Options           TimePickerOptions
	Disabled, Invalid bool
	OnChange          func(TimeOfDay)
	OnCommit          func(TimeOfDay)
}
```

TimePickerProps 组合出一个原生的一天内时间字段。选项包含受控值、精度、小时制和可选的区域设置格式。提交值时会触发 OnChange，包括失去焦点、按 Enter、按 Up/Down、滚动滚轮以及使用步进器进行更改。显式按 Enter 和完成步进操作时，OnCommit 也会进行报告。

### TimePickerOptions

```go
type TimePickerOptions struct {
	// HourCycleExplicit preserves a 24-hour clock when a UI locale is installed.
	HourCycleExplicit bool

	Value     TimeOfDay
	Precision TimePrecision
	Hour12    bool
	Format    func(TimeOfDay) string
	Parse     func(string) (TimeOfDay, error)

}
```

TimePickerOptions 用于配置原生的一天内时间字段。Value 由应用程序控制，仅当用户提交有效输入或按下步进控件时才会更改。Precision 默认为分钟。Hour12 使用带 AM/PM 的12小时制进行显示和输入；未提供上下午标记时，仍允许按24小时制输入。

Format 和 Parse 用于提供特定于区域设置或平台的显示与输入方式。当 Parse 为 nil 时，默认解析器接受“15”、“15:04”、“15:04:05”、“3 PM”、“3:04 PM”和“3:04:05 PM”；前后可以包含空白字符，且上下午后缀不区分大小写。自定义解析器返回零值 TimeOfDay 是有效的；超出有效范围的值会在使用前被拒绝。

该字段支持常规文本编辑操作（键入、选择、剪贴板和撤销）；按 Enter 提交，按 Escape 还原，按 Up/Down 根据配置的精度步进。无效草稿仍会显示，并将 Widget.Invalid 设为已设置状态，但绝不会替换 Value。

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay 表示不含日期或地点的墙上时钟时间。各字段独立验证：Hour 的范围为0..23，Minute 和 Second 的范围为0..59。

### TimePrecision

```go
type TimePrecision string
```

TimePrecision 用于选择时间选择器编辑和显示的最小单位。更小的单位会归一化为零，因此精度为小时的值，其分钟和秒始终为零。

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker`，并使用上述任意名称。
