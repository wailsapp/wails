---
title: "접을 수 있는 영역"
description: "접을 수 있는 영역은 트리거를 누르면 콘텐츠 영역 하나를 표시하거나 숨깁니다. 숨겨진 동안에도 입력한 텍스트 등의 콘텐츠 상태는 유지됩니다."
slug: "experimental/fluidui/reference/components/collapsible"
sourcePath: "experimental/fluidui/reference/components/collapsible.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/collapsible-dark.webp?theme=dark" alt="확장 아이콘과 ‘변경된 파일 표시’라는 레이블이 있는 윤곽선 버튼, 그리고 그 아래에 열린 상태로 표시된 파일 이름 3개의 목록" width="308" height="214">
<img src="/assets/fluidui/reference/collapsible-light.webp?theme=light" alt="확장 아이콘과 ‘변경된 파일 표시’라는 레이블이 있는 윤곽선 버튼, 그리고 그 아래에 열린 상태로 표시된 파일 이름 3개의 목록" width="308" height="214">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func collapsibleExample() fluidui.Element {
	return fluidui.NewCollapsible(fluidui.CollapsibleProps{Open: true},
		fluidui.NewButton("Show changed files", fluidui.ButtonProps{
			Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.ChevronsUpDown}, Trigger: "repo-files",
		}).WithFlex(fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}),
		// The content keeps its state while it is closed.
		fluidui.NewCollapsibleContent(
			fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 6, Padding: fluidui.AllEdges(8)},
				fluidui.NewText("README.md", fluidui.TextProps{}),
				fluidui.NewText("docs/install.md", fluidui.TextProps{}),
				fluidui.NewText("cmd/server/main.go", fluidui.TextProps{})))).ID("repo-files")
}
```

## API

### NewCollapsible

```go
func NewCollapsible(props CollapsibleProps, children ...Element) Element
```

### NewCollapsibleContent

```go
func NewCollapsibleContent(children ...Element) Element
```

### CollapsibleProps

```go
type CollapsibleProps struct {
	Open         bool
	OnOpenChange func(bool)
}
```

터미널에서 이 API를 읽으려면 위 이름 중 하나를 지정하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCollapsible`을 실행하세요.
