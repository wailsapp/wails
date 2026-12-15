package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The tour is a guide through the real editor: its steps, in editor_tour_steps.go, say
// what to do and how to tell it is done, and nothing here does the work for the person.
// It lives on a project of its own, and watches only that one.

const (
	tourDim     = "tour:dim"
	tourLayer   = "tour:layer"
	tourCard    = "tour:card"
	tourCount   = "tour:count"
	tourBar     = "tour:bar"
	tourTitle   = "tour:title"
	tourText    = "tour:text"
	tourSnippet = "tour:snippet"
	tourNote    = "tour:note"
	tourSpinner = "tour:spinner"
	tourNoteBox = "tour:note-box"
	tourPrimary = "tour:primary"
	tourFooter  = "tour:footer"
	tourBack    = "tour:back"
	tourSkip    = "tour:skip"
	tourLeave   = "tour:leave"
	tourGlow    = "tour:glow"

	tourStateFile = "tour.json"
	tourName      = "my-first-app"
	tourTemplate  = "views-blank"

	tourCardWide   = 324.
	tourCardNarrow = 286.
	tourCardInset  = 16.
	tourEdge       = 12.  // what the card keeps from the window's edge
	tourGap        = 14.  // and from what it is pointing at
	tourHolePad    = 4.   // how far a hole stands off what it shows
	tourHoleCorner = 8.   // its corners
	tourDimLight   = 110. // of 255
	tourDimDark    = 150.

	tourGlide      = 220 * time.Millisecond // the spotlight going to its next target
	tourSettleTime = 1100 * time.Millisecond
	tourRevealTime = 1200 * time.Millisecond // how often an auto-hidden panel is kept out
	tourGlowTime   = 900 * time.Millisecond
	tourReloadWait = 8 * time.Second  // the longest a save waits to see a rebuild start
	tourSlowBuild  = 45 * time.Second // when a rebuild that has not finished is worth explaining
)

// ErrNoTourStep is what ShowTourStep says of a name no step has.
var ErrNoTourStep = errors.New("no such tour step")

// tourRecord is what is kept between sessions, in the state folder. Nothing about the
// tour is in a project.
type tourRecord struct {
	Offered  bool `json:"offered,omitempty"`  // the first run's offer has been made
	Declined bool `json:"declined,omitempty"` // and turned down
	Finished bool `json:"finished,omitempty"`
	Left     bool `json:"left,omitempty"` // Leave tour: it waits to be asked for
	// Project is the folder of the run under way, and Step how far it has got, by ID so
	// that a step added later does not move anyone.
	Project  string          `json:"project,omitempty"`
	Step     string          `json:"step,omitempty"`
	Node     string          `json:"node,omitempty"`     // the button they added
	Label    string          `json:"label,omitempty"`    // what it said then
	Baseline []string        `json:"baseline,omitempty"` // the controls the project came with
	Actions  []string        `json:"actions,omitempty"`  // and the Go methods
	Marks    map[string]bool `json:"marks,omitempty"`    // what cannot be read back from the editor
	Skipped  []string        `json:"skipped,omitempty"`
	ReturnTo string          `json:"returnTo,omitempty"` // the project the tour took them from
}

func (r *tourRecord) running() bool { return r.Project != "" && r.Step != "" }

// tourGuide runs the tour: its state, and what it does with the editor it guides
// around. e is that editor; the methods reach it through e as they did when they
// were the editor's own.
type tourGuide struct {
	tourState
	e *Editor
}

// tourState is the tour as the editor has it.
type tourState struct {
	record     tourRecord
	file       string
	options    TourOptions
	active     bool // the card is showing a step
	offering   bool // the card is showing the first run's offer
	step       int
	holding    bool // Back: a step that is done waits for Next
	reached    int  // the furthest step, which Skip step and Back keep their count from
	settling   time.Time
	settled    uint64 // the revision settling started from
	arrived    bool   // the step's arrive has run
	creating   bool
	failed     string // why the project could not be made
	progress   string // what wails3 init last said
	queued     func() // what a press on the card asked for, which runs from Tick
	spoken     string
	view       tourView
	viewed     bool
	aim        string         // the target the spotlight last moved to
	focused    string         // the target focus last went to
	focusTries int            // and how many times it has been tried
	revealed   time.Time      // when an auto-hidden panel was last brought out
	scrolled   string         // the step and window a target was last scrolled back for
	holes      []fluidui.Rect // what is painted
	glideOld   []fluidui.Rect
	glideNew   []fluidui.Rect
	glideAt    time.Time
	savedAt    time.Time // when the Save that is being watched happened
	buildsAt   int       // the compiles begun before it, so that its rebuild can be told apart
	clickAt    uint64    // the Timeline's last press of the button then, which trying it goes past
	glowAt     time.Time // the finish
	snap       bool      // nothing eases: a picture is being taken
	noWait     bool      // conditions count at once, for a test
	clock      func() time.Time
	held       bool // a step shown for a picture stays where it was put
}

// TourOptions is what a host says about this session.
type TourOptions struct {
	// Offer allows the first run's offer on the Start screen. Automation leaves it off.
	Offer bool
	// Folder is where a practice project goes when no Start screen says.
	Folder string
}

// tourView is one state of the card and the spotlight. It is worked out from the
// editor every Tick, so that it cannot go on saying what has stopped being true.
type tourView struct {
	title, text, snippet, note string
	busy, problem              bool
	index, total               int
	primary                    string
	primaryDo                  func()
	secondary                  string
	secondaryDo                func()
	leave                      string
	leaveDo                    func() // in place of leaving, on a card with nothing to leave
	back                       bool
	ids                        []string
	keepClear                  []string // not pointed at, and not covered by the card
	panel                      string
	rects                      []fluidui.Rect
	key                        string
	ringOnly                   bool // a dialog's own scrim is doing the dimming
}

