---
title: "RTF 編輯器"
description: "RTF 編輯器可編輯包含標題、粗體、斜體、清單和連結的格式化文字。文件是可儲存為 Markdown 或 HTML 的純值，並會回報每一次變更。"
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="編輯器中顯示版本資訊，其中包含一個標題、一個含粗體和斜體文字的段落，以及一份項目符號清單，下方顯示字元數" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="編輯器中顯示版本資訊，其中包含一個標題、一個含粗體和斜體文字的段落，以及一份項目符號清單，下方顯示字元數" width="828" height="361">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，你可以將其放在視窗樹狀結構中任何接受該值的位置。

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

NewRichTextEditor 是原生捲動區域內的可編輯文件。Options.ID 會由 id 取代。使用 Into 取得其\*RichTextEditor。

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

RichTextEditorOptions 用於設定可編輯的 RTF 文件。Document 會被複製並正規化；每次內容或格式變更後，OnChange 都會收到一份分離的副本。Label 提供無障礙名稱。

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument 是 RichTextEditor 所編輯的可序列化值。每個文字區段恰好屬於一個區塊；區塊之間以邏輯換行分隔。Normalized 會合併具有相同標記的相鄰範圍。

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown 會重複使用原生 Markdown 剖析器。表格會轉換為以定位字元分隔的段落；其他受支援的區塊則保留其文件結構。

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor 會在原生捲動區域內掛載可編輯文件。

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor 是支援行內標記以及段落或清單區塊的原生可編輯文件。傳送文字或鍵盤輸入前，請先呼叫 Focus。指標、鍵盤和工具列方法共用同一份復原歷程，其中同時記錄文字和格式。

#### 方法

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks 會傳回新輸入文字將套用的標記。

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes 會傳回目前選取範圍中新文字將套用的樣式。

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo 會回報是否可執行重做步驟。

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo 會回報是否可執行復原步驟。

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document 會傳回目前文件的一份分離副本。

```go
func (e *RichTextEditor) Focus() error
```

Focus 會將鍵盤焦點移至可編輯文件。

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format 會將樣式變更套用至選取範圍或後續輸入的文字。回呼會針對選取的字元執行，且不得修改編輯器。

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs 會在單一復原步驟中，變更選取範圍觸及的每個段落。

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment 會插入一個可選取物件。ResolveAttachment 提供該物件的像素資料。

```go
func (e *RichTextEditor) PlainText() string
```

PlainText 會傳回文件文字，並以換行分隔各區塊。

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo 會重新套用下一個已復原的編輯。

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection 會使用目前的輸入樣式插入純文字，並將其記為單一復原步驟。

```go
func (e *RichTextEditor) Root() *Widget
```

Root 會傳回編輯器的捲動區域小工具。

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText 會依文件順序傳回選取的文字。

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection 會以 rune 偏移量傳回錨點和作用中的插入點。區塊間的換行計為一個偏移量。

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind 會將結構性區塊種類套用至每個選取的區塊；選取範圍折疊時，則套用至插入點所在的區塊。

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument 會取代文件並重設復原歷程。選取範圍會限制在新文字的範圍內。

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink 會設定網頁或電子郵件連結。即使宿主提供 OnLink，也會拒絕不安全的配置。

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList 會將選取的區塊轉換為項目符號或編號清單項目。

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph 會將選取的區塊轉換為段落。

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection 會設定錨點和插入點，而不變更內容。

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold 會對選取範圍套用或移除粗體；選取範圍折疊時，則切換下一個輸入字元的標記。

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode 會套用或移除行內程式碼格式。

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic 會套用或移除斜體。

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark 會對非空的選取範圍套用一個標記。若每個選取的字元都已有該標記，則改為移除標記。折疊的選取範圍只會影響後續輸入的文字。

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo 會還原先前的內容、格式和選取範圍。

若要在終端機中閱讀此 API，請以以上任一名稱執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor`。
