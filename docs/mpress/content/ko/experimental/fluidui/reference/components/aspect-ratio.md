---
title: "종횡비"
description: "종횡비 상자는 높이를 너비에 비례하게 유지하므로 동영상이나 이미지가 어떤 크기에서도 형태를 유지합니다. 자식 요소가 .Fill()을 사용하면 상자를 가득 채웁니다."
slug: "experimental/fluidui/reference/components/aspect-ratio"
sourcePath: "experimental/fluidui/reference/components/aspect-ratio.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/aspect-ratio-dark.webp?theme=dark" alt="16 : 9 텍스트가 있고 높이보다 너비가 넓으며 16 대 9 비율인 카드" width="503" height="308">
<img src="/assets/fluidui/reference/aspect-ratio-light.webp?theme=light" alt="16 : 9 텍스트가 있고 높이보다 너비가 넓으며 16 대 9 비율인 카드" width="503" height="308">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 넣을 수 있습니다.

```go
func aspectRatioExample() fluidui.Element {
	// The box is 16:9 whatever its width, so a picture placed in it never jumps.
	return fluidui.NewAspectRatio(16.0/9,
		fluidui.NewCard(fluidui.CardProps{},
			fluidui.NewTypography("16 : 9", fluidui.TypographyProps{Style: fluidui.Heading2})).ID("poster").Fill()).ID("video").
		WithWidth(fluidui.Px(320))
}
```

## API

### NewAspectRatio

```go
func NewAspectRatio(ratio float64, children ...Element) Element
```

터미널에서 이 API를 읽으려면 위의 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAspectRatio`을 실행하세요.
