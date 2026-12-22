---
title: "時間選擇器"
description: "時間選擇器可讓使用者在單一文字欄位中透過輸入或使用向上鍵與向下鍵編輯一天中的時間。其精確度可設定為小時、分鐘或秒。"
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="顯示07:30的時間欄位，位於「鬧鐘時間：07:30」這一行上方" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="顯示07:30的時間欄位，位於「鬧鐘時間：07:30」這一行上方" width="302" height="137">
</figure>

## 範例

以下程式碼繪製了上圖。它會傳回`Element`，可放在視窗樹中任何接受此類項目的位置。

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

TimePickerProps 組合出原生的一天時間欄位。選項包含受控值、精度、小時制和選用的地區設定格式。提交值時會觸發 OnChange，包括失焦、Enter、Up/Down、滾輪及步進器變更。OnCommit 也會回報明確按下 Enter 及步進完成的情況。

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

TimePickerOptions 用於設定原生的一天時間欄位。Value 由應用程式控制，只有在使用者提交有效輸入或按下步進控制項時才會變更。Precision 預設為分鐘。Hour12 會以帶有 AM/PM 的12小時制顯示並接受輸入；未提供上下午標記時，仍允許輸入24小時制時間。

Format 和 Parse 用於提供地區設定或平台特定的顯示與輸入格式。Parse 為 nil 時，預設剖析器接受「15」、「15:04」、「15:04:05」、「3 PM」、「3:04 PM」和「3:04:05 PM」；前後可有空白，且上下午後綴不區分大小寫。自訂剖析器傳回零值 TimeOfDay 是有效的；無效範圍會在使用該值之前遭到拒絕。

此欄位支援一般文字編輯（輸入、選取、剪貼簿和復原）。Enter 會提交，Escape 會還原，Up/Down 則依設定的精度步進。無效草稿仍會顯示並將 Widget.Invalid 設為有效狀態，但絕不會取代 Value。

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay 是不含日期或地點的時鐘時間。各欄位會分別驗證：Hour 的範圍為0..23，Minute 和 Second 的範圍為0..59。

### TimePrecision

```go
type TimePrecision string
```

TimePrecision 選擇時間選擇器所編輯和顯示的最小單位。更小的單位會正規化為零，因此精度為小時的值，其分鐘和秒一律為零。

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

若要在終端機中閱讀此 API，請使用上述任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker`。
