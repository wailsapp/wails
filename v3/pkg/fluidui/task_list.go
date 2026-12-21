package fluidui

import (
	"fmt"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// TaskStatus is where one step of an agent's plan has got to.
type TaskStatus string

// The empty status is TaskPending: a task waits until the agent starts it.
const (
	TaskPending   TaskStatus = "pending"
	TaskRunning   TaskStatus = "running"
	TaskCompleted TaskStatus = "completed"
)

// Task is one step of an agent's plan: what it is, and where it has got to.
type Task struct {
	Title  string
	Status TaskStatus
}

// TaskListProps configures a TaskList. Tasks are the plan's steps in order.
// Open starts the list open. OnOpenChange is called when the user
// opens or closes it.
type TaskListProps struct {
	Tasks []Task
	// Active shimmers the running step, while the agent is at work on it. A
	// list from an earlier turn, or one the agent has stopped, is still.
	Active       bool
	Open         bool
	OnOpenChange func(bool)
}

// TaskList is an agent's plan or todo list in its timeline, such as Claude's
// TodoWrite or Codex's update_plan: one line of progress that opens to list
// every step.
type TaskList struct {
	ui                   *UI
	root, header, body   *Widget
	label, count, detail *Widget
	tasks                []Task
	active               bool
	titles               []*Widget // each row's title, to start or stop its shimmer
	rows                 []string
	accessible           string
}

// The header lines up with a ToolCall's, and the steps start under its label.
const (
	taskListPadX   = 10
	taskListIcon   = 14
	taskListGap    = 8
	taskListIndent = taskListPadX + taskListIcon + taskListGap
)

// AddTaskList is NewTaskList followed by AddTree.
func (ui *UI) AddTaskList(id string, props TaskListProps) (*TaskList, error) {
	return addMounted[*TaskList](ui, idNewTaskList(id, props))
}

// NewTaskList is a row for an agent's plan. Closed, it is one line: a list
// icon, "Tasks", how many are done of how many, the step under way, or else the
// next one to do, cut short to fit, and a chevron. Once every step is done it
// says so. Pointer, Enter and Space open it, to list each step with its status:
// a check for a completed step, a ringed dot and a shimmering title for the one
// running, and an empty ring for one still to do. SetTasks replaces the plan as
// the agent revises it. BindOpen opens and closes it. Use Into to reach its
// *TaskList:
//
//	var plan *fluidui.TaskList
//	fluidui.NewTaskList(fluidui.TaskListProps{Tasks: []fluidui.Task{
//		{Title: "Read the config loader", Status: fluidui.TaskCompleted},
//		{Title: "Apply defaults first", Status: fluidui.TaskRunning},
//		{Title: "Add a test for an empty path"},
//	}}).Into(&plan)
//	// when the agent updates its plan
//	err := plan.SetTasks(tasks)
func NewTaskList(props TaskListProps) Element {
	return idNewTaskList(placeholderID(), props)
}

// idNewTaskList is NewTaskList with the ID it is given.
func idNewTaskList(id string, props TaskListProps) Element {
	if id == "" {
		return failedElement(id, fmt.Errorf("task list requires an ID"))
	}
	tasks, err := validTasks(props.Tasks)
	if err != nil {
		return failedElement(id, fmt.Errorf("task list %q: %w", id, err))
	}
	c := &TaskList{ui: unmounted, tasks: tasks, active: props.Active}
	c.root = &Widget{ID: id, Kind: CollapsibleKind, Open: props.Open,
		Flex: &FlexStyle{Direction: Column, Width: Percent(100), NoShrink: true},
		OnEvent: func(e Event) {
			open, ok := e.Value.(bool)
			if e.Type != OpenChange || !ok {
				return
			}
			c.refresh()
			if props.OnOpenChange != nil {
				props.OnOpenChange(open)
			}
		}}

	// The header is the collapsible's trigger: the engine opens and closes the
	// body, restores focus and reports OpenChange. OnKey only makes it a stop.
	c.header = &Widget{ID: id + "::header", Kind: FlexKind, Trigger: id,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: taskListGap, MinHeight: Px(32), Width: Percent(100),
			Padding: Edges{Top: 6, Right: taskListPadX, Bottom: 6, Left: taskListPadX}, NoShrink: true},
		OnKey:         func(Key, Modifiers) bool { return false },
		Accessibility: &AccessibilityOptions{Role: AccessibilityButton, Label: &c.accessible}}
	c.header.component = &componentHooks{paint: func(r *Renderer, w *Widget, b Rect) {
		// The step under way shimmers in the line only while the list is closed:
		// open, its own row does.
		c.detail.setShimmer(c.active && c.running() >= 0 && !c.root.Open)
		paintAgentRowHeader(c.ui, r, w, b)
	}}
	icon := &Widget{ID: id + "::icon", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(taskListIcon), Height: Px(taskListIcon), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	icon.Paint = func(r *Renderer, b Rect) {
		_ = r.DrawIcon(b, lucide.ListTodo, IconOptions{Color: r.Theme.MutedForeground})
	}
	c.label = &Widget{ID: id + "::label", Kind: TextKind, Text: "Tasks", Size: 13, Weight: 500,
		Flex: &FlexStyle{NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.count = &Widget{ID: id + "::count", Kind: TextKind, Size: 13, Tone: ToneMuted,
		Flex: &FlexStyle{NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	c.detail = &Widget{ID: id + "::detail", Kind: TextKind, Size: 13, Tone: ToneMuted, Truncate: true,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron := &Widget{ID: id + "::chevron", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(taskListIcon), Height: Px(taskListIcon), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	chevron.Paint = func(r *Renderer, b Rect) {
		if len(c.tasks) == 0 {
			// With no steps there is nothing to open.
			return
		}
		glyph := lucide.ChevronRight
		if c.root.Open {
			glyph = lucide.ChevronDown
		}
		_ = r.DrawIcon(b, glyph, IconOptions{Color: r.Theme.MutedForeground})
	}
	c.body = &Widget{ID: id + "::body", Kind: CollapsibleContentKind,
		Flex:          &FlexStyle{Direction: Column, Width: Percent(100), Padding: Edges{Bottom: 6}},
		Accessibility: &AccessibilityOptions{Role: AccessibilityList}}
	c.refresh()
	tree := Element{Widget: c.root, Children: []Element{
		{Widget: c.header, Children: []Element{{Widget: icon}, {Widget: c.label}, {Widget: c.count}, {Widget: c.detail}, {Widget: chevron}}},
		{Widget: c.body},
	}}
	return mounted(tree, c, func(ui *UI) { c.ui = ui }, func(*UI) error { return c.mountRows() })
}

func validTasks(tasks []Task) ([]Task, error) {
	out := make([]Task, len(tasks))
	for i, task := range tasks {
		switch task.Status {
		case "":
			task.Status = TaskPending
		case TaskPending, TaskRunning, TaskCompleted:
		default:
			return nil, fmt.Errorf("task %d has an invalid status %q", i, task.Status)
		}
		out[i] = task
	}
	return out, nil
}

// Root returns the list's collapsible widget.
func (c *TaskList) Root() *Widget { return c.root }

// Tasks returns a copy of the plan's steps. A step given no status reports
// TaskPending.
func (c *TaskList) Tasks() []Task { return append([]Task(nil), c.tasks...) }

// SetTasks replaces the plan's steps, as an agent revises them or moves on. It
// reports a step with an unknown status, and then leaves the list as it was.
func (c *TaskList) SetTasks(tasks []Task) error {
	valid, err := validTasks(tasks)
	if err != nil {
		return fmt.Errorf("task list %q: %w", c.root.ID, err)
	}
	c.tasks = valid
	c.refresh()
	if !c.mounted() {
		return nil
	}
	for _, id := range c.rows {
		if err := c.ui.Remove(id); err != nil {
			return err
		}
	}
	c.rows, c.titles = nil, nil
	return c.mountRows()
}

// Open reports whether the list shows every step.
func (c *TaskList) Open() bool { return c.root.Open }

// Active reports whether the running step shimmers.
func (c *TaskList) Active() bool { return c.active }

// SetActive starts or stops the shimmer on the running step: stop it when
// the agent's turn ends, so a list from the past is still and asks for no
// frames.
func (c *TaskList) SetActive(active bool) {
	c.active = active
	c.detail.setShimmer(active && c.running() >= 0 && !c.root.Open)
	for _, t := range c.titles {
		t.setShimmer(active)
	}
}

// SetOpen opens or closes the list, as the user would, so OnOpenChange is called.
func (c *TaskList) SetOpen(open bool) {
	if !c.mounted() {
		c.root.Open = open
		c.refresh()
		return
	}
	_ = c.ui.SetCollapsibleOpen(c.root.ID, open)
}

func (c *TaskList) mounted() bool {
	return c.ui != unmounted && c.ui.byID[c.root.ID] == c.root
}

// running is the index of the step under way, or -1.
func (c *TaskList) running() int {
	for i, task := range c.tasks {
		if task.Status == TaskRunning {
			return i
		}
	}
	return -1
}

func (c *TaskList) refresh() {
	done, next := 0, -1
	for i, task := range c.tasks {
		if task.Status == TaskCompleted {
			done++
		} else if next < 0 {
			next = i
		}
	}
	running := c.running()
	if running >= 0 {
		next = running
	}
	total := len(c.tasks)
	c.count.Text = strconv.Itoa(done) + "/" + strconv.Itoa(total)
	c.count.Hidden = total == 0
	switch {
	case total == 0:
		c.detail.Text = "No tasks"
	case next < 0:
		c.detail.Text = "All done"
	default:
		c.detail.Text = c.tasks[next].Title
	}
	c.detail.setShimmer(c.active && running >= 0 && !c.root.Open)
	c.accessible = "Tasks, " + strconv.Itoa(done) + " of " + strconv.Itoa(total) + " done"
	info := c.detail.Text
	if running >= 0 {
		info = "Running: " + c.detail.Text
	}
	c.header.Accessibility.Description = info
	c.header.Accessibility.Busy = running >= 0
	c.root.Accessibility = &AccessibilityOptions{Role: AccessibilityGroup, Label: &c.accessible}
}

// mountRows adds a row for each step to the mounted list.
func (c *TaskList) mountRows() error {
	if len(c.tasks) == 0 {
		return nil
	}
	rows := make([]Element, len(c.tasks))
	for i, task := range c.tasks {
		rows[i] = c.row(i, task)
		rows[i].Widget.Parent = c.body.ID
	}
	if err := c.ui.AddTree(rows...); err != nil {
		return err
	}
	for _, row := range rows {
		c.rows = append(c.rows, row.Widget.ID)
	}
	return nil
}

// row is one step: its status icon and its title.
func (c *TaskList) row(index int, task Task) Element {
	id := c.root.ID + "::task:" + strconv.Itoa(index)
	label := task.Title + ", " + string(task.Status)
	row := &Widget{ID: id, Kind: FlexKind,
		Flex: &FlexStyle{Direction: Row, AlignItems: AlignCenter, Gap: taskListGap, MinHeight: Px(24), Width: Percent(100),
			Padding: Edges{Top: 3, Right: taskListPadX, Bottom: 3, Left: taskListIndent}, NoShrink: true},
		Accessibility: &AccessibilityOptions{Role: AccessibilityListItem, Label: &label}}
	status := task.Status
	icon := &Widget{ID: id + "::icon", Kind: CustomKind,
		Flex: &FlexStyle{Width: Px(taskListIcon), Height: Px(taskListIcon), NoShrink: true}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	icon.Paint = func(r *Renderer, b Rect) {
		glyph, ink := lucide.Circle, r.Theme.MutedForeground
		switch status {
		case TaskCompleted:
			glyph, ink = lucide.CircleCheck, toneInk(ToneSuccess, r.Theme)
		case TaskRunning:
			glyph, ink = lucide.CircleDot, r.Theme.Primary
		}
		_ = r.DrawIcon(b, glyph, IconOptions{Color: ink})
	}
	title := &Widget{ID: id + "::title", Kind: TextKind, Text: task.Title, Size: 13, Tone: ToneMuted, Truncate: true,
		Flex: &FlexStyle{Grow: 1, Shrink: 1, Basis: Px(0), MinWidth: Px(0)}, Accessibility: &AccessibilityOptions{Role: AccessibilityPresentation}}
	if status == TaskRunning {
		title.Tone = ""
		title.setShimmer(c.active)
		c.titles = append(c.titles, title)
	}
	return Element{Widget: row, Children: []Element{{Widget: icon}, {Widget: title}}}
}
