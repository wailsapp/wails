package fluidui

import (
	"strings"
	"testing"
	"time"
)

func mountTaskList(t *testing.T, props TaskListProps) (*UI, *TaskList) {
	t.Helper()
	ui := NewUI()
	r, _ := newFillRecorder(t, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	var c *TaskList
	if err := ui.AddTree(idFlexColumn("timeline", idNewTaskList("plan", props).Into(&c)).Size(480, 600)); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 600)
	return ui, c
}

func planTasks() []Task {
	return []Task{
		{Title: "Read the config loader", Status: TaskCompleted},
		{Title: "Find where defaults apply", Status: TaskCompleted},
		{Title: "Apply defaults before the file is read", Status: TaskRunning},
		{Title: "Add a test for an empty path"},
		{Title: "Run go test", Status: TaskPending},
	}
}

func taskListWidget(t *testing.T, ui *UI, id string) *Widget {
	t.Helper()
	w, ok := ui.Lookup(id)
	if !ok {
		t.Fatalf("no widget %q", id)
	}
	return w
}

func TestTaskListValidation(t *testing.T) {
	for name, element := range map[string]Element{
		"empty ID":       idNewTaskList("", TaskListProps{}),
		"unknown status": idNewTaskList("plan", TaskListProps{Tasks: []Task{{Title: "a", Status: "paused"}}}),
	} {
		if element.Err() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if err := NewUI().AddTree(idNewTaskList("plan", TaskListProps{Tasks: []Task{{Title: "a", Status: "done"}}})); err == nil {
		t.Fatal("AddTree took a task list with an unknown status")
	}
	if idNewTaskList("plan", TaskListProps{}).Err() != nil {
		t.Fatal("an empty task list is valid")
	}
	_, c := mountTaskList(t, TaskListProps{Tasks: planTasks()})
	if err := c.SetTasks([]Task{{Title: "a", Status: "skipped"}}); err == nil {
		t.Fatal("SetTasks took an unknown status")
	}
	if len(c.Tasks()) != 5 {
		t.Fatal("a rejected SetTasks changed the list")
	}
}

func TestTaskListClosedIsOneLineOfProgress(t *testing.T) {
	ui, c := mountTaskList(t, TaskListProps{Tasks: planTasks()})
	root, _ := ui.Bounds("plan")
	header, _ := ui.Bounds("plan::header")
	if root.H != 32 || header.H != 32 || root.W != 480 {
		t.Fatalf("root %+v header %+v: a closed list is one 32px line", root, header)
	}
	icon, _ := ui.Bounds("plan::icon")
	label, _ := ui.Bounds("plan::label")
	count, _ := ui.Bounds("plan::count")
	detail, _ := ui.Bounds("plan::detail")
	chevron, _ := ui.Bounds("plan::chevron")
	if icon.X != 10 || label.X != taskListIndent {
		t.Fatalf("icon %+v label %+v: the line should match a ToolCall's", icon, label)
	}
	if count.X < label.X+label.W || detail.X < count.X+count.W || detail.X+detail.W > chevron.X {
		t.Fatalf("label %+v count %+v detail %+v chevron %+v", label, count, detail, chevron)
	}
	if got := taskListWidget(t, ui, "plan::count").Text; got != "2/5" {
		t.Fatalf("count %q", got)
	}
	if got := taskListWidget(t, ui, "plan::detail").Text; got != "Apply defaults before the file is read" {
		t.Fatalf("the line shows %q, want the running step", got)
	}
	if ui.Visible("plan::task:0") || c.Open() {
		t.Fatal("closed, the steps show")
	}

	// With nothing running, the line shows the next step to do.
	tasks := planTasks()
	tasks[2].Status = TaskCompleted
	if err := c.SetTasks(tasks); err != nil {
		t.Fatal(err)
	}
	if got := taskListWidget(t, ui, "plan::detail").Text; got != "Add a test for an empty path" || taskListWidget(t, ui, "plan::count").Text != "3/5" {
		t.Fatalf("the line shows %q", got)
	}
	for i := range tasks {
		tasks[i].Status = TaskCompleted
	}
	if err := c.SetTasks(tasks); err != nil {
		t.Fatal(err)
	}
	if got := taskListWidget(t, ui, "plan::detail").Text; got != "All done" || taskListWidget(t, ui, "plan::count").Text != "5/5" {
		t.Fatalf("a finished plan shows %q", got)
	}
	if err := c.SetTasks(nil); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 600)
	if got := taskListWidget(t, ui, "plan::detail").Text; got != "No tasks" || ui.Visible("plan::count") {
		t.Fatalf("an empty plan shows %q", got)
	}
}

