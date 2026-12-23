---
title: "PDF 뷰어"
description: "PDF 뷰어는 페이지 컨트롤과 확대/축소 기능을 사용해 PDF 문서의 페이지를 표시합니다. 암호 사용 여부와 관계없이, 메모리에 이미 있는 바이트 또는 디스크의 파일을 엽니다."
slug: "experimental/fluidui/reference/components/pdf-viewer"
sourcePath: "experimental/fluidui/reference/components/pdf-viewer.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/pdf-viewer-dark.webp?theme=dark" alt="페이지 이동 화살표, 페이지 입력란, 확대/축소 버튼으로 구성된 도구 모음과 왼쪽의 페이지 썸네일 열을 갖춘 PDF 뷰어. 그 옆에는 교회 첨탑 아래로 알록달록한 집들이 늘어선 항구 마을을 담은 ‘This is Wales’ 브로슈어 표지가 표시되어 있습니다." width="796" height="606">
<img src="/assets/fluidui/reference/pdf-viewer-light.webp?theme=light" alt="페이지 이동 화살표, 페이지 입력란, 확대/축소 버튼으로 구성된 도구 모음과 왼쪽의 페이지 썸네일 열을 갖춘 PDF 뷰어. 그 옆에는 교회 첨탑 아래로 알록달록한 집들이 늘어선 항구 마을을 담은 ‘This is Wales’ 브로슈어 표지가 표시되어 있습니다." width="796" height="606">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에든 배치할 수 있습니다.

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

NewPDFViewerFromBytes는 NewPDFViewerFromFile과 동일한 기능을 메모리 내 데이터에 제공합니다.

### NewPDFViewerFromBytesWithPassword

```go
func NewPDFViewerFromBytesWithPassword(id string, data []byte, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromBytesWithPassword는 NewPDFViewerFromFileWithPassword와 동일한 기능을 암호화된 메모리 내 데이터에 제공합니다.

### NewPDFViewerFromFile

```go
func NewPDFViewerFromFile(id, path string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewer는 뷰어를 생성하지만 UI에는 추가하지 않습니다. UI.AddTree를 사용해 Element를 한 번 추가하고, 상호작용하기 전에 Layout을 호출하십시오. nil provider는 유효한 빈 상태이며, 패닉을 일으키는 대신 구성 메시지를 표시합니다. NewPDFViewerFromFile은 저장소에 포함된 네이티브 리더로 실제 PDF를 열고 이를 기반으로 하는 뷰어를 반환합니다. 문서는 한 번만 파싱되며, 페이지 래스터화는 뷰어의 worker를 통해 계속 비동기식으로 수행됩니다. 뷰어는 파일을 연 후 해당 파일의 소유권을 갖지 않습니다.

### NewPDFViewerFromFileWithPassword

```go
func NewPDFViewerFromFileWithPassword(id, path, password string, props PDFViewerProps) (*PDFViewer, error)
```

NewPDFViewerFromFileWithPassword는 Standard Security Handler로 보호된 문서에 암호를 사용하도록 한 NewPDFViewerFromFile입니다. 암호 오류는 pdf.ErrPasswordRequired(Open의 경우) 또는 pdf.ErrInvalidPassword로 반환됩니다.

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

PDFViewerProps는 provider 기반 페이지 뷰어를 구성합니다. Page는 0부터 시작하는 초기 페이지 인덱스입니다. Zoom은 배율이며 1은 72 DPI를 의미하고, 0이면 기본값으로 1을 사용합니다. FitWidth는 레이아웃에서 뷰포트가 제공되면 너비 맞춤 모드로 시작합니다. 콜백은 0부터 시작하는 페이지 인덱스를 받으며 프로그래밍 방식의 setter에서는 절대 실행되지 않습니다.

### PDFPageProvider

```go
type PDFPageProvider interface {
	PageCount() int
	PageSize(page int) (width, height float64, err error)
	RenderPage(page int, dpi float64) (image.Image, error)
}
```

PDFPageProvider는 페이지의 기하 정보와 래스터 페이지 콘텐츠를 제공합니다. RenderPage는 느릴 수 있습니다. 뷰어는 worker goroutine에서 이를 호출하고 Poll을 통해 결과를 게시합니다. 구현은 뷰어가 수행하는 소수의 동시 렌더링 호출에 안전해야 하며 UI 상태를 변경해서는 안 됩니다.

이는 의도적으로 네이티브 페이지 provider 추상화로 설계되었습니다. ASMR/HTML renderer는 HTML chrome을 렌더링할 수 있지만 PDF 페이지 콘텐츠는 렌더링할 수 없으므로, 뷰어는 페이지를 이를 통해 처리하지 않습니다. HTML 미리 보기가 필요한 host는 ASMR surface 옆에 이 뷰어를 임베드할 수 있지만, 페이지 bitmap과 text layer는 계속 여기에 유지됩니다.

### PDFViewer

```go
type PDFViewer struct {
	Element Element
	// contains filtered or unexported fields
}
```

PDFViewer는 도구 모음, 페이지 레일, 스크롤 가능한 페이지 surface를 갖춘 다중 페이지 문서 뷰어입니다. 렌더링된 페이지는 Bitmap으로 캐시되고 Renderer.DrawBitmap으로 그려집니다. 완료된 렌더링 결과를 전달하려면 Poll 또는 Poll을 호출하는 host 업데이트 루프를 사용하십시오. UI goroutine은 provider를 기다리느라 차단되지 않습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewPDFViewerFromBytes`을 실행하십시오.
