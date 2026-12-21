---
title: "问卷"
description: "问卷每次提出一个问题，以简短的问题序列收集单选、多选、短文本或长文本回答。必须回答必答问题才能继续，所有答案会一起返回。"
slug: "experimental/fluidui/reference/components/questionnaire"
sourcePath: "experimental/fluidui/reference/components/questionnaire.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/questionnaire-dark.webp?theme=dark" alt="问卷的第一个问题“选择你的工作区”，包含“个人”和“团队”选项、进度条、“返回”和“继续”按钮，以及下方的状态行" width="828" height="452">
<img src="/assets/fluidui/reference/questionnaire-light.webp?theme=light" alt="问卷的第一个问题“选择你的工作区”，包含“个人”和“团队”选项、进度条、“返回”和“继续”按钮，以及下方的状态行" width="828" height="452">
</figure>

## 示例

以上图片由这段代码绘制。它返回一个`Element`，可以将其放在窗口树中任何接受该类型的位置。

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

NewQuestionnaire每次提出一个问题并收集类型化答案。Options.ID会替换为id。使用Into访问其\*Questionnaire。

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

Choice描述保留型选择组中的一个值。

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


要在终端中阅读此API，请运行`go doc github.com/wailsapp/wails/v3/pkg/fluidui NewQuestionnaire`，并使用上面的任意名称。