func TestTaskListOpenListsEachStepWithItsStatus(t *testing.T) {
	ui, _ := mountTaskList(t, TaskListProps{Tasks: planTasks(), Open: true, Active: true})
	label, _ := ui.Bounds("plan::label")
	header, _ := ui.Bounds("plan::header")
	previous := header.Y + header.H
	for i, task := range planTasks() {
		id := "plan::task:" + string(rune('0'+i))
		row, _ := ui.Bounds(id)
		title, _ := ui.Bounds(id + "::title")
		icon, _ := ui.Bounds(id + "::icon")
		if !ui.Visible(id) || row.Y < previous-.01 || row.H < 24 {
			t.Fatalf("step %d at %+v: the steps are listed in order below the line", i, row)
		}
		previous = row.Y + row.H
		if icon.X != label.X || icon.W != 14 || title.X != icon.X+icon.W+taskListGap {
			t.Fatalf("step %d icon %+v title %+v: steps start under the label", i, icon, title)
		}
		w := taskListWidget(t, ui, id+"::title")
		wantTone := ToneMuted
		if task.Status == TaskRunning {
			wantTone = ""
		}
		if w.Text != task.Title || w.Tone != wantTone {
			t.Fatalf("step %d: %q in tone %q", i, w.Text, w.Tone)
		}
		if shimmer := ui.textEffect(w) != nil; shimmer != (task.Status == TaskRunning) {
			t.Fatalf("step %d shimmers: %v", i, shimmer)
		}
	}
	if ui.textEffect(taskListWidget(t, ui, "plan::detail")) != nil {
		t.Fatal("open, the line's step should not shimmer as well as its row")
	}
}

func TestTaskListOpensWithPointerEnterAndSpace(t *testing.T) {
	var changes []bool
	ui, c := mountTaskList(t, TaskListProps{Tasks: planTasks(), OnOpenChange: func(open bool) { changes = append(changes, open) }})
	header, _ := ui.Bounds("plan::header")
	ui.PointerDown(header.X+40, header.Y+16)
	ui.PointerUp(header.X+40, header.Y+16)
	layoutAt(t, ui, 480, 600)
	if !c.Open() || !ui.Visible("plan::task:4") {
		t.Fatal("clicking the line did not open it")
	}
	if err := ui.Focus("plan::header"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if c.Open() {
		t.Fatal("Enter did not close the list")
	}
	ui.KeyDown(KeySpace, false)
	if !c.Open() {
		t.Fatal("Space did not open the list")
	}
	if len(changes) != 3 || !changes[0] || changes[1] || !changes[2] {
		t.Fatalf("OnOpenChange heard %v", changes)
	}
	c.SetOpen(false)
	if c.Open() || len(changes) != 4 {
		t.Fatal("SetOpen(false)", changes)
	}
}

func TestTaskListIsAKeyboardStopNamedByProgress(t *testing.T) {
	ui, c := mountTaskList(t, TaskListProps{Tasks: planTasks()})
	stop := false
	for _, w := range ui.focusOrder() {
		stop = stop || w.ID == "plan::header" && ui.tabStop(w)
	}
	if !stop {
		t.Fatal("the line is not a keyboard stop")
	}
	node := accessibleNode(t, ui, "plan::header")
	if node.Role != AccessibilityButton || node.Name != "Tasks, 2 of 5 done" || node.Description != "Running: Apply defaults before the file is read" || !node.Busy || node.Expanded != AccessibilityFalse {
		t.Fatalf("node %+v", node)
	}
	if !ui.PerformAccessibilityAction(node.ID, AccessibilityExpand) || !c.Open() {
		t.Fatal("the expand action did not open the list")
	}
	// A step's status is in its name, not only in its icon and colour.
	if row := accessibleNode(t, ui, "plan::task:0"); row.Role != AccessibilityListItem || row.Name != "Read the config loader, completed" {
		t.Fatalf("row %+v", row)
	}
	if row := accessibleNode(t, ui, "plan::task:3"); row.Name != "Add a test for an empty path, pending" {
		t.Fatalf("row %+v", row)
	}
	if body := accessibleNode(t, ui, "plan::body"); body.Role != AccessibilityList {
		t.Fatalf("body %+v", body)
	}
	tasks := planTasks()
	tasks[2].Status = TaskCompleted
	if err := c.SetTasks(tasks); err != nil {
		t.Fatal(err)
	}
	if node := accessibleNode(t, ui, "plan::header"); node.Name != "Tasks, 3 of 5 done" || node.Busy {
		t.Fatalf("node %+v", node)
	}
}

func TestTaskListAsksForFramesOnlyWhileAStepRunsInView(t *testing.T) {
	ui, c := mountTaskList(t, TaskListProps{Tasks: planTasks(), Active: true})
	ui.Update(time.Second / 60)
	if !ui.HasPendingTimers() || ui.textEffect(taskListWidget(t, ui, "plan::detail")) == nil {
		t.Fatal("closed with a step running, the line should shimmer")
	}
	// The hidden running row must not keep asking for frames.
	taskListWidget(t, ui, "plan::detail").setShimmer(false)
	ui.Update(time.Second / 60)
	if ui.HasPendingTimers() {
		t.Fatal("a hidden row asked for frames")
	}
	c.SetOpen(true)
	layoutAt(t, ui, 480, 600)
	ui.Update(time.Second / 60)
	if !ui.HasPendingTimers() {
		t.Fatal("open, the running row should shimmer")
	}
	tasks := planTasks()
	tasks[2].Status = TaskCompleted
	if err := c.SetTasks(tasks); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 480, 600)
	ui.Update(time.Second / 60)
	if ui.HasPendingTimers() {
		t.Fatal("with nothing running the list should be still")
	}
}

