---
title: "태그 입력"
description: "태그 입력은 짧은 태그 목록을 보관합니다. Enter 키나 쉼표를 누르면 태그가 추가되고, Backspace 키나 제거 버튼을 누르면 태그가 삭제되며, 유효성 검사기는 메시지와 함께 태그를 거부할 수 있습니다."
slug: "experimental/fluidui/reference/components/tag-input"
sourcePath: "experimental/fluidui/reference/components/tag-input.md"
---

<figure class="component-shot">
<img src="/assets/fluidui/reference/tag-input-dark.webp?theme=dark" alt="레이블 아래에 설명이 있고 각각 제거 버튼이 있는 go, gpu, desktop 태그 세 개와 그 뒤에 다른 태그를 추가할 수 있는 빈 상자가 표시된 Topics 필드" width="588" height="106">
<img src="/assets/fluidui/reference/tag-input-light.webp?theme=light" alt="레이블 아래에 설명이 있고 각각 제거 버튼이 있는 go, gpu, desktop 태그 세 개와 그 뒤에 다른 태그를 추가할 수 있는 빈 상자가 표시된 Topics 필드" width="588" height="106">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창의 트리에서 이를 받는 곳이라면 어디든 넣을 수 있습니다.

```go
func tagInputExample() fluidui.Element {
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Px(380)},
		fluidui.NewTagInput(fluidui.TagInputOptions{
			Label:       "Topics",
			Description: "Press Enter or comma to add a tag.",
			Placeholder: "Add a topic",
			Tags:        []string{"go", "gpu", "desktop"},
			MaxTags:     6,
			Validate: func(tag string) error {
				if len(tag) < 2 {
					return fmt.Errorf("tags need at least two characters")
				}
				return nil
			},
		}))
}
```

## API

### NewTagInput

```go
func NewTagInput(options TagInputOptions) Element
```

NewTagInput은 칩으로 표시되는 짧은 값의 목록을 편집합니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*TagInput에 접근합니다.

### TagInputOptions

```go
type TagInputOptions struct {
	ID, Parent      string
	Tags            []string
	Separators      []rune
	Placeholder     string
	Label           string
	Description     string
	MaxTags         int
	AllowDuplicates bool
	Disabled        bool
	Invalid         bool
	Validate        func(string) error
	OnChange        func(TagInputState)
	Flex            *FlexStyle
}
```

TagInputOptions는 토큰화된 텍스트 컨트롤을 구성합니다. 태그는 위젯 자식이 아니라 값이므로 그 의미는 애플리케이션에서 관리합니다. Enter 키와 구성된 구분자는 입력 중인 값을 확정하며, 필드를 벗어날 때도 확정됩니다.

Separators가 nil이면 기본값은 쉼표입니다. nil이 아닌 빈 슬라이스를 지정하면 Enter 키로만 확정할 수 있습니다. Validate는 공백 제거, 중복 검사 및 MaxTags 검사 후에 실행됩니다. AllowDuplicates가 설정되지 않은 경우 중복 비교에서는 대소문자를 구분하지 않습니다. 모든 메서드와 콜백은 UI 업데이트 고루틴에서 실행해야 합니다.

### TagInput

```go
type TagInput struct {
	// contains filtered or unexported fields
}
```

TagInput은 상태가 유지되는 태그 필드입니다. 칩 버튼은 포인터나 키보드로 활성화하면 태그를 제거하며, 임시 입력 필드에서는 일반적인 텍스트 편집 기능이 그대로 유지됩니다.

#### 메서드

```go
func (t *TagInput) AddTag(value string) error
```

AddTag는 태그의 유효성을 검사한 후 추가합니다. 유효하지 않은 값은 Errors에 유지되고 OnChange를 통해 보고되며, 현재 태그를 대체하지 않습니다.

```go
func (t *TagInput) Error() error
```

Error는 가장 최근의 유효성 검사 오류를 반환하며, 오류가 없으면 nil을 반환합니다.

```go
func (t *TagInput) Errors() []TagInputError
```

Errors는 현재 유효성 검사 오류의 복사본을 반환합니다.

```go
func (t *TagInput) RemoveTag(value string) bool
```

RemoveTag는 정확히 일치하는 첫 번째 태그를 제거하고 해당 태그가 있었는지 여부를 반환합니다.

```go
func (t *TagInput) Root() *Widget
```

Root는 상태가 유지되는 루트 위젯을 반환합니다.

```go
func (t *TagInput) SetTags(tags []string) error
```

SetTags는 유효성 검사 후 허용된 태그를 대체합니다. 슬라이스가 실제로 변경된 경우에만 OnChange를 발생시킵니다.

```go
func (t *TagInput) Tags() []string
```

Tags는 허용된 태그를 표시 순서대로 복사하여 반환합니다.

### UI.AddTagInput

```go
func (ui *UI) AddTagInput(options TagInputOptions) (*TagInput, error)
```

AddTagInput은 태그 입력을 마운트하고 해당 컨트롤러를 반환합니다. Parent와 Flex는 루트의 위치를 지정하며, 칩이 다음 행으로 줄 바꿈되면 필드 자체가 늘어납니다.

터미널에서 이 API를 읽으려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewTagInput`을 실행합니다.
