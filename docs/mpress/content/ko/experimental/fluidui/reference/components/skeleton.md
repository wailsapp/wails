---
title: "스켈레톤"
description: "스켈레톤은 아직 로드 중인 콘텐츠의 자리를 차지하는 연한 회색 블록으로, 콘텐츠가 표시될 때 페이지가 갑자기 움직이지 않도록 합니다."
slug: "experimental/fluidui/reference/components/skeleton"
sourcePath: "experimental/fluidui/reference/components/skeleton.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/skeleton-dark.webp?theme=dark" alt="길이가 서로 다른 회색 막대 두 개 옆에 회색 원이 있는 모습으로, 제목과 부제목이 포함된 아바타의 윤곽" width="840" height="134">
<img src="/assets/fluidui/reference/skeleton-light.webp?theme=light" alt="길이가 서로 다른 회색 막대 두 개 옆에 회색 원이 있는 모습으로, 제목과 부제목이 포함된 아바타의 윤곽" width="840" height="134">
</figure>

## 예제

위 그림을 그린 코드입니다. `Element`을 반환하며, 이를 받는 창 트리의 어느 위치에나 배치할 수 있습니다.

```go
func skeletonExample() fluidui.Element {
	// A skeleton holds the place of content that is still loading.
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSkeleton().ID("avatar").WithWidth(fluidui.Px(48)).WithHeight(fluidui.Px(48)),
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8},
			fluidui.NewSkeleton().WithWidth(fluidui.Px(260)).WithHeight(fluidui.Px(16)),
			fluidui.NewSkeleton().WithWidth(fluidui.Px(190)).WithHeight(fluidui.Px(16))))
}
```

## API

### NewSkeleton

```go
func NewSkeleton() Element
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSkeleton`을 실행하세요.
