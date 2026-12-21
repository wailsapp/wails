---
title: "콤보박스"
description: "콤보박스는 사용자가 입력할수록 제안 목록이 좁혀지는 텍스트 입력 필드입니다. 긴 목록에 적합하며 선택을 지울 수 있습니다."
slug: "experimental/fluidui/reference/components/combobox"
sourcePath: "experimental/fluidui/reference/components/combobox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/combobox-dark.webp?theme=dark" alt="Search a framework 자리표시자가 있고 그 아래에 목록이 열린 콤보박스. 목록에는 Wails, Gio, Ebitengine, Fyne이 표시되어 있습니다." width="487" height="315">
<img src="/assets/fluidui/reference/combobox-light.webp?theme=light" alt="Search a framework 자리표시자가 있고 그 아래에 목록이 열린 콤보박스. 목록에는 Wails, Gio, Ebitengine, Fyne이 표시되어 있습니다." width="487" height="315">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func comboboxExample() fluidui.Element {
	status := fluidui.NewText("Search a framework", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(300)},
		fluidui.NewCombobox(fluidui.ComboboxProps{
			Placeholder: "Search a framework",
			Options: fluidui.ComboboxOptions{
				ShowClear:     true,
				AutoHighlight: true,
				Options: []fluidui.ComboboxOption{
					{Value: "wails", Text: "Wails"},
					{Value: "gio", Text: "Gio"},
					{Value: "ebiten", Text: "Ebitengine"},
					{Value: "fyne", Text: "Fyne"},
				},
			},
			OnChange: func(choice fluidui.ComboboxSelection) { status.Widget.Text = "Selected: " + choice.Text },
		}).ID("framework"),
		status)
}
```

## API

### NewCombobox

```go
func NewCombobox(props ComboboxProps) Element
```

### ComboboxProps

```go
type ComboboxProps struct {
	Options            ComboboxOptions
	Placeholder        string
	Disabled, Invalid  bool
	OnChange, OnCommit func(ComboboxSelection)
	OnQueryChange      func(string)
	OnOpenChange       func(bool)
}
```

### ComboboxOptions

```go
type ComboboxOptions struct {
	Options                    []ComboboxOption
	Selected, Query, EmptyText string
	ShowClear, AutoHighlight   bool
	DisableLoop                bool
	MaxHeight                  float64
	Filter                     func(ComboboxOption, string) bool
	// contains filtered or unexported fields
}
```

ComboboxOptions는 편집 가능한 단일 선택 콤보박스를 구성합니다. Selected는 확정된 Value이고, Query는 편집 가능한 레이블입니다. 생성된 ID+"::input"은 일반적인 텍스트 선택, 편집 기록 및 클립보드 기능을 지원합니다. Add를 호출한 후에는 Selected나 Query에 직접 할당하지 말고 setter를 사용하세요.

필터링은 옵션 순서를 유지하며 레이블과 Keywords를 대상으로 대소문자를 구분하지 않는 부분 문자열 일치를 사용합니다. Filter를 사용하면 로캘을 고려한 일치 방식이나 다른 정책을 제공할 수 있습니다. 이 기본 동작은 Intl.Collator의 로캘 규칙을 재현하지 않습니다. MaxHeight는 스크롤 가능한 목록의 높이를 제한합니다(기본값: 논리 픽셀 348개). AutoHighlight는 입력 중 활성화된 첫 번째 결과를 선택합니다. 그렇지 않으면 화살표 키와 포인터 이동으로만 결과가 강조 표시됩니다. 탐색은 기본적으로 순환합니다.

### ComboboxOption

```go
type ComboboxOption struct {
	Value, Text string
	Icons       IconSlots
	Disabled    bool
	Keywords    []string
}
```

ComboboxOption은 하나의 선택 항목입니다. Value는 비어 있지 않고 고유해야 하며, Text의 기본값은 Value입니다. 비활성화된 선택 항목은 계속 표시되지만 선택할 수 없습니다.

### ComboboxSelection

```go
type ComboboxSelection struct{ Value, Text string }
```

ComboboxSelection은 확정된 선택 항목의 변경 불가능한 스냅샷입니다. 선택을 지우면 두 필드 모두 비게 되며, 강조 표시된 결과는 선택 항목이 아닙니다.

### UI.OpenCombobox

```go
func (ui *UI) OpenCombobox(id string) error
```

OpenCombobox는 키보드 포커스를 입력 필드에 유지한 채 연결된 목록을 엽니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCombobox`을 실행하세요.
