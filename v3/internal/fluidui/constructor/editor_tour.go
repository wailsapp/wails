package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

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
	tourLead    = "tour:lead"
	tourBody    = "tour:body"
	tourBack    = "tour:back"
	tourSkip    = "tour:skip"
	tourLeave   = "tour:leave"
	tourGlow    = "tour:glow"

	tourStateFile = "tour.json"

	tourBarInset   = 12.  // inside the bar
	tourBarLowest  = 64.  // the bar, whatever it says: a steady height keeps the canvas still
	tourLeadWide   = 180. // the tutorial's place, at the bar's start
	tourHolePad    = 4.   // how far the outline stands off what it marks
	tourHoleCorner = 8.   // its corners

	tourGlide      = 220 * time.Millisecond // the spotlight going to its next target
	tourSettleTime = 1100 * time.Millisecond
	tourRevealTime = 1200 * time.Millisecond // how often an auto-hidden panel is kept out
	tourGlowTime   = 900 * time.Millisecond
	tourReloadWait = 8 * time.Second  // the longest a save waits to see a rebuild start
	tourSlowBuild  = 45 * time.Second // when a rebuild that has not finished is worth explaining
)

// ErrNoTourStep is what ShowTourStep says of a name no step has.
var ErrNoTourStep = errors.New("no such tutorial step")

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
	Tutorial string          `json:"tutorial,omitempty"` // the one under way
	Done     []string        `json:"done,omitempty"`     // the tutorials finished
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
	steps      []tourStep // the tutorial's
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
	barTall    float64   // the bar's height, which the workspace leaves room for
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
	panel                      string
	rects                      []fluidui.Rect
	key                        string
	ringOnly                   bool // a dialog's own scrim is doing the dimming
}

func (t *tourGuide) mount() error {
	e := t.e
	label := "Tutorial"
	// The outline goes round what to use next. It covers nothing and takes no input.
	if err := e.add(&fluidui.Widget{ID: tourDim, Kind: fluidui.CustomKind, Guide: true, Inert: true, Hidden: true, Paint: e.tour.paintRing}); err != nil {
		return err
	}
	// The layer holds the bar: a place in a flex parent can change, and a root's cannot.
	// It takes no input of its own.
	layer := &fluidui.Widget{ID: tourLayer, Kind: fluidui.FlexKind, Guide: true, Hidden: true, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := e.add(layer); err != nil {
		return err
	}
	// The bar sits under the workspace, in room the workspace gives up for it, so it is
	// never over what a step asks for.
	card := &fluidui.Widget{ID: tourCard, Parent: tourLayer, Kind: fluidui.FlexKind, Paint: e.tour.paintCard, PaintsPanel: true,
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(0), Top: fluidui.Px(0), Direction: fluidui.Row, Gap: 16, AlignItems: fluidui.AlignCenter,
			Padding: fluidui.AllEdges(tourBarInset), Width: fluidui.Percent(100), Height: fluidui.Px(tourBarLowest)},
		Accessibility: &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityGroup, Label: &label}}
	if err := e.add(card); err != nil {
		return err
	}
	button := func(id string, variant fluidui.Variant, press func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id, Parent: tourFooter, Kind: fluidui.ButtonKind, Variant: variant, Size: 12, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.tour.queued = press
			}
		}}
	}
	// Two lines, always: what to do, and under it the line to type or how it is going.
	// What does not fit is in the tooltip, and all of it is in what a screen reader hears.
	line := &fluidui.Widget{ID: tourText, Parent: tourBody, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(20), NoShrink: true}, Paint: e.tour.paintLine}
	note := &fluidui.Widget{ID: tourNote, Parent: tourNoteBox, Kind: fluidui.CustomKind, Flex: &fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0), Height: fluidui.Px(18)}, Paint: e.tour.paintNote}
	snippet := &fluidui.Widget{ID: tourSnippet, Parent: tourNoteBox, Kind: fluidui.TextKind, FontFamily: fluidui.MonospaceFont, Size: 12, Hidden: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(18), NoShrink: true}}
	children := []*fluidui.Widget{
		{ID: tourLead, Parent: tourCard, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(tourLeadWide), NoShrink: true}},
		{ID: tourCount, Parent: tourLead, Kind: fluidui.TextKind, Size: 12, Weight: 600, Truncate: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}},
		{ID: tourBar, Parent: tourLead, Kind: fluidui.CustomKind, Inert: true, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(8), NoShrink: true}, Paint: e.tour.paintBar},
		{ID: tourBody, Parent: tourCard, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Gap: 2, Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}},
		{ID: tourTitle, Parent: tourBody, Kind: fluidui.TextKind, Hidden: true, Flex: &fluidui.FlexStyle{Height: fluidui.Px(0)}}, // painted with the line
		line,
		{ID: tourNoteBox, Parent: tourBody, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, Width: fluidui.Percent(100), AlignItems: fluidui.AlignCenter, Height: fluidui.Px(18), NoShrink: true}},
		{ID: tourSpinner, Parent: tourNoteBox, Kind: fluidui.SpinnerKind, Hidden: true, Flex: &fluidui.FlexStyle{Width: fluidui.Px(12), Height: fluidui.Px(12), NoShrink: true}},
		snippet, note,
		{ID: tourFooter, Parent: tourCard, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8, AlignItems: fluidui.AlignCenter, Height: fluidui.Px(30), NoShrink: true}},
		button(tourBack, fluidui.Ghost, e.tour.goBack),
		button(tourSkip, fluidui.Ghost, e.tour.pressSecondary),
		button(tourPrimary, fluidui.Default, e.tour.pressPrimary),
		button(tourLeave, fluidui.Secondary, e.tour.pressLeave),
	}
	for _, w := range children {
		if err := e.add(w); err != nil {
			return err
		}
	}
	e.widgets[tourBack].Text, e.widgets[tourSkip].Text, e.widgets[tourLeave].Text = "Back", "Skip step", "Leave tutorial"
	return nil
}

