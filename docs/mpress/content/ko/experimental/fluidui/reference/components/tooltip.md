---
title: "툴팁"
description: "툴팁은 포인터를 컨트롤 위에 두거나 컨트롤이 키보드 포커스를 받을 때 그 옆에 표시되는 짧은 안내 문구입니다. WithTooltip을 사용하면 모든 요소에 툴팁을 추가할 수 있으며, WithTooltipOptions로 툴팁의 방향, 정렬 및 너비를 설정할 수 있습니다."
slug: "experimental/fluidui/reference/components/tooltip"
sourcePath: "experimental/fluidui/reference/components/tooltip.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tooltip-dark.webp?theme=dark" alt="왼쪽 가장자리에 맞춰진 작은 안내 문구 ‘문서 저장(Ctrl+S)’가 아래에 표시된 저장 버튼과 그 옆의 공유 버튼" width="313" height="151">
<img src="/assets/fluidui/reference/tooltip-light.webp?theme=light" alt="왼쪽 가장자리에 맞춰진 작은 안내 문구 ‘문서 저장(Ctrl+S)’가 아래에 표시된 저장 버튼과 그 옆의 공유 버튼" width="313" height="151">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 모든 위치에 넣을 수 있습니다.

```go
func tooltipExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		// Any element can have a tooltip. It shows on hover, and at once on keyboard focus.
		fluidui.NewButton("Save", fluidui.ButtonProps{Variant: fluidui.Outline}).ID("save").
			WithTooltip("Save the document (Ctrl+S)").
			WithTooltipOptions(fluidui.TooltipOptions{Side: fluidui.HoverBottom, Align: fluidui.HoverStart}),
		fluidui.NewButton("Share", fluidui.ButtonProps{Variant: fluidui.Outline}).
			WithTooltip("Anyone with the link can view").
			WithTooltipOptions(fluidui.TooltipOptions{MaxWidth: 160}))
}
```

## API

### Element.WithTooltip

```go
func (e Element) WithTooltip(text string) Element
```

WithTooltip은 요소의 루트 위젯에 툴팁을 추가합니다.

### Element.WithTooltipOptions

```go
func (e Element) WithTooltipOptions(options TooltipOptions) Element
```

WithTooltipOptions는 WithTooltip의 배치, 지연 시간 및 호버 동작을 설정합니다.

### TooltipOptions

```go
type TooltipOptions struct {
	Side              TooltipSide
	Align             TooltipAlign
	SideOffset        float64
	AlignOffset       float64
	CollisionPadding  float64
	DisableCollisions bool
	// MaxWidth limits the content's border-box width in logical pixels. Zero
	// preserves the natural width. A positive limit also fits the viewport.
	MaxWidth float64
	// OpenDelay overrides UI.TooltipTiming.OpenDelay; nil inherits it.
	OpenDelay *time.Duration
	// DisableHoverableContent closes the tooltip when the pointer leaves its trigger.
	DisableHoverableContent bool
}
```

TooltipOptions는 연결된 툴팁을 제어합니다. 기본값은 Australis와 동일하게 위쪽, 가운데 정렬, 방향 오프셋 0, 뷰포트 충돌 처리 활성화입니다. 측정된 10px 화살표 크기가 SideOffset에 더해집니다. 시작/끝 정렬은 트리거의 텍스트 방향을 따릅니다. TooltipBounds의 너비와 높이를 명시적으로 양수로 설정하면 수동 배치가 유지됩니다.

### TooltipTiming

```go
type TooltipTiming struct {
	OpenDelay time.Duration
	SkipDelay time.Duration
}
```

TooltipTiming은 UI에 연결된 모든 툴팁을 설정합니다. OpenDelay의 기본값은 0(Australis)입니다. NewUI는 300ms의 SkipDelay를 사용합니다. 툴팁이 닫힌 후 이 시간 안에 다른 트리거에 마우스 포인터를 올리면 툴팁이 즉시 열립니다. 0으로 설정하면 이 건너뛰기 동작이 비활성화됩니다. 키보드 포커스를 받으면 항상 즉시 열립니다. 음수 지속 시간은 0으로 처리됩니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui Element.WithTooltip`을 실행하세요.