func (t *tourGuide) mount() error {
	e := t.e
	label := "Tour"
	if err := e.add(&fluidui.Widget{ID: tourDim, Kind: fluidui.CustomKind, Guide: true, Inert: true, Hidden: true, Paint: e.tour.paintDim}); err != nil {
		return err
	}
	// The layer is there to hold the card: a place in a flex parent can change, and a
	// root's cannot. It takes no input of its own.
	layer := &fluidui.Widget{ID: tourLayer, Kind: fluidui.FlexKind, Guide: true, Hidden: true, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := e.add(layer); err != nil {
		return err
	}
	card := &fluidui.Widget{ID: tourCard, Parent: tourLayer, Kind: fluidui.FlexKind, Paint: e.tour.paintCard, PaintsPanel: true,
		Flex:          &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(40), Top: fluidui.Px(40), Direction: fluidui.Column, Gap: 8, Padding: fluidui.AllEdges(tourCardInset), Width: fluidui.Px(tourCardWide)},
		Accessibility: &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label}}
	if err := e.add(card); err != nil {
		return err
	}
	button := func(id, parent string, variant fluidui.Variant, press func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.ButtonKind, Variant: variant, Size: 12, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.tour.queued = press
			}
		}}
	}
	// The footer's buttons are secondary and share the row evenly, however many show.
	footer := func(id string, press func()) *fluidui.Widget {
		w := button(id, tourFooter, fluidui.Secondary, press)
		w.Flex.Grow, w.Flex.Basis, w.Flex.MinWidth, w.Flex.NoShrink = 1, fluidui.Px(0), fluidui.Px(0), false
		return w
	}
	text := deployNote(tourText, tourCard, "", func(t fluidui.Theme) color.NRGBA { return t.Foreground })
	text.Flex.NoShrink = true // its lines are painted whatever room it is given
	note := deployNote(tourNote, tourNoteBox, "", func(t fluidui.Theme) color.NRGBA {
		if e.tour.view.problem {
			return t.Destructive
		}
		return t.MutedForeground
	})
	note.Flex.Width, note.Flex.Grow, note.Flex.Basis, note.Flex.MinWidth = fluidui.Length{}, 1, fluidui.Px(0), fluidui.Px(0)
	snippet := &fluidui.Widget{ID: tourSnippet, Parent: tourCard, Kind: fluidui.TextKind, FontFamily: fluidui.MonospaceFont, Size: 11, Hidden: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}}
	children := []*fluidui.Widget{
		{ID: tourCount, Parent: tourCard, Kind: fluidui.TextKind, Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}},
		{ID: tourBar, Parent: tourCard, Kind: fluidui.CustomKind, Inert: true, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(3), NoShrink: true}, Paint: e.tour.paintBar},
		{ID: tourTitle, Parent: tourCard, Kind: fluidui.TextKind, Size: 15, Weight: 600, Flex: &fluidui.FlexStyle{Height: fluidui.Px(22), NoShrink: true}},
		text, snippet,
		{ID: tourNoteBox, Parent: tourCard, Kind: fluidui.FlexKind, Hidden: true, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart, NoShrink: true}},
		{ID: tourSpinner, Parent: tourNoteBox, Kind: fluidui.SpinnerKind, Hidden: true, Flex: &fluidui.FlexStyle{Width: fluidui.Px(14), Height: fluidui.Px(14), NoShrink: true}},
		note,
		button(tourPrimary, tourCard, fluidui.Default, e.tour.pressPrimary),
		{ID: tourFooter, Parent: tourCard, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter, Height: fluidui.Px(30), NoShrink: true}},
		footer(tourBack, e.tour.goBack),
		footer(tourSkip, e.tour.pressSecondary),
		footer(tourLeave, e.tour.pressLeave),
	}
	for _, w := range children {
		if err := e.add(w); err != nil {
			return err
		}
	}
	e.widgets[tourBack].Text, e.widgets[tourSkip].Text, e.widgets[tourLeave].Text = "Back", "Skip step", "Leave tour"
	return nil
}

// UseTour reads what is remembered, and picks a tour up if this is its project. On the
// Start screen of a first run it offers itself, once.
func (e *Editor) UseTour(options TourOptions) {
	t := &e.tour
	t.options = options
	t.file = tourStateFilePath()
	t.record = readTourRecord(t.file)
	if r := &t.record; e.start != nil && options.Offer && !r.Offered && !r.Finished && !r.Declined && !r.running() {
		r.Offered = true
		e.tour.save()
		t.offering = len(e.startRecents()) == 0 // someone with projects is not new here
	}
	if e.start != nil {
		e.start.dirty = true
	}
	e.tour.refreshEntry()
	e.tour.projectOpened()
}

func tourStateFilePath() string {
	state := StateFolder()
	if state == "" {
		return ""
	}
	return filepath.Join(state, tourStateFile)
}

func readTourRecord(path string) tourRecord {
	var record tourRecord
	if path == "" {
		return record
	}
	if data, err := os.ReadFile(path); err == nil && json.Unmarshal(data, &record) != nil {
		return tourRecord{Offered: true} // whatever it held, it was not a first run
	}
	return record
}

func (t *tourGuide) save() {
	e := t.e
	if t.file == "" {
		return
	}
	if t.active && t.step < len(tourSteps) {
		t.record.Step = tourSteps[t.step].id
	}
	data, err := json.MarshalIndent(t.record, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(t.file), 0o755)
	}
	if err == nil {
		err = writeFileAtomically(t.file, data)
	}
	if err != nil {
		e.Status = "Tour progress not saved: " + err.Error()
	}
}

// entry is what the Start screen and the menu call the tour at the moment.
func (t *tourGuide) entry() string {
	e := t.e
	if r := &e.tour.record; r.running() && folderThere(r.Project) {
		return "Continue the tour"
	}
	return "Take the tour"
}

