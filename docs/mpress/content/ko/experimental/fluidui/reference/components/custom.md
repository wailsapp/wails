---
title: "사용자 지정 그리기"
description: "사용자 지정 요소는 스스로를 그립니다. NewCustom은 레이아웃이 할당한 공간에 Renderer로 그리는 함수를 인수로 받습니다. 어떤 컴포넌트도 그리지 않는 도형에 사용하세요. 자체 크기가 없으므로 크기를 지정하고, 밝은 테마와 어두운 테마를 따르도록 Renderer의 Theme에서 색상을 가져오세요. Renderer는 공개 API이지만 변경될 수 있습니다."
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="레이블이 지정된 막대 3개: Storage는 72% 사용됨, Memory는 35% 사용됨, Battery는 90% 남음. 각 막대는 둥근 회색 트랙이며 해당 비율만큼 강조 색상으로 채워져 있음" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="레이블이 지정된 막대 3개: Storage는 72% 사용됨, Memory는 35% 사용됨, Battery는 90% 남음. 각 막대는 둥근 회색 트랙이며 해당 비율만큼 강조 색상으로 채워져 있음" width="459" height="229">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 어느 곳에나 배치할 수 있습니다.

```go
func customExample() fluidui.Element {
	// meter is a bar filled to share, from 0 to 1, painted by hand.
	meter := func(share float64) fluidui.Element {
		return fluidui.NewCustom(func(r *fluidui.Renderer, b fluidui.Rect) {
			r.Fill(b, 4, r.Theme.Muted)
			r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W * share, H: b.H}, 4, r.Theme.Primary)
		}).Height(fluidui.Px(8))
	}
	row := func(label string, share float64) fluidui.Element {
		return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6},
			fluidui.NewText(label, fluidui.TextProps{}), meter(share))
	}
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(320)},
		row("Storage, 72% used", .72), row("Memory, 35% used", .35), row("Battery, 90% left", .9))
}
```

## API

### NewCustom

```go
func NewCustom(paint func(*Renderer, Rect)) Element
```

NewCustom은 일반 레이아웃, 클리핑 및 불투명도 시스템 내에 사용자 지정 그리기 콜백을 유지합니다. Renderer 메서드는 선택된 렌더링 백엔드를 사용합니다.

### Renderer

```go
type Renderer struct {
	Theme Theme
	Font  string
	// contains filtered or unexported fields
}
```

### Rect

```go
type Rect struct{ X, Y, W, H float64 }
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom`을 실행하세요.
