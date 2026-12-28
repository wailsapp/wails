---
title: "이동 경로"
description: "브레드크럼은 계층 구조에서 사용자의 현재 위치를 링크 경로로 표시하고, 사용자가 상위 단계로 돌아갈 수 있게 합니다. Current로 표시된 항목이 현재 페이지입니다."
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="홈, 컴포넌트, 이동 경로가 갈매기형 기호로 구분되어 나열되고 마지막 항목은 굵게 표시되어 있으며, 그 아래에는 경로 항목을 클릭하라는 문구가 있는 화면" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="홈, 컴포넌트, 이동 경로가 갈매기형 기호로 구분되어 나열되고 마지막 항목은 굵게 표시되어 있으며, 그 아래에는 경로 항목을 클릭하라는 문구가 있는 화면" width="411" height="114">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 넣을 수 있습니다.

```go
func breadcrumbExample() fluidui.Element {
	status := fluidui.NewText("Click a crumb", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewBreadcrumb(fluidui.BreadcrumbProps{
			Items: []fluidui.BreadcrumbItem{
				{Value: "home", Text: "Home"},
				{Value: "components", Text: "Components"},
				{Value: "breadcrumb", Text: "Breadcrumb", Current: true},
			},
			OnNavigate: func(value string) { status.Widget.Text = "Go to " + value },
		}),
		status)
}
```

## API

### NewBreadcrumb

```go
func NewBreadcrumb(props BreadcrumbProps) Element
```

### BreadcrumbProps

```go
type BreadcrumbProps struct {
	Items      []BreadcrumbItem
	OnNavigate func(string)
}
```

### BreadcrumbItem

```go
type BreadcrumbItem struct {
	Value, Text string
	Current     bool
}
```

터미널에서 이 API를 확인하려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb`을 실행하세요.
