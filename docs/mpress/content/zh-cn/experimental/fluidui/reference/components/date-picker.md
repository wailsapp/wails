---
title: "日期选择器"
description: "日期选择器是一个按钮，点击后会在弹出窗口中打开日历，并在按钮上显示所选日期。"
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="一个标有“选择截止日期”的按钮，其下方打开了日历弹出窗口，显示十月 2026；按钮位于“尚未选择日期”这行文字上方" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="一个标有“选择截止日期”的按钮，其下方打开了日历弹出窗口，显示十月 2026；按钮位于“尚未选择日期”这行文字上方" width="420" height="515">
</figure>

## 示例

以下代码绘制了上图。它返回一个`Element`，可将其放在窗口树中任何接受该类型值的位置。

```go
func datePickerExample() fluidui.Element {
	status := fluidui.NewText("No date chosen", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewDatePicker(fluidui.DatePickerProps{
			Placeholder: "Pick a due date",
			Options: fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{
				Month: time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
			}},
			OnChange: func(chosen fluidui.CalendarSelection) {
				if len(chosen.Dates) > 0 {
					status.Widget.Text = "Due " + chosen.Dates[0].Format("2 January 2006")
				}
			},
		}).ID("due"),
		status)
}
```

## API

### NewDatePicker

```go
func NewDatePicker(props DatePickerProps) Element
```

### DatePickerProps

```go
type DatePickerProps struct {
	Options           DatePickerOptions
	Placeholder       string
	Disabled, Invalid bool
	OnChange          func(CalendarSelection)
	OnOpenChange      func(bool)
}
```

### DatePickerOptions

```go
type DatePickerOptions struct {
	Calendar CalendarOptions
	Format   func(CalendarSelection) string
	KeepOpen bool
	// contains filtered or unexported fields
}
```

DatePickerOptions 由轮廓样式的触发器、锚定的弹出框和 Calendar 组成。Calendar 的民用日期语义与 CalendarOptions 相同。选择单个日期后会关闭弹出窗口，除非 KeepOpen 为 true。范围模式和多选模式会保持打开，以便用户调整选择；按 Escape 或点击外部区域可将其关闭。Format 接收选择内容的副本。无论 Format 如何设置，值为空时都会使用 Widget.Placeholder（默认为“选择日期”）。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection 是日历 Change 事件的值。Dates 是经过复制和排序的选择内容。在范围模式下，From 和 To 还会公开两个端点；用户正在选择范围终点时，To 为零值。

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker 会锚定并打开弹出窗口，同时将焦点置于其中的日历。每次打开时都会显示所选日期所在的月份（如果值为空，则显示配置的月份）。

要在终端中查看此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker`，并使用上述任意名称。
