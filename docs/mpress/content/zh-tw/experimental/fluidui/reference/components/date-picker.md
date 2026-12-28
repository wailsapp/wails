---
title: "日期選擇器"
description: "日期選擇器是一個按鈕，按下後會在彈出視窗中開啟日曆，並在按鈕上顯示所選日期。"
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="一個顯示「選擇到期日」的按鈕，其下方開啟了日曆彈出視窗，顯示 2026 年 10 月；按鈕下方一行顯示「尚未選擇日期」" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="一個顯示「選擇到期日」的按鈕，其下方開啟了日曆彈出視窗，顯示 2026 年 10 月；按鈕下方一行顯示「尚未選擇日期」" width="420" height="515">
</figure>

## 範例

以下是繪製上圖的程式碼。它會傳回一個`Element`，可放在視窗樹中任何接受此型別的位置。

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

DatePickerOptions 由外框樣式的觸發元件、錨定的彈出視窗和 Calendar 組成。Calendar 的民用日期語意與 CalendarOptions 相同。選擇單一日期後會關閉彈出視窗，除非 KeepOpen 為 true。範圍和多選模式會保持開啟，讓使用者可以調整選取內容；按下 Escape 或點擊外部則會關閉。Format 會收到選取內容的副本。無論 Format 為何，空值都會使用 Widget.Placeholder（預設為「選擇日期」）。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection 是日曆 Change 事件的值。Dates 是經過複製並排序的選取內容。在範圍模式中，From 和 To 也會提供端點；使用者正在選擇範圍終點時，To 為零值。

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker 會錨定並開啟彈出視窗，並將焦點移至其中的日曆。每次開啟時都會顯示所選日期的月份；若值為空，則顯示設定的月份。

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker`。
