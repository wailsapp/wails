---
title: "숫자 입력"
description: "숫자 입력은 키보드, 화살표 키 또는 필드에서 드래그하여 숫자를 편집합니다. 단위, auto와 같은 키워드, 증감 단위 및 제한을 지정할 수 있습니다."
slug: "experimental/fluidui/reference/components/number-input"
sourcePath: "experimental/fluidui/reference/components/number-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/number-input-dark.webp?theme=dark" alt="두 개의 숫자 입력. 첫 번째에는 px 단위 드롭다운과 함께 240이 표시되고, 두 번째에는 s 접미사와 함께 0.3이 표시되며, 그 아래 줄에는 Width: 240px가 표시됨" width="392" height="214">
<img src="/assets/fluidui/reference/number-input-light.webp?theme=light" alt="두 개의 숫자 입력. 첫 번째에는 px 단위 드롭다운과 함께 240이 표시되고, 두 번째에는 s 접미사와 함께 0.3이 표시되며, 그 아래 줄에는 Width: 240px가 표시됨" width="392" height="214">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func numberInputExample() fluidui.Element {
	status := fluidui.NewText("Width: 240px", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(240)},
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label: "Width",
			Value: fluidui.NumberValue{Number: 240, Unit: "px"},
			Units: []fluidui.NumberUnit{
				{Value: "px", Precision: 0, Factor: 1},
				{Value: "%", Precision: 1},
				{Value: "rem", Step: 0.1, Precision: 2, Factor: 16},
			},
			Keywords: []string{"auto"},
			Min:      fluidui.NumberLimit(0),
			OnCommit: func(v fluidui.NumberValue) { status.Widget.Text = "Width: " + v.String() },
		}),
		fluidui.NewNumberInput(fluidui.NumberInputOptions{
			Label:  "Duration",
			Value:  fluidui.NumberValue{Number: 0.3},
			Suffix: "s",
			Step:   0.05,
			Min:    fluidui.NumberLimit(0),
		}),
		status)
}
```

## API

### NewNumberInput

```go
func NewNumberInput(options NumberInputOptions) Element
```

NewNumberInput은 일반적으로 단위가 있는 숫자를 편집합니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*NumberInput에 접근합니다.

### NumberInputOptions

```go
type NumberInputOptions struct {
	ID, Parent  string
	Value       NumberValue
	Units       []NumberUnit
	Suffix      string
	Keywords    []string
	Min, Max    *float64
	Step        float64
	Precision   int
	AllowEmpty  bool
	Default     float64
	Placeholder string
	Label       string
	Description string
	Tooltip     string
	Disabled    bool
	Invalid     bool
	OnChange    func(NumberValue)
	OnCommit    func(NumberValue)
	OnText      func(string) bool
	Flex        *FlexStyle
}
```

NumberInputOptions는 선택적 단위가 옆에 배치되고 하나의 컨트롤로 결합된 숫자 필드를 구성합니다. Units는 드롭다운을 제공하며, 고정된 단위 하나에는 Suffix를 대신 사용합니다. 키워드는 auto처럼 숫자가 없는 값입니다. 키워드는 드롭다운에 추가되며, 키워드를 선택하면 단위를 다시 선택할 때까지 숫자 입력이 비활성화됩니다.

Step의 기본값은 1이며, Precision은 값이 유지할 최대 소수 자릿수입니다. 단, Step에 필요한 자릿수보다 적어지지는 않습니다. Min 또는 Max가 nil이면 해당 쪽의 제한이 없습니다. Value는 지정될 때가 아니라 입력하거나 드래그할 때 범위 내로 제한되므로, 파일에 저장된 범위 밖의 값도 그대로 표시됩니다.

OnChange는 제스처가 거치는 모든 값마다 실행되고 OnCommit은 제스처가 끝날 때 한 번 실행되므로, OnCommit 한 번이 실행 취소 단계 하나에 해당합니다. 드래그, 입력 편집, 화살표 키 누르기 및 휠의 각 눈금 이동은 각각 하나의 제스처입니다. 드래그 중 Escape를 누르면 값이 복원되며, 다른 경우와 마찬가지로 OnChange로 보고되고 OnCommit으로 마무리됩니다. 입력만 할 때는 Enter를 누르거나 필드에서 포커스를 벗어날 때까지 아무 이벤트도 실행되지 않습니다.

AllowEmpty를 사용하면 사용자가 필드를 비워 Empty 값을 만들 수 있으며, Default는 필드가 비어 있을 때 단계 조절을 시작할 값입니다. OnText는 calc(100% - 8px)처럼 값으로 해석되지 않는 입력 텍스트를 받습니다. true를 반환하면 이를 허용하고, 그렇지 않으면 수정할 텍스트를 그대로 둔 채 필드가 유효하지 않은 것으로 표시됩니다.

### NumberValue

```go
type NumberValue struct {
	Number  float64
	Unit    string
	Keyword string
	Empty   bool
}
```

NumberValue는 NumberInput이 보유하는 값입니다. 숫자와 단위, auto처럼 숫자가 없는 키워드 또는 AllowEmpty를 사용하는 경우 빈 값일 수 있습니다. Keyword가 설정되어 있거나 Empty가 true이면 Number와 Unit은 의미가 없습니다.

### NumberUnit

```go
type NumberUnit struct {
	Value, Label string
	Step         float64
	Precision    int
	Factor       float64
}
```

NumberUnit은 NumberInput의 단위 드롭다운에 있는 선택지 하나입니다. Value는 NumberValue에 담기는 값이자 사용자가 숫자 뒤에 입력하는 값이며, Label은 기본적으로 Value를 사용합니다. Step과 Precision은 이 단위에 대해 필드의 설정을 대체합니다. 예를 들어 rem의 변화 폭은 픽셀보다 작습니다. Factor는 목록 전체에서 공유하는 임의의 기준 단위에 대한 해당 단위의 크기입니다. 예를 들어 px는 1이고 rem은 16입니다. Factor가 있는 두 단위는 단위를 선택할 때나 1rem+4px 같은 수식을 입력할 때 서로 변환됩니다. Factor가 없는 단위는 숫자를 그대로 유지합니다.

### NumberLimit

```go
func NumberLimit(value float64) *float64
```

NumberLimit은 NumberInputOptions의 Min 또는 Max를 만듭니다.

### UI.AddNumberInput

```go
func (ui *UI) AddNumberInput(options NumberInputOptions) (*NumberInput, error)
```

AddNumberInput은 숫자 입력을 마운트하고 해당 컨트롤러를 반환합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNumberInput`을 실행합니다.
