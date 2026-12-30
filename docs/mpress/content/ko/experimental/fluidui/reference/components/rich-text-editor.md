---
title: "서식 있는 텍스트 편집기"
description: "서식 있는 텍스트 편집기는 제목, 굵게, 기울임꼴, 목록, 링크가 포함된 텍스트를 편집합니다. 문서는 Markdown이나 HTML로 저장할 수 있는 단순 값이며, 모든 변경 사항을 보고합니다."
slug: "experimental/fluidui/reference/components/rich-text-editor"
sourcePath: "experimental/fluidui/reference/components/rich-text-editor.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/rich-text-editor-dark.webp?theme=dark" alt="제목, 굵게 및 기울임꼴 단어가 포함된 문단, 글머리 기호 목록으로 구성된 릴리스 정보를 담고 있으며 아래에 문자 수가 표시된 편집기" width="828" height="361">
<img src="/assets/fluidui/reference/rich-text-editor-light.webp?theme=light" alt="제목, 굵게 및 기울임꼴 단어가 포함된 문단, 글머리 기호 목록으로 구성된 릴리스 정보를 담고 있으며 아래에 문자 수가 표시된 편집기" width="828" height="361">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 모든 위치에 배치할 수 있습니다.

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

NewRichTextEditor는 네이티브 스크롤 영역 안에 편집 가능한 문서를 만듭니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*RichTextEditor에 접근합니다.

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

RichTextEditorOptions는 편집 가능한 서식 있는 텍스트 문서를 구성합니다. Document는 복사된 후 정규화되며, OnChange는 콘텐츠나 서식이 변경될 때마다 원본과 분리된 복사본을 받습니다. Label은 접근성 이름을 제공합니다.

### RichTextDocument

```go
type RichTextDocument struct {
	Blocks []RichTextBlock `json:"blocks"`
}
```

RichTextDocument는 RichTextEditor가 편집하는 직렬화 가능한 값입니다. 각 텍스트 런은 정확히 하나의 블록에 속하며, 블록은 논리적 줄바꿈으로 구분됩니다. Normalized는 마크가 같은 인접 스팬을 병합합니다.

### ParseRichTextMarkdown

```go
func ParseRichTextMarkdown(source string) RichTextDocument
```

ParseRichTextMarkdown은 네이티브 Markdown 파서를 재사용합니다. 표는 탭으로 구분된 문단이 되며, 지원되는 다른 블록은 문서 구조를 유지합니다.

### UI.AddRichTextEditor

```go
func (ui *UI) AddRichTextEditor(options RichTextEditorOptions) (*RichTextEditor, error)
```

AddRichTextEditor는 네이티브 스크롤 영역 안에 편집 가능한 문서를 마운트합니다.

### RichTextEditor

```go
type RichTextEditor struct {
	// contains filtered or unexported fields
}
```

RichTextEditor는 인라인 마크와 문단 또는 목록 블록을 지원하는 편집 가능한 네이티브 문서입니다. 텍스트나 키보드 입력을 보내기 전에 Focus를 호출하십시오. 포인터, 키보드 및 도구 모음 메서드는 텍스트와 서식을 모두 기록하는 하나의 실행 취소 기록을 공유합니다.

#### 메서드

```go
func (e *RichTextEditor) ActiveMarks() RichTextMark
```

ActiveMarks는 새로 입력하는 텍스트에 적용될 마크를 반환합니다.

```go
func (e *RichTextEditor) Attributes() RichTextAttributes
```

Attributes는 현재 선택 영역에서 새 텍스트에 적용될 스타일을 반환합니다.

```go
func (e *RichTextEditor) CanRedo() bool
```

CanRedo는 다시 실행할 단계가 있는지 보고합니다.

```go
func (e *RichTextEditor) CanUndo() bool
```

CanUndo는 실행 취소할 단계가 있는지 보고합니다.

```go
func (e *RichTextEditor) Document() RichTextDocument
```

Document는 현재 문서에서 분리된 복사본을 반환합니다.

```go
func (e *RichTextEditor) Focus() error
```

Focus는 키보드 포커스를 편집 가능한 문서로 이동합니다.

```go
func (e *RichTextEditor) Format(change func(*RichTextAttributes)) bool
```

Format은 선택 영역이나 이후 입력에 스타일 변경을 적용합니다. 콜백은 선택된 문자마다 실행됩니다. 콜백은 편집기를 변경해서는 안 됩니다.

