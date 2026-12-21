---
title: "差分ビュー"
description: "差分ビューは、2つのテキスト間の変更点を行単位で表示し、変更前と変更後の行番号、プラス／マイナス記号、背景色付きの行を示します。追加および削除された行では、シンタックスカラーが維持されます。"
slug: "experimental/fluidui/reference/components/diff-view"
sourcePath: "experimental/fluidui/reference/components/diff-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/diff-view-dark.webp?theme=dark" alt="Go関数の統合差分。1行が赤色で削除され、2行が緑色で追加されており、左側に行番号が表示されています" width="828" height="319">
<img src="/assets/fluidui/reference/diff-view-light.webp?theme=light" alt="Go関数の統合差分。1行が赤色で削除され、2行が緑色で追加されており、左側に行番号が表示されています" width="828" height="319">
</figure>

## 例

上の図を描画したコードです。`Element`を返すため、ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
func diffViewExample() fluidui.Element {
	before := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg, err := load(path)\n\treturn cfg, err\n}\n"
	after := "func parseConfig(path string) (Config, error) {\n\tif path == \"\" {\n\t\treturn Config{}, errNoPath\n\t}\n\tcfg := defaults()\n\terr := load(path, &cfg)\n\treturn cfg, err\n}\n"
	// CompareText can take a while on large files; call it off the UI goroutine there.
	changes, err := fluidui.CompareText(context.Background(), before, after)
	if err != nil {
		return fluidui.NewText(err.Error(), fluidui.TextProps{})
	}
	return fluidui.NewDiffView(fluidui.DiffViewOptions{
		Diff:     changes,
		Language: syntax.Go,
		Flex:     &fluidui.FlexStyle{Height: fluidui.Px(215)},
	}).ID("config")
}
```

## API

### NewDiffView

```go
func NewDiffView(options DiffViewOptions) Element
```

NewDiffViewは、行番号と+/-記号を備えた統合差分です。Options.IDはidに置き換えられます。Intoを使用すると、その\*DiffViewにアクセスできます。

### DiffViewOptions

```go
type DiffViewOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Diff       TextDiff
	Language   syntax.Language
}
```

### CompareText

```go
func CompareText(ctx context.Context, before, after string) (TextDiff, error)
```

CompareTextは、改行コードを正規化せずに行単位の差分を計算します。ワーカーgoroutine上で実行できます。コンテキストのキャンセルによりマッチング処理の実行時間が制限されます。未一致の入力が大きい場合は、二次時間の処理を行わず、全体を置換として扱います。

### TextDiff

```go
type TextDiff struct {
	Lines                 []DiffLine
	Insertions, Deletions int
	// Coarse reports a large unmatched block shown as deletions then insertions.
	// All text remains represented; matching is bounded to four million cells.
	Coarse bool
}
```

### UI.AddDiffView

```go
func (ui *UI) AddDiffView(options DiffViewOptions) (*DiffView, error)
```

### DiffView

```go
type DiffView struct {
	// contains filtered or unexported fields
}
```

DiffViewは、変更前／変更後の行番号、+/-記号、テーマに応じた行の背景色を備えた統合行比較を表示します。そのドキュメントでは、TextViewのスクロールとビューポート描画を使用します。CompareTextを使用して、別スレッドで差分を計算してください。

#### メソッド

```go
func (d *DiffView) ChangeCount() int
```

ChangeCountは、連続する変更ブロックを数えます。ScrollToChangeはゼロ始まりです。

```go
func (d *DiffView) ChangeRows() []int
```

```go
func (d *DiffView) Root() *Widget
```

```go
func (d *DiffView) ScrollToChange(index int) error
```

```go
func (d *DiffView) SetDiff(diff TextDiff) error
```

SetDiffはデータをコピーし、スクロール位置をリセットします。不正な行種別がある場合、以前のドキュメントはそのまま維持されます。差分行のテキストに含められるソース行は、最大1行です。

```go
func (d *DiffView) SetLanguage(language syntax.Language) error
```


このAPIをターミナルで読むには、上記のいずれかの名前を指定して`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewDiffView`を実行します。