// UseTour reads what is remembered, and picks a tour up if this is its project. On the
// Start screen of a first run it offers itself, once.
func (e *Editor) UseTour(options TourOptions) {
	t := &e.tour
	t.options = options
	t.file = tourStateFilePath()
	t.record = readTourRecord(t.file)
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
	if t.active && t.step < len(t.steps) {
		t.record.Step = t.steps[t.step].id
	}
	data, err := json.MarshalIndent(t.record, "", "  ")
	if err == nil {
		err = os.MkdirAll(filepath.Dir(t.file), 0o755)
	}
	if err == nil {
		err = writeFileAtomically(t.file, data)
	}
	if err != nil {
		e.Status = "Tutorial progress not saved: " + err.Error()
	}
}

// entry is what the Start screen and the ⋯ menu call the tutorials at the moment.
func (t *tourGuide) entry() string {
	if t.resumable() {
		return "Continue: " + t.current().title
	}
	return "Tutorials…"
}

// resumable reports a tutorial left part way, whose project is still there.
func (t *tourGuide) resumable() bool {
	r := &t.record
	return r.running() && folderThere(r.Project)
}

func folderThere(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// TourRunning reports whether the tour is on screen.
func (e *Editor) TourRunning() bool { return e.tour.active }

// StartTour is the person asking for a tutorial: the one under way, where they got to,
// if its project is still there, and otherwise the first they have not finished.
func (e *Editor) StartTour() {
	t := &e.tour
	e.tour.load()
	if r := &t.record; r.running() && folderThere(r.Project) {
		e.StartTutorial(r.Tutorial)
		return
	}
	for _, u := range tutorials {
		if !t.done(u.id) {
			e.StartTutorial(u.id)
			return
		}
	}
	e.StartTutorial(tutorials[0].id)
}

// StartTutorial starts one tutorial, or goes back to it where they got to. Unlike the
// offer it is never refused for having been finished or declined.
func (e *Editor) StartTutorial(id string) {
	t := &e.tour
	u, ok := tutorialByID(id)
	if !ok {
		e.Status = "There is no tutorial called " + id
		return
	}
	if e.OnTourProject == nil {
		e.Status = "A tutorial makes a project with wails3, which this session does not have. Open Constructor with wails3 constructor"
		return
	}
	if t.active && t.record.Tutorial == id {
		return
	}
	t.offering = false
	e.tour.load()
	r := &t.record
	if r.running() && r.Tutorial == id && folderThere(r.Project) {
		e.tour.use(u)
		r.Left = false
		t.active, t.holding, t.arrived = true, false, false
		t.step = max(0, t.index(r.Step))
		t.reached = t.step
		e.tour.save()
		e.tour.openProject()
		return
	}
	if t.active {
		e.tour.hide()
	}
	request := e.tour.request(u)
	if err := os.MkdirAll(request.Folder, 0o755); err != nil {
		e.Status = "The tutorial's folder could not be made: " + err.Error()
		return
	}
	*r = tourRecord{Offered: true, Declined: r.Declined, Finished: r.Finished, Done: r.Done, Project: request.Path(), ReturnTo: e.tour.returnTo()}
	e.tour.use(u)
	t.active, t.step, t.reached, t.holding, t.arrived, t.creating, t.failed = true, 0, 0, false, false, true, ""
	e.tour.save()
	e.OnTourProject(request)
}

// load reads what is remembered, for a session that has not yet.
func (t *tourGuide) load() {
	if t.file == "" && t.options == (TourOptions{}) {
		t.file = tourStateFilePath()
		t.record = readTourRecord(t.file)
	}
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
func (t *tourGuide) request(u tutorial) ProjectRequest {
	e := t.e
	folder := e.tour.folder()
	base := "tutorial-" + u.id
	name := base
	for i := 2; ; i++ {
		if _, err := os.Lstat(filepath.Join(folder, name)); errors.Is(err, os.ErrNotExist) {
			break
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
	return ProjectRequest{Name: name, Folder: folder, Template: u.template}
}

// tutorialFolder holds every practice project, so that they are together and apart
// from the person's own.
const tutorialFolder = "Constructor tutorials"

// folder is somewhere the person can see, and outside the project that is open.
func (t *tourGuide) folder() string {
	e := t.e
	folder := e.tour.options.Folder
	if folder == "" {
		folder, _ = os.UserHomeDir()
	}
	folder = filepath.Join(folder, tutorialFolder)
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
		e.tour.use(e.tour.current())
		t.active, t.holding, t.arrived = true, false, false
		t.step = max(0, t.index(r.Step))
		t.reached = t.step
	}
}

func (t *tourGuide) index(id string) int {
	return slices.IndexFunc(t.steps, func(s tourStep) bool { return s.id == id })
}

// current is the tutorial under way, or the first.
func (t *tourGuide) current() tutorial {
	if u, ok := tutorialByID(t.record.Tutorial); ok {
		return u
	}
	return tutorials[0]
}

// use takes up a tutorial's steps.
func (t *tourGuide) use(u tutorial) {
	t.record.Tutorial, t.steps = u.id, u.stepList()
}

// done reports a tutorial finished before.
func (t *tourGuide) done(id string) bool { return slices.Contains(t.record.Done, id) }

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
	return t.active && t.step < len(t.steps) && t.steps[t.step].id == id && e.tour.inProject()
}

// enterStep moves to a step, which something on the way there may already have done.
func (t *tourGuide) enterStep(index int) {
	e := t.e
	t.step, t.holding, t.arrived = index, false, false
	t.settling, t.aim, t.focused, t.savedAt, t.buildsAt, t.clickAt = time.Time{}, "", "", time.Time{}, 0, 0
	t.reached = max(t.reached, index)
	e.tour.save()
	if t.steps[index].id == tourFinish {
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
	s := &t.steps[t.step]
	if !e.tour.inProject() {
		return // nothing of theirs is filled in, and the card offers the way back
	}
	if s.fill != nil {
		s.fill(e, &t.record)
	}
	if !slices.Contains(t.record.Skipped, s.id) {
		t.record.Skipped = append(t.record.Skipped, s.id)
	}
	if t.step+1 < len(t.steps) {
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
	e.Status = "Tutorial left · " + e.tour.entry() + " is in the ⋯ menu"
	if back := t.record.ReturnTo; back != "" {
		if _, err := os.Stat(back); err == nil {
			e.report(e.OpenProject(back))
		}
	}
}

func (t *tourGuide) finish() {
	e := t.e
	// The project is theirs to keep as it is now, and the next tutorial or the Start
	// screen should not stop to ask about it.
	if t.inProject() && e.Document.Dirty() {
		e.report(e.SaveProject(e.Path))
	}
	t.active = false
	done := t.record.Done
	if id := t.record.Tutorial; id != "" && !slices.Contains(done, id) {
		done = append(done, id)
	}
	t.record = tourRecord{Offered: true, Declined: t.record.Declined, Finished: true, Done: done}
	e.tour.save()
	e.tour.hide()
	e.Status = "Tutorial finished · the project is yours to keep"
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
	e.reportBuild(e.Layout(e.bounds)) // the workspace has the bar's room back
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
	for range len(t.steps) {
		if t.step >= len(t.steps) {
			return
		}
		s := &t.steps[t.step]
		if t.step > 0 && !e.tour.inProject() {
			return // another project does not count for anything
		}
		if t.step == 1 && t.record.Baseline == nil && e.tour.inProject() {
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
	// A tutorial whose project has its control works on that one.
	if id := e.tour.current().node; id != "" {
		if node := e.design().Node(id); node != nil {
			r.Node, r.Label = id, fmt.Sprint(node.Props["label"])
		}
	}
	e.tour.save()
}

// viewNow is what the card should say and where it should point, from what is true.
func (t *tourGuide) viewNow(now time.Time) tourView {
	e := t.e
	if t.offering {
		return tourView{title: "New to Constructor?", text: "The tutorial takes about ten minutes, and you build a small working app of your own as you go. It uses a practice project, so nothing of yours is touched.",
			primary: "Start the tutorial", primaryDo: e.StartTour, leave: "Not now", key: "offer", ids: []string{"editor:start-tour"}}
	}
	s := &t.steps[t.step]
	v := tourView{title: s.title, text: s.text, snippet: s.snippet, index: t.step, total: len(t.steps) - 1, leave: "Leave tutorial", back: t.step > 1, key: s.id, panel: s.panel}
	if t.step > 0 && !s.ack {
		v.secondary, v.secondaryDo = "Skip step", e.tour.skipStep
		if s.fill != nil {
			v.secondary = "Do it for me" // what the steps after it need is then there
		}
	}
	if t.step == 0 {
		v = e.tour.projectView(v)
		return v
	}
	if !e.tour.inProject() {
		v.title = "The tutorial is waiting"
		v.text = fmt.Sprintf("It is working in %s, and what is open now is not touched.", filepath.Base(t.record.Project))
		v.snippet, v.primary, v.primaryDo, v.key = "", "Back to the tutorial", e.tour.openProject, "project"
		return v
	}
	// Arriving puts them where the step is: its stage, its control selected, and its
	// Inspector tab. Going somewhere else afterwards is theirs, and the bar offers the
	// way back.
	if !t.arrived {
		if s.stage != "" && e.stage != s.stage {
			e.ShowStage(s.stage)
		}
		if s.selects {
			if node := tourNode(e, &t.record); node != nil && e.Document.Selected != node.ID {
				e.selectNode(node.ID)
			}
		}
		if s.tab != "" {
			e.inspectorTab, e.inspectorDirty = s.tab, true
		}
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
		// The end has nothing to go back to, and nothing to leave: what is next takes
		// those places.
		v.leave, v.leaveDo, v.back = "", nil, false
		if s.otherDo != nil {
			v.leave, v.leaveDo = s.otherLabel, func() { s.otherDo(e) }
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
	dim, layer := e.widgets[tourDim], e.widgets[tourLayer]
	if layer.Hidden {
		layer.Hidden, changed = false, true
	}
	if changed {
		e.reportBuild(e.UI.Layout(e.bounds))
	}
	// The bar is as tall as what it says, and the workspace gives up that much room.
	if tall := e.tour.barNeeds(); tall != t.barTall {
		t.barTall, changed = tall, true
		e.reportBuild(e.Layout(e.bounds))
		rects, _ = e.tour.rects(&v)
	}
	holes := make([]fluidui.Rect, len(rects))
	for i, r := range rects {
		holes[i] = fluidui.Rect{X: math.Round(r.X - tourHolePad), Y: math.Round(r.Y - tourHolePad), W: math.Round(r.W + 2*tourHolePad), H: math.Round(r.H + 2*tourHolePad)}
	}
	if dim.Hidden != (len(holes) == 0) {
		dim.Hidden, changed = len(holes) == 0, true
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

// barNeeds is the bar's height. It is the same whatever the step says, so the
// workspace does not jump from step to step.
func (t *tourGuide) barNeeds() float64 { return tourBarLowest }

// barHeight is the room the workspace leaves for the bar, nothing when it is away.
func (t *tourGuide) barHeight() float64 {
	if !t.viewed || t.e.widgets[tourLayer] == nil || t.e.widgets[tourLayer].Hidden {
		return 0
	}
	return t.barTall
}

// placeBar puts the bar in the room under the workspace.
func (t *tourGuide) placeBar(bounds fluidui.Rect) {
	card := t.e.widgets[tourCard]
	if card == nil {
		return
	}
	tall := max(t.barTall, tourBarLowest)
	card.Flex.Left, card.Flex.Top, card.Flex.Width, card.Flex.Height = fluidui.Px(bounds.X), fluidui.Px(bounds.Y+bounds.H-tall), fluidui.Px(bounds.W), fluidui.Px(tall)
}

// showTarget brings a target back. Focus scrolls its panel, and the step puts right
// what it knows about, such as the Library's tab.
func (t *tourGuide) showTarget(v *tourView) {
	e := t.e
	if s := &t.steps[t.step]; s.arrive != nil {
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
		parts = append(parts, fmt.Sprintf("Tutorial step %d of %d.", v.index, v.total))
	}
	parts = append(parts, v.title+".", v.text)
	if v.snippet != "" {
		parts = append(parts, v.snippet)
	}
	if v.note != "" {
		parts = append(parts, v.note)
	}
	if e.tour.active && e.tour.step < len(t.steps) {
		if speak := t.steps[e.tour.step].speak; speak != "" {
			parts = append(parts, speak)
		}
	}
	parts = append(parts, "Press F1 for the tutorial's buttons.")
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
	// The start of the bar is which tutorial this is, and its steps as dots.
	set(tourCount, e.tour.current().title)
	e.widgets[tourBar].Hidden = v.total == 0
	set(tourTitle, v.title)
	e.widgets[tourTitle].Hidden = true // the line paints it, before what to do
	set(tourText, v.text)
	set(tourSnippet, v.snippet)
	set(tourNote, v.note)
	e.widgets[tourText].Tooltip = strings.TrimSpace(v.title + ". " + v.text)
	e.widgets[tourNote].Tooltip = v.note
	if spinner := e.widgets[tourSpinner]; spinner.Hidden != !v.busy {
		spinner.Hidden, changed = !v.busy, true
	}
	set(tourPrimary, v.primary)
	set(tourSkip, v.secondary)
	set(tourLeave, v.leave)
	// At least room for the words before anything is drawn, which is when a button
	// first learns how wide they are.
	for _, id := range []string{tourBack, tourSkip, tourPrimary, tourLeave} {
		w := e.widgets[id]
		w.Flex.MinWidth = fluidui.Px(float64(utf8.RuneCountInString(w.Text))*6.5 + 24)
	}
	if back := e.widgets[tourBack]; back.Hidden != !v.back {
		back.Hidden, changed = !v.back, true
	}
	if card := e.widgets[tourCard]; card.Accessibility.Description != v.text {
		card.Accessibility.Description = v.text
	}
	return changed
}

// paintLine is the step's title, then what to do, on one line.
func (t *tourGuide) paintLine(r *fluidui.Renderer, b fluidui.Rect) {
	e, v := t.e, t.view
	x := b.X
	if v.title != "" {
		w, _ := r.Measure(v.title, 13, 600)
		r.Text(fluidui.Rect{X: x, Y: b.Y, W: w + 1, H: b.H}, v.title, 13, 600, e.Theme.Foreground, false)
		x += w + 10
	}
	if room := b.X + b.W - x; room > 8 {
		r.Text(fluidui.Rect{X: x, Y: b.Y, W: room, H: b.H}, fitText(r, v.text, room, 13, 400), 13, 400, e.Theme.Foreground, false)
	}
}

// paintNote is how it is going: muted, or in the problem colour, on one line.
func (t *tourGuide) paintNote(r *fluidui.Renderer, b fluidui.Rect) {
	e, v := t.e, t.view
	ink := e.Theme.MutedForeground
	if v.problem {
		ink = e.Theme.Destructive
	}
	r.Text(b, fitText(r, v.note, b.W, 12, 400), 12, 400, ink, false)
}

// fitText shortens text to width, ending it with an ellipsis.
func fitText(r *fluidui.Renderer, text string, width, size float64, weight int) string {
	if w, _ := r.Measure(text, size, weight); w <= width {
		return text
	}
	runes := []rune(text)
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if w, _ := r.Measure(string(runes[:mid])+"…", size, weight); w <= width {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return strings.TrimRight(string(runes[:lo]), " ,.") + "…"
}

// paintRing outlines what to use next. Nothing else is dimmed or covered.
func (t *tourGuide) paintRing(r *fluidui.Renderer, _ fluidui.Rect) {
	e := t.e
	for _, hole := range t.holes {
		radius := min(tourHoleCorner, hole.W/2, hole.H/2)
		r.Border(hole.Inset(-2), radius+2, 2, withAlpha(e.Theme.Primary, 70))
		r.Border(hole, radius, 2, e.Theme.Primary)
	}
}

func (t *tourGuide) paintCard(r *fluidui.Renderer, b fluidui.Rect) {
	e := t.e
	r.Fill(b, 0, e.Theme.Card)
	r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, e.Theme.Border)
}

// paintBar is a dot a step: the ones done filled, the one now wider.
func (t *tourGuide) paintBar(r *fluidui.Renderer, b fluidui.Rect) {
	e, v := t.e, t.view
	steps := v.total - 1 // the end is not a step
	if steps <= 0 {
		return
	}
	const dot, gap, now = 6., 6., 16.
	x := b.X
	for i := 1; i <= steps; i++ {
		w, ink := dot, e.Theme.Muted
		switch {
		case i == v.index:
			w, ink = now, e.Theme.Primary
		case i < v.index:
			ink = e.Theme.Primary
		}
		r.Fill(fluidui.Rect{X: x, Y: b.Y + (b.H-dot)/2, W: w, H: dot}, dot/2, ink)
		x += w + gap
	}
}

// startGlow is the finish: the logo plays, as it does at the start.
func (t *tourGuide) startGlow() {
	e := t.e
	if e.UI.ReducedMotion || e.tour.snap {
		return
	}
	e.PlayLogo()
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
func (t *tourGuide) wait(_ time.Time) time.Duration {
	switch {
	case !t.active && !t.offering:
		return -1
	case !t.glideAt.IsZero():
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
	s := &t.steps[t.step]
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
		if !t.active || t.step == 0 || t.steps[t.step].ack {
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
		return fmt.Errorf("tutorial action must be start, back, skip, leave, next or press, not %q", action)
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
