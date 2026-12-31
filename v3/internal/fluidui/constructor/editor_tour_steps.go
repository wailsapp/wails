package constructor

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	tourFirstStep = "button"
	tourFinish    = "finish"

	// tourGoLine is what the Code step asks them to type. Home.Message is in the Blank
	// template, and the button's new method is on Home.
	tourGoLine = `h.Message.Set("It works")`

	// tourComponentName is what the wizard suggests in the tour: a name that says what a
	// component is, where "new-component" says only that it is new.
	tourComponentName = "info-card"
)

// tourStep is one row of the tour. To add a step, add a row: everything else, the card,
// Back, Skip step, resuming and the tests that walk the tour, reads the table.
type tourStep struct {
	id      string
	title   string
	text    string // what to do and why, in a sentence or two
	snippet string // a line to type, in the card
	speak   string // what a screen reader needs that the spotlight says to everyone else
	stage   stage  // where it happens, and "" for anywhere
	panel   string // the panel its targets are in, brought out if it is auto-hidden
	// aim says what to point at now, and how the step is going. A step with several
	// parts has several answers, and each part moves on as the one before it is done.
	aim func(*Editor, *tourRecord) tourAim
	// done is the condition. It reads the editor, so it holds however it came about.
	done func(*Editor, *tourRecord) bool
	// settles waits for a pause, for a step done by typing or dragging.
	settles bool
	// arrive puts things as the step needs them, once, on getting there.
	arrive func(*Editor, *tourRecord)
	// fill is Skip step: what the steps after this one build on.
	fill func(*Editor, *tourRecord)
	// tab is the Inspector tab the step is on, opened on arriving.
	tab string
	// selects selects the control the steps work on, on arriving.
	selects bool
	// ack is a step with nothing to wait for, which the card's button ends.
	ack                             bool
	ackLabel, alsoLabel, otherLabel string
	ackDo, alsoDo, otherDo          func(*Editor)
}

// tourAim is what a step wants shown at this moment.
type tourAim struct {
	ids         []string       // widgets to point at, the first one first
	rects       []fluidui.Rect // places to point at that are not widgets
	panel       string
	say         string // in place of the step's text
	keepSnippet bool
	step        string // names this part, so that the spotlight moves when it changes
	note        string
	busy        bool
	problem     bool
	ringOnly    bool   // over a dialog, whose scrim is already dimming
	primary     string // a button for what it would take to go on
	press       func(*Editor)
	also        string // in place of Skip step, once there is nothing left to skip
	alsoPress   func(*Editor)
}

// tourStepTable is every step a tutorial can have, set in init because its steps read
// the editor, which reads this. A tutorial lists the ones it takes, by ID.
var tourStepTable []tourStep

// enterKey is what the key that ends a field is called here.
var enterKey = map[bool]string{true: "Return", false: "Enter"}[runtime.GOOS == "darwin"]