```go
func (e *RichTextEditor) FormatParagraphs(change func(*RichTextBlock)) bool
```

FormatParagraphs는 선택 영역이 걸쳐 있는 모든 문단을 하나의 실행 취소 단계로 변경합니다.

```go
func (e *RichTextEditor) Indent(levels int) bool
```

```go
func (e *RichTextEditor) InsertAttachment(attachment RichTextAttachment) bool
```

InsertAttachment는 선택 가능한 객체 하나를 삽입합니다. ResolveAttachment는 해당 객체의 픽셀을 제공합니다.

```go
func (e *RichTextEditor) PlainText() string
```

PlainText는 블록 사이에 줄바꿈을 넣은 문서 텍스트를 반환합니다.

```go
func (e *RichTextEditor) ReadOnly() bool
```

```go
func (e *RichTextEditor) Redo() bool
```

Redo는 다음 실행 취소된 편집을 다시 적용합니다.

```go
func (e *RichTextEditor) ReplaceSelection(text string) bool
```

ReplaceSelection은 현재 입력 스타일의 일반 텍스트를 하나의 실행 취소 단계로 삽입합니다.

```go
func (e *RichTextEditor) Root() *Widget
```

Root는 편집기의 스크롤 영역 위젯을 반환합니다.

```go
func (e *RichTextEditor) SelectedText() string
```

SelectedText는 선택된 텍스트를 문서 순서대로 반환합니다.

```go
func (e *RichTextEditor) Selection() (anchor, caret int)
```

Selection은 앵커와 활성 캐럿을 룬 오프셋으로 반환합니다. 블록 사이의 줄바꿈은 오프셋 하나로 계산됩니다.

```go
func (e *RichTextEditor) SetAlignment(a RichTextAlignment) bool
```

```go
func (e *RichTextEditor) SetBlockKind(kind RichTextBlockKind) bool
```

SetBlockKind는 선택된 모든 블록에 구조적 블록 종류를 적용하며, 선택 영역이 축소되어 있으면 캐럿이 있는 블록에 적용합니다.

```go
func (e *RichTextEditor) SetDocument(document RichTextDocument) error
```

SetDocument는 문서를 교체하고 실행 취소 기록을 초기화합니다. 선택 영역은 새 텍스트 범위에 맞게 제한됩니다.

```go
func (e *RichTextEditor) SetHeading(level int) bool
```

```go
func (e *RichTextEditor) SetLink(link string) bool
```

SetLink는 웹 또는 메일 링크를 설정합니다. 호스트가 OnLink를 제공하더라도 안전하지 않은 스킴은 거부됩니다.

```go
func (e *RichTextEditor) SetList(ordered bool) bool
```

SetList는 선택된 블록을 글머리 기호 또는 번호 매기기 목록 항목으로 변환합니다.

```go
func (e *RichTextEditor) SetParagraph() bool
```

SetParagraph는 선택된 블록을 문단으로 변환합니다.

```go
func (e *RichTextEditor) SetReadOnly(readOnly bool)
```

```go
func (e *RichTextEditor) SetSelection(anchor, caret int) error
```

SetSelection은 콘텐츠를 변경하지 않고 앵커와 캐럿을 설정합니다.

```go
func (e *RichTextEditor) SetTaskList() bool
```

```go
func (e *RichTextEditor) ToggleBold() bool
```

ToggleBold는 선택 영역에 굵게를 적용하거나 제거하며, 선택 영역이 축소되어 있으면 다음에 입력할 문자의 마크를 전환합니다.

```go
func (e *RichTextEditor) ToggleInlineCode() bool
```

ToggleInlineCode는 인라인 코드를 적용하거나 제거합니다.

```go
func (e *RichTextEditor) ToggleItalic() bool
```

ToggleItalic은 기울임꼴을 적용하거나 제거합니다.

```go
func (e *RichTextEditor) ToggleMark(mark RichTextMark) bool
```

ToggleMark는 비어 있지 않은 선택 영역에 마크 하나를 적용합니다. 선택된 모든 문자에 이미 해당 마크가 있으면 마크를 제거합니다. 축소된 선택 영역에서는 이후에 입력하는 텍스트에만 영향을 줍니다.

```go
func (e *RichTextEditor) ToggleTask(index int) bool
```

```go
func (e *RichTextEditor) Undo() bool
```

Undo는 이전 콘텐츠, 서식 및 선택 영역을 복원합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나를 사용하여 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewRichTextEditor`을 실행하십시오.
