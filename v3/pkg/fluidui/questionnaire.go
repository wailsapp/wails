package fluidui

import (
	"fmt"
	"slices"
	"strings"
)

type QuestionType string

const (
	QuestionSingle   QuestionType = ""
	QuestionMultiple QuestionType = "multiple"
	QuestionText     QuestionType = "text"
	QuestionLongText QuestionType = "textarea"
)

type Answer struct {
	Text    string
	Values  []string
	Skipped bool
}
type Question struct {
	ID, Title, Description, Placeholder string
	Type                                QuestionType
	Options                             []Choice
	Required                            bool
	Validate                            func(Answer) error
}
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
type QuestionnaireState struct {
	Index, Count int
	Complete     bool
	Answers      map[string]Answer
	Errors       map[string]string
}
type Questionnaire struct {
	ui           *UI
	root         *Widget
	options      QuestionnaireOptions
	answers      map[string]Answer
	errors       map[string]string
	index        int
	complete     bool
	focusPending bool
	widgets      map[string]*Widget
}

func cloneAnswer(a Answer) Answer      { a.Values = slices.Clone(a.Values); return a }
func (q *Questionnaire) Root() *Widget { return q.root }

func (ui *UI) AddQuestionnaire(options QuestionnaireOptions) (*Questionnaire, error) {
	return addMounted[*Questionnaire](ui, idNewQuestionnaire(options.ID, options))
}

// NewQuestionnaire asks questions one at a time and collects typed answers.
// Options.ID is replaced by id. Use Into to reach its *Questionnaire.
func NewQuestionnaire(options QuestionnaireOptions) Element {
	return idNewQuestionnaire(placeholderID(), options)
}

// idNewQuestionnaire is NewQuestionnaire with the ID it is given.
func idNewQuestionnaire(id string, options QuestionnaireOptions) Element {
	options.ID = id
	if len(options.Questions) == 0 {
		return failedElement(id, fmt.Errorf("questionnaire requires questions"))
	}
	options.Questions = slices.Clone(options.Questions)
	seen := map[string]bool{}
	for i, question := range options.Questions {
		if question.ID == "" || seen[question.ID] || strings.TrimSpace(question.Title) == "" {
			return failedElement(id, fmt.Errorf("question IDs must be unique and titles nonempty"))
		}
		seen[question.ID] = true
		switch question.Type {
		case QuestionText, QuestionLongText:
			if len(question.Options) != 0 {
				return failedElement(id, fmt.Errorf("text question %q cannot contain choices", question.ID))
			}
		case QuestionSingle, QuestionMultiple:
			if len(question.Options) == 0 {
				return failedElement(id, fmt.Errorf("choice question %q requires options", question.ID))
			}
			enabled := false
			for _, choice := range question.Options {
				if strings.TrimSpace(choice.Text) == "" {
					return failedElement(id, fmt.Errorf("question %q contains an unlabelled choice", question.ID))
				}
				enabled = enabled || !choice.Disabled
			}
			if question.Required && !enabled {
				return failedElement(id, fmt.Errorf("required question %q needs an enabled choice", question.ID))
			}
			if err := validateChoices(question.Options, nil, true); err != nil {
				return failedElement(id, err)
			}
		default:
			return failedElement(id, fmt.Errorf("unsupported question type %q", question.Type))
		}
		options.Questions[i].Options = slices.Clone(question.Options)
	}
	q := &Questionnaire{ui: unmounted, options: options, answers: map[string]Answer{}, errors: map[string]string{}}
	for question, answer := range options.Answers {
		if err := q.validateAnswer(question, answer, false); err != nil {
			return failedElement(id, err)
		}
		q.answers[question] = cloneAnswer(answer)
	}
	style := FlexStyle{Direction: Column, Gap: 20, NoShrink: true}
	if options.Flex != nil {
		style = *options.Flex
		style.Direction = Column
	}
	tree := Element{Widget: &Widget{ID: options.ID, Parent: options.Parent, Kind: FlexKind, Bounds: options.Bounds, Flex: &style}}
	tree.Widget.component = &componentHooks{afterLayout: func(*UI, *Widget) { q.applyPendingFocus() }}
	tree.Children = append(tree.Children, idText(options.ID+"::status", ""), idNewProgress(options.ID+"::progress", 0))
	for _, question := range options.Questions {
		fieldID := options.ID + "::question:" + question.ID
		control := q.control(question, fieldID+"::control")
		field := idField(fieldID, control).Label(question.Title).Description(question.Description).Required(question.Required).built()
		tree.Children = append(tree.Children, field)
	}
	footer := idFlexRow(options.ID+"::footer",
		idButton(options.ID+"::back", "Back").Variant(Outline).OnClick(func() { q.Back() }),
		idButton(options.ID+"::skip", "Skip").Variant(Ghost).OnClick(func() { _ = q.Skip() }),
		idButton(options.ID+"::next", "Continue").OnClick(func() { _ = q.Next() })).Gap(8).Wrap().NoShrink()
	tree.Children = append(tree.Children, footer)
	q.root = tree.Widget
	return mounted(tree, q, func(ui *UI) { q.ui = ui }, func(ui *UI) error {
		q.widgets = map[string]*Widget{}
		for _, w := range ui.widgets {
			if ui.descendant(w, q.root.ID) {
				q.widgets[w.ID] = w
			}
		}
		q.sync()
		return nil
	})
}