func init() {
	tourStepTable = []tourStep{
		{id: "project", title: "Making your practice project", done: func(e *Editor, _ *tourRecord) bool { return e.tour.inProject() }},
		{id: tourFirstStep, title: "Add a button", text: "Drag Button from the Library onto the page.",
			speak: "Or move to Button in the Library and press " + enterKey + ".",
			stage: stageDesign, panel: "library", arrive: tourShowLibrary, aim: aimButton, done: tourHasButton, fill: fillButton},
		{id: "label", title: "Say what it does", text: "Type what the button says in Label.",
			stage: stageDesign, panel: "inspector", tab: "Properties", selects: true, aim: aimLabel, done: tourLabelChanged, settles: true, fill: fillLabel},
		{id: "size", title: "Make it wider", text: "Type 240 in Width and press " + enterKey + ".",
			stage: stageDesign, panel: "inspector", tab: "Style", selects: true, aim: aimSize, done: tourSized, settles: true, fill: fillSize},
		{id: "run", title: "Run it", text: "Press Run to open your app in a window of its own.",
			stage: "", aim: aimRun, done: tourAppTried},
		{id: "wire", title: "Wire the button", text: "Click the pin beside your button.",
			speak: "Or, in the Inspector, open Click under Events and choose New…",
			stage: stageDesign, selects: true, aim: aimWire, done: tourWired, fill: fillWire},
		{id: "code", title: "Write what it does", text: "Add this line above return nil, then press Save.",
			snippet: tourGoLine, stage: stageCode, panel: codePanelID, arrive: arriveCode, aim: aimCode, done: tourCodeSaved, fill: fillCode},
		{id: "enter", title: "Give it an entrance", text: "Choose an entrance under Enter.",
			stage: stageDesign, panel: "inspector", tab: "Motion", selects: true, aim: aimEnter, done: tourHasEntrance, settles: true, fill: fillEntrance},
		{id: "play", title: "Play it", text: "Press Play to watch it on the canvas.",
			stage: stageDesign, panel: "inspector", tab: "Motion", selects: true, aim: aimPlay, done: tourPlayed},
		{id: "component", title: "Make a component", text: "Press New component.",
			aim: aimComponent, done: tourHasComponent, arrive: func(e *Editor, _ *tourRecord) { e.ShowStage(stageDesign) }}, // a component has a canvas of its own, so no one stage
		{id: "place", title: "Use it", text: "Drag your component from the Library onto the page.",
			stage: stageDesign, panel: "library", aim: aimPlace, done: tourPlaced, fill: fillPlace},
		{id: "timeline", title: "See what happened", text: "The Timeline records what your running app does.",
			stage: stageTest, panel: timelinePanel, arrive: arriveTimeline, aim: aimTimeline, done: tourTimelineOnly},
		{id: "name", title: "Name your app", text: "Type the name people will see in Product name and press " + enterKey + ".",
			stage: stageDeploy, panel: deployPanelID, aim: aimName, done: func(e *Editor, _ *tourRecord) bool { return e.tour.marked("named") }},
		{id: "package", title: "Package it", text: "Press Package to make something you can hand to someone.",
			stage: stageDeploy, panel: pipelinePanel, aim: aimPackage, done: tourPackaged},
		{id: tourFinish, title: "Done", aim: aimFinish, ack: true, ackLabel: "Done", ackDo: func(e *Editor) { e.tour.finish() }},
	}
}

// tutorial is one short tutorial: a few steps, in a practice project made for them, so
// that each can be taken on its own and in any order.
type tutorial struct {
	id, title string
	summary   string // what it covers, for the list it is chosen from
	minutes   int
	template  string   // what wails3 init makes its project from
	node      string   // the control its steps work on, which the template has; "" when a step adds it
	steps     []string // its steps, in order
	made      string   // what they have done, said at the end
}

// tutorials are in the order the Start screen lists them, which is the order of the
// stages: design, then Go, then testing and shipping.
var tutorials = []tutorial{
	{id: "first-screen", title: "Your first screen", minutes: 3, template: "tutorial-first-screen",
		summary: "Add a button, say what it does, make it wider and run your app.",
		steps:   []string{"button", "label", "size", "run"}, made: "You laid out a screen and ran it as an app of its own."},
	{id: "connect", title: "Connect to Go", minutes: 4, template: "tutorial-connect", node: "greet",
		summary: "Wire a button to Go, write one line of it, and try it in your app.",
		steps:   []string{"wire", "code", "run"}, made: "Your button runs Go that you wrote."},
	{id: "timeline", title: "See what your app did", minutes: 3, template: "tutorial-timeline", node: "count",
		summary: "Run your app, press a button in it, and find that press on the Timeline.",
		steps:   []string{"run", "timeline"}, made: "You can see what your app did, and what happened to one control."},
	{id: "motion", title: "Bring it to life", minutes: 2, template: "tutorial-motion", node: "start",
		summary: "Give a button an entrance, and play it on the canvas. No build needed.",
		steps:   []string{"enter", "play"}, made: "Your button comes into view with motion."},
	{id: "components", title: "Make a component", minutes: 3, template: "tutorial-components",
		summary: "Make a control of your own, keep it in the Library and use it on the page.",
		steps:   []string{"component", "place"}, made: "Your component is in the Library, ready to use on any page."},
	{id: "ship", title: "Ship it", minutes: 3, template: "tutorial-ship",
		summary: "Name your app and package it for someone else.",
		steps:   []string{"name", "package"}, made: "Your app is packaged, ready to hand to someone."},
}

func tutorialByID(id string) (tutorial, bool) {
	for _, u := range tutorials {
		if u.id == id {
			return u, true
		}
	}
	return tutorial{}, false
}

