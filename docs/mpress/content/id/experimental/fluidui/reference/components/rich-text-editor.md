---
title: "Editor teks kaya"
description: "Editor teks kaya mengedit teks berformat dengan judul, huruf tebal, huruf miring, daftar, dan tautan. Dokumennya berupa nilai biasa yang dapat Anda simpan sebagai Markdown atau HTML, dan editor melaporkan setiap perubahan."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="Editor yang berisi catatan rilis dengan judul, paragraf dengan kata-kata bercetak tebal dan miring, serta daftar berpoin, dengan jumlah karakter di bawahnya" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="Editor yang berisi catatan rilis dengan judul, paragraf dengan kata-kata bercetak tebal dan miring, serta daftar berpoin, dengan jumlah karakter di bawahnya" width="828" height="361">
</figure>

## Contoh

Berikut adalah kode yang menggambar gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di mana pun pohon sebuah jendela menerima nilai tersebut.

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

NewRichTextEditor adalah dokumen yang dapat diedit di dalam area gulir native. Options.ID diganti dengan id. Gunakan Into untuk mengakses \*RichTextEditor miliknya.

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

RichTextEditorOptions mengonfigurasi dokumen teks kaya yang dapat diedit. Document disalin dan dinormalisasi; OnChange menerima salinan terpisah setelah setiap perubahan konten atau pemformatan. Label menyediakan nama aksesibel.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument adalah nilai yang dapat diserialisasi dan diedit oleh RichTextEditor. Setiap rentang teks berada tepat dalam satu blok; blok dipisahkan oleh baris baru logis. Span bersebelahan dengan markah yang sama digabungkan oleh Normalized.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown menggunakan kembali parser Markdown native. Tabel menjadi paragraf bertab; blok lain yang didukung mempertahankan struktur dokumennya.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor memasang dokumen yang dapat diedit di dalam area gulir native.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor adalah dokumen native yang dapat diedit dengan markah sebaris serta blok paragraf atau daftar. Panggil Focus sebelum mengirim teks atau input papan ketik. Metode penunjuk, papan ketik, dan bilah alat berbagi satu riwayat urungkan yang mencatat teks maupun pemformatan.

#### Metode

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks mengembalikan markah yang akan diterapkan pada teks yang baru diketik.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes mengembalikan gaya yang akan diterapkan pada teks baru di pilihan saat ini.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo melaporkan apakah langkah ulangi tersedia.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo melaporkan apakah langkah urungkan tersedia.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document mengembalikan salinan terpisah dari dokumen saat ini.

```go
func (e *RichTextEditor) Focus() error
```

Focus memindahkan fokus papan ketik ke dokumen yang dapat diedit.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format menerapkan perubahan gaya pada pilihan atau pengetikan berikutnya. Callback dijalankan untuk karakter yang dipilih. Callback tidak boleh mengubah editor.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs mengubah setiap paragraf yang tersentuh oleh pilihan sebagai satu langkah urungkan.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment menyisipkan satu objek yang dapat dipilih. ResolveAttachment menyediakan pikselnya.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText mengembalikan teks dokumen dengan baris baru di antara blok.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo menerapkan kembali pengeditan berikutnya yang telah diurungkan.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection menyisipkan teks biasa dengan gaya pengetikan saat ini sebagai satu langkah urungkan.

```go
func (e *RichTextEditor) Root() *Widget
```

Root mengembalikan widget area gulir milik editor.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText mengembalikan teks yang dipilih sesuai urutan dalam dokumen.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection mengembalikan jangkar dan karet aktif sebagai offset rune. Baris baru di antara blok dihitung sebagai satu offset.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind menerapkan jenis blok struktural pada setiap blok yang dipilih, atau pada blok tempat karet berada ketika pilihan diciutkan.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument mengganti dokumen dan mengatur ulang riwayat urungkan. Pilihan dibatasi agar tetap berada dalam teks baru.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink menetapkan tautan web atau surel. Skema yang tidak aman ditolak meskipun host menyediakan OnLink.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList mengonversi blok yang dipilih menjadi item daftar berpoin atau bernomor.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph mengonversi blok yang dipilih menjadi paragraf.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection menetapkan jangkar dan karet tanpa mengubah konten.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold menerapkan atau menghapus cetak tebal pada pilihan, atau mengalihkan markah untuk karakter berikutnya yang diketik ketika pilihan diciutkan.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode menerapkan atau menghapus kode sebaris.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic menerapkan atau menghapus cetak miring.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark menerapkan satu markah pada pilihan yang tidak kosong. Jika setiap karakter yang dipilih sudah memiliki markah tersebut, markah itu akan dihapus. Pilihan yang diciutkan hanya memengaruhi teks yang diketik setelahnya.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo memulihkan konten, pemformatan, dan pilihan sebelumnya.

Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor` dengan salah satu nama di atas.