func folderThere(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// TourRunning reports whether the tour is on screen.
func (e *Editor) TourRunning() bool { return e.tour.active }

// StartTour is the person asking for the tour: where they got to, if a run is under
// way and its project is still there, and a new practice project otherwise. Unlike the
// offer it is never refused for having been finished or declined.
func (e *Editor) StartTour() {
	t := &e.tour
	if e.OnTourProject == nil {
		e.Status = "The tour makes a project with wails3, which this session does not have. Open Constructor with wails3 constructor"
		return
	}
	if t.active {
		return
	}
	t.offering = false
	if t.file == "" && t.options == (TourOptions{}) {
		t.file = tourStateFilePath()
		t.record = readTourRecord(t.file)
	}
	r := &t.record
	if r.running() && folderThere(r.Project) {
		r.Left = false
		t.active, t.holding, t.arrived = true, false, false
		t.step = max(0, tourIndex(r.Step))
		t.reached = t.step
		e.tour.save()
		e.tour.openProject()
		return
	}
	request := e.tour.request()
	*r = tourRecord{Offered: true, Declined: r.Declined, Finished: r.Finished, Project: request.Path(), ReturnTo: e.tour.returnTo()}
	t.active, t.step, t.reached, t.holding, t.arrived, t.creating, t.failed = true, 0, 0, false, false, true, ""
	e.tour.save()
	e.OnTourProject(request)
}

// returnTo is the project they came from, which Leave goes back to.
func (t *tourGuide) returnTo() string {
	e := t.e
	if e.start != nil || !viewdoc.IsViewFile(e.Path) {
		return ""
	}
	return e.Path
}

// request chooses a folder nobody has: nothing that is there already is ever used.
func (t *tourGuide) request() ProjectRequest {
	e := t.e
	folder := e.tour.folder()
	name := tourName
	for i := 2; ; i++ {
		if _, err := os.Lstat(filepath.Join(folder, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d", tourName, i)
	}
	return ProjectRequest{Name: name, Folder: folder, Template: tourTemplate}
}

// folder is somewhere the person can see, and outside the project that is open.
func (t *tourGuide) folder() string {
	e := t.e
	folder := e.tour.options.Folder
	if e.start != nil && e.start.Folder != "" {
		folder = e.start.Folder
	}
	if folder == "" {
		folder, _ = os.UserHomeDir()
	}
	if e.start == nil && viewdoc.IsViewFile(e.Path) && insideFolder(folder, e.projectFolder()) {
		folder = filepath.Dir(e.projectFolder())
	}
	return folder
}

// TourProgress is what making the project has said.
func (e *Editor) TourProgress(lines []string) {
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			e.tour.progress = line
		}
	}
}

// TourProjectFailed says why the practice project could not be made.
func (e *Editor) TourProjectFailed(err error) {
	t := &e.tour
	t.creating, t.failed = false, err.Error()
	t.record.Project = ""
	e.tour.save()
}

// TourProjectMade opens the practice project, which has been created where it was asked.
func (e *Editor) TourProjectMade() {
	e.tour.creating = false
	e.tour.openProject()
}

// openProject goes to the tour's project. A switch away from unsaved work asks as
// any switch does, and until it is answered the card offers to come back.
func (t *tourGuide) openProject() {
	e := t.e
	if e.tour.inProject() {
		return
	}
	if e.start != nil {
		e.start.opening = t.record.Project
		return
	}
	if err := e.OpenProject(t.record.Project); err != nil {
		e.Status = err.Error()
	}
}

// inProject reports whether what is open is the tour's project. Everything the tour
// reads or fills in waits for this.
func (t *tourGuide) inProject() bool {
	e := t.e
	project := e.tour.record.Project
	return project != "" && e.start == nil && viewdoc.IsViewFile(e.Path) && insideFolder(e.Path, project)
}

// projectOpened sees whether a project that has just opened is the one a run is in.
func (t *tourGuide) projectOpened() {
	e := t.e
	if r := &t.record; !t.active && r.running() && !r.Left && e.tour.inProject() {
		t.active, t.holding, t.arrived = true, false, false
		t.step = max(0, tourIndex(r.Step))
		t.reached = t.step
	}
}

func tourIndex(id string) int {
	return slices.IndexFunc(tourSteps, func(s tourStep) bool { return s.id == id })
}

// mark notes what the editor does not keep, such as Play having been pressed.
func (t *tourGuide) mark(name string) {
	e := t.e
	if !t.active || !e.tour.inProject() {
		return
	}
	if t.record.Marks == nil {
		t.record.Marks = map[string]bool{}
	}
	if !t.record.Marks[name] {
		t.record.Marks[name] = true
		e.tour.save()
	}
}

func (t *tourGuide) marked(name string) bool { e := t.e; return e.tour.record.Marks[name] }

// onStep reports whether the tour is showing a step, in its own project.
func (t *tourGuide) onStep(id string) bool {
	e := t.e
	return t.active && t.step < len(tourSteps) && tourSteps[t.step].id == id && e.tour.inProject()
}

// enterStep moves to a step, which something on the way there may already have done.
func (t *tourGuide) enterStep(index int) {
	e := t.e
	t.step, t.holding, t.arrived = index, false, false
	t.settling, t.aim, t.focused, t.savedAt, t.buildsAt, t.clickAt = time.Time{}, "", "", time.Time{}, 0, 0
	t.reached = max(t.reached, index)
	e.tour.save()
	if tourSteps[index].id == tourFinish {
		e.tour.startGlow()
	}
}

func (t *tourGuide) goBack() {
	e := t.e
	if !t.active || t.step <= 1 {
		return
	}
	e.tour.enterStep(t.step - 1)
	t.holding = true
}

// skipStep goes on without the step. Its fill leaves what the steps after it build
// on, and only in the tour's own project.
func (t *tourGuide) skipStep() {
	e := t.e
	s := &tourSteps[t.step]
	if !e.tour.inProject() {
		return // nothing of theirs is filled in, and the card offers the way back
	}
	if s.fill != nil {
		s.fill(e, &t.record)
	}
	if !slices.Contains(t.record.Skipped, s.id) {
		t.record.Skipped = append(t.record.Skipped, s.id)
	}
	if t.step+1 < len(tourSteps) {
		e.tour.enterStep(t.step + 1)
	}
}

// leave puts it away where it stands. The project stays, the place is kept, and they
// go back to what they came from.
func (t *tourGuide) leave() {
	e := t.e
	if !t.active {
		return
	}
	t.active = false
	t.record.Left = true
	e.tour.save()
	e.tour.hide()
	e.Status = "Tour left · " + e.tour.entry() + " is in the ⋯ menu"
	if back := t.record.ReturnTo; back != "" {
		if _, err := os.Stat(back); err == nil {
			e.report(e.OpenProject(back))
		}
	}
}

func (t *tourGuide) finish() {
	e := t.e
	t.active = false
	t.record = tourRecord{Offered: true, Declined: t.record.Declined, Finished: true}
	e.tour.save()
	e.tour.hide()
	e.Status = "Tour finished · your app is yours to keep"
}

func (t *tourGuide) decline() {
	e := t.e
	t.offering = false
	t.record.Declined = true
	e.tour.save()
	e.tour.hide()
}

func (t *tourGuide) hide() {
	e := t.e
	t.holes, t.glideNew, t.viewed, t.aim, t.spoken = nil, nil, false, "", ""
	e.widgets[tourDim].Hidden, e.widgets[tourLayer].Hidden = true, true
	if strings.HasPrefix(e.UI.Focused(), "tour:") {
		e.UI.FocusWidget("")
	}
	if e.start != nil {
		e.start.dirty = true
	}
	e.tour.refreshEntry()
}

func (t *tourGuide) refreshEntry() {
	e := t.e
	if more := e.widgets["editor:more"]; more != nil {
		for i := range more.Options {
			if more.Options[i].Value == "tour" {
				more.Options[i].Label = e.tour.entry()
			}
		}
	}
}

func (t *tourGuide) pressPrimary() {
	e := t.e
	if do := e.tour.view.primaryDo; do != nil {
		do()
	}
}

func (t *tourGuide) pressSecondary() {
	e := t.e
	if do := e.tour.view.secondaryDo; do != nil {
		do()
	}
}

func (t *tourGuide) pressLeave() {
	e := t.e
	if do := e.tour.view.leaveDo; do != nil {
		do()
		return
	}
	if e.tour.offering {
		e.tour.decline()
		return
	}
	e.tour.leave()
}

// tick runs from Tick. It reports whether anything changed that needs a layout.
func (t *tourGuide) tick(now time.Time) bool {
	e := t.e
	changed := false
	if press := t.queued; press != nil {
		t.queued = nil
		press()
		changed = true
	}
	if !t.active && !t.offering {
		return changed
	}
	if t.active {
		e.tour.projectOpened()
		e.tour.follow(now)
	}
	if !t.active && !t.offering {
		return true
	}
	view := e.tour.viewNow(now)
	e.tour.reveal(&view, now)
	return e.tour.showView(view, now) || changed
}

// follow moves on from a step that is done. It runs from wherever the person is:
// a step done from somewhere unexpected is still done.
func (t *tourGuide) follow(now time.Time) {
	e := t.e
	for range len(tourSteps) {
		if t.step >= len(tourSteps) {
			return
		}
		s := &tourSteps[t.step]
		if t.step > 0 && !e.tour.inProject() {
			return // another project does not count for anything
		}
		if s.id == tourFirstStep && t.record.Baseline == nil && e.tour.inProject() {
			e.tour.takeBaseline()
		}
		if t.held || s.done == nil || !s.done(e, &t.record) {
			if s.done != nil && t.holding && !s.done(e, &t.record) {
				t.holding = false
			}
			t.settling = time.Time{}
			return
		}
		if t.holding {
			return
		}
		if s.settles && !t.noWait {
			// Done is not finished while they are still typing.
			if revision := e.design().Revision; t.settling.IsZero() || t.settled != revision {
				t.settling, t.settled = now, revision
				return
			}
			if now.Sub(t.settling) < tourSettleTime {
				return
			}
		}
		e.tour.enterStep(t.step + 1)
	}
}

func (t *tourGuide) takeBaseline() {
	e := t.e
	r := &e.tour.record
	r.Baseline = []string{}
	e.design().CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		r.Baseline = append(r.Baseline, n.ID)
		return true
	})
	if e.manifest != nil {
		r.Actions = slices.Clone(e.manifest.Actions)
	}
	e.tour.save()
}