// tutorialWith is the first tutorial that has a step, for automation that names one.
func tutorialWith(step string) (tutorial, bool) {
	for _, u := range tutorials {
		if slices.Contains(u.steps, step) {
			return u, true
		}
	}
	return tutorial{}, false
}

func stepByID(id string) tourStep {
	for _, s := range tourStepTable {
		if s.id == id {
			return s
		}
	}
	panic("no tutorial step " + id)
}

// stepList is a tutorial's steps: making its project, its own, and the end.
func (u tutorial) stepList() []tourStep {
	list := []tourStep{stepByID("project")}
	for _, id := range u.steps {
		list = append(list, stepByID(id))
	}
	end := stepByID(tourFinish)
	end.title, end.text = u.title+": done", u.made+" The project is yours to keep."
	if next, ok := u.next(); ok {
		end.ackLabel, end.ackDo = "Next: "+next.title, func(e *Editor) { e.tour.finish(); e.StartTutorial(next.id) }
	}
	end.alsoLabel, end.alsoDo = "All tutorials", func(e *Editor) { e.tour.finish(); e.GoToStart(false) }
	if slices.Contains(u.steps, "package") {
		// What was made is the point: the folder it is in, to hand over.
		end.otherLabel, end.otherDo = "Show in folder", func(e *Editor) {
			if e.OnOpenBuilt != nil && e.console.banner.path != "" {
				e.OnOpenBuilt(e.console.banner.path)
			}
		}
	}
	return append(list, end)
}

// next is the tutorial after this one.
func (u tutorial) next() (tutorial, bool) {
	at := slices.IndexFunc(tutorials, func(o tutorial) bool { return o.id == u.id })
	if at < 0 || at+1 >= len(tutorials) {
		return tutorial{}, false
	}
	return tutorials[at+1], true
}

// aimFinish does not claim what was skipped.
func aimFinish(e *Editor, r *tourRecord) tourAim {
	if len(r.Skipped) > 0 {
		return tourAim{say: "That is the end of " + e.tour.current().title + ". The steps you skipped are still there to try: start it again from Tutorials."}
	}
	return tourAim{}
}

func tourShowLibrary(e *Editor, _ *tourRecord) {
	if e.libraryTab == "Layers" {
		e.showLibraryTab("Components")
		if e.widgets["editor:tab:Components"] != nil {
			e.widgets["editor:tab:Components"].Checked, e.widgets["editor:tab:Layers"].Checked = true, false
		}
	}
	e.filter, e.paletteFolded = "", nil
	if search := e.widgets["editor:search"]; search != nil {
		search.Text = ""
	}
	e.libraryDirty = true
}

// tourNode is the button the tour is about, or nil if it has gone.
func tourNode(e *Editor, r *tourRecord) *viewdoc.Node {
	if r.Node == "" {
		return nil
	}
	return e.design().Node(r.Node)
}

func tourHasButton(e *Editor, r *tourRecord) bool {
	if tourNode(e, r) != nil {
		return true
	}
	r.Node = ""
	e.design().CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		if r.Node == "" && n.Type == "button" && !containsID(r.Baseline, n.ID) {
			r.Node, r.Label = n.ID, fmt.Sprint(n.Props["label"])
		}
		return r.Node == ""
	})
	return r.Node != ""
}

func containsID(ids []string, id string) bool {
	for _, other := range ids {
		if other == id {
			return true
		}
	}
	return false
}

func aimButton(e *Editor, _ *tourRecord) tourAim {
	return tourAim{ids: []string{"palette:button", e.canvasRoot}, panel: "library"}
}

func fillButton(e *Editor, r *tourRecord) {
	if tourHasButton(e, r) {
		return
	}
	e.selectNode(e.design().CurrentWindow().Root.ID)
	e.insert("button")
	tourHasButton(e, r)
}

// tourSelect is the first part of a step that works on the button: having it selected.
func tourSelect(e *Editor, r *tourRecord) (tourAim, bool) {
	node := tourNode(e, r)
	if node == nil {
		return tourAim{say: "Your button has gone. Undo brings it back, or go back a step and add another.", step: "gone",
			primary: "Add one for me", press: func(e *Editor) { fillButton(e, r) }}, false
	}
	if e.Document.Selected != r.Node {
		return tourAim{ids: []string{viewdoc.WidgetID(r.Node)}, say: "Click your button on the page to select it.", step: "select", panel: "canvas"}, false
	}
	return tourAim{}, true
}

