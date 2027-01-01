---
title: "テキストビュー"
description: "テキストビューは、読み取り専用テキストを等幅フォントで表示し、必要に応じて行番号とシンタックスカラーも表示します。ユーザーはスクロールしてテキストを選択でき、コピーはコード側で管理します。"
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="行番号が付き、キーワード、文字列、関数呼び出しがシンタックスカラーで色分けされた Go ソースファイル" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="行番号が付き、キーワード、文字列、関数呼び出しがシンタックスカラーで色分けされた Go ソースファイル" width="814" height="425">
</figure>

## 例

これは、上の画像を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView は、読み取り専用でスクロール可能なテキストドキュメントです。Options.ID は id に置き換えられます。対応する \*TextView にアクセスするには、Into を使用します。

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions は、折り返しを行わない、読み取り専用の等幅フォントによるドキュメントを構成します。コピーはアプリケーション側で管理します。Text は、改行を含む元のテキストをそのまま返します。

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView は表示されている行だけを描画し、標準のネイティブスクロールバーを使用します。これはドキュメントのプレビューであり、エディターではありません。選択や変更を行う UI はありません。

#### メソッド

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText はドキュメントを置き換え、スクロール位置を左上に戻します。

```go
func (v *TextView) Text() string
```


ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`を実行します。