// viewNow is what the card should say and where it should point, from what is true.
func (t *tourGuide) viewNow(now time.Time) tourView {
	e := t.e
	if t.offering {
		return tourView{title: "New to Constructor?", text: "The tour takes about ten minutes, and you build a small working app of your own as you go. It uses a practice project, so nothing of yours is touched.",
			primary: "Take the tour", primaryDo: e.StartTour, leave: "Not now", key: "offer", ids: []string{"editor:start-tour"}}
	}
	s := &tourSteps[t.step]
	v := tourView{title: s.title, text: s.text, snippet: s.snippet, index: t.step, total: len(tourSteps) - 1, leave: "Leave tour", back: t.step > 1, key: s.id, panel: s.panel}
	if t.step > 0 && !s.ack {
		v.secondary, v.secondaryDo = "Skip step", e.tour.skipStep
	}
	if t.step == 0 {
		v = e.tour.projectView(v)
		return v
	}
	if !e.tour.inProject() {
		v.title = "The tour is waiting"
		v.text = fmt.Sprintf("It is working in %s, and what is open now is not touched.", filepath.Base(t.record.Project))
		v.snippet, v.primary, v.primaryDo, v.key = "", "Back to the tour", e.tour.openProject, "project"
		return v
	}
	if e.Preview && s.stage == stageDesign {
		v.text, v.snippet = "Preview is on. This step needs the design, so press the pencil to go back to editing.", ""
		v.ids, v.panel, v.key, v.primary, v.primaryDo = []string{"editor:preview"}, "", "preview", "Bring me back", func() {
			e.pressButton("editor:preview")
		}
		return v
	}
	if s.stage != "" && e.stage != s.stage {
		label := stageLabel(s.stage)
		v.text, v.snippet = "This step is in "+label+".", ""
		v.ids, v.panel, v.key, v.primary, v.primaryDo = []string{stageID(s.stage)}, "", "stage:"+string(s.stage), "Take me there", func() { e.ShowStage(s.stage) }
		return v
	}
	if !t.arrived {
		t.arrived = true
		if s.arrive != nil {
			s.arrive(e, &t.record)
		}
	}
	if s.aim != nil {
		aim := s.aim(e, &t.record)
		if aim.say != "" {
			v.text = aim.say
		}
		if !aim.keepSnippet && aim.say != "" {
			v.snippet = ""
		}
		v.ids, v.rects, v.note, v.busy, v.problem, v.ringOnly = aim.ids, aim.rects, aim.note, aim.busy, aim.problem, aim.ringOnly
		v.keepClear = aim.keepClear
		if aim.panel != "" {
			v.panel = aim.panel
		}
		if aim.step != "" {
			v.key += ":" + aim.step
		}
		if aim.primary != "" {
			v.primary, v.primaryDo = aim.primary, func() { aim.press(e) }
			if aim.also != "" {
				v.secondary, v.secondaryDo = aim.also, func() { aim.alsoPress(e) }
			}
		}
	}
	if s.ack {
		v.primary, v.primaryDo = s.ackLabel, func() { s.ackDo(e) }
		v.secondary, v.secondaryDo = s.alsoLabel, func() {
			if s.alsoDo != nil {
				s.alsoDo(e)
			}
		}
		v.leave, v.leaveDo = "", nil
		if s.otherDo != nil && e.OnStartScreen {
			// Three ways on do not fit a narrow card's row with Back, and the finish has
			// nothing to go back to: Package is done.
			v.leave, v.leaveDo, v.back = s.otherLabel, func() { s.otherDo(e) }, false
		}
	}
	if s.done != nil && t.holding && s.done(e, &t.record) {
		v.primary, v.primaryDo = "Next", func() { t.holding = false }
		v.note, v.busy, v.problem = "You did this one already.", false, false
	}
	return v
}

