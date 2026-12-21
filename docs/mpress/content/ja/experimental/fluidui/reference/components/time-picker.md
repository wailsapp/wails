---
title: "時刻ピッカー"
description: "時刻ピッカーでは、矢印キーまたは文字入力を使って、時刻をフィールドごとに編集できます。精度は時、分、秒のいずれかに設定できます。"
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="時と分のセグメントで 07:30 を表示する時刻フィールド。その下に「アラーム時刻 07:30」と表示されています" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="時と分のセグメントで 07:30 を表示する時刻フィールド。その下に「アラーム時刻 07:30」と表示されています" width="302" height="137">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、これを受け取るウィンドウツリー内の任意の場所に配置できます。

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

TimePickerProps は、ネイティブの時刻フィールドを構成します。Options には、制御対象の値、精度、時刻表記、および省略可能なロケール形式設定を指定します。OnChange は、フォーカスが外れたとき、Enter、Up/Down、ホイール、およびステッパーによる変更を含め、値が確定されると発生します。OnCommit は、明示的な Enter による確定とステップ操作の完了も通知します。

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

TimePickerOptions は、ネイティブの時刻フィールドを設定します。Value はアプリケーションによって制御され、ユーザーが有効な入力を確定するか、ステップ操作用のコントロールを押した場合にのみ変更されます。Precision のデフォルトは分です。Hour12 は AM/PM 付きの 12 時間制時計を表示して受け付けますが、午前・午後の指定がない場合は 24 時間制の入力も受け付けます。

Format と Parse は、ロケールまたはプラットフォームに固有の表示形式と入力形式を提供します。Parse が nil の場合、デフォルトのパーサーは「15」、「15:04」、「15:04:05」、「3 PM」、「3:04 PM」、「3:04:05 PM」を受け付けます。前後の空白は省略可能で、午前・午後を示す接尾辞では大文字と小文字を区別しません。カスタムパーサーがゼロ値の TimeOfDay を返すことは有効です。範囲が無効な値は、使用される前に拒否されます。

このフィールドでは、入力、選択、クリップボード、元に戻す操作など、通常のテキスト編集を行えます。Enter で確定し、Escape で元に戻し、Up/Down で設定された精度単位のステップ操作を行います。無効な編集中の値は Widget.Invalid が設定された状態で表示され続け、Value を置き換えることはありません。

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay は、日付や場所を伴わない時計上の時刻です。各フィールドは個別に検証されます。Hour の範囲は 0..23、Minute と Second の範囲は 0..59 です。

### TimePrecision

```go
type TimePrecision string
```

TimePrecision は、時刻ピッカーが編集および表示する最小単位を選択します。それより小さい単位はゼロに正規化されるため、時単位の精度を持つ値では、分と秒は常にゼロになります。

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

ターミナルでこの API を参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker` を実行します。
