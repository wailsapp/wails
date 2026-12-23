---
title: "検索フィールド"
description: "検索フィールドは、文書内の項目を検索するための、虫眼鏡アイコンとクリアボタンを備えたテキスト入力です。検索クエリを通知し、一致項目を順に移動するための「前へ」と「次へ」のアクションがあります。"
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="虫眼鏡アイコンとプレースホルダー「ファイルを検索」を備え、右側に前後へ移動する山形アイコンがある検索フィールド。その下のステータス行には「5 ファイル」と表示されています" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="虫眼鏡アイコンとプレースホルダー「ファイルを検索」を備え、右側に前後へ移動する山形アイコンがある検索フィールド。その下のステータス行には「5 ファイル」と表示されています" width="511" height="137">
</figure>

## 例

上の図を描画したコードを次に示します。このコードは `Element` を返し、ウィンドウのツリーが要素を受け取る任意の場所に配置できます。

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField は SearchField を要素として返します。その \*SearchField にアクセスするには Into を使用します。

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps は、ステータスキャプションと「前へ」／「次へ」アクションを備えたクエリ入力である検索フィールドを構成します。Enter キーを押すと次の一致項目へ、Shift+Enter キーを押すと前の一致項目へ移動し、Escape キーを押すとクエリをクリアします。

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField は複合要素です。Element を使用してマウントし、その後は各メソッドを使用して内容を読み取り、更新します。

#### メソッド

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus は「12 件中 3 件目」のような一致件数を表示します。

この API をターミナルで参照するには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField` を実行します。