// projectView is the card while the practice project is being made.
func (t *tourGuide) projectView(v tourView) tourView {
	e := t.e
	v.index, v.total, v.back, v.key = 0, 0, false, "making"
	path := t.record.Project
	switch {
	case t.failed != "":
		v.title, v.key, v.problem = "That project could not be made", "making:failed", true
		v.text = "Nothing else has changed. Trying again usually needs what this says to be put right first."
		v.note, v.primary, v.primaryDo = t.failed, "Try again", func() {
			t.active, t.failed = false, ""
			t.record = tourRecord{Offered: true, Declined: t.record.Declined, Finished: t.record.Finished}
			e.StartTour()
		}
	case t.creating:
		v.text = "It goes in " + path + ". You can keep it, and your own projects are not touched."
		v.busy, v.note = true, cmpOr(t.progress, "Starting")
	default:
		v.text = "It goes in " + path + ". You can keep it, and your own projects are not touched."
		v.busy, v.note = true, "Opening it"
		// Opening it can stop on a question or a note: the card waits only while it is
		// under way.
		if !e.tour.inProject() && e.pendingOpenPath == "" && !t.creating && (e.start == nil || e.start.opening == "") {
			v.note, v.busy, v.primary, v.primaryDo = "It is ready.", false, "Open it", e.tour.openProject
		}
	}
	return v
}

func stageLabel(s stage) string {
	for _, tab := range append(slices.Clone(stages), componentTab) {
		if tab.id == s {
			return tab.label
		}
	}
	return string(s)
}

// reveal brings out an auto-hidden panel for as long as a step needs it, and moves
// focus to what is being pointed at when that changes, unless they are typing.
func (t *tourGuide) reveal(v *tourView, now time.Time) {
	e := t.e
	if v.panel != "" && e.Workspace.AutoHide(v.panel) && now.Sub(t.revealed) >= tourRevealTime {
		t.revealed = now
		e.reportBuild(e.Workspace.Reveal(v.panel))
	}
	if len(v.ids) == 0 || t.held {
		return
	}
	// The spotlight's ring looks like focus, so what it rings has the keyboard. A field
	// takes it in its input, and a panel being rebuilt can take it away again, so this
	// tries for a few frames, and once it holds leaves focus to the person.
	if v.ids[0] != t.focused {
		t.focused, t.focusTries = v.ids[0], 0
	}
	target := v.ids[0]
	if _, ok := e.UI.Lookup(target + "::input"); ok {
		target += "::input"
	}
	if e.UI.Focused() == target {
		t.focusTries = tourFocusTries
	} else if t.focusTries < tourFocusTries && e.tour.canMoveFocus() {
		t.focusTries++
		e.UI.RestoreFocus(target)
	}
}

// tourFocusTries is how many looks the keyboard gets to reach what the card points at.
const tourFocusTries = 12

// canMoveFocus keeps a person's typing where they are typing it.
func (t *tourGuide) canMoveFocus() bool {
	e := t.e
	focus := e.focusedWidget()
	if focus.ID == "" || strings.HasPrefix(focus.ID, "tour:") {
		return true
	}
	return focus.Kind != fluidui.InputKind && focus.Kind != fluidui.TextareaKind && focus.ID != codeSource
}

// rects finds what the view points at, as it is on the screen now. Something
// clipped out of its panel is not there to be pressed, so it does not count.
func (t *tourGuide) rects(v *tourView) (rects []fluidui.Rect, seen bool) {
	e := t.e
	clip := e.bounds
	if b, ok := e.Workspace.ContentBounds(v.panel); ok && v.panel != "" {
		clip = b
	}
	for i, id := range v.ids {
		if !e.UI.Visible(id) {
			continue
		}
		b, ok := e.UI.Bounds(id)
		if !ok {
			continue
		}
		area := clip
		if !e.tour.inPanel(id) {
			area = e.bounds
		}
		if r, ok := tourClip(b, area); ok {
			rects = append(rects, r)
			seen = seen || i == 0
		}
	}
	return append(rects, v.rects...), seen
}

// inPanel tells a control in the step's panel from the navbar, the canvas or a
// dialog, which that panel does not clip.
func (t *tourGuide) inPanel(id string) bool {
	return !strings.HasPrefix(id, "editor:stage:") && !strings.HasPrefix(id, "wizard:") && !strings.HasPrefix(id, "design:") && id != quickPopover && !slices.Contains(navControls, strings.TrimPrefix(id, "editor:"))
}

func tourClip(b, clip fluidui.Rect) (fluidui.Rect, bool) {
	x, y := max(b.X, clip.X), max(b.Y, clip.Y)
	right, bottom := min(b.X+b.W, clip.X+clip.W), min(b.Y+b.H, clip.Y+clip.H)
	if right-x < 2 || bottom-y < 2 {
		return fluidui.Rect{}, false
	}
	return fluidui.Rect{X: x, Y: y, W: right - x, H: bottom - y}, true
}

