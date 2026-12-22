---
title: "パンくずリスト"
description: "パンくずリストは、階層内でのユーザーの現在位置をリンクの並びとして示し、上位階層へ戻れるようにします。Current と示された項目が現在のページです。"
slug: "experimental/fluidui/reference/components/breadcrumb"
sourcePath: "experimental/fluidui/reference/components/breadcrumb.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/breadcrumb-dark.webp?theme=dark" alt="「ホーム」、「コンポーネント」、「パンくずリスト」が山括弧で区切られ、最後の項目が太字で表示されたパンくずリスト。その下には、項目をクリックするよう促す行がある" width="411" height="114">
<img src="/assets/fluidui/reference/breadcrumb-light.webp?theme=light" alt="「ホーム」、「コンポーネント」、「パンくずリスト」が山括弧で区切られ、最後の項目が太字で表示されたパンくずリスト。その下には、項目をクリックするよう促す行がある" width="411" height="114">
</figure>

## 例

これは、上の図を描画したコードです。`Element` を返すため、ウィンドウのツリーでこれを受け取れる任意の場所に配置できます。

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

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewBreadcrumb` を実行します。
