---
title: "박스 모델"
description: "박스 모델 다이어그램은 브라우저 개발자 도구처럼 요소의 마진, 테두리, 패딩 및 콘텐츠 크기를 중첩된 박스로 보여 줍니다."
slug: "experimental/fluidui/reference/components/box-model"
sourcePath: "experimental/fluidui/reference/components/box-model.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/box-model-dark.webp?theme=dark" alt="320 × 96 크기의 콘텐츠 박스 주위를 둘러싼, 마진, 테두리 및 패딩으로 표시된 중첩 박스" width="817" height="352">
<img src="/assets/fluidui/reference/box-model-light.webp?theme=light" alt="320 × 96 크기의 콘텐츠 박스 주위를 둘러싼, 마진, 테두리 및 패딩으로 표시된 중첩 박스" width="817" height="352">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이면 어디든 배치할 수 있습니다.

```go
func boxModelExample() fluidui.Element {
	return fluidui.NewBoxModel(&fluidui.BoxModelValues{
		Present: true,
		Margin:  [4]float64{16, 24, 16, 24},
		Border:  [4]float64{1, 1, 1, 1},
		Padding: [4]float64{12, 16, 12, 16},
		Width:   320,
		Height:  96,
	}).WithFlex(fluidui.FlexStyle{Height: fluidui.Px(220), NoShrink: true})
}
```

## API

### NewBoxModel

```go
func NewBoxModel(values *BoxModelValues) Element
```

NewBoxModel은 애플리케이션이 제자리에서 업데이트한 후 호스트를 무효화하는 \*values의 중첩된 마진, 테두리, 패딩 및 콘텐츠 박스를 그립니다. Hover가 설정된 경우 링 위에 포인터를 올리면 OnHover를 통해 해당 영역을 "margin", "border", "padding", "content" 또는 ""로 보고합니다.

### BoxModelValues

```go
type BoxModelValues struct {
	Margin, Border, Padding [4]float64
	Width, Height           float64
	Present                 bool
	// Position names the element's position when it is not static, for the
	// diagram's caption.
	Position string
}
```

BoxModelValues는 박스 모델 다이어그램이 보여 주는 값, 즉 사용된 위쪽, 오른쪽, 아래쪽, 왼쪽 가장자리와 콘텐츠 크기를 나타냅니다. 박스가 없는 요소에서는 Present가 false입니다.

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBoxModel`을 실행하세요.