func (q *Questionnaire) control(question Question, id string) Element {
	answer := q.answers[question.ID]
	switch question.Type {
	case QuestionText, QuestionLongText:
		props := InputProps{Value: answer.Text, Placeholder: question.Placeholder, OnChange: func(value string) { _ = q.SetAnswer(question.ID, Answer{Text: value}) }}
		if question.Type == QuestionLongText {
			return idNewTextarea(id, props)
		}
		props.OnCommit = func(string) { _ = q.Next() }
		return idNewInput(id, props)
	case QuestionMultiple:
		group := idFlexColumn(id).Gap(12)
		for _, option := range question.Options {
			checkbox := idCheckbox(id + "::" + option.Value).Checked(slices.Contains(answer.Values, option.Value)).Disabled(option.Disabled).OnChange(func(checked bool) {
				value := cloneAnswer(q.answers[question.ID])
				value.Skipped = false
				value.Values = slices.DeleteFunc(value.Values, func(s string) bool { return s == option.Value })
				if checked {
					value.Values = append(value.Values, option.Value)
				}
				_ = q.SetAnswer(question.ID, value)
			})
			label := idNewLabel(id+"::label:"+option.Value, option.Text)
			label.Widget.component = &componentHooks{pointer: func(ui *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
				w := ui.byID[checkbox.Widget.ID]
				if phase != pointerDown || w == nil || !ui.available(w) || !ui.worldBounds(label.Widget).Contains(x, y) || !ui.pointVisible(label.Widget, x, y) {
					return false
				}
				ui.setFocus(w, false)
				ui.activate(w)
				return true
			}}
			group = group.WithChildren(idFlexRow(id+"::row:"+option.Value, checkbox, label).Gap(8).Align(AlignCenter))
		}
		return group
	default:
		value := ""
		if len(answer.Values) > 0 {
			value = answer.Values[0]
		}
		return idNewRadioGroup(id, RadioGroupProps{Options: question.Options, Value: value, OnChange: func(value string) { _ = q.SetAnswer(question.ID, Answer{Values: []string{value}}) }})
	}
}

func (q *Questionnaire) question(id string) (Question, bool) {
	for _, question := range q.options.Questions {
		if question.ID == id {
			return question, true
		}
	}
	return Question{}, false
}
func (q *Questionnaire) validateAnswer(id string, answer Answer, required bool) error {
	question, ok := q.question(id)
	if !ok {
		return fmt.Errorf("unknown question %q", id)
	}
	if answer.Skipped {
		if answer.Text != "" || len(answer.Values) != 0 {
			return fmt.Errorf("skipped answer cannot also contain a response")
		}
		if question.Required {
			return fmt.Errorf("this question is required")
		}
		return nil
	}
	if question.Type == QuestionText || question.Type == QuestionLongText {
		if len(answer.Values) > 0 {
			return fmt.Errorf("text question requires a text answer")
		}
		if required && question.Required && strings.TrimSpace(answer.Text) == "" {
			return fmt.Errorf("enter an answer to continue")
		}
	} else {
		if answer.Text != "" || question.Type == QuestionSingle && len(answer.Values) > 1 {
			return fmt.Errorf("invalid choice answer")
		}
		seen := map[string]bool{}
		for _, value := range answer.Values {
			valid := false
			for _, choice := range question.Options {
				valid = valid || choice.Value == value && !choice.Disabled
			}
			if !valid || seen[value] {
				return fmt.Errorf("invalid or repeated choice %q", value)
			}
			seen[value] = true
		}
		if required && question.Required && len(answer.Values) == 0 {
			return fmt.Errorf("select an option to continue")
		}
	}
	if required && question.Validate != nil {
		return question.Validate(cloneAnswer(answer))
	}
	return nil
}

func (q *Questionnaire) SetAnswer(id string, answer Answer) error {
	if err := q.alive(); err != nil {
		return err
	}
	if err := q.validateAnswer(id, answer, false); err != nil {
		return err
	}
	q.answers[id] = cloneAnswer(answer)
	delete(q.errors, id)
	q.complete = false
	question, _ := q.question(id)
	control := q.options.ID + "::question:" + id + "::control"
	if question.Type == QuestionText || question.Type == QuestionLongText {
		if w := q.ui.byID[control]; w != nil && w.Text != answer.Text {
			w.Text = answer.Text
			w.cursor = len([]rune(answer.Text))
			w.selectionAnchor = w.cursor
			w.editHistory = nil
			w.textPresentation = nil
		}
	} else {
		for _, option := range question.Options {
			if w := q.ui.byID[control+"::"+option.Value]; w != nil {
				w.Checked = slices.Contains(answer.Values, option.Value)
			}
		}
	}
	q.sync()
	if q.options.OnChange != nil {
		q.options.OnChange(id, cloneAnswer(answer))
	}
	return nil
}

