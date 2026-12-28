---
title: "問卷"
description: "問卷會一次提出一題，依序詢問一小組問題：單選、多選、短文字或長文字。必填問題必須回答後才能繼續，所有答案會一併傳回。"
slug: "experimental/fluidui/reference/components/questionnaire"
sourcePath: "experimental/fluidui/reference/components/questionnaire.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/questionnaire-dark.webp?theme=dark" alt="問卷顯示第一題「選擇您的工作區」，提供「個人」和「團隊」選項、進度列、「返回」和「繼續」按鈕，以及下方的狀態列" width="828" height="452">
<img src="/assets/fluidui/reference/questionnaire-light.webp?theme=light" alt="問卷顯示第一題「選擇您的工作區」，提供「個人」和「團隊」選項、進度列、「返回」和「繼續」按鈕，以及下方的狀態列" width="828" height="452">
</figure>

## 範例

這是繪製上圖的程式碼。它會傳回`Element`，您可以將其放在視窗樹狀結構中任何接受此值的位置。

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

NewQuestionnaire 會一次提出一個問題，並收集具型別的答案。Options.ID 會由 id 取代。使用 Into 取得其\*Questionnaire。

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

Choice 描述保留式選取群組中的一個值。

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

#### 方法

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


若要在終端機中閱讀此 API，請執行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewQuestionnaire`，並使用上方任一名稱。