func TestTaskListControllerBeforeAndAfterMount(t *testing.T) {
	var c *TaskList
	open := NewProperty(false)
	element := idNewTaskList("plan", TaskListProps{}).Into(&c).BindOpen(open)
	if err := c.SetTasks(planTasks()[:2]); err != nil {
		t.Fatal(err)
	}
	c.SetOpen(true)
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("timeline", element).Size(400, 400)); err != nil {
		t.Fatal(err)
	}
	ui.Flush()
	if c.Open() {
		t.Fatal("the bound Ref did not decide whether the list is open")
	}
	open.Set(true)
	ui.Flush()
	layoutAt(t, ui, 400, 400)
	if !c.Open() || !ui.Visible("plan::task:1") || ui.Visible("plan::task:2") {
		t.Fatal("tasks set before mounting were not listed")
	}
	if c.Root() == nil || c.Root().ID != "plan" {
		t.Fatal("Root")
	}

	// After mounting, a longer plan adds rows, a shorter one removes them, and
	// changed steps show their new title and status.
	if err := c.SetTasks(planTasks()); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 400)
	if !ui.Visible("plan::task:4") {
		t.Fatal("a longer plan did not add rows")
	}
	if err := c.SetTasks([]Task{{Title: "Ship it", Status: TaskRunning}}); err != nil {
		t.Fatal(err)
	}
	layoutAt(t, ui, 400, 400)
	if _, ok := ui.Lookup("plan::task:1"); ok {
		t.Fatal("a shorter plan left rows behind")
	}
	if w := taskListWidget(t, ui, "plan::task:0::title"); w.Text != "Ship it" || w.Tone != "" {
		t.Fatalf("row 0 shows %q in tone %q", w.Text, w.Tone)
	}
	tasks := c.Tasks()
	tasks[0].Title = "changed"
	if c.Tasks()[0].Title != "Ship it" {
		t.Fatal("Tasks did not return a copy")
	}
	// An empty status reads back as pending.
	if err := c.SetTasks([]Task{{Title: "Later"}}); err != nil {
		t.Fatal(err)
	}
	if got := c.Tasks()[0].Status; got != TaskPending {
		t.Fatalf("status %q", got)
	}

	open.Set(false)
	ui.Flush()
	if c.Open() {
		t.Fatal("BindOpen did not close the list")
	}
	open.Set(true)
	ui.Flush()
	layoutAt(t, ui, 400, 400)
	header, _ := ui.Bounds("plan::header")
	ui.PointerDown(header.X+20, header.Y+16)
	ui.PointerUp(header.X+20, header.Y+16)
	if c.Open() || open.Get() {
		t.Fatal("closing the list did not reach the Ref")
	}
}

func TestTaskListLongTitlesAreCutShort(t *testing.T) {
	long := strings.Repeat("Refactor the loader so that defaults apply first ", 6)
	ui, _ := mountTaskList(t, TaskListProps{Tasks: []Task{{Title: long, Status: TaskRunning}}, Open: true})
	row, _ := ui.Bounds("plan::task:0")
	title, _ := ui.Bounds("plan::task:0::title")
	detail, _ := ui.Bounds("plan::detail")
	chevron, _ := ui.Bounds("plan::chevron")
	if row.H > 30 || title.X+title.W > row.X+row.W-taskListPadX+.01 {
		t.Fatalf("row %+v title %+v: a long title is one line, cut short", row, title)
	}
	if detail.X+detail.W > chevron.X {
		t.Fatalf("detail %+v chevron %+v", detail, chevron)
	}
}

// A list from a turn that has ended is still: SetActive(false) stops the
// running step's shimmer, closed or open, and the list asks for no frames.
func TestTaskListIsStillOnceInactive(t *testing.T) {
	ui, c := mountTaskList(t, TaskListProps{Tasks: planTasks()})
	ui.Update(time.Second / 60)
	if c.Active() || ui.HasPendingTimers() || ui.textEffect(taskListWidget(t, ui, "plan::detail")) != nil {
		t.Fatal("a list that is not active should be still")
	}
	c.SetActive(true)
	if !ui.HasPendingTimers() {
		t.Fatal("SetActive(true) did not start the shimmer")
	}
	c.SetOpen(true)
	layoutAt(t, ui, 480, 600)
	c.SetActive(false)
	ui.Update(2 * time.Second / 60)
	if ui.HasPendingTimers() {
		t.Fatal("an open list still shimmers after SetActive(false)")
	}
}
