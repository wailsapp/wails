---
title: "PDF ビューアー"
description: "PDF ビューアーは、ページ操作とズーム機能を備え、PDF 文書の各ページを表示します。メモリ上にすでにあるバイト列、またはディスク上のファイルを、パスワードの有無にかかわらず開けます。"
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="ページ移動用の矢印、ページ入力欄、ズームボタンを備えたツールバー、左側に並ぶページのサムネイル、その横に表示されたパンフレット『This is Wales』の表紙を含む PDF ビューアー。表紙には、教会の尖塔の下に色とりどりの家々が並ぶ港町が描かれている" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="ページ移動用の矢印、ページ入力欄、ズームボタンを備えたツールバー、左側に並ぶページのサムネイル、その横に表示されたパンフレット『This is Wales』の表紙を含む PDF ビューアー。表紙には、教会の尖塔の下に色とりどりの家々が並ぶ港町が描かれている" width="796" height="606">
</figure>

## 例

上の画像を描画したコードを次に示します。このコードは `Element` を返します。ウィンドウのツリーがこれを受け取る任意の場所に配置できます。

```go
// samplePDF is the document the PDF viewer example opens: Visit Wales's This is Wales. Here the
// gallery embeds the one copy of the file; in your own program, embed yours with
// //go:embed sample.pdf over a []byte variable.
var samplePDF = components.SamplePDF()

func pdfViewerExample() fluidui.Element {
	// samplePDF holds the file's bytes, from go:embed or os.ReadFile. To open a
	// file by path use NewPDFViewerFromFile, and for a protected one the
	// WithPassword variants.
	viewer, err := fluidui.NewPDFViewerFromBytes("manual", samplePDF, fluidui.PDFViewerProps{
		Label:    "Sample document",
		FitWidth: true,
	})
	if err != nil {
		return fluidui.NewText("Cannot open the document: "+err.Error(), fluidui.TextProps{})
	}
	return viewer.Element.WithHeight(fluidui.Px(420))
}
```

## API

### NewPDFViewerFromBytes

```go
func NewPDFViewerFromBytes(id string, data []byte, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytes は、NewPDFViewerFromFile のメモリ内データ版です。

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword は、NewPDFViewerFromFileWithPassword の暗号化されたメモリ内データ版です。

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer はビューアーを作成しますが、UI には追加しません。UI.AddTree で Element を一度追加し、操作する前に Layout を呼び出してください。nil の provider は有効な空状態です。パニックを発生させる代わりに、設定に関するメッセージを表示します。NewPDFViewerFromFile は、リポジトリ内のネイティブリーダーで実際の PDF を開き、それを基盤とするビューアーを返します。文書は一度だけ解析されます。ページのラスタライズは、ビューアーの worker を介して非同期のまま実行されます。ビューアーは、ファイルを開いた後、そのファイルを所有しません。

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword は、Standard Security Handler で保護された文書向けにパスワードを指定できる NewPDFViewerFromFile です。パスワードエラーは、pdf.ErrPasswordRequired（Open の場合）または pdf.ErrInvalidPassword として返されます。

### NewPDFViewer

```go
func NewPDFViewer(id string, props PDFViewerProps) *PDFViewer
```

### PDFViewerProps

```go
type PDFViewerProps struct {
	Provider     PDFPageProvider
	Page         int
	Zoom         float64
	Label        string
	FitWidth     bool
	OnPageChange func(page int)
	OnError      func(error)
}
```

PDFViewerProps は、provider を基盤とするページビューアーを設定します。Page は 0 から始まる初期ページインデックスです。Zoom は倍率で、1 は 72 DPI を意味します。0 の場合は 1 がデフォルト値になります。FitWidth は、レイアウトによってビューポートが提供されると、幅に合わせるモードで開始します。コールバックは 0 から始まるページインデックスを受け取り、プログラムから setter を呼び出した場合には実行されません。

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider は、ページのジオメトリとラスタライズされたページ内容を提供します。RenderPage の処理には時間がかかる場合があります。ビューアーは worker goroutine からこれを呼び出し、Poll を介して結果を公開します。実装は、ビューアーが行う少数の並行レンダリング呼び出しに対して安全でなければならず、UI の状態を変更してはいけません。

これは意図的にネイティブのページ provider 抽象化として設計されています。ASMR/HTML renderer は HTML chrome をレンダリングできますが、PDF のページ内容はレンダリングできないため、ビューアーはページをそこに経由させません。HTML プレビューを必要とするホストは、このビューアーを ASMR surface の横に埋め込めますが、ページの bitmap と text layer は引き続きこちらで扱われます。

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer は、ツールバー、ページレール、スクロール可能なページ領域を備えた複数ページ文書ビューアーです。レンダリング済みのページは Bitmap としてキャッシュされ、Renderer.DrawBitmap で描画されます。完了したレンダリング結果を渡すには、Poll（または Poll を呼び出すホストの更新ループ）を使用してください。UI goroutine が provider の処理待ちでブロックされることはありません。

ターミナルでこの API を参照するには、上記のいずれかの名前を指定して `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes` を実行します。
