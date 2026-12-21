---
title: "Markdown ビュー"
description: "Markdown ビューは、見出し、リスト、表、コードブロック、リンク、画像などの書式付きテキストを表示します。幅に合わせて折り返し、スクロールでき、ユーザーがテキストを選択できます。リンクがクリックされたときは、リンクを開く代わりにコードへ処理を引き渡します。"
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="「はじめに」という見出し、リンク、コマンドを示す2列の表、Go コードブロック、および最後にクリックされたリンクを示す下部の行を含む Markdown ドキュメント" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="「はじめに」という見出し、リンク、コマンドを示す2列の表、Go コードブロック、および最後にクリックされたリンクを示す下部の行を含む Markdown ドキュメント" width="723" height="469">
</figure>

## 例

上の画像を描画したコードです。`Element` を返すため、ウィンドウのツリーがそれを受け取る任意の場所に配置できます。

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView は、通常のスクロール領域内に Markdown ドキュメントを作成します。Options.AutoHeight を指定した場合は、ドキュメントと同じ高さの列を作成します。Options.ID は id に置き換えられます。内部の \*MarkdownView にアクセスするには、Into を使用します。

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions は、読み取り専用の Markdown ドキュメントを設定します。ビューアーは垂直方向にスクロールし、ビューポートに合わせてテキストを折り返します。テキストと図形の描画には、コンポーネントライブラリのほかの部分と同じ GPU 描画を使用します。

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView は、通常のスクロール領域内にネイティブの Markdown ドキュメントをマウントします。テキストのレイアウトには UI の計測機能を使用します。ヘッドレスの呼び出し元が計測機能を指定していない場合は、決定論的なフォールバックを使用します。

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView は、保持されるネイティブドキュメントです。SetText は、TextView と同様にソースを再解析し、ビューポートを先頭に戻します。

#### メソッド

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

ソースマッピングが利用可能な場合、CopyMarkdownSelection は選択範囲が触れているブロックの元の Markdown をホストのクリップボードに書き込みます。

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection は、選択したプレーンテキストをホストのクリップボードに書き込みます。選択範囲が空の場合、クリップボードは変更されません。ビューアーが HTML を書き込むことはありません。

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images は、現在のレイアウトに含まれる画像を返します。読み込みの完了と最終的な境界を確認するには、WaitForImages の後に Layout を呼び出します。

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll は、ドキュメントのプレーンテキスト全体を選択します。

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown は、選択された表示行を含む、正規化済みの元の Markdown を返します。部分的な選択範囲は、選択が触れている各行の基となるソースブロック全体に拡張されるため、結果は常に有効な Markdown になります。触れている行のいずれかにソース範囲がない場合、ブール値は false です。

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText は、選択されたテキストをドキュメント内の順序で返します。ソフトラップされた表示行は連結されますが、ハード改行とブロック境界は改行として維持されます。

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection は、ドキュメントを平坦化したプレーンテキスト内のルーンオフセットとして、アンカーとアクティブなキャレットを返します。

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection は、アンカーとアクティブなキャレットを配置します。オフセットは、現在のプレーンテキストの範囲内に制限されます。選択操作には、計測済みのドキュメントが必要です。レイアウト後またはイベントコールバック内で呼び出してください。

```go
func (v *MarkdownView) SetText(text string) error
```

SetText はソースを置き換え、ビューアーを先頭に戻します。AutoHeight ビューには、次回のレイアウト時に新しいドキュメントの高さが適用されます。

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages は、保留中のすべての画像読み込みが完了するか、ctx が終了するまでブロックします。アプリケーションの goroutine から呼び出してください。画像のデコードが UI goroutine で実行されることはないため、その間もビューはプレースホルダーの描画を継続できます。

ターミナルでこの API を読むには、上記の任意の名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView` を実行します。