func (q *Questionnaire) check(index int) error {
	question := q.options.Questions[index]
	err := q.validateAnswer(question.ID, q.answers[question.ID], true)
	if err != nil {
		q.errors[question.ID] = err.Error()
	} else {
		delete(q.errors, question.ID)
	}
	return err
}
func (q *Questionnaire) Next() error {
	if err := q.alive(); err != nil {
		return err
	}
	if q.options.ShowAll || q.index == len(q.options.Questions)-1 {
		_, err := q.Submit()
		return err
	}
	if err := q.check(q.index); err != nil {
		q.sync()
		return err
	}
	q.index++
	q.sync()
	q.focusCurrent()
	return nil
}
func (q *Questionnaire) Back() {
	if q.alive() != nil {
		return
	}
	if q.index > 0 {
		q.index--
		q.complete = false
		q.sync()
		q.focusCurrent()
	}
}
func (q *Questionnaire) Skip() error {
	if err := q.alive(); err != nil {
		return err
	}
	question := q.options.Questions[q.index]
	if err := q.SetAnswer(question.ID, Answer{Skipped: true}); err != nil {
		return err
	}
	return q.Next()
}
func (q *Questionnaire) Submit() (map[string]Answer, error) {
	if err := q.alive(); err != nil {
		return nil, err
	}
	if q.complete {
		return q.State().Answers, nil
	}
	var first error
	index := q.index
	for i := range q.options.Questions {
		if err := q.check(i); err != nil && first == nil {
			first = err
			index = i
		}
	}
	if first != nil {
		q.index = index
		q.sync()
		q.focusCurrent()
		return nil, first
	}
	q.complete = true
	q.sync()
	answers := q.State().Answers
	if q.options.OnSubmit != nil {
		q.options.OnSubmit(answers)
	}
	return q.State().Answers, nil
}
func (q *Questionnaire) State() QuestionnaireState {
	state := QuestionnaireState{Index: q.index, Count: len(q.options.Questions), Complete: q.complete, Answers: map[string]Answer{}, Errors: map[string]string{}}
	for k, v := range q.answers {
		state.Answers[k] = cloneAnswer(v)
	}
	for k, v := range q.errors {
		state.Errors[k] = v
	}
	return state
}
func (q *Questionnaire) sync() {
	if q.root == nil {
		return
	}
	id := q.options.ID
	q.ui.byID[id+"::status"].Text = fmt.Sprintf("Question %d of %d", q.index+1, len(q.options.Questions))
	if q.complete {
		q.ui.byID[id+"::status"].Text = "Responses submitted"
	}
	q.ui.byID[id+"::progress"].Value = float64(q.index) / float64(len(q.options.Questions))
	if q.complete {
		q.ui.byID[id+"::progress"].Value = 1
	}
	for i, question := range q.options.Questions {
		field := id + "::question:" + question.ID
		q.ui.byID[field].Hidden = !q.options.ShowAll && i != q.index
		_ = q.ui.SetFieldError(field, q.errors[question.ID])
	}
	q.ui.byID[id+"::back"].Hidden = q.options.ShowAll
	q.ui.byID[id+"::back"].Disabled = q.index == 0
	q.ui.byID[id+"::skip"].Hidden = q.options.ShowAll || q.options.Questions[q.index].Required
	next := q.ui.byID[id+"::next"]
	next.Text = "Continue"
	if q.options.ShowAll || q.index == len(q.options.Questions)-1 {
		next.Text = "Submit"
	}
	next.Disabled = q.complete
}
func (q *Questionnaire) alive() error {
	for id, original := range q.widgets {
		if q.ui.byID[id] != original {
			return fmt.Errorf("questionnaire widget %q has been removed or replaced", id)
		}
	}
	if q.root == nil || q.ui.byID[q.root.ID] != q.root {
		return fmt.Errorf("questionnaire has been removed")
	}
	return nil
}

// Newly revealed questions have not been laid out yet. Reveal their focus only
// after layout, so a stale zero rectangle cannot scroll an ancestor to the top.
func (q *Questionnaire) focusCurrent() { q.focusPending = true }
func (q *Questionnaire) applyPendingFocus() {
	if !q.focusPending || q.alive() != nil {
		return
	}
	q.focusPending = false
	id := q.options.ID + "::question:" + q.options.Questions[q.index].ID
	for _, w := range q.ui.focusOrder() {
		if q.ui.descendant(w, id) && q.ui.tabStop(w) {
			q.ui.setFocus(w, true)
			return
		}
	}
}
