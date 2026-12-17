---
title: "PDF viewer"
description: "A PDF viewer shows the pages of a PDF document with page controls and zoom. It opens bytes already in memory or a file on disk, with or without a password."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="A PDF viewer with a toolbar of page arrows, a page box and zoom buttons, a column of page thumbnails at the left, and the cover of the brochure This is Wales beside it, a harbour town of coloured houses under a church spire" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="A PDF viewer with a toolbar of page arrows, a page box and zoom buttons, a column of page thumbnails at the left, and the cover of the brochure This is Wales beside it, a harbour town of coloured houses under a church spire" width="796" height="606">
</figure>

## Example

This is the code that drew the picture above. It returns an `Element`, which you can put
anywhere a window's tree takes one.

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
		return fluidui.NewText("pdf-error", "Cannot open the document: "+err.Error(), fluidui.TextProps{})
	}
	return viewer.Element.WithHeight(fluidui.Px(420))
}
```

## API

### NewPDFViewerFromBytes

```go
func NewPDFViewerFromBytes(id string, data []byte, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytes is the in-memory equivalent of NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword is the encrypted in-memory equivalent of NewPDFViewerFromFileWithPassword.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer creates the viewer but does not add it to a UI. Add Element once with UI.AddTree and call Layout before interaction. A nil provider is a valid empty state; it reports a configuration message rather than panicking. NewPDFViewerFromFile opens a real PDF with the in-repository native reader and returns a viewer backed by it. The document is parsed once; page rasterisation remains asynchronous through the viewer's worker. The viewer does not own the file after opening.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword is NewPDFViewerFromFile with a password for Standard Security Handler protected documents. Password errors are returned as pdf.ErrPasswordRequired (for Open) or pdf.ErrInvalidPassword.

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

PDFViewerProps configures a provider-backed page viewer. Page is a zero-based initial page index. Zoom is a multiplier where 1 means 72 DPI; zero defaults to 1. FitWidth starts in fit-to-width mode once layout supplies a viewport. Callbacks receive zero-based page indexes and never run for programmatic setters.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider supplies page geometry and raster page content. RenderPage may be slow; the viewer calls it from a worker goroutine and publishes the result through Poll. Implementations must be safe for the viewer's small number of concurrent render calls and must not mutate UI state.

This is intentionally a native page-provider abstraction. The ASMR/HTML renderer can render HTML chrome but not PDF page content, so the viewer does not route pages through it. A host that wants an HTML preview can embed this viewer beside an ASMR surface, but the page bitmap and text layer remain here.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer is a multi-page document viewer with a toolbar, a page rail and a scrolling page surface. Rendered pages are cached as Bitmaps and painted with Renderer.DrawBitmap. Use Poll (or a host update loop that calls it) to deliver completed renders; the UI goroutine never blocks on the provider.

To read this API in a terminal, run `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes`, with any name above.
