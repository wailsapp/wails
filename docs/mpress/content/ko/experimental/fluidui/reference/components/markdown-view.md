---
title: "Markdown 뷰"
description: "Markdown 뷰는 제목, 목록, 표, 코드 블록, 링크, 이미지 등 서식이 적용된 텍스트를 표시합니다. 너비에 맞춰 줄을 바꾸고 스크롤할 수 있으며, 사용자가 텍스트를 선택할 수 있습니다. 링크를 클릭하면 링크를 여는 대신 해당 클릭을 코드에 전달합니다."
slug: "experimental/fluidui/reference/components/markdown-view"
sourcePath: "experimental/fluidui/reference/components/markdown-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/markdown-view-dark.webp?theme=dark" alt="시작하기 제목, 링크, 명령어로 구성된 2열 표, Go 코드 블록, 마지막 링크를 표시하는 아래쪽 줄이 있는 Markdown 문서" width="723" height="469">
<img src="/assets/fluidui/reference/markdown-view-light.webp?theme=light" alt="시작하기 제목, 링크, 명령어로 구성된 2열 표, Go 코드 블록, 마지막 링크를 표시하는 아래쪽 줄이 있는 Markdown 문서" width="723" height="469">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func markdownViewExample() fluidui.Element {
	status := fluidui.NewText("Links report where they point", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewMarkdownView(fluidui.MarkdownViewOptions{
			Text: "# Getting started\n\nInstall the CLI, then read the [guide](https://wails.io/docs).\n\n" +
				"| Command | What it does |\n| --- | --- |\n| `wails3 init` | Create a project |\n| `wails3 dev` | Run with live reload |\n\n" +
				"```go\napp := application.New(application.Options{Name: \"notes\"})\n```\n",
			Flex:   &fluidui.FlexStyle{Height: fluidui.Px(290)},
			OnLink: func(url string) { status.Widget.Text = "Link: " + url },
		}).ID("readme"),
		status)
}
```

## API

### NewMarkdownView

```go
func NewMarkdownView(options MarkdownViewOptions) Element
```

NewMarkdownView는 일반 스크롤 영역 안에 Markdown 문서를 만들며, Options.AutoHeight를 사용하면 문서 높이만큼 긴 열을 만듭니다. Options.ID는 id로 대체됩니다. Into를 사용해 해당 \*MarkdownView에 접근하세요.

### MarkdownViewOptions

```go
type MarkdownViewOptions struct {
	ID, Parent string
	Text       string
	Bounds     Rect
	Flex       *FlexStyle
	// AutoHeight lays the document out at its natural height for the width it
	// is given, with no scroll area of its own, so that it sits in a
	// MessageScroller or a FlexColumn like a paragraph: a chat reply, say. It
	// measures again when its width or its text changes. Whatever holds it does
	// the scrolling, and a Height or MaxHeight in Flex is ignored. Selection,
	// links, tables and code blocks work as usual.
	AutoHeight bool
	// Images configures inline image sources and their display limits.
	Images MarkdownImageOptions
	// Padding is the space around the document. Nil keeps 16 on every side.
	// A transcript sets it smaller so a reply lines up with the rows around it.
	Padding *Edges
	// OnLink receives a sanitised destination after a click, Enter or Space.
	// The viewer never launches a browser itself. Links with active content
	// schemes (javascript:, data:, vbscript:, file:) are not activated.
	OnLink func(url string)
}
```

MarkdownViewOptions는 읽기 전용 Markdown 문서를 구성합니다. 뷰어는 세로로 스크롤하고 뷰포트에 맞춰 텍스트 줄을 바꾸며, 구성 요소 라이브러리의 나머지 부분과 동일한 GPU 그리기 방식으로 텍스트와 도형을 그립니다.

### UI.AddMarkdownView

```go
func (ui *UI) AddMarkdownView(options MarkdownViewOptions) (*MarkdownView, error)
```

AddMarkdownView는 일반 스크롤 영역 안에 네이티브 Markdown 문서를 마운트합니다. 텍스트는 UI의 측정기를 사용해 배치되며, 헤드리스 호출자가 측정기를 제공하지 않은 경우에는 결정론적 대체 구현을 사용합니다.

### MarkdownView

```go
type MarkdownView struct {
	// contains filtered or unexported fields
}
```

MarkdownView는 상태가 유지되는 네이티브 문서입니다. SetText는 TextView와 마찬가지로 소스를 다시 파싱하고 뷰포트를 맨 위로 되돌립니다.

#### 메서드

```go
func (v *MarkdownView) CopyMarkdownSelection() error
```

소스 매핑을 사용할 수 있으면 CopyMarkdownSelection은 선택이 닿은 블록의 원본 Markdown을 호스트 클립보드에 씁니다.

```go
func (v *MarkdownView) CopySelection() error
```

CopySelection은 선택한 일반 텍스트를 호스트 클립보드에 씁니다. 선택 영역이 비어 있으면 클립보드는 변경되지 않습니다. 뷰어는 HTML을 쓰지 않습니다.

```go
func (v *MarkdownView) Images() []MarkdownImage
```

Images는 현재 레이아웃에 있는 이미지를 반환합니다. 로드 완료 여부와 최종 경계를 확인하려면 WaitForImages 후에 Layout을 호출하세요.

```go
func (v *MarkdownView) Root() *Widget
```

```go
func (v *MarkdownView) SelectAll()
```

SelectAll은 문서의 전체 일반 텍스트를 선택합니다.

```go
func (v *MarkdownView) SelectedMarkdown() (string, bool)
```

SelectedMarkdown은 선택된 시각적 줄을 포함하는 정규화된 원본 Markdown을 반환합니다. 부분 선택은 선택이 닿은 각 줄의 기반이 되는 전체 소스 블록으로 확장되므로 결과는 항상 유효한 Markdown입니다. 선택이 닿은 줄 중 소스 범위가 없는 줄이 하나라도 있으면 불리언 값은 false입니다.

```go
func (v *MarkdownView) SelectedText() string
```

SelectedText는 선택한 텍스트를 문서 순서대로 반환합니다. 자동 줄바꿈으로 생긴 시각적 줄은 이어 붙이고, 명시적 줄바꿈과 블록 경계는 줄바꿈으로 유지합니다.

```go
func (v *MarkdownView) Selection() (anchor, caret int)
```

Selection은 문서의 평탄화된 일반 텍스트에서 앵커와 활성 캐럿의 위치를 룬 오프셋으로 반환합니다.

```go
func (v *MarkdownView) SetSelection(anchor, caret int)
```

SetSelection은 앵커와 활성 캐럿을 배치합니다. 오프셋은 현재 일반 텍스트 범위로 제한됩니다. 선택하려면 문서가 이미 측정되어 있어야 하므로, 레이아웃 후나 이벤트 콜백에서 호출하세요.

```go
func (v *MarkdownView) SetText(text string) error
```

SetText는 소스를 대체하고 뷰어를 맨 위로 되돌립니다. AutoHeight 뷰는 다음 레이아웃에서 새 문서의 높이를 적용합니다.

```go
func (v *MarkdownView) Text() string
```

```go
func (v *MarkdownView) WaitForImages(ctx context.Context) error
```

WaitForImages는 대기 중인 모든 이미지 로드가 완료되거나 ctx가 종료될 때까지 실행을 차단합니다. 애플리케이션 고루틴에서 호출하세요. 이미지 디코딩은 UI 고루틴에서 실행되지 않으므로, 그동안에도 뷰는 자리표시자를 계속 그릴 수 있습니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewMarkdownView`을 실행하세요.
