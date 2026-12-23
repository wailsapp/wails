---
title: "빈 상태"
description: "빈 상태는 아직 아무것도 없는 공간을 채워 무엇이 없고 이를 해결하려면 무엇을 해야 하는지 안내합니다. 첫 작업을 시작하는 버튼과 함께 사용하세요."
slug: "experimental/fluidui/reference/components/empty"
sourcePath: "experimental/fluidui/reference/components/empty.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/empty-dark.webp?theme=dark" alt="‘아직 프로젝트가 없습니다’라는 제목 위의 폴더 아이콘, 한 줄의 설명, ‘프로젝트 만들기’ 버튼이 가운데 정렬된 모습" width="337" height="340">
<img src="/assets/fluidui/reference/empty-light.webp?theme=light" alt="‘아직 프로젝트가 없습니다’라는 제목 위의 폴더 아이콘, 한 줄의 설명, ‘프로젝트 만들기’ 버튼이 가운데 정렬된 모습" width="337" height="340">
</figure>

## 예제

위 그림을 그리는 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 넣을 수 있습니다.

```go
func emptyExample() fluidui.Element {
	status := fluidui.NewText("", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignCenter},
		fluidui.NewEmpty("No projects yet", fluidui.EmptyProps{Description: "Create a project to get started.", Icon: "folder"}),
		fluidui.NewButton("Create project", fluidui.ButtonProps{OnClick: func() { status.Widget.Text = "Creating a project…" }}),
		status)
}
```

## API

### NewEmpty

```go
func NewEmpty(title string, props EmptyProps) Element
```

### EmptyProps

```go
type EmptyProps struct{ Description, Icon string }
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewEmpty`을 실행하세요.
