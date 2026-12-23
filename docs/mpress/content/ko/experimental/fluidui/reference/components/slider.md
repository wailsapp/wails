---
title: "슬라이더"
description: "슬라이더는 썸을 끌거나 화살표 키를 사용해 범위 안의 숫자를 고르는 컨트롤입니다. 단계에 맞춰 스냅할 수도 있습니다."
slug: "experimental/fluidui/reference/components/slider"
sourcePath: "experimental/fluidui/reference/components/slider.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/slider-dark.webp?theme=dark" alt="가로 슬라이더 둘. 첫 번째는 100 중 40에 있고 그 아래에 Volume: 40이라는 줄이 있으며, 두 번째는 트랙의 첫 삼분의 일에 조금 못 미치는 곳에 있는 모습" width="548" height="176">
<img src="/assets/fluidui/reference/slider-light.webp?theme=light" alt="가로 슬라이더 둘. 첫 번째는 100 중 40에 있고 그 아래에 Volume: 40이라는 줄이 있으며, 두 번째는 트랙의 첫 삼분의 일에 조금 못 미치는 곳에 있는 모습" width="548" height="176">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`를 반환하며, 창의 트리에서 요소를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func sliderExample() fluidui.Element {
	volume := fluidui.NewText("Volume: 40", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewSlider(fluidui.SliderProps{
			Value: 40,
			Max:   100,
			OnChange: func(v float64) {
				volume.Widget.Text = fmt.Sprintf("Volume: %.0f", v)
			},
		}),
		volume,
		fluidui.NewSlider(fluidui.SliderProps{Min: 0.5, Max: 2, Step: 0.25, Value: 1}))
}
```

## API

### NewSlider

```go
func NewSlider(props SliderProps) Element
```

### SliderProps

```go
type SliderProps struct {
	Value, Min, Max, Step float64
	Disabled, Invalid     bool
	OnChange, OnCommit    func(float64)
}
```

두 경계가 모두 영이면 SliderProps는 0..100 범위를 사용합니다. Step의 기본값은 1입니다.

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 넣어 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSlider`을 실행하세요.
