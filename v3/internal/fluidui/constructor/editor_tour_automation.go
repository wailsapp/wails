package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewtrace"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	toolTourState  = "tour_state"
	toolTourAction = "tour_action"
)

// TourTools describes the tour to an agent. It reads where the tour is and presses what
// the card has. The step itself is done as a person does it, with the session's own
// click and drag on the targets tour_state gives, so that nothing can pass without the
// editor having been used.
func TourTools() []automation.ToolDefinition {
	return []automation.ToolDefinition{
		{Name: toolTourState, ReadOnly: true, Description: "Read the Constructor tutorial: its step, what the card says, what it points at, with bounds to click or drag, and what is on the card.",
			Schema: json.RawMessage(`{"type":"object","properties":{},"additionalProperties":false}`)},
		{Name: toolTourAction, Description: "Do what the tutorial's card does: start it, go back, skip a step, leave, or press its main button.",
			Schema: json.RawMessage(`{"type":"object","properties":{"action":{"type":"string","enum":["start","back","skip","leave","next","press"]}},"required":["action"],"additionalProperties":false}`)},
	}
}

// IsTourTool reports whether a method is one of TourTools.
func IsTourTool(method string) bool { return method == toolTourState || method == toolTourAction }

// InvokeTourTool runs a tool. It belongs on the UI goroutine.
func (e *Editor) InvokeTourTool(method string, args json.RawMessage) (automation.Reply, error) {
	if method == toolTourAction {
		var in struct {
			Action string `json:"action"`
		}
		if err := decodeTool(args, &in); err != nil {
			return automation.Reply{}, err
		}
		if err := e.TourAction(in.Action); err != nil {
			return automation.Reply{}, err
		}
	}
	return automation.Reply{Data: e.TourStatusNow()}, nil
}

// heldJob is a command that only looks to be running or failed, for a picture.
type heldJob struct{ failed error }

func (j *heldJob) Drain() ([]string, int) { return nil, 0 }
func (j *heldJob) Running() bool          { return j.failed == nil }
func (j *heldJob) Err() error             { return j.failed }

// tourPictureStates is what -tour can show of a step beyond its waiting state.
var tourPictureStates = map[string]func(*Editor, *tourRecord){
	"run:compiling": func(e *Editor, _ *tourRecord) { e.StartJob(RunJob, &heldJob{}, "wails3 dev") },
	"run:failed": func(e *Editor, _ *tourRecord) {
		e.StartJob(RunJob, &heldJob{failed: errors.New("exit status 1")}, "wails3 dev")
	},
	"package:packaging": func(e *Editor, _ *tourRecord) { e.StartJob(PackageJob, &heldJob{}, "wails3 package") },
	"package:failed": func(e *Editor, _ *tourRecord) {
		e.StartJob(PackageJob, &heldJob{failed: errors.New("exit status 1")}, "wails3 package")
	},
	"component:how":     func(e *Editor, _ *tourRecord) { e.showComponentWizard() },
	"component:details": func(e *Editor, _ *tourRecord) { e.showComponentWizard(); e.wizard.step = stepDetails; e.wizard.sync() },
	"timeline:pick":     tourPictureRecords,
	"timeline:only": func(e *Editor, r *tourRecord) {
		tourPictureRecords(e, r)
		e.timeline.selectRecord(e.timeline.log.Find(1, 1))
	},
	"wire:pins":       func(e *Editor, r *tourRecord) { e.selectNode(r.Node); e.wiring.open = r.Node },
	"wire:deselected": func(e *Editor, _ *tourRecord) { e.selectNode(e.Document.CurrentWindow().Root.ID) },
	"wire:action": func(e *Editor, r *tourRecord) {
		e.requestQuick(r.Node, "click", true, fluidui.Rect{X: 700, Y: 400, W: 1, H: 1})
	},
	"button:away": func(e *Editor, _ *tourRecord) { e.ShowStage(stageCode) },
	"button:scrolled": func(e *Editor, _ *tourRecord) {
		e.reportBuild(e.UI.ScrollTo(e.Workspace.ContentID("library"), 0, 1200))
	},
	"label:gone":    func(e *Editor, r *tourRecord) { e.report(e.Document.Remove(r.Node)) },
	"run:try":       tourPictureRunning,
	"code:problem":  func(e *Editor, r *tourRecord) { tourPictureRunning(e, r); tourPictureBuild(e, tourPictureError) },
	"code:reload":   func(e *Editor, r *tourRecord) { tourPictureRunning(e, r); e.tour.noteSave() },
	"code:reloaded": func(e *Editor, r *tourRecord) { tourPictureRunning(e, r); e.tour.mark("code-saved") },
	"code:slow": func(e *Editor, r *tourRecord) {
		tourPictureRunning(e, r)
		e.tour.noteSave()
		e.tour.savedAt = e.tour.savedAt.Add(-time.Minute)
		tourPictureBuild(e)
	},
	"timeline:wait": tourPictureRunning,
	"timeline:other": func(e *Editor, r *tourRecord) {
		tourPictureRunning(e, r)
		tourPictureRecords(e, r)
		e.timeline.receiveRecords([]viewtrace.Record{{Seq: 3, Kind: viewtrace.KindEvent, Node: "greet", Event: "click"}}, 0)
		e.timeline.selectRecord(e.timeline.lastClick("greet"))
	},
	"finish:skipped": func(e *Editor, r *tourRecord) { r.Skipped = []string{"run", "code"} },
	"play:playing": func(e *Editor, r *tourRecord) {
		e.inspectorTab, e.inspectorDirty = "Motion", true
		e.selectNode(r.Node)
		node := r.Node
		e.tour.queued = func() { // once the button is on the canvas
			e.playMotion(node)
			if e.motionPlay != nil {
				e.motionPlay.next = time.Now().Add(time.Hour) // held, for a picture
			}
		}
	},
}

