---
title: "行事曆"
description: "行事曆會顯示一個月份，讓使用者選擇一天、多天或一段日期範圍。NewCalendarControls 會加入月份與年份下拉式選單。"
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="2026 年 10 月的行事曆，含月份與年份下拉式選單，並將 12 日至 16 日反白為日期範圍；下方顯示「選擇日期範圍」" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="2026 年 10 月的行事曆，含月份與年份下拉式選單，並將 12 日至 16 日反白為日期範圍；下方顯示「選擇日期範圍」" width="415" height="581">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，你可以將其放在視窗樹中任何接受此值的位置。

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

CalendarOptions 用於設定單月行事曆。日期採用民用曆的年、月、日（輸入的時區與時間不影響比較）。傳回的日期為 UTC 午夜。Month 預設為第一個選取日期所在的月份，其次為 Today；Today 預設為小工具加入時的本機當日日期。在單選模式下，Selected 最多包含一個日期；在多選模式下可包含任意數量的日期；在範圍模式下則包含起始日期及選填的結束日期。在範圍模式中，第一次按一下會選取完整的一天範圍；之後按一下會調整範圍端點。預設會顯示相鄰月份的日期。FixedWeeks 會保留六列，避免切換月份時高度改變。自然尺寸為寬 248px，每個日期儲存格為 32px 的正方形。按 Tab 鍵會依序移至上個月、下個月及作用中的日期，並略過不可用的箭頭和所有日期皆停用的網格。UI.Focus(calendarID) 會將焦點移至日期網格；產生的按鈕分別使用 calendarID+"::previous" 與 calendarID+"::next"。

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

CalendarControlsProps 會將保留狀態之行事曆的標題替換為月份／年份選擇器。子行事曆的 ID 為 id+"::calendar"，供 UI 行事曆操作使用。年份範圍包含起訖年份，預設為 Today 前後各 100 年，並會與 MinDate/MaxDate 的範圍取交集。建構時會複製 MonthNames。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection 是行事曆 Change 事件的值。Dates 是經複製並排序的選取項目。在範圍模式中，From 與 To 也會提供端點；使用者正在選擇範圍結束日期時，To 為零值。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`，並使用上述任一名稱。