func tourLabelChanged(e *Editor, r *tourRecord) bool {
	node := tourNode(e, r)
	return node != nil && fmt.Sprint(node.Props["label"]) != r.Label && fmt.Sprint(node.Props["label"]) != ""
}

func aimLabel(e *Editor, r *tourRecord) tourAim {
	if aim, ready := tourSelect(e, r); !ready {
		return aim
	}
	if e.inspectorTab != "Properties" && e.inspectorTab != "" {
		return tourAim{ids: []string{"inspector:tab:Properties"}, say: "Open Properties in the Inspector.", step: "tab"}
	}
	return tourAim{ids: []string{"property:label"}}
}

func fillLabel(e *Editor, r *tourRecord) {
	if tourNode(e, r) != nil {
		e.report(e.Document.Update(r.Node, "Set label", func(n *viewdoc.Node) { n.Props["label"] = "Press me" }))
	}
}

// tourSized is a width the button can be seen at: 0 is not wider.
func tourSized(e *Editor, r *tourRecord) bool {
	node := tourNode(e, r)
	if node == nil || node.Style["width"] == "" {
		return false
	}
	width := strings.TrimSpace(node.Style["width"])
	number := strings.TrimRightFunc(width, func(r rune) bool { return r < '0' || r > '9' && r != '.' })
	value, err := strconv.ParseFloat(number, 64)
	return err != nil || value > 0 // a keyword such as auto is someone's choice
}

func aimSize(e *Editor, r *tourRecord) tourAim {
	if aim, ready := tourSelect(e, r); !ready {
		return aim
	}
	if e.inspectorTab != "Style" {
		return tourAim{ids: []string{"inspector:tab:Style"}, say: "Open the Style tab in the Inspector.", step: "tab"}
	}
	return tourAim{ids: []string{"style:width"}}
}

// tourRunFailed is why the last Run ended without the app, or "".
func tourRunFailed(e *Editor) string {
	c := &e.console
	if c.job != nil || c.kind != RunJob || c.headline == consoleIdle || c.headline == "Stopped" {
		return ""
	}
	return c.headline
}

func tourAppUp(e *Editor, _ *tourRecord) bool {
	return e.AppRunning() && !e.console.compiling
}

// tourAppTried is the app up and looked at: a press of one of its buttons, or Next.
func tourAppTried(e *Editor, r *tourRecord) bool {
	if !tourAppUp(e, r) {
		return false
	}
	if e.tour.marked("app-tried") {
		return true
	}
	if e.timeline.lastClick("") > 0 {
		e.tour.mark("app-tried")
		return true
	}
	return false
}

// tourShowApp is the card's way to the app, which can be behind this window or another.
func tourShowApp(aim tourAim) tourAim {
	aim.also, aim.alsoPress = "Show app", func(e *Editor) { e.showApp() }
	return aim
}

func aimRun(e *Editor, r *tourRecord) tourAim {
	if tourAppUp(e, r) {
		if !e.tour.marked("app-shown") {
			e.tour.mark("app-shown")
			e.showApp() // it opened behind Constructor, where nobody would see it
		}
		return tourShowApp(tourAim{say: tourTryText(e, r),
			step: "try", primary: "Next", press: func(e *Editor) { e.tour.mark("app-tried") }})
	}
	if e.AppRunning() {
		return tourAim{say: "Your app is building, and opens in a window of its own when it is ready.", note: "Compiling. The first run builds the whole toolkit, which can take a few minutes, so nothing is wrong. Skip step goes on without waiting, and this carries on.",
			busy: true, step: "compiling"}
	}
	if problem := tourRunFailed(e); problem != "" {
		return tourAim{ids: []string{"editor:run-app"}, step: "failed", problem: true,
			note:    problem + ". The Console has the detail, and wails3 doctor checks for what is missing, such as Go or a C compiler. You can skip this: only the Timeline needs a running app.",
			primary: "Open the Console", press: func(e *Editor) { e.ShowStage(stageTest) }}
	}
	return tourAim{ids: []string{"editor:run-app"}}
}

