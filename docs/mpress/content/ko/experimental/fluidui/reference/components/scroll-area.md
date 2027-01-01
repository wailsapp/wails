---
title: "스크롤 영역"
description: "스크롤 영역은 상자보다 큰 콘텐츠에 스크롤 막대와 휠, 터치 및 키보드 스크롤을 지원하는 스크롤 뷰포트를 제공합니다. 스크롤 오프셋을 보고하며 스크롤 위치를 지정할 수 있습니다."
slug: "experimental/fluidui/reference/components/scroll-area"
sourcePath: "experimental/fluidui/reference/components/scroll-area.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/scroll-area-dark.webp?theme=dark" alt="2.30.0부터 아래로 버전 목록을 표시하는 테두리 상자. 목록은 스크롤 막대와 함께 상자 하단에서 잘려 있으며, 상자 아래에는 목록을 스크롤하라는 문구가 있음" width="828" height="345">
<img src="/assets/fluidui/reference/scroll-area-light.webp?theme=light" alt="2.30.0부터 아래로 버전 목록을 표시하는 테두리 상자. 목록은 스크롤 막대와 함께 상자 하단에서 잘려 있으며, 상자 아래에는 목록을 스크롤하라는 문구가 있음" width="828" height="345">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

```go
func scrollAreaExample() fluidui.Element {
	status := fluidui.NewText("Scroll the list", fluidui.TextProps{})
	list := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 4, Padding: fluidui.AllEdges(8)})
	for i := range 30 {
		list = list.WithChildren(fluidui.NewText(fmt.Sprintf("Version 2.%d.0", 30-i), fluidui.TextProps{}).ID(fmt.Sprintf("version-%d", i)))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewScrollArea(fluidui.ScrollAreaProps{
			Variant:  fluidui.Outline,
			OnScroll: func(offset fluidui.ScrollOffset) { status.Widget.Text = fmt.Sprintf("Scrolled %.0f px", offset.Y) },
		}, list).ID("changelog").WithFlex(fluidui.FlexStyle{Height: fluidui.Px(180)}),
		status)
}
```

## API

### NewScrollArea

```go
func NewScrollArea(props ScrollAreaProps, children ...Element) Element
```

NewScrollArea는 300x200 뷰포트로 시작합니다. 크기를 지정하려면 WithBounds/WithFlex를 사용하세요. 유지되는 자식 요소가 콘텐츠 크기를 정의하는 경우 콘텐츠 치수를 생략할 수 있습니다.

### ScrollAreaProps

```go
type ScrollAreaProps struct {
	ContentWidth, ContentHeight float64
	Offset                      ScrollOffset
	Variant                     Variant
	OnScroll                    func(ScrollOffset)
}
```

### ScrollOffset

```go
type ScrollOffset struct{ X, Y float64 }
```

ScrollOffset은 논리적 콘텐츠 픽셀 단위로 표현됩니다.

### ScrollAreaOptions

```go
type ScrollAreaOptions struct {
	// AnchorOnResize keeps the first visible descendant at its vertical position
	// when the application viewport changes size. It uses layout coordinates;
	// transforms do not change the scroll extent. Default preserves raw offsets.
	AnchorOnResize bool
	// FadeWidth fades overflowing content at viewport edges; zero disables it.
	FadeWidth                                float64
	Behavior                                 ScrollBehavior
	HorizontalElasticity, VerticalElasticity ScrollElasticity
	PullToRefresh                            bool
	// FreeAxes lets one gesture move both axes at once, as a drawing canvas wants. By
	// default a gesture over an area that overflows both ways keeps to one axis.
	FreeAxes bool
	// RequireChildScrollFocus leaves wheel input with this area until a nested
	// scroller or control contains keyboard focus. Open popup menus are exempt.
	// This is useful for galleries containing independently scrollable examples.
	RequireChildScrollFocus bool
	// Zero selects 64 and 48 logical pixels respectively. Threshold measures
	// visible resisted displacement, not raw device movement.
	RefreshThreshold, RefreshHold float64
	// Scrollbars overrides UI.Scrollbars for this area.
	Scrollbars *ScrollbarStyle
}
```

ScrollAreaOptions는 ScrollAreaKind를 구성합니다. Nil을 지정하면 부드러운 움직임과 자동 탄성 효과가 선택됩니다. Instant는 동작 감소를 위해 스프링/이징 애니메이션도 제거하지만, 직접 당기기와 명시적 새로 고침 유지 기능은 계속 사용할 수 있습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewScrollArea`을 실행하세요.
