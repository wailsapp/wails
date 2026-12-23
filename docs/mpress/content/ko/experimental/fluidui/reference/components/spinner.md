---
title: "스피너"
description: "스피너는 진행 정도를 알 수 없을 때 작업이 진행 중임을 나타내는 회전하는 호입니다. 진행 정도를 알 수 있는 경우에는 진행률 표시줄을 사용하세요."
slug: "experimental/fluidui/reference/components/spinner"
sourcePath: "experimental/fluidui/reference/components/spinner.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/spinner-dark.webp?theme=dark" alt="라이브러리 동기화 중이라는 텍스트 옆의 작은 스피너" width="289" height="84">
<img src="/assets/fluidui/reference/spinner-light.webp?theme=light" alt="라이브러리 동기화 중이라는 텍스트 옆의 작은 스피너" width="289" height="84">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 모든 위치에 배치할 수 있습니다.

```go
func spinnerExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewSpinner().WithWidth(fluidui.Px(24)).WithHeight(fluidui.Px(24)),
		fluidui.NewText("Syncing your library…", fluidui.TextProps{}))
}
```

## API

### NewSpinner

```go
func NewSpinner() Element
```

터미널에서 이 API를 확인하려면 위에 있는 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSpinner`을 실행하세요.
