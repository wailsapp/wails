---
title: "Questionário"
description: "Um questionário apresenta uma breve série de perguntas, uma de cada vez: escolha única, múltiplas escolhas ou texto curto ou longo. As perguntas obrigatórias precisam ser respondidas antes de prosseguir, e as respostas são retornadas em conjunto."
slug: "experimental/fluidui/reference/components/questionnaire"
sourcePath: "experimental/fluidui/reference/components/questionnaire.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/questionnaire-dark.webp?theme=dark" alt="Um questionário em sua primeira pergunta, Escolha seu espaço de trabalho, com as opções Pessoal e Equipe, uma barra de progresso, os botões Voltar e Continuar e uma linha de status abaixo" width="828" height="452">
<img src="/assets/fluidui/reference/questionnaire-light.webp?theme=light" alt="Um questionário em sua primeira pergunta, Escolha seu espaço de trabalho, com as opções Pessoal e Equipe, uma barra de progresso, os botões Voltar e Continuar e uma linha de status abaixo" width="828" height="452">
</figure>

## Exemplo

Este é o código que gerou a imagem acima. Ele retorna um `Element`, que você pode inserir em qualquer lugar que aceite esse elemento na árvore de uma janela.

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

NewQuestionnaire apresenta uma pergunta de cada vez e coleta respostas tipadas. Options.ID é substituído por id. Use Into para acessar seu \*Questionnaire.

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

Choice descreve um valor em um grupo de seleção retido.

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

#### Métodos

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


Para consultar esta API em um terminal, execute `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewQuestionnaire` usando qualquer um dos nomes acima.