// tourTryText is what to do in the app: press the button, if it does something.
func tourTryText(e *Editor, r *tourRecord) string {
	if node := tourNode(e, r); node != nil {
		if events, _ := node.Events(); events["click"] != "" {
			return fmt.Sprintf("Your app is open in a window of its own. Press %s in it, then come back to this window.", fmt.Sprint(node.Props["label"]))
		}
	}
	return "Your app is open in a window of its own, with your button in it. Have a look, then come back to this window."
}

// tourStageAim points at a stage's tab, for a step that can start from more than one.
func tourStageAim(s stage, say string) tourAim {
	return tourAim{ids: []string{stageID(s)}, say: say, step: "stage", primary: "Take me there", press: func(e *Editor) { e.ShowStage(s) }}
}

func tourWired(e *Editor, r *tourRecord) bool {
	node := tourNode(e, r)
	if node == nil {
		return false
	}
	events, _ := node.Events()
	return events["click"] != ""
}

func aimWire(e *Editor, r *tourRecord) tourAim {
	if tourNode(e, r) == nil {
		aim, _ := tourSelect(e, r)
		return aim
	}
	if !e.wiringOn() {
		return tourAim{ids: []string{wiringToggle}, say: "Turn on Connections, which shows how the design is wired to Go.", step: "connections"}
	}
	if q := e.code.quick; q != nil {
		aim := tourAim{ids: []string{quickPopover}, say: "Choose New…, or press Return. It writes the Go for you.", step: "action", panel: "canvas"}
		// A button named as a method that is there already is offered that method, and
		// nothing is written.
		if name := q.proposed(); name != "" {
			if fits, _ := e.nameState(q, name); fits {
				aim.say, aim.step = "Your Go already has a method called "+name+", so the list offers that. Press Return to use it, or type another name for a new one.", "existing"
			}
		}
		return aim
	}
	aim := tourAim{ids: []string{viewdoc.WidgetID(r.Node)}, panel: "canvas", step: "pins"}
	if tray := e.shownTray(); tray != nil {
		aim.rects = []fluidui.Rect{tray.card}
	}
	return aim
}

// tourWiredToOld reports whether the button runs a method the project came with, which
// the wire did not write.
func tourWiredToOld(e *Editor, r *tourRecord) bool {
	node := tourNode(e, r)
	if node == nil {
		return false
	}
	events, _ := node.Events()
	return events["click"] != "" && containsID(r.Actions, events["click"])
}

func fillWire(e *Editor, r *tourRecord) {
	if tourNode(e, r) == nil {
		return
	}
	// What New… does: a method of its own, written, as the wire would have asked for.
	// A tutorial's project has none to choose, so picking one is not doing it for them.
	q := &quickBind{view: e.Path, nodeID: r.Node, event: true, target: "click", title: "On click"}
	q.suggested = e.suggestedName(q)
	if e.quickCreate(q, "") {
		if e.code.written != "" {
			e.Status, e.code.written = e.code.written, ""
		}
	} else if actions := e.actionsFor(r.Node); len(actions) > 0 {
		// Go could not be written here: one it has will do.
		e.report(e.Document.SetEvent(r.Node, "click", actions[0]))
	}
	e.inspectorDirty = true
}

// arriveCode shows the method in the Code panel, at its line. This stays in Constructor:
// goToDefinition would hand the file to the system's editor.
func arriveCode(e *Editor, r *tourRecord) {
	node := tourNode(e, r)
	if node == nil || !e.goCode() {
		return
	}
	events, _ := node.Events()
	if events["click"] == "" {
		return
	}
	location, err := e.Code.Where(e.Path, events["click"])
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.openFile(e.modelName(), location.Line)
	// The card says above return nil. A method the project came with has lines of its
	// own, and the new one has to come after them to be the one that is seen.
	if w := e.widgets[codeSource]; w != nil && e.code.panel != nil {
		if at, ok := returnPosition(w.Text, location.Line); ok {
			e.report(e.UI.SetSelection(codeSource, at, at))
		}
	}
}

// returnPosition is the rune position of the last return nil of the function that
// starts at line, where a line typed is the last thing it does.
func returnPosition(source string, line int) (int, bool) {
	start := lineOffset(source, line)
	end := strings.Index(source[start:], "\n}")
	if end < 0 {
		return 0, false
	}
	at := strings.LastIndex(source[start:start+end], "return nil")
	if at < 0 {
		return 0, false
	}
	return utf8.RuneCountInString(source[:start+at]), true
}

