---
title: "진행률"
description: "진행률 표시줄은 작업이 얼마나 진행되었는지를 0부터 1까지의 비율로 보여 줍니다. 작업이 진행됨에 따라 Widget.Value를 변경하거나 숫자에 바인딩하세요."
slug: "experimental/fluidui/reference/components/progress"
sourcePath: "experimental/fluidui/reference/components/progress.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/progress-dark.webp?theme=dark" alt="설명이 있는 두 개의 진행률 표시줄: 사진 업로드 60퍼센트(일부 채워짐), 백업 완료(끝까지 채워짐)" width="560" height="184">
<img src="/assets/fluidui/reference/progress-light.webp?theme=light" alt="설명이 있는 두 개의 진행률 표시줄: 사진 업로드 60퍼센트(일부 채워짐), 백업 완료(끝까지 채워짐)" width="560" height="184">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디에나 넣을 수 있습니다.

```go
func progressExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 16, Width: fluidui.Px(360)},
		fluidui.NewText("Uploading photos, 60%", fluidui.TextProps{}),
		fluidui.NewProgress(0.6),
		fluidui.NewText("Backup complete", fluidui.TextProps{}),
		fluidui.NewProgress(1))
}
```

## API

### NewProgress

```go
func NewProgress(value float64) Element
```

NewProgress는 작업이 얼마나 진행되었는지를 0(진행되지 않음)부터 1(완료)까지의 값으로 보여 줍니다. 작업이 진행됨에 따라 Widget.Value를 변경하거나 BindNumber로 바인딩하세요.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewProgress`을 실행하세요.
