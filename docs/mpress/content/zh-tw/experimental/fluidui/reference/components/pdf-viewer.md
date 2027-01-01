---
title: "PDF 檢視器"
description: "PDF 檢視器會顯示 PDF 文件的頁面，並提供頁面控制與縮放功能。它可以開啟已載入記憶體的位元組資料或磁碟上的檔案，無論是否受密碼保護。"
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="PDF 檢視器，工具列包含翻頁箭頭、頁碼方塊與縮放按鈕；左側有一欄頁面縮圖，旁邊顯示《This is Wales》手冊的封面，畫面是一座教堂尖塔下、遍布彩色房屋的港口小鎮" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="PDF 檢視器，工具列包含翻頁箭頭、頁碼方塊與縮放按鈕；左側有一欄頁面縮圖，旁邊顯示《This is Wales》手冊的封面，畫面是一座教堂尖塔下、遍布彩色房屋的港口小鎮" width="796" height="606">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將它放在視窗樹中任何接受此型別的位置。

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

NewPDFViewerFromBytes 是 NewPDFViewerFromFile 的記憶體內版本。

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword 是 NewPDFViewerFromFileWithPassword 的加密記憶體內版本。

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer 會建立檢視器，但不會將它加入 UI。請使用 UI.AddTree 加入一次 Element，並在互動前呼叫 Layout。nil provider 是有效的空白狀態；它會回報設定訊息，而不會發生 panic。NewPDFViewerFromFile 使用儲存庫內的原生讀取器開啟真正的 PDF，並傳回以該讀取器為後端的檢視器。文件只會剖析一次；頁面點陣化仍由檢視器的 worker 非同步執行。檢視器開啟檔案後並不擁有該檔案。

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword 是可傳入密碼的 NewPDFViewerFromFile，用於受 Standard Security Handler 保護的文件。密碼錯誤會以 pdf.ErrPasswordRequired（針對 Open）或 pdf.ErrInvalidPassword 傳回。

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

PDFViewerProps 用來設定以 provider 為後端的頁面檢視器。Page 是從零開始的初始頁面索引。Zoom 是倍率，其中1表示72 DPI；若為零，則預設為1。在版面配置提供 viewport 後，FitWidth 會以符合寬度模式啟動。回呼會接收從零開始的頁面索引，且絕不會因程式呼叫 setter 而執行。

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider 提供頁面幾何資訊與點陣化頁面內容。RenderPage 可能很慢；檢視器會從 worker goroutine 呼叫它，並透過 Poll 發布結果。實作必須能安全處理檢視器少量的並行算繪呼叫，且不得修改 UI 狀態。

這是刻意設計的原生頁面 provider 抽象層。ASMR/HTML 算繪器可以算繪 HTML 介面框架，但無法算繪 PDF 頁面內容，因此檢視器不會透過它處理頁面。若 host 需要 HTML 預覽，可以將此檢視器嵌入 ASMR surface 旁，但頁面點陣圖與文字圖層仍保留於此。

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer 是多頁文件檢視器，包含工具列、頁面導覽列與可捲動的頁面區域。算繪完成的頁面會以 Bitmap 快取，並使用 Renderer.DrawBitmap 繪製。請使用 Poll（或會呼叫它的 host 更新迴圈）傳遞已完成的算繪結果；UI goroutine 絕不會因 provider 而阻塞。

若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes`，並搭配上述任一名稱。
