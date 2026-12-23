---
title: "캐러셀"
description: "캐러셀은 드래그하거나 화살표 키 또는 버튼을 사용해 가로로 스크롤하는 슬라이드 행입니다. 반복해서 순환하거나 세로로 실행할 수 있으며, 한 번에 여러 슬라이드를 표시할 수도 있습니다."
slug: "experimental/fluidui/reference/components/carousel"
sourcePath: "experimental/fluidui/reference/components/carousel.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/carousel-dark.webp?theme=dark" alt="캐러셀 안에 있는 Mountains라는 제목의 카드, 4장 중 1번째 사진이며 양옆에 원형 이전 화살표 버튼과 원형 다음 화살표 버튼이 있음" width="830" height="280">
<img src="/assets/fluidui/reference/carousel-light.webp?theme=light" alt="캐러셀에 있는 Mountains라는 제목의 카드. 4장 중 1번째 사진이며, 양옆에 둥근 이전 화살표 버튼과 둥근 다음 화살표 버튼이 있습니다." width="830" height="280">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func carouselExample() fluidui.Element {
	var slides []fluidui.Element
	for i, title := range []string{"Mountains", "Lakes", "Forests", "Deserts"} {
		slides = append(slides, fluidui.NewCard(fluidui.CardProps{Title: title, Description: fmt.Sprintf("Photo %d of 4", i+1)},
			fluidui.NewText("Drag, use the arrow keys or press a button.", fluidui.TextProps{}).ID(fmt.Sprintf("caption-%d", i))).ID(fmt.Sprintf("slide-%d", i)))
	}
	// The buttons sit 16px outside the slides, so leave room for them.
	return fluidui.NewFlex(fluidui.FlexStyle{Padding: fluidui.Edges{Left: 48, Right: 48}},
		fluidui.NewCarousel(fluidui.CarouselProps{Options: fluidui.CarouselOptions{Loop: true}}, slides...).
			WithFlex(fluidui.FlexStyle{Grow: 1, Height: fluidui.Px(160)}))
}
```

## API

### NewCarousel

```go
func NewCarousel(props CarouselProps, slides ...Element) Element
```

### CarouselProps

```go
type CarouselProps struct {
	Options  CarouselOptions
	OnChange func(CarouselState)
}
```

### CarouselOptions

```go
type CarouselOptions struct {
	Vertical, Loop, HideControls bool
	ReducedMotion                bool
	Gap                          float64
	Index                        int
	Align                        CarouselAlign
}
```

CarouselOptions는 캐러셀의 직계 자식을 상태가 유지되는 슬라이드로 구성합니다. Bounds는 슬라이드가 잘려 표시되는 뷰포트를 나타냅니다. 표준 32px 탐색 버튼은 뷰포트 바깥쪽 16px 지점에 배치되므로, 주변 레이아웃에서 양쪽에 각각 48px의 공간을 확보하세요. Gap의 기본값은 논리 픽셀 16입니다. 슬라이드의 FlexStyle.Basis는 간격을 포함한 슬롯 크기를 제어하며, auto는 뷰포트를 채웁니다. Percent(50)를 사용하면 슬라이드 두 개가 들어갑니다. Index는 0부터 시작하는 스냅 위치입니다. 끝부분에서 콘텐츠가 영역 안에 맞춰지면 여러 슬라이드가 하나의 스냅 위치에 포함될 수 있습니다. 탐색이나 크기 조절로 슬라이드가 이동해도 슬라이드의 위젯 상태는 유지됩니다. 마우스 드래그에는 속도에 따라 최종 위치가 결정되는 스프링을 사용합니다. ReducedMotion이 로컬 또는 UI에 설정되어 있지 않으면 탐색 버튼, 키 및 ScrollCarouselTo에 애니메이션이 적용됩니다. 모션 감소가 설정되면 포인터 이동을 그대로 따라가며 즉시 최종 위치에 정착합니다. 자동 재생 기능은 없습니다.

### CarouselState

```go
type CarouselState struct {
	Index, Count         int
	CanPrevious, CanNext bool
}
```

CarouselState는 현재 스냅 인덱스, 스냅 개수 및 탐색 가능 여부를 나타냅니다. 여러 슬라이드가 한 번에 들어가면 Count가 슬라이드 수보다 작을 수 있습니다. Carousel Change 이벤트는 선택한 슬라이드가 변경된 후 이 값을 전달합니다.

### CarouselAlign

```go
type CarouselAlign uint8
```

CarouselAlign은 스냅 지점에서 슬라이드의 위치를 제어합니다. 반복되지 않는 캐러셀은 양쪽 끝에서 콘텐츠를 영역 안에 맞추므로 끝에 빈 여백이 생기지 않습니다.

```go
const (
	CarouselCenter CarouselAlign = iota
	CarouselStart
	CarouselEnd
)
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCarousel`을 실행하세요.
