---
title: "달력"
description: "달력은 한 달을 표시하며 사용자가 하루, 여러 날 또는 기간을 선택할 수 있게 합니다. NewCalendarControls는 월 및 연도 드롭다운을 추가합니다."
slug: "experimental/fluidui/reference/components/calendar"
sourcePath: "experimental/fluidui/reference/components/calendar.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/calendar-dark.webp?theme=dark" alt="월 및 연도 드롭다운이 있고 12일부터 16일까지가 기간으로 강조 표시된 2026년 10월 달력. 아래에는 Pick a range 문구가 있음" width="415" height="581">
<img src="/assets/fluidui/reference/calendar-light.webp?theme=light" alt="월 및 연도 드롭다운이 있고 12일부터 16일까지가 기간으로 강조 표시된 2026년 10월 달력. 아래에는 Pick a range 문구가 있음" width="415" height="581">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 넣을 수 있습니다.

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

CalendarOptions는 한 달짜리 달력을 구성합니다. 날짜에는 민간력의 연도, 월, 일을 사용하며 입력 시간대와 시각은 비교에 영향을 주지 않습니다. 반환되는 날짜는 UTC 자정입니다. Month의 기본값은 첫 번째 선택 날짜이고, 선택 날짜가 없으면 Today입니다. Today의 기본값은 위젯을 추가할 때의 현지 현재 날짜입니다. Selected에는 단일 모드에서 최대 하나의 날짜, 다중 모드에서 임의 개수의 날짜, 기간 모드에서 시작일과 선택적 종료일이 포함됩니다. 기간을 처음 클릭하면 하루짜리 완전한 기간이 선택되며, 이후 클릭으로 양 끝점을 조정합니다. 기본적으로 현재 달에 속하지 않는 날짜도 표시됩니다. FixedWeeks는 6개 행을 확보하여 월이 바뀔 때 높이가 달라지지 않게 합니다. 기본 크기는 너비 248px이며, 날짜 셀은 한 변이 32px인 정사각형입니다. Tab 키를 누르면 이전 달, 다음 달, 활성 날짜 순으로 이동하며, 사용할 수 없는 화살표와 모든 날짜가 비활성화된 그리드는 건너뜁니다. UI.Focus(calendarID)는 날짜 그리드를 대상으로 하며, 생성된 버튼은 calendarID+"::previous"와 calendarID+"::next"를 사용합니다.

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

CalendarControlsProps는 유지형 달력의 캡션을 월/연도 선택기로 바꿉니다. UI 달력 작업에서 하위 달력의 ID는 id+"::calendar"입니다. 양 끝을 포함하는 연도 범위의 기본값은 Today를 기준으로 앞뒤 각각 100년입니다. 이 범위는 MinDate/MaxDate와의 교집합으로 제한됩니다. MonthNames는 생성 시 복사됩니다.

### CalendarSelection

```go
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}
```

CalendarSelection은 달력 Change 이벤트의 값입니다. Dates는 복사한 뒤 정렬한 선택 항목입니다. 기간 모드에서는 From과 To도 양 끝점을 노출하며, 사용자가 기간의 종료일을 선택하는 동안 To는 0 값입니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCalendar`을 실행하세요.
