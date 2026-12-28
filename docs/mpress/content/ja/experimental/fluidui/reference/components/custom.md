---
title: "カスタム描画"
description: "カスタム要素は自身を描画します。NewCustom は、レイアウトから割り当てられた領域に Renderer を使って描画する関数を受け取ります。既存のコンポーネントでは描画できない図形に使用してください。カスタム要素自体にはサイズがないため、サイズを指定してください。また、明暗テーマに追従するよう、色は Renderer の Theme から取得してください。Renderer は公開 API ですが、変更される可能性があります。"
slug: "experimental/fluidui/reference/components/custom"
sourcePath: "experimental/fluidui/reference/components/custom.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/custom-dark.webp?theme=dark" alt="Storage（72% 使用済み）、Memory（35% 使用済み）、Battery（残り 90%）というラベル付きの3本のバー。それぞれ、角の丸いグレーのトラックが、その割合までアクセントカラーで塗りつぶされている" width="459" height="229">
<img src="/assets/fluidui/reference/custom-light.webp?theme=light" alt="Storage（72% 使用済み）、Memory（35% 使用済み）、Battery（残り 90%）というラベル付きの3本のバー。それぞれ、角の丸いグレーのトラックが、その割合までアクセントカラーで塗りつぶされている" width="459" height="229">
</figure>

## 例

これは、上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーがそれを受け取れる任意の場所に配置できます。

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

NewCustom は、通常のレイアウト、クリッピング、不透明度の仕組みの中にカスタム描画コールバックを保持します。Renderer のメソッドは、選択されたレンダリングバックエンドを使用します。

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

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewCustom` を実行します。