// tourPictureError is a compile error as the Console reads one.
const tourPictureError = "views/home.go:23:30: syntax error: unexpected newline in argument list; possibly missing comma or )"

// tourPictureRunning is the app up, its first build over.
func tourPictureRunning(e *Editor, _ *tourRecord) {
	e.StartJob(RunJob, &heldJob{}, "wails3 dev")
	e.console.receive("task: [run] ./bin/app")
}

// tourPictureBuild is a rebuild begun, and what it has said.
func tourPictureBuild(e *Editor, lines ...string) {
	for _, line := range append([]string{"task: [sync] wails3 edit sync"}, lines...) {
		e.console.receive(line)
	}
}

func tourPictureRecords(e *Editor, r *tourRecord) {
	e.timeline.live = viewtrace.NewLog(viewtrace.SessionCapacity)
	e.timeline.showLog(e.timeline.live, "")
	e.timeline.receiveRecords([]viewtrace.Record{{Seq: 1, Kind: viewtrace.KindEvent, Node: r.Node, Event: "click"}, {Seq: 2, Kind: viewtrace.KindEvent, Node: r.Node, Event: "click"}}, 0)
}

// ShowTourStep opens the tour at a step, as if the ones before it had been done, for
// automation and pictures. Name a step, or a step and a state as step:state. Nothing is
// remembered of it, and the step stays until it is left: offer shows the first run's
// offer, on the Start screen, and making and making:failed the project being created.
func (e *Editor) ShowTourStep(name string) error {
	t := &e.tour
	t.snap, t.file = true, ""
	id, state, _ := strings.Cut(name, ":")
	if id == "offer" {
		t.offering = true
		return nil
	}
	// A step is found in the first tutorial that has it, or one named first, as
	// connect/run; finish is the end of the tutorial named, or the first.
	u := tutorials[0]
	if named, step, ok := strings.Cut(id, "/"); ok {
		found, known := tutorialByID(named)
		if !known {
			return fmt.Errorf("%w: %q", ErrNoTourStep, name)
		}
		u, id = found, step
	} else if found, known := tutorialWith(id); known {
		u = found
	}
	e.tour.use(u)
	if id == "making" {
		t.active, t.step, t.creating, t.record.Project = true, 0, state == "", "/Users/you/projects/tutorial-"+u.id
		t.progress = "Resolving Go modules"
		if state == "failed" {
			t.failed = "The folder could not be written: permission denied"
		}
		return nil
	}
	index := t.index(id)
	if index <= 0 {
		return fmt.Errorf("%w: %q", ErrNoTourStep, name)
	}
	if !viewdoc.IsViewFile(e.Path) {
		return errors.New("-tour needs a view file")
	}
	t.record = tourRecord{Project: e.projectFolder(), Offered: true, Tutorial: u.id}
	t.active, t.step, t.held = true, 1, true
	e.tour.takeBaseline()
	if r := &t.record; u.node != "" && tourNode(e, r) == nil {
		// A picture of a tutorial whose practice project is not the one open: a button
		// stands in for the one it came with.
		r.Node = ""
		fillButton(e, r)
	}
	for i := 1; i < index; i++ {
		if fill := t.steps[i].fill; fill != nil {
			fill(e, &t.record)
		}
	}
	e.tour.enterStep(index)
	if state == "" {
		return nil
	}
	if s := &t.steps[index]; s.stage != "" && state != "away" {
		e.ShowStage(s.stage)
	}
	if state == "there" {
		e.inspectorTab, e.inspectorDirty = tourPictureTabs[id], true
		return nil
	}
	show, known := tourPictureStates[id+":"+state]
	if !known {
		return fmt.Errorf("%w: %q", ErrNoTourStep, name)
	}
	show(e, &t.record)
	return nil
}

// tourPictureTabs is the Inspector tab a step's target is on, for -tour step:there.
var tourPictureTabs = map[string]string{"size": "Style", "enter": "Motion", "play": "Motion"}
