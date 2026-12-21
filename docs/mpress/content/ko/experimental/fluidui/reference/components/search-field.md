---
title: "검색 필드"
description: "검색 필드는 문서에서 항목을 찾기 위한 텍스트 입력 필드로, 돋보기와 지우기 버튼이 있습니다. 검색어를 전달하며, 일치 항목을 차례로 탐색할 수 있는 이전 및 다음 동작을 제공합니다."
slug: "experimental/fluidui/reference/components/search-field"
sourcePath: "experimental/fluidui/reference/components/search-field.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/search-field-dark.webp?theme=dark" alt="돋보기 아이콘과 Find a file 자리표시자, 오른쪽의 이전 및 다음 갈매기형 아이콘이 있는 검색 필드. 아래에는 5 files라고 표시된 상태 줄이 있음" width="511" height="137">
<img src="/assets/fluidui/reference/search-field-light.webp?theme=light" alt="돋보기 아이콘과 Find a file 자리표시자, 오른쪽의 이전 및 다음 갈매기형 아이콘이 있는 검색 필드. 아래에는 5 files라고 표시된 상태 줄이 있음" width="511" height="137">
</figure>

## 예제

위 그림을 그리는 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 어느 위치에나 배치할 수 있습니다.

```go
func searchFieldExample() fluidui.Element {
	files := []string{"README.md", "main.go", "main_test.go", "go.mod", "ui.go"}
	status := fluidui.NewText("5 files", fluidui.TextProps{})
	var matches []string
	step := 0
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(340)},
		fluidui.NewSearchField(fluidui.SearchFieldProps{
			Placeholder: "Find a file",
			OnChange: func(query string) {
				matches, step = nil, 0
				for _, f := range files {
					if query != "" && strings.Contains(f, strings.ToLower(query)) {
						matches = append(matches, f)
					}
				}
				status.Widget.Text = fmt.Sprintf("%d matches", len(matches))
			},
			OnNext: func() {
				if len(matches) > 0 {
					step = (step + 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
			OnPrevious: func() {
				if len(matches) > 0 {
					step = (step + len(matches) - 1) % len(matches)
					status.Widget.Text = "Showing " + matches[step]
				}
			},
		}),
		status)
}
```

## API

### NewSearchField

```go
func NewSearchField(p SearchFieldProps) Element
```

NewSearchField는 SearchField를 요소로 반환합니다. 해당 \*SearchField에 접근하려면 Into를 사용하세요.

### SearchFieldProps

```go
type SearchFieldProps struct {
	Placeholder        string
	OnChange           func(query string)
	OnNext, OnPrevious func()
}
```

SearchFieldProps는 상태 캡션 및 이전/다음 동작이 있는 검색어 입력 필드인 검색 필드를 구성합니다. Enter를 누르면 다음 일치 항목으로 이동하고, Shift+Enter를 누르면 이전 일치 항목으로 이동하며, Escape를 누르면 검색어를 지웁니다.

### SearchField

```go
type SearchField struct {
	// contains filtered or unexported fields
}
```

SearchField는 합성 요소입니다. Element를 사용해 마운트한 다음, 메서드를 사용해 이를 읽고 업데이트하세요.

#### 메서드

```go
func (s *SearchField) InputID() string
```

```go
func (s *SearchField) Query() string
```

```go
func (s *SearchField) SetQuery(q string)
```

```go
func (s *SearchField) SetStatus(text string)
```

SetStatus는 "12개 중 3"와 같은 일치 항목 수를 표시합니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewSearchField`을 실행하세요.
