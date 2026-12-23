package constructor

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Constructor has no status bar: what it has to say comes and goes as toasts in the
// window's corner. What an action did is said briefly, each saying replacing the last;
// a problem stays until it is put right; and a job in progress, such as a build, is
// there for as long as it runs. Hints about where to start, and what is under the
// pointer, are not said at all: the panels say them.

const noticesID = "editor:notices"

type notices struct {
	toaster                  *fluidui.Toaster
	said, problem, job       string // what is shown
	saidID, problemID, jobID string
}

func (e *Editor) mountNotices() error {
	t, err := e.UI.AddToaster(fluidui.ToasterOptions{ID: noticesID, MaxVisible: 3})
	e.notices.toaster = t
	return err
}

// hint is whether a Status is only a hint, which is not worth a toast.
func (e *Editor) hint(status string) bool {
	// "Updated" follows any change that went through: the change itself shows it.
	if e.wiring.hinted || status == designHint || status == "Updated" {
		return true
	}
	for _, s := range []stage{stageCode, stageTest, stageDeploy, stageComponent} {
		if status == stageHint(s) {
			return true
		}
	}
	return false
}

// syncNotices shows what the editor has to say now, and takes down what it no longer
// does. It reports whether anything changed.
func (e *Editor) syncNotices() bool {
	n := &e.notices
	if n.toaster == nil {
		return false
	}
	said, problem := e.Status, e.statusProblem()
	if e.start != nil || e.hint(said) {
		said = ""
	}
	job, _ := e.jobLine()
	if job == "Does not compile" {
		job = "" // Problems says it, with the lines
	}
	if said == job {
		said = "" // a job's toast says it, and stays for as long as the job runs
	}
	changed := false
	if said != n.said {
		n.said, changed = said, true
		n.saidID = n.show(n.saidID, said, fluidui.ToastOptions{Description: said, Duration: 4 * time.Second}, false)
	}
	if problem != n.problem {
		n.problem, changed = problem, true
		n.problemID = n.show(n.problemID, problem, fluidui.ToastOptions{Title: "Problem", Description: problem, Variant: fluidui.Destructive, Persistent: true}, false)
	}
	if job != n.job {
		n.job, changed = job, true
		n.jobID = n.show(n.jobID, job, fluidui.ToastOptions{Description: job, Persistent: true}, true)
	}
	return changed
}

// show puts text up as a toast in place of the one at id, or takes it down when there
// is none. One updated in place, as a job's is, keeps its place in the corner.
func (n *notices) show(id, text string, options fluidui.ToastOptions, inPlace bool) string {
	if text == "" {
		if id != "" {
			_ = n.toaster.Dismiss(id)
		}
		return ""
	}
	if inPlace && id != "" && n.toaster.Update(id, options) == nil {
		return id
	}
	if id != "" {
		_ = n.toaster.Dismiss(id)
	}
	id, _ = n.toaster.Add(options)
	return id
}

// noticeWait is how long until the saying in the corner runs out, which the window
// must wake for, or a negative duration when there is none: a problem and a job stay
// until they change, which something else wakes it for.
func (e *Editor) noticeWait() time.Duration {
	n := &e.notices
	if n.toaster == nil || n.saidID == "" {
		return -1
	}
	for _, s := range n.toaster.State() {
		if s.ID == n.saidID && s.Visible {
			return max(s.Remaining, 50*time.Millisecond) // (the step that takes it down comes after)
		}
	}
	return -1
}
