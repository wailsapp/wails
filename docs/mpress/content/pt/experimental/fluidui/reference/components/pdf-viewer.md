---
title: "Visualizador de PDF"
description: "Um visualizador de PDF exibe as páginas de um documento PDF com controles de página e zoom. Ele abre bytes que já estão na memória ou um arquivo no disco, com ou sem senha."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="Um visualizador de PDF com uma barra de ferramentas que contém setas de navegação entre páginas, um campo de página e botões de zoom; uma coluna de miniaturas de páginas à esquerda; e, ao lado, a capa do folheto This is Wales, que mostra uma cidade portuária com casas coloridas sob a torre de uma igreja" width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="Um visualizador de PDF com uma barra de ferramentas que contém setas de navegação entre páginas, um campo de página e botões de zoom; uma coluna de miniaturas de páginas à esquerda; e, ao lado, a capa do folheto This is Wales, que mostra uma cidade portuária com casas coloridas sob a torre de uma igreja" width="796" height="606">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que pode ser colocado em qualquer lugar da árvore de uma janela que aceite esse tipo de elemento.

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

NewPDFViewerFromBytes é o equivalente em memória de NewPDFViewerFromFile.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword é o equivalente criptografado em memória de NewPDFViewerFromFileWithPassword.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer cria o visualizador, mas não o adiciona a uma interface do usuário. Adicione Element uma vez com UI.AddTree e chame Layout antes de qualquer interação. Um provider nil é um estado vazio válido; ele exibe uma mensagem de configuração em vez de causar panic. NewPDFViewerFromFile abre um PDF real com o leitor nativo presente no repositório e retorna um visualizador baseado nele. O documento é analisado uma única vez; a rasterização das páginas permanece assíncrona por meio do worker do visualizador. Após a abertura, o visualizador não é proprietário do arquivo.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword é NewPDFViewerFromFile com uma senha para documentos protegidos pelo Standard Security Handler. Os erros de senha são retornados como pdf.ErrPasswordRequired (para Open) ou pdf.ErrInvalidPassword.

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

PDFViewerProps configura um visualizador de páginas baseado em um provider. Page é o índice inicial da página, começando em zero. Zoom é um multiplicador em que 1 significa 72 DPI; o valor zero usa 1 como padrão. FitWidth inicia no modo de ajuste à largura assim que o layout fornece uma viewport. Os callbacks recebem índices de página começando em zero e nunca são executados por setters programáticos.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider fornece a geometria das páginas e o conteúdo rasterizado delas. RenderPage pode ser lento; o visualizador o chama a partir de uma goroutine worker e publica o resultado por meio de Poll. As implementações devem ser seguras para o pequeno número de chamadas de renderização simultâneas do visualizador e não devem modificar o estado da interface do usuário.

Esta é intencionalmente uma abstração nativa de provider de páginas. O renderizador ASMR/HTML pode renderizar a estrutura visual em HTML, mas não o conteúdo das páginas do PDF; por isso, o visualizador não encaminha as páginas por ele. Um host que queira uma visualização em HTML pode incorporar este visualizador ao lado de uma superfície ASMR, mas o bitmap da página e a camada de texto permanecem aqui.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer é um visualizador de documentos com várias páginas, uma barra de ferramentas, uma faixa de páginas e uma superfície de páginas rolável. As páginas renderizadas são armazenadas em cache como Bitmaps e desenhadas com Renderer.DrawBitmap. Use Poll (ou um loop de atualização do host que o chame) para entregar as renderizações concluídas; a goroutine da interface do usuário nunca é bloqueada pelo provider.

Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes` com qualquer um dos nomes acima.
