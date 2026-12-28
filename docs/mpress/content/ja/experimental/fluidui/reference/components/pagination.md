---
title: "ページネーション"
description: "ページネーションを使用すると、ユーザーは番号付きのページ単位で長いリストを移動できます。ページ番号は1から始まります。"
slug: "experimental/fluidui/reference/components/pagination"
sourcePath: "experimental/fluidui/reference/components/pagination.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pagination-dark.webp?theme=dark" alt="ページ番号1から12までが横一列に並び、現在のページである4が枠線で囲まれ、その下に「全12ページ中4ページ」と表示されています" width="704" height="147">
<img src="/assets/fluidui/reference/pagination-light.webp?theme=light" alt="ページ番号1から12までが横一列に並び、現在のページである4が枠線で囲まれ、その下に「全12ページ中4ページ」と表示されています" width="704" height="147">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは`Element`を返すため、ウィンドウのツリーでそれを受け付ける任意の場所に配置できます。

```go
func paginationExample() fluidui.Element {
	status := fluidui.NewText("Page 4 of 12", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, AlignItems: fluidui.AlignStart},
		fluidui.NewPagination(fluidui.PaginationProps{
			Pages: 12,
			Page:  4,
			OnChange: func(page int) {
				status.Widget.Text = fmt.Sprintf("Page %d of 12", page)
			},
		}),
		status)
}
```

## API

### NewPagination

```go
func NewPagination(props PaginationProps) Element
```

### PaginationProps

```go
type PaginationProps struct {
	Pages, Page int
	OnChange    func(int)
}
```

PaginationPropsでは、1から始まるページ番号を使用します。Pageに0を指定すると、1ページ目が選択されます。

このAPIをターミナルで確認するには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPagination`を実行します。
