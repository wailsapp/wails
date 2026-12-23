---
title: "날짜 선택기"
description: "날짜 선택기는 팝업으로 달력을 여는 버튼이며, 선택한 날짜를 버튼에 표시합니다."
slug: "experimental/fluidui/reference/components/date-picker"
sourcePath: "experimental/fluidui/reference/components/date-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/date-picker-dark.webp?theme=dark" alt="마감일 선택이라고 표시된 버튼 아래에 달력 팝업이 열려 있고, 날짜를 선택하지 않음 문구 위에 10월 2026이 표시된 모습" width="420" height="515">
<img src="/assets/fluidui/reference/date-picker-light.webp?theme=light" alt="마감일 선택이라고 표시된 버튼 아래에 달력 팝업이 열려 있고, 날짜를 선택하지 않음 문구 위에 10월 2026이 표시된 모습" width="420" height="515">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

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

DatePickerOptions는 윤곽선 스타일의 트리거, 트리거에 고정된 팝오버, Calendar를 조합합니다. Calendar의 민간력 날짜 의미 체계는 CalendarOptions와 같습니다. 단일 날짜 선택에서는 KeepOpen이 true가 아닌 한 팝업이 닫힙니다. 범위 및 다중 선택 모드에서는 사용자가 선택을 조정할 수 있도록 팝업이 열린 상태로 유지되며, Escape 키를 누르거나 외부를 클릭하면 닫힙니다. Format에는 선택 항목의 복사본이 전달됩니다. 값이 비어 있으면 Format과 관계없이 Widget.Placeholder(기본값은 "날짜 선택")를 사용합니다.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection은 달력 Change 이벤트의 값입니다. Dates는 복사하여 정렬한 선택 항목입니다. 범위 모드에서는 From과 To로 양 끝점도 제공하며, 사용자가 범위의 끝을 선택하는 동안에는 To가 0 값입니다.

### UI.OpenDatePicker

```go
func (ui *UI) OpenDatePicker(id string) error
```

OpenDatePicker는 팝업을 트리거에 고정해 열고 팝업의 달력에 포커스를 둡니다. 팝업을 열 때마다 선택한 날짜의 월이 표시됩니다. 값이 비어 있으면 구성된 월이 표시됩니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDatePicker`을 실행하세요.
