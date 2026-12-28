---
title: "PDF 查看器"
description: "PDF 查看器可显示 PDF 文档的页面，并提供翻页控件和缩放功能。它可以打开内存中已有的字节数据或磁盘上的文件，支持有密码和无密码两种情况。"
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="一个 PDF 查看器，工具栏中有翻页箭头、页码框和缩放按钮，左侧有一列页面缩略图，旁边显示宣传册《This is Wales》的封面，画面是一座港口小镇，教堂尖塔下坐落着色彩缤纷的房屋" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="一个 PDF 查看器，工具栏中有翻页箭头、页码框和缩放按钮，左侧有一列页面缩略图，旁边显示宣传册《This is Wales》的封面，画面是一座港口小镇，教堂尖塔下坐落着色彩缤纷的房屋" width="796" height="606">
</figure>

## 示例

以下是绘制上图的代码。它返回一个`Element`，可将其放在窗口树中任何接受该类型的位置。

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

NewPDFViewerFromBytes 是 NewPDFViewerFromFile 的内存数据版本。

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword 是 NewPDFViewerFromFileWithPassword 的加密内存数据版本。

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer 会创建查看器，但不会将其添加到 UI。使用 UI.AddTree 添加一次 Element，并在交互前调用 Layout。nil provider 是有效的空状态；此时会报告配置消息，而不会发生 panic。NewPDFViewerFromFile 使用仓库内置的原生读取器打开真实的 PDF，并返回由该读取器支持的查看器。文档只解析一次；页面栅格化仍由查看器的工作协程异步执行。打开后，查看器不负责管理该文件。

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword 是带密码的 NewPDFViewerFromFile，用于受 Standard Security Handler 保护的文档。密码错误会返回 pdf.ErrPasswordRequired（针对 Open）或 pdf.ErrInvalidPassword。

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

PDFViewerProps 用于配置由 provider 支持的页面查看器。Page 是从零开始的初始页面索引。Zoom 是缩放倍数，其中1表示72 DPI；零值默认为1。布局提供视口后，FitWidth 会以适应宽度模式启动。回调接收从零开始的页面索引，并且绝不会因程序化 setter 而运行。

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider 提供页面几何信息和栅格化页面内容。RenderPage 可能较慢；查看器会从工作 goroutine 中调用它，并通过 Poll 发布结果。实现必须能安全处理查看器发起的少量并发渲染调用，并且不得修改 UI 状态。

这是有意设计的原生页面 provider 抽象。ASMR/HTML 渲染器可以渲染 HTML 界面框架，但无法渲染 PDF 页面内容，因此查看器不会让页面经过该渲染器。若宿主需要 HTML 预览，可以将此查看器嵌入 ASMR 表面旁边，但页面位图和文本层仍保留在此处。

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer 是一个多页文档查看器，包含工具栏、页面栏和可滚动的页面区域。渲染后的页面会作为 Bitmap 缓存，并使用 Renderer.DrawBitmap 绘制。使用 Poll（或调用 Poll 的宿主更新循环）传递已完成的渲染结果；UI goroutine 绝不会因 provider 而阻塞。

要在终端中阅读此 API，请以以上任意名称运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes`。
