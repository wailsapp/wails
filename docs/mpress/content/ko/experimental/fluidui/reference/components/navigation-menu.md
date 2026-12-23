---
title: "탐색 메뉴"
description: "탐색 메뉴는 사이트 수준의 링크를 모아 놓은 막대이며, 일부 링크는 마우스 포인터를 올리거나 누르면 더 풍부한 콘텐츠가 담긴 팝업을 엽니다. 키보드 사용자는 화살표 키로 링크 사이를 이동하고 팝업 안으로 들어갑니다."
slug: "experimental/fluidui/reference/components/navigation-menu"
sourcePath: "experimental/fluidui/reference/components/navigation-menu.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/navigation-menu-dark.webp?theme=dark" alt="가이드, 컴포넌트, 변경 로그가 있는 메뉴 모음. 그 아래에는 가이드 팝업이 열려 있으며, &#39;도구 모음 알아보기&#39;라는 제목과 &#39;설치&#39;, &#39;첫 번째 앱&#39;이라는 두 개의 고스트 버튼이 있습니다." width="574" height="316">
<img src="/assets/fluidui/reference/navigation-menu-light.webp?theme=light" alt="가이드, 컴포넌트, 변경 로그가 있는 메뉴 모음. 그 아래에는 가이드 팝업이 열려 있으며, &#39;도구 모음 알아보기&#39;라는 제목과 &#39;설치&#39;, &#39;첫 번째 앱&#39;이라는 두 개의 고스트 버튼이 있습니다." width="574" height="316">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이면 어디든 넣을 수 있습니다.

```go
func navigationMenuExample() fluidui.Element {
	status := fluidui.NewText("Open a menu", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Height: fluidui.Px(300)},
		fluidui.NewNavigationMenu(fluidui.NavigationMenuOptions{
			Items: []fluidui.NavigationItem{
				// An item with Content opens a popup when it is hovered or pressed.
				{ID: "guides", Label: "Guides", Content: []fluidui.Element{
					fluidui.NewTypography("Learn the toolkit", fluidui.TypographyProps{Style: fluidui.Heading4}),
					fluidui.NewButton("Installation", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "Installation" }}),
					fluidui.NewButton("First app", fluidui.ButtonProps{Variant: fluidui.Ghost, OnClick: func() { status.Widget.Text = "First app" }}),
				}},
				{ID: "components", Label: "Components", Content: []fluidui.Element{
					fluidui.NewInput(fluidui.InputProps{Placeholder: "Search components"})}},
				// An item with OnClick and no Content is a plain link.
				{ID: "changelog", Label: "Changelog", OnClick: func() { status.Widget.Text = "Changelog" }},
			},
		}).ID("site-menu"),
		status)
}
```

## API

### NewNavigationMenu

```go
func NewNavigationMenu(options NavigationMenuOptions) Element
```

NewNavigationMenu는 링크와 패널로 구성된 행입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*NavigationMenu에 접근하세요.

### NavigationMenuOptions

```go
type NavigationMenuOptions struct {
	ID, Parent   string
	Bounds       Rect
	Flex         *FlexStyle
	Items        []NavigationItem
	ContentWidth float64
}
```

### NavigationItem

```go
type NavigationItem struct {
	ID, Label string
	// Choice is copied to the trigger, for a host reading it from the Click event.
	Choice   string
	Disabled bool
	Content  []Element
	OnClick  func()
}
```

### UI.AddNavigationMenu

```go
func (ui *UI) AddNavigationMenu(options NavigationMenuOptions) (*NavigationMenu, error)
```

### NavigationMenu

```go
type NavigationMenu struct {
	// contains filtered or unexported fields
}
```

#### 메서드

```go
func (n *NavigationMenu) Root() *Widget
```


터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewNavigationMenu`을 실행하세요.
