---
title: "PDF-Viewer"
description: "Ein PDF-Viewer zeigt die Seiten eines PDF-Dokuments mit Steuerelementen für die Seitennavigation und den Zoom an. Er öffnet bereits im Arbeitsspeicher vorhandene Bytes oder eine Datei auf dem Datenträger, jeweils mit oder ohne Passwort."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="Ein PDF-Viewer mit einer Symbolleiste mit Pfeilen zur Seitennavigation, einem Seitenfeld und Zoomschaltflächen, einer Spalte mit Seitenminiaturen links und daneben dem Titelbild der Broschüre „This is Wales“, das eine Hafenstadt mit farbigen Häusern unter einem Kirchturm zeigt" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="Ein PDF-Viewer mit einer Symbolleiste mit Pfeilen zur Seitennavigation, einem Seitenfeld und Zoomschaltflächen, einer Spalte mit Seitenminiaturen links und daneben dem Titelbild der Broschüre „This is Wales“, das eine Hafenstadt mit farbigen Häusern unter einem Kirchturm zeigt" width="796" height="606">
</figure>

## Beispiel

Dies ist der Code, mit dem die obige Abbildung erstellt wurde. Er gibt ein `Element` zurück, das Sie überall dort einfügen können, wo der Baum eines Fensters ein solches Element akzeptiert.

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

NewPDFViewerFromBytes ist das im Arbeitsspeicher arbeitende Gegenstück zu NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword ist das im Arbeitsspeicher arbeitende Gegenstück zu NewPDFViewerFromFileWithPassword für verschlüsselte Dokumente.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer erstellt den Viewer, fügt ihn aber keiner Benutzeroberfläche hinzu. Fügen Sie Element einmal mit UI.AddTree hinzu und rufen Sie vor der Interaktion Layout auf. Ein nil-Provider ist ein gültiger leerer Zustand; statt einer Panic wird eine Konfigurationsmeldung ausgegeben. NewPDFViewerFromFile öffnet mit dem nativen Reader aus dem Repository eine echte PDF-Datei und gibt einen darauf basierenden Viewer zurück. Das Dokument wird einmal geparst; die Rasterung der Seiten erfolgt weiterhin asynchron durch den Worker des Viewers. Nach dem Öffnen besitzt der Viewer die Datei nicht.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword entspricht NewPDFViewerFromFile mit einem Passwort für Dokumente, die durch den Standard Security Handler geschützt sind. Passwortfehler werden als pdf.ErrPasswordRequired (bei Open) oder pdf.ErrInvalidPassword zurückgegeben.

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

PDFViewerProps konfiguriert einen Provider-basierten Seiten-Viewer. Page ist ein nullbasierter Index der anfänglich angezeigten Seite. Zoom ist ein Multiplikator, wobei 1 für 72 DPI steht; bei null wird standardmäßig 1 verwendet. Wenn das Layout einen Viewport bereitstellt, startet FitWidth im Modus zum Anpassen an die Breite. Callbacks erhalten nullbasierte Seitenindizes und werden bei programmatischen Settern nie ausgeführt.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider stellt die Seitengeometrie und den gerasterten Seiteninhalt bereit. RenderPage kann langsam sein; der Viewer ruft es aus einer Worker-Goroutine auf und veröffentlicht das Ergebnis über Poll. Implementierungen müssen für die geringe Anzahl gleichzeitiger Renderaufrufe des Viewers sicher sein und dürfen den Zustand der Benutzeroberfläche nicht verändern.

Dies ist bewusst eine native Abstraktion für Seiten-Provider. Der ASMR/HTML-Renderer kann HTML-Oberflächenelemente, aber keine PDF-Seiteninhalte rendern. Daher leitet der Viewer die Seiten nicht durch ihn. Ein Host, der eine HTML-Vorschau benötigt, kann diesen Viewer neben einer ASMR-Oberfläche einbetten; das Seitenbitmap und die Textebene verbleiben jedoch hier.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer ist ein mehrseitiger Dokument-Viewer mit einer Symbolleiste, einer Seitenleiste und einer scrollbaren Seitenfläche. Gerenderte Seiten werden als Bitmaps zwischengespeichert und mit Renderer.DrawBitmap gezeichnet. Verwenden Sie Poll oder eine Aktualisierungsschleife des Hosts, die Poll aufruft, um abgeschlossene Renderings bereitzustellen. Die UI-Goroutine wird durch den Provider nie blockiert.

Um diese API in einem Terminal zu lesen, führen Sie `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes` mit einem beliebigen der oben genannten Namen aus.
