---
title: "カレンダー"
description: "カレンダーは1か月分を表示し、ユーザーが1日、複数の日、または期間を選択できるようにします。NewCalendarControlsを使用すると、月と年のドロップダウンが追加されます。"
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="月と年のドロップダウンがある2026年10月のカレンダー。Pick a rangeという行の上で、12日から16日までが期間として強調表示されています" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="月と年のドロップダウンがある2026年10月のカレンダー。Pick a rangeという行の上で、12日から16日までが期間として強調表示されています" width="415" height="581">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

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

CalendarOptionsは、1か月分のカレンダーを設定します。日付には暦上の年、月、日を使用します（入力のタイムゾーンと時刻は比較に影響しません）。返される日付はUTCの午前0時です。Monthのデフォルトは最初に選択された日付で、選択された日付がなければTodayです。Todayのデフォルトは、ウィジェットが追加された時点でのローカルの現在日です。Selectedには、単一選択モードでは最大1つの日付、複数選択モードでは任意の数の日付、期間選択モードでは開始日と省略可能な終了日が含まれます。期間選択では、最初のクリックで1日だけの完結した期間が選択され、それ以降のクリックで両端が調整されます。前月や翌月の日付はデフォルトで表示されます。FixedWeeksは6行を確保し、月が変わったときに高さが変化するのを防ぎます。自然サイズは幅248pxで、各日付セルは一辺32pxの正方形です。Tabキーを押すと、前月、翌月、アクティブな日付の順にフォーカスが移動します。使用できない矢印と、すべて無効な日付グリッドはスキップされます。UI.Focus(calendarID)は日付グリッドを対象とします。生成されるボタンにはcalendarID+"::previous"とcalendarID+"::next"が使用されます。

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

CalendarControlsPropsは、保持されるカレンダーのキャプションを月と年のセレクターに置き換えます。UIのカレンダー操作で使用する子カレンダーのIDはid+"::calendar"です。年の範囲は両端を含み、デフォルトではTodayの前後それぞれ100年です。この範囲とMinDate/MaxDateの共通部分が使用されます。MonthNamesは構築時にコピーされます。

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelectionは、カレンダーのChangeイベントの値です。Datesは、コピーして並べ替えられた選択内容です。期間選択モードでは、FromとToでも両端を参照できます。ユーザーが期間の終了日を選択している間、Toはゼロ値です。

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`を実行します。