// tourReload is how the rebuild after the Code step's Save is going.
type tourReload int

const (
	reloadUnsaved tourReload = iota // nothing saved yet
	reloadWaiting                   // saved, and the rebuild has not been seen to start
	reloadBuilding
	reloadFailed
	reloadDone
)

// tourReloadNow reads the rebuild from the Console. Only a compile that began after the
// Save counts for or against it: the error still showing from the save before is not
// this save's, and a Save watched on an earlier visit to the step is over.
func (e *Editor) tourReloadNow() tourReload {
	t, c := &e.tour, &e.console
	if !e.tour.marked("code-saved") {
		return reloadUnsaved
	}
	problem := e.compileProblemShown()
	if t.savedAt.IsZero() || !e.AppRunning() {
		if problem {
			return reloadFailed
		}
		return reloadDone
	}
	started := c.builds > t.buildsAt
	switch {
	case started && problem && c.problemBuild > t.buildsAt:
		return reloadFailed
	case started && c.compiling:
		return reloadBuilding
	case started && problem:
		return reloadFailed
	case started:
		return reloadDone
	case e.tour.now().Sub(t.savedAt) < tourReloadWait:
		return reloadWaiting
	case problem:
		return reloadFailed // nothing rebuilt, and the problem from before stands
	}
	return reloadDone // nothing rebuilt it, which a change the app does not need can do
}

// tourCodeSaved is the change saved and in the app, and, if the app is running, tried
// there: the button pressed after the rebuild, or Next.
func tourCodeSaved(e *Editor, r *tourRecord) bool {
	if e.tourReloadNow() != reloadDone {
		return false
	}
	if !e.AppRunning() || e.tour.marked("code-tried") {
		return true
	}
	if r.Node != "" && e.timeline.lastClick(r.Node) > e.tour.clickAt {
		e.tour.mark("code-tried")
		return true
	}
	return false
}

func aimCode(e *Editor, r *tourRecord) tourAim {
	reload := e.tourReloadNow()
	switch {
	case reload == reloadFailed || reload == reloadUnsaved && e.compileProblemShown():
		return tourAim{ids: []string{"problems:row:0"}, panel: problemsPanel, step: "problem", problem: true, keepSnippet: true,
			say:  "That does not compile yet. The line it stopped at is under Problems: fix it there, and save again.",
			note: e.console.banner.text}
	case reload == reloadWaiting || reload == reloadBuilding:
		aim := tourAim{say: "Your app is rebuilding, and will come back by itself with your change in it.", busy: true, note: "Rebuilding", step: "reload"}
		if e.tour.now().Sub(e.tour.savedAt) >= tourSlowBuild {
			// A build that fails without naming a line says so only in the Console.
			aim.note, aim.step = "This is taking a while. The Console shows what the build is doing.", "slow"
			aim.primary, aim.press = "Open the Console", func(e *Editor) { e.ShowStage(stageTest) }
		}
		return aim
	case e.code.dirty():
		return tourAim{ids: []string{"editor:save"}, say: "Press Save. With the app running, saving rebuilds it and reloads it.", step: "save"}
	case reload == reloadDone && e.AppRunning():
		return tourShowApp(tourAim{say: "Your app has rebuilt with your change, and stays behind this window. Bring it forward with Show app, and press your button: it says It works.",
			note: "Rebuilt and reloaded", step: "reloaded", primary: "Next", press: func(e *Editor) { e.tour.mark("code-tried") }})
	}
	aim := tourAim{ids: []string{codeSource}, keepSnippet: true}
	if tourWiredToOld(e, r) {
		aim.say = "Your button runs this method, which the project came with. Put this line inside it, above return nil, then press Save."
	}
	aim.primary, aim.press = "Insert it for me", func(e *Editor) { insertGoLine(e) }
	return aim
}

func tourHasEntrance(e *Editor, r *tourRecord) bool {
	node := tourNode(e, r)
	if node == nil {
		return false
	}
	motion, err := node.Motion()
	return err == nil && motion != nil && motion.Enter.Preset != ""
}

