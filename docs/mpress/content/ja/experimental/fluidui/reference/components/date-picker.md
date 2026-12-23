---
title: "日付ピッカー"
description: "日付ピッカーは、ポップアップでカレンダーを開き、選択した日付をボタン上に表示するボタンです。"
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="「期限を選択」と表示されたボタン。その下に開いたカレンダーのポップアップには 2026 年10月が表示され、さらにその下には「日付が選択されていません」と表示されている" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="「期限を選択」と表示されたボタン。その下に開いたカレンダーのポップアップには 2026 年10月が表示され、さらにその下には「日付が選択されていません」と表示されている" width="420" height="515">
</figure>

## 例

上の画像は、次のコードで描画したものです。このコードは `Element` を返します。これは、ウィンドウのツリーで同じ型の値を受け取る任意の場所に配置できます。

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

DatePickerOptions は、アウトライン形式のトリガー、トリガーに固定されたポップオーバー、Calendar を組み合わせます。Calendar の暦日セマンティクスは CalendarOptions と同じです。単一日付の選択では、KeepOpen が true でない限りポップアップが閉じます。範囲選択モードと複数選択モードでは、ユーザーが選択を調整できるようポップアップは開いたままになります。Escape キーを押すか外側をクリックすると閉じます。Format には選択内容のコピーが渡されます。値が空の場合は、Format に関係なく Widget.Placeholder（デフォルトは「日付を選択」）が使用されます。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection は、カレンダーの Change イベントの値です。Dates は、コピーされて並べ替えられた選択内容です。範囲選択モードでは、From と To で両端の日付も公開されます。ユーザーが範囲の終了日を選択している間、To はゼロ値です。

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker はポップアップをトリガーに固定して開き、そのカレンダーにフォーカスを移します。開くたびに、選択した日付の月が表示されます。値が空の場合は、設定された月が表示されます。

ターミナルでこの API を確認するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker` を実行します。
