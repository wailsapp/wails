---
title: "시간 선택기"
description: "시간 선택기는 화살표 키나 직접 입력을 사용해 하루 중 시간을 필드별로 편집합니다. 정밀도는 시간, 분 또는 초 단위로 설정할 수 있습니다."
slug: "experimental/fluidui/reference/components/time-picker"
sourcePath: "experimental/fluidui/reference/components/time-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/time-picker-dark.webp?theme=dark" alt="시 및 분 세그먼트로 07:30을 표시하는 시간 필드와 그 아래의 알람 시간 07:30 문구" width="302" height="137">
<img src="/assets/fluidui/reference/time-picker-light.webp?theme=light" alt="시 및 분 세그먼트로 07:30을 표시하는 시간 필드와 그 아래의 알람 시간 07:30 문구" width="302" height="137">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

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

TimePickerProps는 네이티브 하루 중 시간 필드를 구성합니다. Options에는 제어되는 값, 정밀도, 시간 표시 방식 및 선택적 로캘 형식 지정이 포함됩니다. OnChange는 포커스 해제, Enter, Up/Down, 휠 및 스테퍼 변경을 포함해 값이 확정될 때 호출됩니다. OnCommit은 명시적인 Enter 입력과 단계 조정 완료도 보고합니다.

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

TimePickerOptions는 네이티브 하루 중 시간 필드를 구성합니다. Value는 애플리케이션에서 제어하며, 사용자가 유효한 입력을 확정하거나 단계 조정 컨트롤을 누를 때만 변경됩니다. Precision의 기본값은 분입니다. Hour12는 AM/PM을 사용하는 12시간제 시계를 표시하고 입력받으며, 오전/오후 표시가 없으면 24시간제 입력도 허용합니다.

Format과 Parse는 로캘 또는 플랫폼별 표시 및 입력 방식을 제공합니다. Parse가 nil이면 기본 파서는 앞뒤 공백을 선택적으로 허용하고 대소문자를 구분하지 않는 오전/오후 접미사와 함께 "15", "15:04", "15:04:05", "3 PM", "3:04 PM", "3:04:05 PM"을 허용합니다. 사용자 지정 파서가 제로 값 TimeOfDay를 반환하는 것은 유효하며, 유효하지 않은 범위는 해당 값이 사용되기 전에 거부됩니다.

이 필드는 일반적인 텍스트 편집(입력, 선택, 클립보드 및 실행 취소)을 지원합니다. Enter는 변경 사항을 확정하고 Escape는 되돌리며, Up/Down은 구성된 정밀도 단위로 값을 조정합니다. 유효하지 않은 임시 입력은 Widget.Invalid가 설정된 상태로 계속 표시되며 Value를 대체하지 않습니다.

### TimeOfDay

```go
type TimeOfDay struct {
	Hour, Minute, Second int
}
```

TimeOfDay는 날짜나 위치 정보가 없는 시계상의 시간입니다. 각 필드는 독립적으로 검증됩니다. Hour의 범위는 0..23이고, Minute와 Second의 범위는 0..59입니다.

### TimePrecision

```go
type TimePrecision string
```

TimePrecision은 시간 선택기가 편집하고 표시하는 최소 단위를 선택합니다. 더 작은 단위는 0으로 정규화되므로 시간 단위 정밀도의 값은 항상 분과 초가 0입니다.

```go
const (
	TimePrecisionHour   TimePrecision = "hour"
	TimePrecisionMinute TimePrecision = "minute"
	TimePrecisionSecond TimePrecision = "second"
)
```

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTimePicker`을 실행하세요.