func aimEnter(e *Editor, r *tourRecord) tourAim {
	if aim, ready := tourSelect(e, r); !ready {
		return aim
	}
	if e.inspectorTab != "Motion" {
		return tourAim{ids: []string{"inspector:tab:Motion"}, say: "Open the Motion tab in the Inspector.", step: "tab"}
	}
	return tourAim{ids: []string{"inspector:motion:enter"}}
}

func fillEntrance(e *Editor, r *tourRecord) {
	if tourNode(e, r) != nil {
		e.setMotion(r.Node, "Set motion", func(m *viewdoc.NodeMotion) { choosePhase(&m.Enter, "fadeInUp") })
	}
}

// tourPlayed is Play pressed and finished: the step moved on as it began, and took the
// spotlight off the button being watched.
func tourPlayed(e *Editor, _ *tourRecord) bool { return e.tour.marked("played") && e.motionPlay == nil }

func aimPlay(e *Editor, r *tourRecord) tourAim {
	if e.motionPlay != nil && tourNode(e, r) != nil {
		return tourAim{ids: []string{viewdoc.WidgetID(r.Node)}, say: "Watch your button come in. When it has, the tutorial goes on.", step: "playing", panel: "canvas"}
	}
	if aim, ready := tourSelect(e, r); !ready {
		return aim
	}
	if e.inspectorTab != "Motion" {
		return tourAim{ids: []string{"inspector:tab:Motion"}, say: "Open the Motion tab in the Inspector.", step: "tab"}
	}
	return tourAim{ids: []string{"inspector:motion:replay"}}
}

func tourHasComponent(e *Editor, _ *tourRecord) bool {
	if c := e.component; c != nil {
		return c.disk != nil
	}
	return len(viewdoc.CurrentProjectComponents()) > 0
}

func aimComponent(e *Editor, _ *tourRecord) tourAim {
	switch {
	case e.wizard.open && e.wizard.step == stepHow:
		return tourAim{ids: []string{wizardNext}, say: "Start blank is fine for now. Press Next.", step: "how", ringOnly: true}
	case e.wizard.open:
		return tourAim{ids: []string{wizardNext}, say: "It has a name to start with, and you can change it. Press Create.", step: "details", ringOnly: true}
	case e.component != nil:
		return tourAim{ids: []string{componentSave}, say: "This is its own small canvas. Press the Save in this panel to put it in the Library.", step: "save"}
	case e.stage != stageDesign:
		return tourStageAim(stageDesign, "This step is in Design.")
	}
	tourShowLibraryOnce(e)
	return tourAim{ids: []string{paletteNewComponent}, panel: "library", step: "new"}
}

// tourShowLibraryOnce puts the Library on its components without touching a search
// someone is typing, as the step's target is only there.
func tourShowLibraryOnce(e *Editor) {
	if e.libraryTab == "Layers" {
		tourShowLibrary(e, nil)
	}
}

func arriveTimeline(e *Editor, _ *tourRecord) {
	e.reportBuild(e.Workspace.Activate(timelinePanel))
}

// tourTimelineOnly is the Timeline showing only the tour's button.
func tourTimelineOnly(e *Editor, r *tourRecord) bool {
	return r.Node != "" && e.timeline.filter == strings.ToLower(r.Node)
}

func aimTimeline(e *Editor, r *tourRecord) tourAim {
	t := &e.timeline
	empty := t.log == nil || t.log.Len() == 0
	item := e.timeline.selectedRecord()
	mark := e.timeline.lastClick(r.Node)
	switch {
	case empty && !e.AppRunning() || mark == 0 && !e.AppRunning():
		return tourAim{ids: []string{"editor:run-app"}, say: "It needs your app running, with your button pressed in it. Press Run, or skip this step.", step: "run"}
	case mark == 0:
		return tourAim{ids: []string{timelineLanes}, say: "Press your button in your app, and what it does appears here. Show app brings the app forward.", step: "wait",
			note: "Waiting for a press of your button", busy: true, primary: "Show app", press: func(e *Editor) { e.showApp() }}
	case item == nil || item.Node != r.Node:
		aim := tourAim{ids: []string{timelineLanes}, say: "Each mark is something that happened. Click the lit one: your button made it.", step: "pick"}
		if item != nil && item.Node != "" {
			aim.say, aim.step = "That one was made by "+item.Node+", not your button. Click the lit one: your button made it.", "other"
		}
		if place, ok := e.timeline.mark(mark); ok && t.log == t.live {
			aim.rects = []fluidui.Rect{place}
		}
		return aim
	}
	return tourAim{ids: []string{"editor:timeline-only-control"}, say: "Press Only this control, to see everything that happened to it and nothing else.", step: "only"}
}

