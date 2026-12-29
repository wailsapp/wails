---
title: "색상 선택기"
description: "색상 선택기는 채도·명도 사각형과 색조 슬라이더에서 색상을 선택하며, 16진수 입력 필드와 선택적 알파를 제공합니다. NewColorPicker는 요소로 변환할 수 있는 컨트롤러를 반환합니다."
slug: "experimental/fluidui/reference/components/color-picker"
sourcePath: "experimental/fluidui/reference/components/color-picker.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/color-picker-dark.webp?theme=dark" alt="보라색 채도 사각형, 색조 슬라이더, 7C3AED가 표시된 16진수 필드가 있고, 그 아래에 Accent #7C3AED 줄이 있는 색상 선택기" width="403" height="408">
<img src="/assets/fluidui/reference/color-picker-light.webp?theme=light" alt="보라색 채도 사각형, 색조 슬라이더, 7C3AED가 표시된 16진수 필드가 있고, 그 아래에 Accent #7C3AED 줄이 있는 색상 선택기" width="403" height="408">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이면 어디든 배치할 수 있습니다.

```go
func colorPickerExample() fluidui.Element {
	status := fluidui.NewText("Accent #7C3AED", fluidui.TextProps{})
	picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Color: color.NRGBA{R: 0x7c, G: 0x3a, B: 0xed, A: 0xff},
		OnCommit: func(c color.NRGBA) {
			status.Widget.Text = fmt.Sprintf("Accent #%02X%02X%02X", c.R, c.G, c.B)
		},
	})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		picker.Element("accent"),
		status)
}
```

## API

### NewColorPicker

```go
func NewColorPicker(options ColorPickerOptions) *ColorPicker
```

NewColorPicker는 16진수 필드가 있는 색조·채도·명도 선택기이며, 초기값은 options.Color입니다. Element를 사용하거나 AddTree용 Widgets를 사용해 트리에 배치하고, Color와 SetColor로 색상을 읽거나 설정합니다.

### ColorPickerOptions

```go
type ColorPickerOptions struct {
	Color              color.NRGBA
	Alpha, Compact     bool
	OnChange, OnCommit func(color.NRGBA)
}
```

ColorPickerOptions는 GPU로 그리는 HSV 선택기를 구성합니다. Alpha를 사용하면 불투명도 그라데이션과 8자리 16진수 값을 사용할 수 있습니다. Compact는 클릭하면 팝오버에서 선택기가 열리는 색상 견본/16진수 필드를 표시합니다. OnChange는 편집 중 변경 사항을 실시간으로 알리고, OnCommit은 완료된 포인터 제스처, 키보드 단계 조작 또는 유효한 16진수 편집을 알립니다. 포인터 조작을 취소하면 커밋하지 않고 제스처 시작 시점의 색상으로 복원합니다.

### ColorPicker

```go
type ColorPicker struct {
	// contains filtered or unexported fields
}
```

ColorPicker는 마운트된 선택기 하나를 위한 렌더러 독립적 상태입니다. Widgets는 이를 하나의 UI 트리에 바인딩합니다. 모든 메서드와 콜백은 해당 UI의 goroutine을 사용합니다.

#### 메서드

```go
func (p *ColorPicker) BindValue(r Ref[string]) (unbind func(), err error)
```

BindValue는 Element.BindValue가 컨트롤에 수행하는 것처럼 선택기와 r을 16진수 색상으로 양방향 연결합니다. 선택기는 Element가 아니라 Widgets를 통해 트리에 접근하므로, Widgets가 등록된 후 UI 스레드에서 이 메서드를 호출합니다. 값이 비어 있으면 색상을 그대로 유지합니다.

```go
func (p *ColorPicker) Color() color.NRGBA
```

```go
func (p *ColorPicker) Element(id string) Element
```

Element는 다른 요소와 마찬가지로 트리에 배치할 수 있는 선택기 요소이며, id를 해당 ID로 사용합니다. 선택기는 트리가 추가되는 UI에 바인딩됩니다. Widgets와 마찬가지로 한 번에 하나의 마운트된 트리에서만 사용할 수 있습니다.

```go
func (p *ColorPicker) Open()
```

Open은 Compact 선택기의 팝오버를 색상 견본 아래에 표시하거나 닫습니다.

```go
func (p *ColorPicker) SetColor(value color.NRGBA)
```

SetColor는 콜백을 호출하지 않고 선택기를 업데이트합니다. 무채색은 마지막 색조를 유지하므로 흰색이나 검은색을 통과해 드래그해도 색조가 재설정되지 않습니다.

```go
func (p *ColorPicker) Widgets(app *UI, id, parent string) []*Widget
```

Widgets는 AddTree 또는 Replace에 사용할 부모 우선 순서의 정의를 반환합니다. 첫 번째 위젯은 flex 컨테이너이며, 호출자가 위치와 너비를 변경할 수 있습니다. 각 ColorPicker 인스턴스는 한 번에 하나의 마운트된 트리에만 바인딩합니다.

터미널에서 이 API를 읽으려면 위에 나온 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewColorPicker`을 실행합니다.