// showView puts a view on the screen, and reports whether that needs a layout.
func (t *tourGuide) showView(v tourView, now time.Time) bool {
	e := t.e
	rects, seen := e.tour.rects(&v)
	if len(v.ids) > 0 && !seen && e.UI.Visible(v.ids[0]) {
		// Only scrolled out of its panel. A new step or a new window size scrolls it
		// back: the person scrolling it away is theirs, and gets the offer below.
		if scene := fmt.Sprint(v.key, e.bounds.W, e.bounds.H); scene != t.scrolled {
			t.scrolled = scene
			e.UI.Reveal(v.ids[0])
			e.reportBuild(e.UI.Layout(e.bounds))
			rects, seen = e.tour.rects(&v)
		}
	}
	if len(v.ids) > 0 && !seen && !t.offering {
		// It should be there and is not: scrolled away, or the panel is covered.
		v.note, v.primary, v.primaryDo = "It has gone out of sight.", "Show me", func() { e.tour.showTarget(&v) }
	} else if panel, over := e.tour.coveredBy(v, rects); over && !t.offering {
		title := panelTitle(panel)
		v.note, v.primary, v.primaryDo = "The floating "+title+" is over it.", "Dock the "+title, func() {
			e.reportBuild(e.Workspace.Redock(panel))
		}
	}
	changed := e.tour.fillCard(v)
	t.view, t.viewed = v, true
	card, dim, layer := e.widgets[tourCard], e.widgets[tourDim], e.widgets[tourLayer]
	if layer.Hidden {
		layer.Hidden, changed = false, true
	}
	width := tourCardWide
	if e.bounds.W < 1000 {
		width = tourCardNarrow
	}
	if card.Flex.Width != fluidui.Px(width) {
		card.Flex.Width, changed = fluidui.Px(width), true
	}
	if changed {
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	holes := make([]fluidui.Rect, len(rects))
	for i, r := range rects {
		holes[i] = fluidui.Rect{X: math.Round(r.X - tourHolePad), Y: math.Round(r.Y - tourHolePad), W: math.Round(r.W + 2*tourHolePad), H: math.Round(r.H + 2*tourHolePad)}
	}
	// The card takes the height of what it holds now. A height kept from what it said
	// before squeezed longer words under the snippet, the spinner and the buttons.
	height := e.tour.cardHeight()
	var clear []fluidui.Rect
	for _, id := range v.keepClear {
		if b, ok := e.UI.Bounds(id); ok && e.UI.Visible(id) {
			clear = append(clear, b)
		}
	}
	place := tourPlace(e.bounds, holes, clear, width, height, v.busy)
	if card.Flex.Left != fluidui.Px(place.X) || card.Flex.Top != fluidui.Px(place.Y) {
		card.Flex.Left, card.Flex.Top, changed = fluidui.Px(place.X), fluidui.Px(place.Y), true
	}
	// With nothing to point at there is nothing to hold them to, least of all while a
	// compile goes on, except at the finish.
	dimmed := !t.offering && (len(holes) > 0 || t.active && tourSteps[t.step].ack)
	if dim.Hidden != !dimmed {
		dim.Hidden, changed = !dimmed, true
	}
	dim.Bounds = e.bounds
	if e.tour.moveHoles(v, holes, now) {
		changed = true
	}
	if spoken := e.tour.speech(v); spoken != t.spoken {
		t.spoken = spoken
		e.UI.Announce(spoken)
	}
	return changed
}

// coveredBy finds a floating panel over the first thing the view points at, which a
// click there would reach instead. A target in that panel is not covered by it.
func (t *tourGuide) coveredBy(v tourView, rects []fluidui.Rect) (string, bool) {
	e := t.e
	if len(v.ids) == 0 || len(rects) == 0 {
		return "", false
	}
	target := rects[0]
	x, y := target.X+target.W/2, target.Y+target.H/2
	for panel, frame := range e.Workspace.Floats() {
		if frame.Contains(x, y) && !e.tour.targetIn(v.ids[0], panel) {
			return panel, true
		}
	}
	return "", false
}

// targetIn reports a widget inside a panel's content.
func (t *tourGuide) targetIn(id, panel string) bool {
	e := t.e
	content := e.Workspace.ContentID(panel)
	for w, ok := e.UI.Lookup(id); ok; w, ok = e.UI.Lookup(w.Parent) {
		if w.ID == content {
			return true
		}
		if w.Parent == "" {
			break
		}
	}
	return false
}

func panelTitle(id string) string {
	for _, p := range workspacePanels() {
		if p.ID == id {
			return p.Title
		}
	}
	return id
}

// cardHeight is what the card's contents came to, for placing it.
func (t *tourGuide) cardHeight() float64 {
	e := t.e
	top, okTop := e.UI.Bounds(tourCard)
	foot, okFoot := e.UI.Bounds(tourFooter)
	if !okTop || !okFoot {
		return 160
	}
	return foot.Y + foot.H + tourCardInset - top.Y
}

// showTarget brings a target back. Focus scrolls its panel, and the step puts right
// what it knows about, such as the Library's tab.
func (t *tourGuide) showTarget(v *tourView) {
	e := t.e
	if s := &tourSteps[t.step]; s.arrive != nil {
		s.arrive(e, &t.record)
	}
	if v.panel != "" {
		e.reportBuild(e.Workspace.Activate(v.panel))
	}
	t.scrolled = "" // it may be rebuilt before it can be scrolled to, so the next look does that
}

// moveHoles eases the spotlight to a new target, and sticks to one that is moving.
func (t *tourGuide) moveHoles(v tourView, holes []fluidui.Rect, now time.Time) bool {
	e := t.e
	same := slices.Equal(holes, t.glideNew)
	if v.key != t.aim {
		ease := !t.snap && !e.UI.ReducedMotion && len(t.holes) == len(holes) && len(holes) > 0
		t.aim, t.glideOld, t.glideNew = v.key, slices.Clone(t.holes), slices.Clone(holes)
		t.glideAt = now
		if !ease {
			t.glideAt = time.Time{}
		}
		same = false
	} else if !same {
		t.glideNew, t.glideAt = slices.Clone(holes), time.Time{}
	}
	if t.glideAt.IsZero() {
		if slices.Equal(t.holes, holes) {
			return false
		}
		t.holes = slices.Clone(holes)
		return true
	}
	at := now.Sub(t.glideAt).Seconds() / tourGlide.Seconds()
	if at >= 1 {
		t.holes, t.glideAt = slices.Clone(holes), time.Time{}
		return true
	}
	at = 1 - (1-at)*(1-at)*(1-at)
	shown := make([]fluidui.Rect, len(holes))
	for i := range holes {
		from, to := t.glideOld[i], holes[i]
		shown[i] = fluidui.Rect{X: from.X + (to.X-from.X)*at, Y: from.Y + (to.Y-from.Y)*at, W: from.W + (to.W-from.W)*at, H: from.H + (to.H-from.H)*at}
	}
	t.holes = shown
	return true
}

// speech is the step for a screen reader, which does not see where the spotlight is.
func (t *tourGuide) speech(v tourView) string {
	e := t.e
	parts := []string{}
	if v.total > 0 {
		parts = append(parts, fmt.Sprintf("Tour step %d of %d.", v.index, v.total))
	}
	parts = append(parts, v.title+".", v.text)
	if v.snippet != "" {
		parts = append(parts, v.snippet)
	}
	if v.note != "" {
		parts = append(parts, v.note)
	}
	if e.tour.active && e.tour.step < len(tourSteps) {
		if speak := tourSteps[e.tour.step].speak; speak != "" {
			parts = append(parts, speak)
		}
	}
	parts = append(parts, "Press F1 for the tour's buttons.")
	return strings.Join(parts, " ")
}

// fillCard gives the card's widgets the view's words.
func (t *tourGuide) fillCard(v tourView) bool {
	e := t.e
	changed := false
	set := func(id, text string) {
		w := e.widgets[id]
		if w.Text != text {
			w.Text, changed = text, true
		}
		if w.Hidden != (text == "") {
			w.Hidden, changed = text == "", true
		}
	}
	count := ""
	if v.total > 0 {
		count = fmt.Sprintf("%d of %d", v.index, v.total)
		if v.index >= v.total {
			count = "Finished"
		}
	}
	set(tourCount, count)
	e.widgets[tourBar].Hidden = count == ""
	set(tourTitle, v.title)
	set(tourText, v.text)
	set(tourSnippet, v.snippet)
	set(tourNote, v.note)
	box := e.widgets[tourNoteBox]
	if box.Hidden != (v.note == "") {
		box.Hidden, changed = v.note == "", true
	}
	if spinner := e.widgets[tourSpinner]; spinner.Hidden != !v.busy {
		spinner.Hidden, changed = !v.busy, true
	}
	set(tourPrimary, v.primary)
	set(tourSkip, v.secondary)
	set(tourLeave, v.leave)
	if back := e.widgets[tourBack]; back.Hidden != !v.back {
		back.Hidden, changed = !v.back, true
	}
	if card := e.widgets[tourCard]; card.Accessibility.Description != v.text {
		card.Accessibility.Description = v.text
	}
	return changed
}

// tourPlace finds room for the card beside what it points at, without covering it.
// With nothing to point at it stays out of the middle of the work, near the foot, and
// in the corner if it is only waiting.
// clear is what the card keeps off besides the holes: it is placed beside the first hole
// and all of these together.
func tourPlace(view fluidui.Rect, holes, clear []fluidui.Rect, width, height float64, waiting bool) fluidui.Rect {
	clamp := func(x, y float64) fluidui.Rect {
		return fluidui.Rect{X: max(view.X+tourEdge, min(x, view.X+view.W-width-tourEdge)), Y: max(view.Y+tourEdge, min(y, view.Y+view.H-height-tourEdge)), W: width, H: height}
	}
	if len(holes) == 0 && waiting {
		return clamp(view.X+view.W, view.Y+view.H-workspaceFoot)
	}
	if len(holes) == 0 {
		return clamp(view.X+(view.W-width)/2, view.Y+(view.H-height)*.62)
	}
	covers := func(r fluidui.Rect) float64 {
		area := 0.
		for _, hole := range append(slices.Clone(holes), clear...) {
			if clipped, ok := tourClip(hole.Inset(-4), r); ok {
				area += clipped.W * clipped.H
			}
		}
		return area
	}
	target := holes[0]
	for _, c := range clear {
		x0, y0 := min(target.X, c.X), min(target.Y, c.Y)
		target = fluidui.Rect{X: x0, Y: y0, W: max(target.X+target.W, c.X+c.W) - x0, H: max(target.Y+target.H, c.Y+c.H) - y0}
	}
	// Too big to stand beside, as the code is. What is in it starts at the left.
	if target.W*target.H > .3*view.W*view.H {
		return clamp(view.X+view.W, view.Y+view.H-workspaceFoot)
	}
	options := []fluidui.Rect{
		clamp(target.X+target.W+tourGap, target.Y-8),
		clamp(target.X-width-tourGap, target.Y-8),
		clamp(target.X+(target.W-width)/2, target.Y+target.H+tourGap),
		clamp(target.X+(target.W-width)/2, target.Y-height-tourGap),
		clamp(view.X+view.W, view.Y+view.H), clamp(view.X, view.Y+view.H),
		clamp(view.X+view.W, view.Y), clamp(view.X, view.Y),
	}
	best, least := options[0], math.Inf(1)
	for _, option := range options {
		if area := covers(option); area < least {
			best, least = option, area
		}
	}
	return best
}

// tourHoleBands cuts the window into rectangles that leave the holes out: what paints
// one solid colour, as overlapping fills would not.
func tourHoleBands(view fluidui.Rect, holes []fluidui.Rect) []fluidui.Rect {
	cuts := []float64{view.Y, view.Y + view.H}
	for _, hole := range holes {
		for _, y := range []float64{hole.Y, hole.Y + hole.H} {
			if y > view.Y && y < view.Y+view.H {
				cuts = append(cuts, y)
			}
		}
	}
	slices.Sort(cuts)
	cuts = slices.Compact(cuts)
	var bands []fluidui.Rect
	for i := 0; i+1 < len(cuts); i++ {
		top, bottom := cuts[i], cuts[i+1]
		var gaps [][2]float64
		for _, hole := range holes {
			if hole.Y <= top && hole.Y+hole.H >= bottom {
				gaps = append(gaps, [2]float64{max(hole.X, view.X), min(hole.X+hole.W, view.X+view.W)})
			}
		}
		slices.SortFunc(gaps, func(a, b [2]float64) int { return int(math.Copysign(1, a[0]-b[0])) })
		x := view.X
		for _, gap := range gaps {
			if gap[0] > x {
				bands = append(bands, fluidui.Rect{X: x, Y: top, W: gap[0] - x, H: bottom - top})
			}
			x = max(x, gap[1])
		}
		if right := view.X + view.W; right > x {
			bands = append(bands, fluidui.Rect{X: x, Y: top, W: right - x, H: bottom - top})
		}
	}
	return bands
}

func tourCorner(x, y, sx, sy, radius float64) [][2]float64 {
	points := [][2]float64{{x, y}}
	const segments = 6
	for i := 0; i <= segments; i++ {
		angle := float64(i) / segments * math.Pi / 2
		points = append(points, [2]float64{x + sx*radius*(1-math.Cos(angle)), y + sy*radius*(1-math.Sin(angle))})
	}
	return points
}

func (t *tourGuide) paintDim(r *fluidui.Renderer, b fluidui.Rect) {
	e := t.e
	alpha := uint8(tourDimLight)
	if e.Theme.Dark {
		alpha = tourDimDark
	}
	ink := color.NRGBA{A: alpha}
	if !t.offering {
		if !t.view.ringOnly {
			for _, band := range tourHoleBands(b, t.holes) {
				r.Fill(band, 0, ink)
			}
		}
		for _, hole := range t.holes {
			radius := min(tourHoleCorner, hole.W/2, hole.H/2)
			if !t.view.ringOnly {
				r.Polygon(tourCorner(hole.X, hole.Y, 1, 1, radius), ink)
				r.Polygon(tourCorner(hole.X+hole.W, hole.Y, -1, 1, radius), ink)
				r.Polygon(tourCorner(hole.X, hole.Y+hole.H, 1, -1, radius), ink)
				r.Polygon(tourCorner(hole.X+hole.W, hole.Y+hole.H, -1, -1, radius), ink)
			}
			r.Border(hole, radius, 2, e.Theme.Primary)
		}
	}
	e.tour.paintGlow(r)
}

func (t *tourGuide) paintCard(r *fluidui.Renderer, b fluidui.Rect) {
	e := t.e
	corner := e.Theme.Corner(fluidui.RadiusLG)
	r.Shadow(b, corner, 24, color.NRGBA{A: 90})
	r.Fill(b, corner, e.Theme.Card)
	r.Border(b, corner, 1, e.Theme.Border)
}

func (t *tourGuide) paintBar(r *fluidui.Renderer, b fluidui.Rect) {
	e := t.e
	r.Fill(b, 1.5, e.Theme.Muted)
	if v := t.view; v.total > 0 {
		done := b
		done.W = max(3, b.W*float64(v.index)/float64(v.total))
		r.Fill(done, 1.5, e.Theme.Primary)
	}
}

// startGlow is the finish: the logo plays, as it does at the start, and light opens
// out behind the card. With reduced motion the card says so on its own.
func (t *tourGuide) startGlow() {
	e := t.e
	if e.UI.ReducedMotion || e.tour.snap {
		return
	}
	e.tour.glowAt = time.Now()
	e.PlayLogo()
}

func (t *tourGuide) glowing(now time.Time) bool {
	e := t.e
	return !e.tour.glowAt.IsZero() && !e.tour.snap && now.Sub(e.tour.glowAt) < tourGlowTime
}

func (t *tourGuide) paintGlow(r *fluidui.Renderer) {
	e := t.e
	now := time.Now()
	if !e.tour.glowing(now) {
		return
	}
	at := now.Sub(t.glowAt).Seconds() / tourGlowTime.Seconds()
	card, ok := e.UI.Bounds(tourCard)
	if !ok {
		return
	}
	for ring := range 3 {
		part := max(0, min(1, at*1.6-float64(ring)*.3))
		if part <= 0 {
			continue
		}
		reach := 1 - (1-part)*(1-part)
		spread := reach * 90
		fade := uint8((1 - part) * 170)
		r.Border(card.Inset(-spread), e.Theme.Corner(fluidui.RadiusLG)+spread, 2, withAlpha(e.Theme.Primary, fade))
	}
}

// key is F1: the card, from wherever the keyboard is.
func (t *tourGuide) key(key fluidui.Key) bool {
	e := t.e
	if key != fluidui.KeyF1 || !t.active && !t.offering {
		return false
	}
	for _, id := range []string{tourPrimary, tourSkip, tourLeave} {
		if !e.widgets[id].Hidden && e.UI.FocusWidget(id) {
			return true
		}
	}
	return false
}

// wait is how long the window may sleep with the tour on screen. What it watches
// mostly changes by itself, from a file or a job.
func (t *tourGuide) wait(now time.Time) time.Duration {
	e := t.e
	switch {
	case !t.active && !t.offering:
		return -1
	case !t.glideAt.IsZero() || e.tour.glowing(now):
		return time.Millisecond
	}
	return 200 * time.Millisecond
}

// TourStatus is the tour as an agent or a test reads it.
type TourStatus struct {
	Active  bool            `json:"active"`
	Step    string          `json:"step,omitempty"`
	Index   int             `json:"index"`
	Total   int             `json:"total"`
	Title   string          `json:"title,omitempty"`
	Text    string          `json:"text,omitempty"`
	Note    string          `json:"note,omitempty"`
	Problem bool            `json:"problem,omitempty"`
	Waiting bool            `json:"waiting,omitempty"`
	Done    bool            `json:"done"`
	Project string          `json:"project,omitempty"`
	Targets []TourTarget    `json:"targets,omitempty"`
	Buttons []string        `json:"buttons,omitempty"`
	Skipped []string        `json:"skipped,omitempty"`
	Record  json.RawMessage `json:"remembered,omitempty"`
}

// TourTarget is one thing a step points at, for clicking or dragging by automation.
type TourTarget struct {
	ID     string       `json:"id,omitempty"`
	Bounds fluidui.Rect `json:"bounds"`
}

// TourStatusNow says where the tour is.
func (e *Editor) TourStatusNow() TourStatus {
	t := &e.tour
	status := TourStatus{Active: t.active}
	status.Record, _ = json.Marshal(tourRecord{Offered: t.record.Offered, Declined: t.record.Declined, Finished: t.record.Finished, Left: t.record.Left})
	if !t.active {
		return status
	}
	s := &tourSteps[t.step]
	v := t.view
	status.Step, status.Index, status.Total, status.Title, status.Text, status.Note, status.Problem, status.Waiting = s.id, v.index, v.total, v.title, v.text, v.note, v.problem, v.busy
	status.Done = s.done != nil && e.tour.inProject() && s.done(e, &t.record)
	status.Project, status.Skipped = t.record.Project, t.record.Skipped
	for _, id := range v.ids {
		if b, ok := e.UI.Bounds(id); ok {
			status.Targets = append(status.Targets, TourTarget{ID: id, Bounds: b})
		}
	}
	for _, rect := range v.rects {
		status.Targets = append(status.Targets, TourTarget{Bounds: rect})
	}
	for _, button := range []string{v.primary, v.secondary, v.leave} {
		if button != "" {
			status.Buttons = append(status.Buttons, button)
		}
	}
	return status
}

// TourAction does what the card's buttons do, for an agent: start, back, skip, leave,
// next or press, the card's main button.
func (e *Editor) TourAction(action string) error {
	t := &e.tour
	switch action {
	case "start":
		e.StartTour()
	case "back":
		e.tour.goBack()
	case "skip":
		if !t.active || t.step == 0 || tourSteps[t.step].ack {
			return errors.New("there is no step to skip")
		}
		e.tour.skipStep()
	case "leave":
		e.tour.leave()
	case "next", "press":
		if t.view.primaryDo == nil {
			return errors.New("the card has no main button now")
		}
		t.view.primaryDo()
	default:
		return fmt.Errorf("tour action must be start, back, skip, leave, next or press, not %q", action)
	}
	e.Tick()
	return nil
}

// noteSave watches a saved edit's rebuild, for the step that asks for one.
func (t *tourGuide) noteSave() {
	e := t.e
	if t.active && e.tour.inProject() {
		t.savedAt, t.buildsAt = e.tour.now(), e.console.builds
		t.clickAt = e.timeline.lastClick(t.record.Node)
		e.tour.mark("code-saved")
	}
}

func (t *tourGuide) now() time.Time {
	e := t.e
	if clock := e.tour.clock; clock != nil {
		return clock()
	}
	return time.Now()
}