func aimName(e *Editor, _ *tourRecord) tourAim {
	return tourAim{ids: []string{"settings:productName"}}
}

func tourPackaged(e *Editor, _ *tourRecord) bool {
	c := &e.console
	return c.job == nil && c.kind == PackageJob && c.headline == "Packaged"
}

func aimPackage(e *Editor, _ *tourRecord) tourAim {
	c := &e.console
	switch {
	case c.job != nil && c.kind == PackageJob:
		return tourAim{ids: []string{pipelineGraph}, say: "Each box is a step of the build, and lights up as it runs. Packaging can take a minute or two.", busy: true, note: strings.TrimSuffix(c.headline, "…"), step: "packaging"}
	case c.banner.kind == offerBanner:
		return tourAim{ids: []string{"editor:console-action"}, panel: consolePanel, say: "Your app is still running, and one command runs at a time. Stop it, and packaging starts by itself.", step: "stop"}
	case c.job == nil && c.kind == PackageJob && strings.HasPrefix(c.headline, "Package failed"):
		return tourAim{ids: []string{deployPackage}, panel: deployPanelID, step: "failed", problem: true,
			note:    c.headline + ". The Console has the detail. Some formats need tools this computer may not have, and you can skip this.",
			primary: "Try again", press: func(e *Editor) { e.pressButton(deployPackage) }}
	}
	return tourAim{ids: []string{deployPackage}, panel: deployPanelID}
}

// fillSize is Do it for me on the Width step.
func fillSize(e *Editor, r *tourRecord) {
	if tourNode(e, r) != nil {
		e.report(e.Document.Update(r.Node, "Set width", func(n *viewdoc.Node) {
			if n.Style == nil {
				n.Style = map[string]string{}
			}
			n.Style["width"] = "240px"
		}))
	}
}

// insertGoLine puts the line the Code step asks for above the method's return nil.
func insertGoLine(e *Editor) bool {
	w := e.widgets[codeSource]
	if w == nil || e.code.panel == nil || strings.Contains(w.Text, tourGoLine) {
		return false
	}
	at, ok := returnPosition(w.Text, 1)
	if !ok {
		return false
	}
	e.report(e.UI.ReplaceText(codeSource, at, at, tourGoLine+"\n\t"))
	return true
}

// fillCode is Do it for me on the Code step: the line, saved.
func fillCode(e *Editor, r *tourRecord) {
	arriveCode(e, r)
	if insertGoLine(e) || e.code.dirty() {
		e.saveCode()
	}
}

// tourComponentType is the project's component to place: the one just made, or the first.
func tourComponentType(e *Editor) string {
	if c := e.component; c != nil && c.disk != nil {
		return c.name
	}
	names := make([]string, 0, len(viewdoc.CurrentProjectComponents()))
	for name := range viewdoc.CurrentProjectComponents() {
		names = append(names, name)
	}
	slices.Sort(names)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

// tourPlaced is a component of the project's on the page, which it did not have before.
func tourPlaced(e *Editor, r *tourRecord) bool {
	components := viewdoc.CurrentProjectComponents()
	found := false
	e.design().CurrentWindow().Root.Walk(func(n *viewdoc.Node) bool {
		if _, ok := components[n.Type]; ok && !containsID(r.Baseline, n.ID) {
			found = true
		}
		return !found
	})
	return found
}

func aimPlace(e *Editor, _ *tourRecord) tourAim {
	name := tourComponentType(e)
	if name == "" {
		return tourAim{say: "Your component is not in the Library yet. Go back a step and save it.", step: "none"}
	}
	tourShowLibraryOnce(e)
	return tourAim{ids: []string{"palette:" + name, e.canvasRoot}, panel: "library"}
}

func fillPlace(e *Editor, _ *tourRecord) {
	if name := tourComponentType(e); name != "" {
		e.selectNode(e.design().CurrentWindow().Root.ID)
		e.insert(name)
	}
}
