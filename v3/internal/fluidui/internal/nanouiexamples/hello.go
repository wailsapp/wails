package nanouiexamples

import (
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/nanoui"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const helloTodoLimit = 8

type Todo struct {
	ID    int
	Title string
	Done  bool
}

// HelloState keeps the greeting, todo collection and periodic status used by
// the upstream Hello example.
type HelloState struct {
	Name   string
	Todos  []Todo
	Uptime uint64
	last   time.Time
	nextID int
}

func NewHelloState() *HelloState {
	s := &HelloState{last: time.Now()}
	_, _ = s.Add("Try NanoUI")
	_, _ = s.Add("Call Go from the native UI")
	return s
}

func (s *HelloState) Greeting() string {
	name := strings.TrimSpace(s.Name)
	if name == "" {
		name = "stranger"
	}
	return "Hello, " + name + "!"
}

func (s *HelloState) Add(title string) (Todo, bool) {
	title = strings.TrimSpace(title)
	if title == "" || len(s.Todos) >= helloTodoLimit {
		return Todo{}, false
	}
	s.nextID++
	t := Todo{ID: s.nextID, Title: title}
	s.Todos = append(s.Todos, t)
	return t, true
}

func (s *HelloState) Toggle(id int) bool {
	for i := range s.Todos {
		if s.Todos[i].ID == id {
			s.Todos[i].Done = !s.Todos[i].Done
			return true
		}
	}
	return false
}

func (s *HelloState) Remove(id int) bool {
	for i := range s.Todos {
		if s.Todos[i].ID == id {
			s.Todos = append(s.Todos[:i], s.Todos[i+1:]...)
			return true
		}
	}
	return false
}

func (s *HelloState) Tick(now time.Time) bool {
	if now.Sub(s.last) < time.Second {
		return false
	}
	steps := uint64(now.Sub(s.last) / time.Second)
	s.Uptime += steps
	s.last = s.last.Add(time.Duration(steps) * time.Second)
	return true
}

// Hello returns the native counterpart of examples/hello. The original uses a
// webview bridge; this version keeps the greeting, CRUD controls and heartbeat
// in one accessible FluidUI window.
func Hello() App {
	state := NewHelloState()
	greeting := nanoui.NewHeading("hello-greeting", state.Greeting(), nanoui.HeadingProps{Level: nanoui.HeadingLevel1})
	name := nanoui.NewTextField("hello-name", nanoui.TextFieldProps{
		Placeholder: "Your name", Label: "Your name",
		OnChange: func(value string) { state.Name = value; greeting.Widget.Text = state.Greeting() },
	})
	status := nanoui.NewText("hello-status", "Connected · 0 seconds · 2 todos", nanoui.TextProps{Tone: nanoui.TextToneMuted})
	status.Widget.Accessibility = &fluidui.AccessibilityOptions{Label: stringPtr("Live status"), Description: "Heartbeat and active todo count"}
	taskInput := nanoui.NewTextField("hello-todo-input", nanoui.TextFieldProps{Placeholder: "Something to do", Label: "New todo"})
	type todoRow struct {
		id     int
		row    fluidui.Element
		check  fluidui.Element
		remove fluidui.Element
	}
	rows := make([]todoRow, helloTodoLimit)
	var refresh func()
	add := func(title string) bool {
		todo, ok := state.Add(title)
		if !ok {
			return false
		}
		for i := range rows {
			if rows[i].id == 0 {
				rows[i].id = todo.ID
				rows[i].check.Widget.Text = todo.Title
				rows[i].check.Widget.Checked = false
				rows[i].row.Widget.Hidden = false
				rows[i].remove.Widget.Hidden = false
				refresh()
				return true
			}
		}
		return false
	}
	for i := range rows {
		index := i
		check := nanoui.NewCheckbox(fmt.Sprintf("hello-todo-%d", i), nanoui.CheckboxProps{
			Label: "", OnChange: func(done bool) {
				if rows[index].id == 0 {
					return
				}
				for j := range state.Todos {
					if state.Todos[j].ID == rows[index].id {
						state.Todos[j].Done = done
						break
					}
				}
				refresh()
			},
		})
		check = check.WithFlex(fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0), Height: fluidui.Px(nanoui.CheckboxSize)})
		remove := nanoui.NewButton(fmt.Sprintf("hello-remove-%d", i), "Remove", nanoui.ButtonProps{Variant: nanoui.ButtonGhost, Size: 12, Label: "Remove todo", OnClick: func() {
			if rows[index].id == 0 {
				return
			}
			id := rows[index].id
			state.Remove(id)
			rows[index].id = 0
			rows[index].row.Widget.Hidden = true
			refresh()
		}})
		row := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Width: fluidui.Percent(100), Gap: 10, AlignItems: fluidui.AlignCenter}, check, remove).ID(fmt.Sprintf("hello-row-%d", i))
		row.Widget.Hidden, remove.Widget.Hidden = true, true
		rows[i] = todoRow{row: row, check: check, remove: remove}
	}
	refresh = func() {
		active, done := 0, 0
		for _, todo := range state.Todos {
			active++
			if todo.Done {
				done++
			}
		}
		status.Widget.Text = fmt.Sprintf("Connected · %d seconds · %d/%d todos complete", state.Uptime, done, active)
	}
	for i, initial := range state.Todos {
		rows[i].id = initial.ID
		rows[i].check.Widget.Text = initial.Title
		rows[i].row.Widget.Hidden, rows[i].remove.Widget.Hidden = false, false
	}
	addButton := nanoui.NewButton("hello-add-todo", "Add", nanoui.ButtonProps{Variant: nanoui.ButtonPrimary, OnClick: func() {
		if add(taskInput.Widget.Text) {
			taskInput.Widget.Text = ""
		}
	}})
	taskRow := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Row, Width: fluidui.Percent(100), Gap: 8, AlignItems: fluidui.AlignCenter}, taskInput, addButton).ID("hello-todo-entry")
	children := []fluidui.Element{
		greeting,
		nanoui.NewText("hello-copy", "A native greeting, editable todo list and live status.", nanoui.TextProps{Tone: nanoui.TextToneMuted}),
		name,
		status,
		nanoui.NewDivider("hello-divider"),
		nanoui.NewHeading("hello-todo-heading", "Todos", nanoui.HeadingProps{Level: nanoui.HeadingLevel2}),
		taskRow,
	}
	for _, row := range rows {
		children = append(children, row.row)
	}
	page := nanoui.NewScrollView("hello-page", nanoui.ScrollViewProps{Label: "Hello", Description: "Greeting and todo example"},
		fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Padding: fluidui.AllEdges(32), Gap: 14}, children...).ID("hello-content"),
	).WithFlex(fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)})
	return App{Title: "Hello", Width: 720, Height: 560, View: func() fluidui.Element { return page }, Tick: func() bool {
		if !state.Tick(time.Now()) {
			return false
		}
		refresh()
		return true
	}}
}

func stringPtr(s string) *string { return &s }
