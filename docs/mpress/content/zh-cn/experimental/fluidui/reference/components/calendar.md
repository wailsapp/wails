---
title: "日历"
description: "日历显示一个月，并允许用户选择一天、多天或一个日期范围。NewCalendarControls 会添加月份和年份下拉列表。"
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="2026 年 10 月的日历，带有月份和年份下拉列表，日期 12 至 16 作为一个范围突出显示，下方是“选择日期范围”一行文字" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="2026 年 10 月的日历，带有月份和年份下拉列表，日期 12 至 16 作为一个范围突出显示，下方是“选择日期范围”一行文字" width="415" height="581">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可以放在窗口树中任何接受该值的位置。

```go
func calendarExample() fluidui.Element {
	status := fluidui.NewText("Pick a range", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewCalendarControls(fluidui.CalendarControlsProps{
			StartYear: 2025,
			EndYear:   2030,
			CalendarProps: fluidui.CalendarProps{
				Options: fluidui.CalendarOptions{
					Mode:       fluidui.CalendarRange,
					FixedWeeks: true,
					Month:      time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
					Selected: []time.Time{
						time.Date(2026, time.October, 12, 0, 0, 0, 0, time.UTC),
						time.Date(2026, time.October, 16, 0, 0, 0, 0, time.UTC),
					},
				},
				OnChange: func(chosen fluidui.CalendarSelection) {
					status.Widget.Text = fmt.Sprintf("%d days selected", len(chosen.Dates))
				},
			},
		}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(280), NoShrink: true}),
		status)
}
```

## API

### NewCalendar

```go
func NewCalendar(props CalendarProps) Element
```

### CalendarProps

```go
type CalendarProps struct {
	Options       CalendarOptions
	Disabled      bool
	OnChange      func(CalendarSelection)
	OnMonthChange func(time.Time)
}
```

### CalendarOptions

```go
type CalendarOptions struct {
	// WeekStartsOnExplicit preserves Sunday when a UI locale is installed.
	WeekStartsOnExplicit bool

	Month, Today                    time.Time
	Mode                            CalendarSelectionMode
	Selected                        []time.Time
	MinDate, MaxDate                time.Time
	DisabledDate                    func(time.Time) bool
	Formatters                      CalendarFormatters
	WeekStartsOn                    time.Weekday
	HideOutsideDays, FixedWeeks     bool
	Required, ExcludeDisabled       bool
	ShowWeekNumbers, HideNavigation bool
	// CellSize defaults to 32 logical pixels. ISOWeek uses Monday and the
	// first week containing January 4; otherwise FirstWeekContainsDate
	// defaults to 1 and WeekStartsOn determines the week boundary.
	CellSize              float64
	ISOWeek               bool
	FirstWeekContainsDate int
	// Formatters takes precedence over these callbacks retained from the
	// published Windows API. Prefer Formatters in new code.
	FormatMonth   func(time.Time) string
	FormatWeekday func(time.Weekday) string
	FormatDay     func(time.Time) string
	WeekNumber    func(time.Time) string
	// PaintDay replaces the day label within the cell's clip, after the
	// themed selection/focus background. It must not mutate the UI.
	PaintDay func(*Renderer, Rect, CalendarDayState)
	// ResetOnSelect starts a pending range on its first click and after each
	// complete range, matching react-day-picker's resetOnSelect option.
	ResetOnSelect bool

}
```

CalendarOptions 用于配置单月日历。日期采用民用历法的年、月、日（输入的时区和时刻不影响比较）。返回的日期为 UTC 午夜。Month 默认取第一个选中日期所在的月份，其次取 Today；Today 在添加该组件时默认取本地当前日期。在单选模式下，Selected 最多包含一个日期；在多选模式下可包含任意数量的日期；在范围模式下则包含起始日期和可选的结束日期。选择范围时，第一次点击会选中一个完整的单日范围；之后的点击会调整范围端点。默认显示当月之外的日期。FixedWeeks 会预留六行，避免月份切换时高度发生变化。自然尺寸的宽度为248px，其中日期单元格为边长32px 的正方形。按 Tab 键会依次聚焦上个月、下个月和当前活动日期，并跳过不可用的箭头；如果整个日期网格均已禁用，也会跳过该网格。UI.Focus(calendarID) 聚焦日期网格；生成的按钮分别使用 calendarID+"::previous" 和 calendarID+"::next"。

### NewCalendarControls

```go
func NewCalendarControls(props CalendarControlsProps) Element
```

### CalendarControlsProps

```go
type CalendarControlsProps struct {
	CalendarProps
	StartYear, EndYear int
	MonthNames         []string
}
```

CalendarControlsProps 会将保留状态的日历标题替换为月份和年份选择器。子日历的 ID 为 id+"::calendar"，供 UI 日历操作使用。包含首尾年份的年份范围默认从 Today 向前和向后各延伸100年，并与 MinDate/MaxDate 的范围取交集。构造时会复制 MonthNames。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection 是日历 Change 事件的值。Dates 是经过复制和排序的选择结果。在范围模式下，From 和 To 还会提供范围端点；用户正在选择范围的结束日期时，To 为零值。

要在终端中阅读此 API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`，并使用上面的任意名称。
