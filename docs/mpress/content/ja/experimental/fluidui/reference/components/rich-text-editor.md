---
title: "リッチテキストエディター"
description: "リッチテキストエディターでは、見出し、太字、斜体、リスト、リンクを含む書式付きテキストを編集できます。ドキュメントは、Markdown または HTML として保存できるプレーンな値であり、変更のたびに通知されます。"
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="見出し、太字と斜体の単語を含む段落、箇条書きリストで構成されたリリースノートが表示され、その下に文字数が示されているエディター" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="見出し、太字と斜体の単語を含む段落、箇条書きリストで構成されたリリースノートが表示され、その下に文字数が示されているエディター" width="828" height="361">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。これは、ウィンドウのツリーがこの型を受け取る任意の場所に配置できます。

```go
func richTextEditorExample() fluidui.Element {
	status := fluidui.NewText("Edit the note, or select text to format it", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewRichTextEditor(fluidui.RichTextEditorOptions{
			Document: fluidui.ParseRichTextMarkdown("# Release notes\n\nVersion **2.4** is out. It adds *offline mode* and fixes the sync bug.\n\n- Faster start-up\n- Dark theme for the editor\n- Fewer crashes on resume\n"),
			Label:    "Release notes",
			Flex:     &fluidui.FlexStyle{Height: fluidui.Px(190)},
			OnChange: func(d fluidui.RichTextDocument) {
				status.Widget.Text = fmt.Sprintf("%d characters", d.TextLength())
			},
		}),
		status)
}
```

## API

### NewRichTextEditor

```go
func NewRichTextEditor(options RichTextEditorOptions) Element
```

NewRichTextEditor は、ネイティブのスクロール領域内に編集可能なドキュメントを作成します。Options.ID は id に置き換えられます。Into を使用すると、その \*RichTextEditor にアクセスできます。

### RichTextEditorOptions

```go
type RichTextEditorOptions struct {
	ID, Parent        string
	Document          RichTextDocument
	Bounds            Rect
	Flex              *FlexStyle
	Placeholder       string
	Label             string
	Description       string
	OnChange          func(RichTextDocument)
	ReadOnly          bool
	OnLink            func(string)
	ResolveAttachment func(RichTextAttachment) *Bitmap
}
```

RichTextEditorOptions は、編集可能なリッチテキストドキュメントを設定します。Document はコピーされて正規化されます。OnChange は、内容または書式が変更されるたびに、独立したコピーを受け取ります。Label はアクセシブル名を指定します。

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument は、RichTextEditor で編集されるシリアライズ可能な値です。各テキストランは必ず1つのブロックだけに属し、ブロックは論理改行で区切られます。Normalized は、同じマークを持つ隣接したスパンを結合します。

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown は、ネイティブの Markdown パーサーを再利用します。表はタブ区切りの段落に変換されます。それ以外のサポート対象ブロックでは、ドキュメント構造が維持されます。

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor は、ネイティブのスクロール領域内に編集可能なドキュメントをマウントします。

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor は、インラインマークと、段落またはリストのブロックを備えた、ネイティブの編集可能なドキュメントです。テキストまたはキーボード入力を送る前に Focus を呼び出してください。ポインター、キーボード、ツールバーの各メソッドは、テキストと書式の両方を記録する1つの取り消し履歴を共有します。

#### メソッド

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks は、新たに入力するテキストに適用されるマークを返します。

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes は、現在の選択位置で新しいテキストに適用されるスタイルを返します。

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo は、やり直せる操作があるかどうかを返します。

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo は、取り消せる操作があるかどうかを返します。

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document は、現在のドキュメントの独立したコピーを返します。

```go
func (e *RichTextEditor) Focus() error
```

Focus は、編集可能なドキュメントにキーボードフォーカスを移動します。

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format は、選択範囲またはそれ以降に入力するテキストにスタイル変更を適用します。コールバックは、選択された文字ごとに実行されます。コールバックでエディターを変更してはいけません。

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs は、選択範囲が触れているすべての段落を、1回の取り消し操作として変更します。

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment は、選択可能なオブジェクトを1つ挿入します。そのピクセルデータは ResolveAttachment が提供します。

```go
func (e *RichTextEditor) PlainText() string
```

PlainText は、ブロック間に改行を挿入したドキュメントのテキストを返します。

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo は、次の取り消された編集を再適用します。

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection は、現在の入力スタイルを使用してプレーンテキストを挿入し、1回の取り消し操作として記録します。

```go
func (e *RichTextEditor) Root() *Widget
```

Root は、エディターのスクロール領域ウィジェットを返します。

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText は、選択されたテキストをドキュメント内の順序で返します。

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection は、アンカーとアクティブなキャレットを rune オフセットとして返します。ブロック間の改行は、1つのオフセットとして数えます。

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind は、選択されたすべてのブロックに構造的なブロック種別を適用します。選択範囲が折りたたまれている場合は、キャレットがあるブロックに適用します。

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument はドキュメントを置き換え、取り消し履歴をリセットします。選択範囲は、新しいテキストの範囲内に収まるよう調整されます。

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink は、Web リンクまたはメールリンクを設定します。ホストが OnLink を提供している場合でも、安全でないスキームは拒否されます。

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList は、選択されたブロックを箇条書きまたは番号付きリストの項目に変換します。

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph は、選択されたブロックを段落に変換します。

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection は、内容を変更せずにアンカーとキャレットを設定します。

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold は、選択範囲に太字を適用するか解除します。選択範囲が折りたたまれている場合は、次に入力する文字のマークを切り替えます。

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode は、インラインコードを適用するか解除します。

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic は、斜体を適用するか解除します。

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark は、空でない選択範囲に1つのマークを適用します。選択されたすべての文字にそのマークがすでに付いている場合は、代わりにマークを解除します。選択範囲が折りたたまれている場合は、それ以降に入力するテキストだけに影響します。

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo は、直前の内容、書式、選択範囲を復元します。

ターミナルでこの API を読むには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor` を実行します。
