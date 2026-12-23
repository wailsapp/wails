---
title: "Kuesioner"
description: "Kuesioner mengajukan serangkaian pertanyaan singkat, satu per satu: satu pilihan, beberapa pilihan, teks pendek, atau teks panjang. Pertanyaan wajib harus dijawab sebelum beralih ke pertanyaan berikutnya, dan semua jawaban dikembalikan secara bersamaan."
slug: "experimental/fluidui/reference/components/questionnaire"
sourcePath: "experimental/fluidui/reference/components/questionnaire.md"
---

<figure class="component-shot wide">
<img src="/assets/fluidui/reference/questionnaire-dark.webp?theme=dark" alt="Kuesioner pada pertanyaan pertamanya, Pilih ruang kerja Anda, dengan pilihan Pribadi dan Tim, bilah kemajuan, tombol Kembali dan Lanjutkan, serta baris status di bawahnya" width="828" height="452">
<img src="/assets/fluidui/reference/questionnaire-light.webp?theme=light" alt="Kuesioner pada pertanyaan pertamanya, Pilih ruang kerja Anda, dengan pilihan Pribadi dan Tim, bilah kemajuan, tombol Kembali dan Lanjutkan, serta baris status di bawahnya" width="828" height="452">
</figure>

## Contoh

Berikut adalah kode yang menghasilkan gambar di atas. Kode ini mengembalikan `Element`, yang dapat Anda tempatkan di bagian mana pun dalam hierarki jendela yang menerima nilai tersebut.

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

NewQuestionnaire mengajukan pertanyaan satu per satu dan mengumpulkan jawaban bertipe. Options.ID digantikan oleh id. Gunakan Into untuk mengakses \*Questionnaire miliknya.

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

Choice mendeskripsikan satu nilai dalam grup pilihan yang dipertahankan.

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

#### Metode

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


Untuk membaca API ini di terminal, jalankan `go doc github.com/wailsapp/wails/v3/pkg/fluidui NewQuestionnaire` dengan salah satu nama di atas.
