---
title: "項目"
description: "項目は、アイコン、タイトル、説明で構成されるリストの1行です。設定、検索結果、および各エントリが何らかの対象を示すリストで使用します。"
slug: "experimental/fluidui/reference/components/item"
sourcePath: "experimental/fluidui/reference/components/item.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/item-dark.webp?theme=dark" alt="2つのリスト行：アイコンとアウトラインがある「ドキュメント」と、アイコンもアウトラインもない「リリースノート」" width="644" height="263">
<img src="/assets/fluidui/reference/item-light.webp?theme=light" alt="2つのリスト行：アイコンとアウトラインがある「ドキュメント」と、アイコンもアウトラインもない「リリースノート」" width="644" height="263">
</figure>

## 例

上の画像は、次のコードで描画されています。このコードは `Element` を返します。ウィンドウツリーがこれを受け取る任意の場所に配置できます。

```go
func itemExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(420)},
		fluidui.NewItem("Documentation", fluidui.ItemProps{Description: "Guides and the API reference.", Icon: "info", Variant: fluidui.Outline}),
		fluidui.NewItem("Release notes", fluidui.ItemProps{Description: "What changed in version 3.2."}))
}
```

## API

### NewItem

```go
func NewItem(title string, props ItemProps) Element
```

### ItemProps

```go
type ItemProps struct {
	Description, Icon string
	Variant           Variant
}
```

この API をターミナルで読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewItem` を実行します。
