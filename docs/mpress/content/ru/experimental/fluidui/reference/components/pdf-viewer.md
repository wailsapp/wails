---
title: "Средство просмотра PDF"
description: "Средство просмотра PDF отображает страницы PDF-документа и предоставляет элементы управления страницами и масштабом. Оно открывает уже находящиеся в памяти байты или файл на диске — с паролем или без него."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="Средство просмотра PDF с панелью инструментов, на которой расположены стрелки навигации по страницам, поле номера страницы и кнопки масштабирования; слева находится столбец миниатюр страниц, а рядом — обложка брошюры This is Wales с изображением портового городка с разноцветными домами под церковным шпилем" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="Средство просмотра PDF с панелью инструментов, на которой расположены стрелки навигации по страницам, поле номера страницы и кнопки масштабирования; слева находится столбец миниатюр страниц, а рядом — обложка брошюры This is Wales с изображением портового городка с разноцветными домами под церковным шпилем" width="796" height="606">
</figure>

## Пример

Это код, с помощью которого создано изображение выше. Он возвращает `Element`, который можно поместить в любое место дерева окна, принимающее такой элемент.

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

NewPDFViewerFromBytes — хранящий данные в памяти эквивалент NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword — хранящий зашифрованные данные в памяти эквивалент NewPDFViewerFromFileWithPassword.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer создаёт средство просмотра, но не добавляет его в пользовательский интерфейс. Один раз добавьте Element с помощью UI.AddTree и перед взаимодействием вызовите Layout. Провайдер со значением nil представляет допустимое пустое состояние: вместо паники выводится сообщение о конфигурации. NewPDFViewerFromFile открывает настоящий PDF-файл с помощью встроенного в репозиторий нативного средства чтения и возвращает работающее на его основе средство просмотра. Документ разбирается один раз, а растеризация страниц по-прежнему выполняется асинхронно рабочей горутиной средства просмотра. После открытия средство просмотра не владеет файлом.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword — это NewPDFViewerFromFile с паролем для документов, защищённых с помощью Standard Security Handler. Ошибки пароля возвращаются как pdf.ErrPasswordRequired (для Open) или pdf.ErrInvalidPassword.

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

PDFViewerProps настраивает средство просмотра страниц на основе провайдера. Page — начальный индекс страницы, отсчитываемый от нуля. Zoom — множитель, где 1 соответствует 72 DPI; при нулевом значении используется 1. Если задано FitWidth, режим подгонки по ширине включается после того, как Layout предоставит область просмотра. Обратные вызовы получают индексы страниц, отсчитываемые от нуля, и никогда не выполняются для программных сеттеров.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider предоставляет геометрию страниц и их растровое содержимое. RenderPage может работать медленно; средство просмотра вызывает его из рабочей горутины и публикует результат через Poll. Реализации должны быть безопасны при небольшом числе одновременных вызовов рендеринга со стороны средства просмотра и не должны изменять состояние пользовательского интерфейса.

Это намеренно реализовано как нативная абстракция провайдера страниц. Рендерер ASMR/HTML может отрисовывать HTML-обрамление, но не содержимое страниц PDF, поэтому средство просмотра не передаёт ему страницы. Хост, которому нужен предварительный просмотр в HTML, может встроить это средство просмотра рядом с поверхностью ASMR, но растровое изображение страницы и текстовый слой останутся здесь.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer — средство просмотра многостраничных документов с панелью инструментов, боковой панелью страниц и прокручиваемой областью страниц. Отрендеренные страницы кэшируются как Bitmap и отрисовываются с помощью Renderer.DrawBitmap. Для доставки результатов завершённого рендеринга используйте Poll или цикл обновления хоста, который его вызывает; горутина пользовательского интерфейса никогда не блокируется в ожидании провайдера.

Чтобы просмотреть этот API в терминале, выполните `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes`, указав любое из приведённых выше имён.
