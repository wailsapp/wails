---
title: "다이얼"
description: "다이얼은 끌거나 화살표 키를 사용해 범위 안의 숫자를 고르는 컨트롤로, 브러시 크기처럼 작은 공간에 두는 컨트롤에 적합합니다."
slug: "experimental/fluidui/reference/components/dial"
sourcePath: "experimental/fluidui/reference/components/dial.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/dial-dark.webp?theme=dark" alt="가운데로 맞춰진 원형 다이얼과 그 옆의 텍스트 Brush size: 50" width="268" height="114">
<img src="/assets/fluidui/reference/dial-light.webp?theme=light" alt="가운데로 맞춰진 원형 다이얼과 그 옆의 텍스트 Brush size: 50" width="268" height="114">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`를 반환하며, 창의 트리에서 요소를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func dialExample() fluidui.Element {
	size := fluidui.NewText("Brush size: 50", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 16, AlignItems: fluidui.AlignCenter},
		fluidui.NewDial(fluidui.SliderProps{
			Value: 50,
			Max:   100,
			OnChange: func(v float64) {
				size.Widget.Text = fmt.Sprintf("Brush size: %.0f", v)
			},
		}),
		size)
}
```

## API

### NewDial

```go
func NewDial(p SliderProps) Element
```

NewDial은 원형 다이얼로 그려지는 슬라이더입니다. 다이얼 위를 끌거나 슬라이더의 화살표 키, Home 키, End 키를 사용하세요. 값, 범위, 단계, 콜백은 Slider와 같습니다.

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

두 경계가 모두 영이면 SliderProps는 0..100 범위를 사용합니다. Step의 기본값은 1입니다.

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 넣어 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDial`을 실행하세요.
