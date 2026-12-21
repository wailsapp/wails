---
title: "アラート"
description: "アラートは、タイトル、説明、アイコンを使用して読者に情報を伝える、ページ内のバナーです。破壊的バリアントはエラーに使用します。"
slug: "experimental/fluidui/reference/components/alert"
sourcePath: "experimental/fluidui/reference/components/alert.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/alert-dark.webp?theme=dark" alt="枠線付きの2つのバナー：説明が付いた「変更を保存しました」と、赤色の破壊的スタイルで表示された「接続できませんでした」" width="828" height="296">
<img src="/assets/fluidui/reference/alert-light.webp?theme=light" alt="枠線付きの2つのバナー：説明が付いた「変更を保存しました」と、赤色の破壊的スタイルで表示された「接続できませんでした」" width="828" height="296">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取れる任意の場所に配置できます。

```go
func alertExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewAlert("Changes saved", fluidui.AlertProps{Description: "Your profile is up to date.", Icon: "info"}),
		fluidui.NewAlert("Could not connect", fluidui.AlertProps{
			Description: "Check your network and try again.", Icon: "info", Variant: fluidui.Destructive}))
}
```

## API

### NewAlert

```go
func NewAlert(title string, props AlertProps) Element
```

### AlertProps

```go
type AlertProps struct {
	Description, Icon string
	Variant           Variant
}
```

### Variant

```go
type Variant string
```

Variantはコントロールの外観を選択します。ゼロ値はDefaultと同等です。

```go
const (
	Default     Variant = "default"
	Secondary   Variant = "secondary"
	Outline     Variant = "outline"
	Destructive Variant = "destructive"
	Ghost       Variant = "ghost"
	Link        Variant = "link"
	// Line is the underlined style of tabs.
	Line Variant = "line"
)
```

ターミナルでこのAPIを読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewAlert`を実行します。
