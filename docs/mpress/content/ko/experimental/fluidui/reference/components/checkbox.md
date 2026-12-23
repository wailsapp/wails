---
title: "체크박스"
description: "체크박스는 켜짐 또는 꺼짐을 선택하는 컨트롤입니다. 하위 항목 중 일부만 선택된 상위 항목에는 불확정 상태도 사용할 수 있습니다."
slug: "experimental/fluidui/reference/components/checkbox"
sourcePath: "experimental/fluidui/reference/components/checkbox.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/checkbox-dark.webp?theme=dark" alt="레이블이 있는 체크박스 3개: 선택되지 않은 ‘이용 약관에 동의’, 선택된 ‘제품 소식 받기’, 불확정 상태를 나타내는 대시가 표시된 ‘모두 선택’. 그 아래에는 흐리게 표시된 ‘계속’ 버튼이 있음" width="371" height="240">
<img src="/assets/fluidui/reference/checkbox-light.webp?theme=light" alt="레이블이 있는 체크박스 3개: 선택되지 않은 ‘이용 약관에 동의’, 선택된 ‘제품 소식 받기’, 불확정 상태를 나타내는 대시가 표시된 ‘모두 선택’. 그 아래에는 흐리게 표시된 ‘계속’ 버튼이 있음" width="371" height="240">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func checkboxExample() fluidui.Element {
	next := fluidui.NewButton("Continue", fluidui.ButtonProps{Disabled: true})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{
				OnChange: func(accepted bool) { next.Widget.Disabled = !accepted },
			}).ID("terms"),
			fluidui.NewLabel("Accept the terms and conditions").For("terms")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Checked: true}).ID("news"),
			fluidui.NewLabel("Send me product news").For("news")),
		fluidui.NewFlex(fluidui.FlexStyle{Gap: 8, AlignItems: fluidui.AlignCenter},
			fluidui.NewCheckbox(fluidui.CheckboxProps{Indeterminate: true}).ID("some"),
			fluidui.NewLabel("Select all (some chosen)").For("some")),
		next)
}
```

## API

### NewCheckbox

```go
func NewCheckbox(props CheckboxProps) Element
```

### CheckboxProps

```go
type CheckboxProps struct {
	Checked, Disabled, Invalid bool
	// Indeterminate displays a mixed selection. Activation checks the checkbox
	// and clears this state. Ignored by switches.
	Indeterminate bool
	OnChange      func(bool)
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCheckbox`을 실행하세요.
