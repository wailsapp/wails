---
title: "텍스트 뷰"
description: "텍스트 뷰는 읽기 전용 텍스트를 고정 폭 글꼴로 표시하며, 선택적으로 줄 번호와 구문 색상을 적용할 수 있습니다. 사용자는 스크롤하고 텍스트를 선택할 수 있으며, 복사본은 코드에서 관리합니다."
slug: "experimental/fluidui/reference/components/text-view"
sourcePath: "experimental/fluidui/reference/components/text-view.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/text-view-dark.webp?theme=dark" alt="줄 번호가 표시되고 키워드, 문자열 및 함수 호출에 구문 색상이 적용된 Go 소스 파일" width="814" height="425">
<img src="/assets/fluidui/reference/text-view-light.webp?theme=light" alt="줄 번호가 표시되고 키워드, 문자열 및 함수 호출에 구문 색상이 적용된 Go 소스 파일" width="814" height="425">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 모든 위치에 넣을 수 있습니다.

```go
func textViewExample() fluidui.Element {
	return fluidui.NewTextView(fluidui.TextViewOptions{
		Text: `package main

import (
	"log"
	"net/http"
)

func main() {
	http.Handle("/", http.FileServer(http.Dir("public")))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
`,
		Language:    syntax.Go,
		LineNumbers: true,
		Flex:        &fluidui.FlexStyle{Height: fluidui.Px(270)},
	}).ID("server")
}
```

## API

### NewTextView

```go
func NewTextView(options TextViewOptions) Element
```

NewTextView는 스크롤할 수 있는 읽기 전용 텍스트 문서입니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*TextView에 접근하세요.

### TextViewOptions

```go
type TextViewOptions struct {
	ID, Parent, Text string
	Bounds           Rect
	Flex             *FlexStyle
	LineNumbers      bool
	Language         syntax.Language
}
```

TextViewOptions는 줄 바꿈을 하지 않는 읽기 전용 고정 폭 글꼴 문서를 구성합니다. 복사는 애플리케이션에서 관리하며, Text는 줄 바꿈을 포함한 원본 텍스트를 정확히 반환합니다.

### UI.AddTextView

```go
func (ui *UI) AddTextView(options TextViewOptions) (*TextView, error)
```

### TextView

```go
type TextView struct {
	// contains filtered or unexported fields
}
```

TextView는 보이는 줄만 그리며 일반 네이티브 스크롤바를 사용합니다. 편집기가 아닌 문서 미리 보기이므로 선택하거나 내용을 변경하는 UI는 없습니다.

#### 메서드

```go
func (v *TextView) Root() *Widget
```

```go
func (v *TextView) SetLanguage(language syntax.Language) error
```

```go
func (v *TextView) SetText(text string) error
```

SetText는 문서를 교체하고 스크롤 위치를 왼쪽 위로 되돌립니다.

```go
func (v *TextView) Text() string
```


터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTextView`을 실행하세요.
