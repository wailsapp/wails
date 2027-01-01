---
title: "설문지"
description: "설문지는 단일 선택, 복수 선택, 짧은 텍스트 또는 긴 텍스트 형식의 질문을 한 번에 하나씩 짧게 이어서 제시합니다. 필수 질문에 답해야 다음 질문으로 넘어가며, 답변은 모두 함께 반환됩니다."
slug: "experimental/fluidui/reference/components/questionnaire"
sourcePath: "experimental/fluidui/reference/components/questionnaire.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/questionnaire-dark.webp?theme=dark" alt="첫 번째 질문인 &#39;작업 공간 선택&#39;이 표시된 설문지. 개인 및 팀 선택 항목, 진행률 표시줄, 뒤로 및 계속 버튼, 아래쪽의 상태 줄이 있습니다." width="828" height="452">
<img src="/assets/fluidui/reference/questionnaire-light.webp?theme=light" alt="첫 번째 질문인 &#39;작업 공간 선택&#39;이 표시된 설문지. 개인 및 팀 선택 항목, 진행률 표시줄, 뒤로 및 계속 버튼, 아래쪽의 상태 줄이 있습니다." width="828" height="452">
</figure>

## 예제

위 그림을 그린 코드입니다. 이 코드는 `Element`을 반환하며, 창 트리에서 이를 받는 곳이라면 어디에나 배치할 수 있습니다.

```go
func questionnaireExample() fluidui.Element {
	status := fluidui.NewText("Answer the questions", fluidui.TextProps{})
	return fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12},
		fluidui.NewQuestionnaire(fluidui.QuestionnaireOptions{
			Questions: []fluidui.Question{
				{ID: "plan", Title: "Choose your workspace", Description: "You can change this later.", Required: true,
					Options: []fluidui.Choice{{Value: "personal", Text: "Personal"}, {Value: "team", Text: "Team"}}},
				{ID: "features", Title: "What do you need?", Type: fluidui.QuestionMultiple,
					Options: []fluidui.Choice{{Value: "charts", Text: "Charts"}, {Value: "forms", Text: "Forms"}, {Value: "chat", Text: "Messaging"}}},
				{ID: "name", Title: "What should we call you?", Type: fluidui.QuestionText, Required: true, Placeholder: "Your name"},
			},
			OnSubmit: func(answers map[string]fluidui.Answer) {
				status.Widget.Text = fmt.Sprintf("Submitted %d answers", len(answers))
			},
		}),
		status)
}
```

## API

### NewQuestionnaire

```go
func NewQuestionnaire(options QuestionnaireOptions) Element
```

NewQuestionnaire는 질문을 한 번에 하나씩 제시하고 형식이 지정된 답변을 수집합니다. Options.ID는 id로 대체됩니다. Into를 사용하여 해당 \*Questionnaire에 접근합니다.

### QuestionnaireOptions

```go
type QuestionnaireOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Questions  []Question
	Answers    map[string]Answer
	ShowAll    bool
	OnChange   func(string, Answer)
	OnSubmit   func(map[string]Answer)
}
```

### Question

```go
type Question struct {
	ID, Title, Description, Placeholder string
	Type                                QuestionType
	Options                             []Choice
	Required                            bool
	Validate                            func(Answer) error
}
```

### QuestionType

```go
type QuestionType string
```

```go
const (
	QuestionSingle   QuestionType = ""
	QuestionMultiple QuestionType = "multiple"
	QuestionText     QuestionType = "text"
	QuestionLongText QuestionType = "textarea"
)
```

### Choice

```go
type Choice struct {
	Value, Text string
	Disabled    bool
	// Icons place Lucide icons beside the label where the component draws them
	// (toggle groups); other components ignore it.
	Icons IconSlots
}
```

Choice는 유지되는 선택 그룹의 값 하나를 설명합니다.

### Answer

```go
type Answer struct {
	Text    string
	Values  []string
	Skipped bool
}
```

### UI.AddQuestionnaire

```go
func (ui *UI) AddQuestionnaire(options QuestionnaireOptions) (*Questionnaire, error)
```

### Questionnaire

```go
type Questionnaire struct {
	// contains filtered or unexported fields
}
```

#### 메서드

```go
func (q *Questionnaire) Back()
```

```go
func (q *Questionnaire) Next() error
```

```go
func (q *Questionnaire) Root() *Widget
```

```go
func (q *Questionnaire) SetAnswer(id string, answer Answer) error
```

```go
func (q *Questionnaire) Skip() error
```

```go
func (q *Questionnaire) State() QuestionnaireState
```

```go
func (q *Questionnaire) Submit() (map[string]Answer, error)
```


터미널에서 이 API를 확인하려면 위 이름 중 하나와 함께 `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewQuestionnaire`을 실행하세요.
