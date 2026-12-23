package constructor

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/skinkit"
	"github.com/wailsapp/wails/v3/internal/fluidui/syntax"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const maxIssues = 100

const (
	closeDialog     = "editor:close-dialog"
	consolePanel    = "console"
	consoleHistory  = 5000
	consoleMaxLine  = 2000 // runes; a longer line is the application's data, not a message
	consoleMaxNoise = 500  // lines kept for Show hidden
	// consolePoll is how often output is collected while a command runs.
	consolePoll = 100 * time.Millisecond

	consoleInset      = 8.
	consoleRowHeight  = 26.
	consoleButton     = 64.
	consoleBannerSize = 12.
	consoleBannerLine = consoleBannerSize * paragraphLeading
	// consoleBannerText is the least width worth wrapping into. Narrower than that the
	// buttons go on a row of their own, and the sentence has the banner to itself.
	consoleBannerText = 200.
	consoleBannerRows = 4 // lines shown before the rest goes to the tooltip
)

// JobKind is what a project command is for.
type JobKind string

const (
	RunJob     JobKind = "run"
	BuildJob   JobKind = "build"
	PackageJob JobKind = "package"
)

// Job is a command as the Console follows it. The host starts it, because this
// package reaches application binaries and must hold no process code.
type Job interface {
	// Drain returns the lines received since the last call, and how many were lost.
	Drain() (lines []string, dropped int)
	// Running reports whether the command is still going. Once false, Drain holds
	// everything that is left.
	Running() bool
	// Err returns how the command ended.
	Err() error
}

// startRetries is how many times a run starts again by itself.
const startRetries = 3

type bannerKind int

const (
	noBanner bannerKind = iota
	compileBanner
	softwareBanner
	resultBanner
	offerBanner
)

// consoleBanner is the one thing the Console asks the user to look at.
type consoleBanner struct {
	kind   bannerKind
	text   string
	action string
	file   string // compileBanner: as the compiler named it
	line   int
	path   string // resultBanner: what was made
	phone  bool   // resultBanner: nothing on this computer opens it
}

// console is the panel's state. Output arrives through Tick, on the UI goroutine.
type console struct {
	// e is the editor whose console this is, which its methods reach through it.
	e        *Editor
	view     *fluidui.TextView
	lines    []string
	unshown  bool // lines has changed since the view was given it
	tail     bool // the view is to be scrolled to its end
	pinned   bool // the view was at its end when last looked at, at pinnedY
	pinnedY  float64
	headline string
	banner   consoleBanner
	issues   []compileIssue // every compile error of the attempt, for the Problems panel
	offer    func()         // offerBanner's action
	// bannerTextWidth is the width the banner's sentence wraps to.
	bannerTextWidth float64
	// ended is when the last command finished. Run takes the place Stop had, so a click
	// aimed at Stop just as it went must not start the app again.
	ended time.Time
	// rechecking says a compile is under way that may take a compile error down.
	rechecking bool
	recheckFor string // the headline to go back to if it does not

	job          Job
	kind         JobKind
	started      time.Time
	stopping     bool
	restart      bool   // run again once the job has stopped
	notStarted   string // the program a run could not start, and why
	notStartedBy string
	startRetries int    // goes at it in a row
	then         func() // what to start instead once the job has stopped
	compiling    bool   // the output is the toolchain's rather than the application's
	// builds counts the compiles begun, and problemBuild is the one the compile banner
	// came from, so a rebuild after a save can be told from the build before it.
	builds, problemBuild int
	failures             int // compile errors in this attempt
	firstFailure         string
	groupTitle           string // a held "# package" line, shown only above an error
	result               string // what the command says it made
	made                 []madeFile
	madeShown            string   // what the list of those last showed
	reported             string   // its own line saying so, which later steps do not replace
	problem              []string // what ConsoleProblem printed, which goes with the problem
	noise                []string // what toolkits said that means nothing to the person
	heldBlanks           int      // blank lines not yet shown: toolkits put them round their noise
	afterNoise           bool     // the blank line after a noisy one is its own
}

var (
	consoleEscape  = regexp.MustCompile("\x1b\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|\x1b\\[[0-9;?]*[ -/]*[@-~]")
	compileProblem = regexp.MustCompile(`((?:[A-Za-z]:[\\/])?[^\s:]+\.go):(\d+)(?::(\d+))?: (.+)$`)
	buildOutput    = regexp.MustCompile(`\s-o\s+"?([^"\s]+)"?`)
	// packagedOutput is not anchored: a progress bar can leave no end of line for it.
	packagedOutput = regexp.MustCompile(`Packaged (?:.* in )?(\S+)$`)
	// appNotStarted is a run that reached its program and could not start it, which is
	// not the program failing. The reason is in the system's language.
	appNotStarted = regexp.MustCompile(`fork/exec (.+): ([^:]+)$`)
	// consoleNoise is what GTK and GLib print about the system's theme and settings.
	// CRITICAL is left out: it can be the only word about a real failure.
	consoleNoise = regexp.MustCompile(`^(?:\(\S+:\d+\): )?(?:Gtk|Gdk|GdkPixbuf|GLib|GLib-GObject|GLib-GIO|GIO|Pango|dconf)-(?:WARNING|Message|INFO|DEBUG)\b`)
)

func (e *Editor) mountConsole() error {
	host := e.Workspace.ContentID(consolePanel)
	if err := e.add(&fluidui.Widget{ID: "editor:console-state", Parent: host, Kind: fluidui.TextKind, Size: 12, Flex: absolute(0, 0, 4, 4)}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text string
		action   func()
	}{
		{"clear", "Clear", e.console.clearAll},
		{"copy", "Copy", e.copyConsole},
		{"noise", "", e.console.showNoise},
	} {
		action := button.action
		if err := e.add(&fluidui.Widget{ID: "editor:console-" + button.id, Parent: host, Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Flex: absolute(0, 0, 4, 4), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				action()
			}
		}}); err != nil {
			return err
		}
	}
	if err := e.mountConsoleEmpty(host); err != nil {
		return err
	}
	activate := func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.bannerAction()
		}
	}
	if err := e.add(&fluidui.Widget{ID: "editor:console-banner", Parent: host, Kind: fluidui.ButtonKind, Hidden: true, Flex: absolute(0, 0, 4, 4), OnEvent: activate, PaintControl: e.paintBanner}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:console-action", Parent: host, Kind: fluidui.ButtonKind, Variant: fluidui.Outline, Hidden: true, Flex: absolute(0, 0, 4, 4), OnEvent: activate}); err != nil {
		return err
	}
	open := func(ev fluidui.Event) {
		if ev.Type == fluidui.Click && e.OnOpenBuilt != nil {
			e.Status = "Opening what was built"
			e.OnOpenBuilt(e.console.banner.path)
		}
	}
	if err := e.add(&fluidui.Widget{ID: "editor:console-open", Parent: host, Kind: fluidui.ButtonKind, Text: openBuiltAction, Variant: fluidui.Outline, Hidden: true, Flex: absolute(0, 0, 4, 4), OnEvent: open}); err != nil {
		return err
	}
	view, err := e.UI.AddTextView(fluidui.TextViewOptions{ID: "editor:console-output", Parent: host, Language: syntax.Plain, Flex: absolute(0, 0, 4, 4)})
	if err != nil {
		return err
	}
	e.console.view = view
	e.widgets[view.Root().ID] = view.Root()
	firm(view.Root())
	e.console.headline = consoleIdle
	if err := e.mountMade(host); err != nil {
		return err
	}
	if err := e.mountCloseDialog(); err != nil {
		return err
	}
	return nil
}

// mountCloseDialog asks before a close stops a command, when nothing else would.
func (e *Editor) mountCloseDialog() error {
	if err := e.add(&fluidui.Widget{ID: closeDialog, Kind: fluidui.AlertDialogKind, Text: "Close Constructor?", AlertDialog: &fluidui.AlertDialogOptions{FooterID: "editor:close-footer", CancelID: "editor:close-cancel"}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: "editor:close-footer", Parent: closeDialog, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 420, H: 38}, Flex: &fluidui.FlexStyle{Direction: fluidui.Row, Gap: 8}}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text string
		action   func()
	}{
		{"editor:close-stop", "Stop and close", func() { e.closing = true }},
		{"editor:close-cancel", "Cancel", func() { e.toStart = nil }},
	} {
		action := button.action
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: "editor:close-footer", Kind: fluidui.ButtonKind, Text: button.text, Variant: fluidui.Outline, Bounds: fluidui.Rect{W: 132, H: 34}, OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				_ = e.UI.CloseOverlay(closeDialog)
				action()
			}
		}}); err != nil {
			return err
		}
	}
	return nil
}

// closeNotice says what closing does to the running command, if there is one.
func (c *console) closeNotice() string {
	e := c.e
	if !e.JobRunning() {
		return ""
	}
	return map[JobKind]string{
		RunJob:     "Closing Constructor stops the running app.",
		BuildJob:   "Closing Constructor stops the build.",
		PackageJob: "Closing Constructor stops packaging.",
	}[c.kind]
}

// HoldsClose reports whether closing has something to ask, so the window must
// not close by itself.
func (e *Editor) HoldsClose() bool { return e.Unsaved() || e.JobRunning() }

// AskToClose is the person asking to close the window. It says what that will
// stop, and RequestClose does the rest.
func (e *Editor) AskToClose() {
	if e.JobRunning() && !e.Unsaved() {
		e.widgets[closeDialog].Content = e.console.closeNotice()
		e.report(e.UI.OpenOverlay(closeDialog))
		return
	}
	e.RequestClose()
}

func place(w *fluidui.Widget, x, y, width, height float64) {
	w.Flex = absolute(x, y, max(0, width), max(0, height))
	w.Bounds = fluidui.Rect{X: x, Y: y, W: max(0, width), H: max(0, height)}
}

// layoutConsole fits the panel's rows to its size: the state and its buttons, the
// banner when there is one, and the output below.
func (e *Editor) layoutConsole() {
	// What the banner says holds in any workspace, shown or not.
	if e.console.banner.kind != noBanner {
		banner, text := e.widgets["editor:console-banner"], e.console.bannerText()
		banner.Text, banner.Tooltip = text, text
	}
	b, ok := e.Workspace.ContentBounds(consolePanel)
	if !ok {
		return
	}
	width := b.W - 2*consoleInset
	y := consoleInset - 2
	empty := e.layoutConsoleEmpty(b)
	e.widgets["editor:console-state"].Hidden = empty
	copyButton := e.widgets["editor:console-copy"]
	copyButton.Hidden, e.widgets["editor:console-clear"].Hidden = empty, empty
	place(copyButton, b.W-consoleInset-consoleButton, y, consoleButton, consoleRowHeight)
	place(e.widgets["editor:console-clear"], b.W-consoleInset-2*consoleButton-6, y, consoleButton, consoleRowHeight)
	buttons := 2*consoleButton + 18
	noise := e.widgets["editor:console-noise"]
	noise.Hidden = len(e.console.noise) == 0
	if !noise.Hidden {
		noise.Text = fmt.Sprintf("Show %d hidden", len(e.console.noise))
		noise.Tooltip = "Warnings from GTK and GLib about the system's theme and settings. They are harmless, so they are kept out of the way."
		noiseWidth := e.buttonWidth(noise.Text)
		place(noise, b.W-consoleInset-2*consoleButton-12-noiseWidth, y, noiseWidth, consoleRowHeight)
		buttons += noiseWidth + 6
	}
	place(e.widgets["editor:console-state"], consoleInset, y+4, width-buttons, consoleRowHeight-4)
	y += consoleRowHeight + 6

	banner, action, open := e.widgets["editor:console-banner"], e.widgets["editor:console-action"], e.widgets["editor:console-open"]
	hasBanner := e.console.banner.kind != noBanner
	banner.Hidden, action.Hidden = !hasBanner, !hasBanner
	open.Hidden = e.console.banner.kind != resultBanner || e.OnOpenBuilt == nil || e.console.banner.phone
	if hasBanner {
		actionWidth := e.buttonWidth(e.console.banner.action) + 8
		openWidth := 0.
		if !open.Hidden {
			openWidth = e.buttonWidth(openBuiltAction) + 12
		}
		text := e.console.bannerText()
		textWidth := width - actionWidth - openWidth - 20
		height, buttonsY := consoleRowHeight+4, y+3
		if textWidth < consoleBannerText {
			textWidth = width - 20
			lines := e.bannerLines(text, textWidth)
			height = float64(lines)*consoleBannerLine + consoleRowHeight + 10
			buttonsY = y + float64(lines)*consoleBannerLine + 8
		} else if lines := e.bannerLines(text, textWidth); lines > 1 {
			height = float64(lines)*consoleBannerLine + 10
		}
		place(banner, consoleInset, y, width, height)
		place(action, consoleInset+width-actionWidth-3, buttonsY, actionWidth, consoleRowHeight-2)
		if !open.Hidden {
			place(open, action.Bounds.X-openWidth+8, buttonsY, openWidth-12, consoleRowHeight-2)
		}
		e.console.bannerTextWidth = textWidth
		action.Text = e.console.banner.action
		y += height + 6
	}
	y = e.layoutMade(b, y)
	place(e.console.view.Root(), 0, y, b.W, b.H-y)
	e.console.view.Root().Hidden = empty
}

func (e *Editor) paintBanner(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
	b := w.Bounds
	ink := e.Theme.Foreground
	tint := e.Theme.Muted
	if e.console.banner.kind != resultBanner {
		ink = e.Theme.Destructive
		tint = mixedTint(e.Theme.Destructive, e.Theme.Card)
	}
	corner := e.Theme.Corner(fluidui.RadiusMD)
	r.Fill(b, corner, tint)
	width := e.console.bannerTextWidth
	lines := r.WrapText(w.Text, width, consoleBannerSize, 500)
	if len(lines) > consoleBannerRows {
		lines = lines[:consoleBannerRows]
		lines[consoleBannerRows-1] = skinkit.FitText(r, lines[consoleBannerRows-1]+" …", width, consoleBannerSize, 500)
	}
	for i, line := range lines {
		r.Text(fluidui.Rect{X: b.X + 10, Y: b.Y + 5 + float64(i)*consoleBannerLine, W: width, H: consoleBannerLine}, line, consoleBannerSize, 500, ink, false)
	}
	if state.Focused {
		r.Border(b, corner, 1, e.Theme.Ring)
	}
	return true
}

// bannerText is the banner's sentence, or that it is being looked into.
func (c *console) bannerText() string {
	if c.rechecking {
		return "Checking whether this is fixed: " + c.banner.text
	}
	return c.banner.text
}

// bannerLines is how many lines the text takes. Layout runs ahead of the renderer's
// wrapping, so words are measured here the same way, and an unknown renderer errs tall.
func (e *Editor) bannerLines(text string, width float64) int {
	const estimated = consoleBannerSize * .55
	measure := func(s string) float64 { return float64(utf8.RuneCountInString(s)) * estimated }
	if e.UI.MeasureWidget != nil {
		measure = func(s string) float64 {
			w, _ := e.UI.MeasureWidget(&fluidui.Widget{Kind: fluidui.TextKind, Text: s, Size: consoleBannerSize, Weight: 500})
			return w
		}
	}
	lines, used := 1, 0.
	for _, word := range strings.SplitAfter(text, " ") {
		w := measure(word)
		if used > 0 && used+w > width {
			lines++
			used = 0
		}
		for ; w > width; w -= width { // a word longer than a line breaks
			lines++
		}
		used += w
	}
	return min(lines, consoleBannerRows)
}

// mixedTint is a pale wash of c over background, readable in either appearance.
func mixedTint(c, background color.Color) color.NRGBA {
	const share = 36 // of 255
	over, under := color.NRGBAModel.Convert(c).(color.NRGBA), color.NRGBAModel.Convert(background).(color.NRGBA)
	mix := func(a, b uint8) uint8 { return uint8((int(a)*share + int(b)*(255-share)) / 255) }
	return color.NRGBA{R: mix(over.R, under.R), G: mix(over.G, under.G), B: mix(over.B, under.B), A: 255}
}

// syncConsolePanel keeps a project that cannot be run in Design.
func (e *Editor) syncConsolePanel() {
	if e.stageBase.Root != nil && !e.stagesAvailable() && e.stage != stageDesign {
		e.ShowStage(stageDesign)
	}
	e.toolbarDirty = true
}

// showConsole brings the panel back when a command starts, leaving a tab in front of
// it alone: pressing Run while reading the Timeline is to see the Timeline.
func (e *Editor) showConsole() {
	if !viewdoc.IsViewFile(e.Path) {
		return
	}
	for _, panel := range e.Workspace.Snapshot().Panels {
		if panel.ID == consolePanel && !panel.Visible {
			e.reportBuild(e.Workspace.SetVisible(consolePanel, true))
		}
	}
}

// consoleHere is whether this stage shows the Console now: Code has it only while
// it debugs.
func (e *Editor) consoleHere() bool {
	return slices.Contains(stagePanels(e.stage), consolePanel) && (e.stage != stageCode || e.debug.session != nil)
}

// surfaceConsole puts the panel in front when it has a problem to show.
func (e *Editor) surfaceConsole() {
	if viewdoc.IsViewFile(e.Path) && e.consoleHere() && !e.Workspace.Showing(consolePanel) {
		e.reportBuild(e.Workspace.Activate(consolePanel))
	}
}

// syncJobButtons allows one command at a time; Stop ends whichever it is. While the
// app runs Build and Package stay live, and pressing one offers to stop it first.
func (e *Editor) syncJobButtons() {
	busy := e.console.job != nil
	building := busy && (e.console.kind != RunJob || e.console.stopping)
	tip := ""
	if building {
		tip = "One command runs at a time: wait for this one, or press Stop"
	}
	e.widgets["editor:build-app"].Disabled = e.OnBuild == nil || building
	e.widgets["editor:build-app"].Tooltip = tip
	e.widgets["editor:run-app"].Disabled = e.OnRun == nil || busy
	e.widgets["editor:debug-app"].Disabled = e.OnDebug == nil || busy
	e.widgets[consoleRun].Disabled = e.OnRun == nil || busy
	for id, start := range map[string]bool{deployBuild: e.OnBuild != nil, deployPackage: e.OnPackage != nil} {
		if w := e.widgets[id]; w != nil {
			w.Disabled, w.Tooltip = !start || building, deployTips[id]
			if building {
				w.Tooltip = tip
			}
		}
	}
	e.widgets["editor:stop-app"].Disabled = e.OnStop == nil || e.console.stopping
	e.widgets["editor:restart-app"].Disabled = e.OnStop == nil || e.console.stopping
	e.widgets["editor:console-state"].Text = e.console.headline
	if e.console.headline == consoleIdle && e.stage == stageDeploy {
		e.widgets["editor:console-state"].Text = "Build or Package to see their output here"
	}
	e.widgets["editor:console-copy"].Disabled = len(e.console.lines) == 0
	e.widgets["editor:console-clear"].Disabled = len(e.console.lines) == 0 && e.console.banner.kind == noBanner
}

// startJob hands what the host runs the design as the user sees it.
// runGuard is how long after a command ends a click on the toolbar's Run is taken for
// one meant for the Stop that was there.
const runGuard = 400 * time.Millisecond

// clickRun is the toolbar's Run, which ignores a click that comes just after a command ends.
func (c *console) clickRun() {
	e := c.e
	if !c.ended.IsZero() && time.Since(c.ended) < runGuard {
		return
	}
	e.startJob(e.OnRun)
}

func (e *Editor) startJob(start func()) {
	if start == nil {
		return
	}
	if viewdoc.IsViewFile(e.Path) && e.Unsaved() {
		e.saveAll()
		if e.Unsaved() {
			return // what could not be saved has said why, or is asking which to keep
		}
	}
	start()
}

// stopFirst starts Build or Package. They cannot run beside the app: the Console
// follows one command, and wails3 dev would see their output and rebuild. So with the
// app running this asks, rather than stopping what the person is looking at.
func (c *console) stopFirst(verb string, start func()) {
	e := c.e
	if c.job == nil {
		e.startJob(start)
		return
	}
	e.ConsoleOffer("The app is running, and one command runs at a time", "Stop it and "+verb, func() {
		c.then = start
		e.StopJob()
	})
}

// StopJob asks the host to end the running command.
func (e *Editor) StopJob() {
	if e.OnStop == nil {
		return
	}
	if e.console.job != nil {
		e.console.stopping = true
		e.console.headline = "Stopping…"
	}
	e.OnStop()
}

// StartJob follows a command the host has just started.
func (e *Editor) StartJob(kind JobKind, job Job, description string) {
	c := &e.console
	c.job, c.kind, c.started, c.stopping, c.restart, c.then = job, kind, time.Now(), false, false, nil
	c.notStarted, c.notStartedBy = "", ""
	c.compiling, c.failures, c.groupTitle, c.result, c.reported, c.made = true, 0, "", "", "", nil
	c.builds++
	c.noise, c.heldBlanks = nil, 0
	e.console.dropProblem() // the command will say so itself if it is still wrong
	c.banner = consoleBanner{}
	c.headline = map[JobKind]string{RunJob: "Starting…", BuildJob: "Building…", PackageJob: "Packaging…"}[kind]
	e.Status = c.headline
	e.ConsolePrint("$ " + description)
	e.pipeline.start(kind)
	e.showConsole()
	e.toolbarDirty, e.geometryDirty = true, true
}

// ConsoleOffer asks for something the host can do about a problem, with a button.
// An empty text withdraws the offer.
func (e *Editor) ConsoleOffer(text, action string, offer func()) {
	c := &e.console
	if text == "" {
		if c.banner.kind == offerBanner {
			c.banner, c.offer = consoleBanner{}, nil
			e.geometryDirty = true
		}
		return
	}
	c.banner, c.offer = consoleBanner{kind: offerBanner, text: text, action: action}, offer
	e.ConsolePrint(text)
	// An offer is a question, and Design and Code have no Console to ask it in.
	if viewdoc.IsViewFile(e.Path) && !e.consoleHere() {
		e.ShowStage(stageTest)
	}
	e.Status = text
	e.surfaceConsole()
	e.geometryDirty = true
}

// RunAfter follows job, which is clearing the way for Run, and runs when it ends.
func (e *Editor) RunAfter(job Job, description string) {
	e.StartJob(RunJob, job, description)
	e.console.restart = true
	e.console.headline = "Stopping…"
	e.Status = e.console.headline
}

// AppRunning reports whether Run has the application going.
func (e *Editor) AppRunning() bool { return e.console.job != nil && e.console.kind == RunJob }

// JobRunning reports whether a command is going, including one being stopped.
func (e *Editor) JobRunning() bool { return e.console.job != nil }

// ConsolePrint adds Constructor's own lines to the output.
func (e *Editor) ConsolePrint(lines ...string) {
	for _, line := range lines {
		e.console.appendLine(line)
	}
}

// ConsoleProblem names something wrong with the project's Go code, which the
// Console can link to if it says where.
func (e *Editor) ConsoleProblem(problem string) {
	c := &e.console
	e.console.dropProblem()
	c.compiling = true
	before := len(c.lines)
	for _, line := range strings.Split(problem, "\n") {
		e.console.receive(line)
	}
	c.problem = slices.Clone(c.lines[before:])
	c.compiling = false
	c.headline = "This project's Go code has a problem"
	e.Status = c.headline
	e.surfaceConsole()
}

// compileBannerShown reports a compile error left over from a command that ended,
// which only a check can clear.
func (c *console) compileBannerShown() bool {
	return c.job == nil && c.banner.kind == compileBanner
}

// recheckCompile says, on the error itself, that a compile is deciding its fate.
func (c *console) recheckCompile() {
	e := c.e
	if !c.compileBannerShown() || c.rechecking {
		return
	}
	c.rechecking, c.recheckFor = true, c.headline
	c.headline = "Checking the code"
	e.geometryDirty = true
}

// endRecheck puts the error back as it was, for the answer to do what it will with it.
func (c *console) endRecheck() {
	e := c.e
	if c.rechecking {
		c.rechecking, c.headline = false, c.recheckFor
		e.geometryDirty = true
	}
}

// compileFixed takes such an error down once the project compiles.
func (c *console) compileFixed() {
	e := c.e
	if !c.compileBannerShown() {
		return
	}
	if len(c.problem) > 0 {
		c.dropProblem()
	} else {
		// A command's own output is a record of what it said, so it stays and is answered.
		e.ConsolePrint("Fixed: " + c.firstFailure)
	}
	c.banner, c.issues = consoleBanner{}, nil
	c.headline = consoleIdle
	e.geometryDirty = true
}

// dropProblem takes back what ConsoleProblem printed. Nothing ran to say it, so left
// there it reads as something still wrong.
func (c *console) dropProblem() {
	for _, line := range c.problem {
		if at := slices.Index(c.lines, line); at >= 0 {
			c.lines = slices.Delete(c.lines, at, at+1)
			c.unshown = true
		}
	}
	c.problem = nil
}

// compileStillFails replaces such an error when a different one has taken its place.
func (c *console) compileStillFails(err error) {
	e := c.e
	if !c.compileBannerShown() || strings.Contains(err.Error(), c.firstFailure) {
		return
	}
	c.banner, c.failures, c.issues = consoleBanner{}, 0, nil
	e.ConsoleProblem(strings.ReplaceAll(err.Error(), " · ", "\n"))
}

func (c *console) appendLine(line string) {
	if runes := []rune(line); len(runes) > consoleMaxLine {
		line = string(runes[:consoleMaxLine]) + "…"
	}
	c.lines = append(c.lines, line)
	if extra := len(c.lines) - consoleHistory; extra > 0 {
		c.lines = append(c.lines[:0], c.lines[extra:]...)
	}
	c.unshown = true
}

// receive reads one line of a command's output: what it means for the
// banner, and whether it is worth showing at all.
func (c *console) receive(raw string) {
	e := c.e
	line := strings.TrimRight(consoleEscape.ReplaceAllString(raw, ""), " \r\t")
	// A progress line rewrites itself with carriage returns: what is left is its end.
	line = line[strings.LastIndexByte(line, '\r')+1:]
	if line == "" {
		if !c.afterNoise {
			c.heldBlanks++
		}
		c.afterNoise = false
		return
	}
	c.afterNoise = false
	if consoleNoise.MatchString(line) && !strings.Contains(line, "open display") {
		c.heldBlanks, c.afterNoise = 0, true
		if extra := len(c.noise) + 1 - consoleMaxNoise; extra > 0 {
			c.noise = c.noise[extra:]
		}
		c.noise = append(c.noise, line)
		e.geometryDirty = true
		return
	}
	for ; c.heldBlanks > 0; c.heldBlanks-- {
		c.appendLine("")
	}
	switch {
	case strings.Contains(line, "ld: warning"):
		return // Harmless deployment-target noise, many lines of it in each build.
	case strings.HasPrefix(line, "# "):
		c.groupTitle = line
		return
	case strings.HasPrefix(line, "task: ["):
		c.toolStep(line)
	}
	e.pipeline.follow(line)
	if c.compiling {
		if match := compileProblem.FindStringSubmatch(line); match != nil {
			if c.groupTitle != "" {
				c.appendLine(c.groupTitle)
			}
			c.compileError(match)
		}
		// A package's binary is a step on the way to it.
		if match := buildOutput.FindStringSubmatch(line); match != nil && strings.Contains(line, "go build") && c.reported == "" && c.kind != PackageJob {
			c.result = match[1]
		}
	}
	if match := packagedOutput.FindStringSubmatch(line); match != nil {
		c.result, c.reported = match[1], line
	}
	if match := appNotStarted.FindStringSubmatch(line); match != nil && c.kind == RunJob {
		c.notStarted, c.notStartedBy = match[1], strings.TrimRight(match[2], ".")
	}
	if strings.Contains(line, softwareSwitch) && !e.SoftwareRendering {
		c.banner = consoleBanner{kind: softwareBanner, text: "The app found no hardware GPU", action: softwareAction}
		c.headline = "The app could not start"
		e.surfaceConsole()
		e.geometryDirty = true
	}
	c.groupTitle = ""
	c.appendLine(line)
}

const (
	consoleIdle     = "Run your app to see its output here"
	softwareSwitch  = "WAILS_FLUIDUI_SOFTWARE=1"
	softwareAction  = "Use software rendering"
	openBuiltAction = "Open built app"
)

// toolStep follows a Taskfile through wails3 dev. Everything before the run task
// is the toolchain; what follows it is the application, so a log line that looks
// like a compile error is not taken for one.
func (c *console) toolStep(line string) {
	if strings.HasPrefix(line, "task: [run]") {
		c.compiling = false
		if c.banner.kind == compileBanner {
			c.banner, c.issues = consoleBanner{}, nil
		}
		c.headline = "Running"
		return
	}
	if !c.compiling || strings.HasPrefix(line, "task: [sync]") {
		c.failures, c.issues = 0, nil
		c.builds++
	}
	c.compiling = true
}

func (c *console) compileError(match []string) {
	e := c.e
	c.failures++
	if at, _ := strconv.Atoi(match[2]); len(c.issues) < maxIssues {
		c.issues = append(c.issues, compileIssue{file: match[1], line: at, message: match[len(match)-1]})
	}
	if c.failures > 1 {
		c.banner.text = fmt.Sprintf("%s (and %d more)", c.firstFailure, c.failures-1)
		return
	}
	line, _ := strconv.Atoi(match[2])
	c.firstFailure = match[0]
	c.banner = consoleBanner{kind: compileBanner, action: "Open file", file: match[1], line: line, text: match[0]}
	c.problemBuild = c.builds
	if c.kind == RunJob && c.job != nil && c.headline == "Running" {
		c.headline = "Running the last build that compiled"
	}
	e.surfaceConsole()
	e.geometryDirty = true
}

// poll collects a job's output and notices its end. The order matters:
// Running goes false only after the last output is in.
func (c *console) poll() bool {
	e := c.e
	changed := false
	if c.job != nil {
		running := c.job.Running()
		lines, dropped := c.job.Drain()
		banner, headline := c.banner, c.headline
		if dropped > 0 {
			c.appendLine(fmt.Sprintf("… %d lines lost", dropped))
		}
		// The events first: a build's start clears its errors, and any in lines that came
		// with it are that build's.
		if source, typed := c.job.(EventJob); typed {
			for _, event := range source.DrainEvents() {
				e.pipeline.followEvent(event)
			}
		}
		for _, line := range lines {
			c.receive(line)
		}
		if banner != c.banner {
			e.geometryDirty = true
			changed = true
		}
		if headline != c.headline {
			e.Status = c.headline
		}
		if !running {
			c.finishJob()
			changed = true
		}
	}
	if c.unshown {
		c.unshown = false
		c.showText()
		changed = true
	}
	return changed
}

// showText follows the tail unless the user has scrolled away from it.
func (c *console) showText() {
	e := c.e
	root := c.view.Root()
	following := c.atEnd()
	x, y := root.ScrollX, root.ScrollY
	text := strings.Join(c.lines, "\n")
	err := c.view.SetText(text + "\n") // a row for the horizontal scrollbar to cover
	if err == nil {
		root.Text = text // what automation reads, as the lines are only painted
		err = e.UI.ScrollTo(root.ID, x, y)
	}
	e.reportBuild(err)
	c.tail = following
}

// atEnd says the Console shows its newest line, or near enough.
func (c *console) atEnd() bool {
	root := c.view.Root()
	return root.ScrollY+root.Bounds.H >= root.ContentHeight-2*consoleRowHeight
}

// followTail scrolls to the end, once a layout has measured the new lines. It also
// keeps to the end when a resize moved it without the reader scrolling: the view is
// where it was left, which is no longer the end.
func (c *console) followTail() {
	e := c.e
	if c.view == nil {
		return
	}
	root := c.view.Root()
	if c.pinned && root.ScrollY == c.pinnedY && !c.atEnd() {
		c.tail = true
	}
	if c.tail {
		c.tail = false
		e.reportBuild(e.UI.ScrollTo(root.ID, root.ScrollX, root.ContentHeight))
	}
	c.pinned, c.pinnedY = c.atEnd(), root.ScrollY
}

func (c *console) finishJob() {
	e := c.e
	job, kind, stopping, restart, then := c.job, c.kind, c.stopping, c.restart, c.then
	retries := c.startRetries
	c.job, c.stopping, c.restart, c.then, c.startRetries = nil, false, false, nil, 0
	c.ended = time.Now()
	c.compiling = false
	e.stopTrace()
	e.toolbarDirty, e.geometryDirty = true, true
	err := job.Err()
	e.pipeline.end(kind, err, stopping)
	switch {
	case restart:
		c.headline = "Stopped"
		e.startJob(e.OnRun)
		return
	case then != nil:
		c.headline = "Stopped"
		e.startJob(then)
		return
	case stopping:
		c.headline = "Stopped"
	case c.banner.kind == softwareBanner:
	case c.banner.kind == compileBanner:
		c.headline = map[JobKind]string{RunJob: "Could not compile", BuildJob: "Build failed", PackageJob: "Package failed"}[kind]
	case kind == RunJob && c.notStarted != "" && retries < startRetries:
		c.startRetries = retries + 1
		c.startAgain()
		return
	case kind == RunJob && c.notStarted != "":
		c.headline = "The app could not start: " + c.notStartedBy + ". Another program may have it open, as antivirus does with a new program: press Run to try again"
	case kind == RunJob && err != nil:
		c.headline = "The app stopped: " + err.Error()
	case kind == RunJob:
		c.headline = "The app has exited"
	case err != nil:
		c.headline = map[JobKind]string{BuildJob: "Build failed: ", PackageJob: "Package failed: "}[kind] + err.Error()
	default:
		c.showResult(kind)
		return
	}
	e.ConsolePrint(c.headline)
	e.Status = c.headline
}

// startAgain runs again after the system refused to start the program. Something else
// can have just opened a new program, and Run builds and starts it afresh, which takes
// long enough for that to pass. What it refused can also be a program whose build was
// stopped part way: the next build takes that for finished, so it goes.
func (c *console) startAgain() {
	e := c.e
	e.ConsolePrint(fmt.Sprintf("The app could not start: %s. Trying again", c.notStartedBy))
	if directory, err := ProjectDirectory(e.Path); err == nil && filepath.Dir(c.notStarted) == filepath.Join(directory, "bin") {
		_ = os.Remove(c.notStarted)
	}
	e.startJob(e.OnRun)
}

// showResult says what a finished command made, as a path from the project folder.
func (c *console) showResult(kind JobKind) {
	e := c.e
	c.headline = map[JobKind]string{BuildJob: "Built", PackageJob: "Packaged"}[kind]
	e.Status = c.headline
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		return
	}
	made := c.result
	if made == "" {
		made = "bin"
	}
	path := filepath.Join(directory, filepath.FromSlash(made))
	text := c.reported
	if text == "" {
		text = c.headline + " " + made
	}
	if kind == BuildJob && len(e.pipeline.published) > 0 && e.pipeline.wake {
		path = filepath.Join(directory, filepath.FromSlash(e.pipeline.published[0]))
		if text == c.headline+" "+made {
			text = c.headline + " " + e.pipeline.published[0]
		}
	}
	if kind == PackageJob {
		c.made = madeSince(path, c.started)
		if e.pipeline.wake {
			// What was up to date is made too, and has an older time on it.
			c.made = madeFiles(directory, e.pipeline.published)
		}
		if len(c.made) > 1 {
			text = fmt.Sprintf("%s %d files in %s", c.headline, len(c.made), filepath.ToSlash(madeFolder(made)))
			e.ConsolePrint(c.headline + " " + strings.Join(madeNames(c.made), ", "))
		} else if len(c.made) == 1 && text == c.headline+" "+made && made == madeFolder(made) {
			text = c.headline + " " + c.made[0].name // the file, and not the folder it is in
		}
		if len(c.made) > 0 {
			path = c.made[0].path
		}
		e.pipeline.made(c.made)
	}
	note, phone := phoneResultNote(path)
	if !phone && e.DescribeResult != nil {
		note = e.DescribeResult(path)
	}
	if note != "" {
		text += " · " + note
	}
	if text != c.reported { // the command has already said it
		e.ConsolePrint(text)
	}
	e.Status = text
	c.banner = consoleBanner{kind: resultBanner, text: text, action: "Reveal", path: path, phone: phone}
	// The person asked for this, and what it made is listed nowhere else.
	e.surfaceConsole()
}

// openProblem takes a compile error to where it is. The editor can show a file that
// does not parse, at the line, and it is right here. Only what it cannot reach goes to
// the system's editor. verb is what to press again to leave unsaved text.
func (e *Editor) openProblem(file string, line int, verb string) {
	directory, err := ProjectDirectory(e.Path)
	if err != nil {
		e.report(err)
		return
	}
	path := file
	if !filepath.IsAbs(path) {
		path = filepath.Join(directory, filepath.FromSlash(path))
	}
	if e.code.panel != nil {
		e.ShowStage(stageCode)
		e.goToLine(path, line, verb)
		return
	}
	if e.goCode() {
		e.moveToFile(e.projectPath(path), line, verb)
		if e.code.panel == nil {
			e.code.openInEditor(SourceLocation{File: path, Line: line})
			return
		}
		e.goToLine(path, line, verb) // the line, not the code it opens
		return
	}
	if e.Code != nil {
		e.code.openInEditor(SourceLocation{File: path, Line: line})
		return
	}
	if e.OnOpenFile != nil {
		e.OnOpenFile(path)
	}
	e.Status = fmt.Sprintf("%s · line %d", file, line)
}

// bannerAction does what the banner offers.
func (e *Editor) bannerAction() {
	c := &e.console
	switch c.banner.kind {
	case compileBanner:
		directory, err := ProjectDirectory(e.Path)
		if err != nil {
			e.report(err)
			return
		}
		path := c.banner.file
		if !filepath.IsAbs(path) {
			path = filepath.Join(directory, filepath.FromSlash(path))
		}
		// The code panel can show a file that does not parse, at the line, and it is
		// right here. Only what it cannot reach goes to the system's editor.
		if e.code.panel != nil {
			e.goToLine(path, c.banner.line, c.banner.action)
			return
		}
		if e.goCode() {
			e.moveToFile(e.projectPath(path), c.banner.line, c.banner.action)
			if e.code.panel == nil {
				e.code.openInEditor(SourceLocation{File: path, Line: c.banner.line})
				return
			}
			e.goToLine(path, c.banner.line, c.banner.action) // the line, not the code it opens
			return
		}
		if e.Code != nil {
			e.code.openInEditor(SourceLocation{File: path, Line: c.banner.line})
			return
		}
		if e.OnOpenFile != nil {
			e.OnOpenFile(path)
		}
		e.Status = fmt.Sprintf("%s · line %d", c.banner.file, c.banner.line)
	case softwareBanner:
		e.SoftwareRendering = true
		c.banner = consoleBanner{}
		e.geometryDirty = true
		if c.job != nil {
			e.StopJob()
			c.restart = true
			return
		}
		e.startJob(e.OnRun)
	case resultBanner:
		if e.OnReveal != nil {
			e.OnReveal(c.banner.path)
		}
	case offerBanner:
		offer := c.offer
		c.banner, c.offer = consoleBanner{}, nil
		e.geometryDirty = true
		if offer != nil {
			offer()
		}
	}
}

func (c *console) clearAll() {
	e := c.e
	c.lines, c.problem, c.noise, c.made = nil, nil, nil, nil
	c.unshown = true
	c.banner = consoleBanner{}
	e.geometryDirty = true
}

// showNoise adds what was kept out of the output, after what is there. It
// has no place in the order of things, and it is not missed there.
func (c *console) showNoise() {
	e := c.e
	e.ConsolePrint(c.noise...)
	c.noise = nil
	e.geometryDirty = true
}

func (e *Editor) copyConsole() {
	if e.UI.Clipboard == nil {
		e.report(fluidui.ErrClipboardUnavailable)
		return
	}
	if err := e.UI.Clipboard.WriteText(strings.Join(e.console.lines, "\n")); err != nil {
		e.report(err)
		return
	}
	e.Status = fmt.Sprintf("Copied %d lines", len(e.console.lines))
}

// ProjectDirectory finds the module a view file belongs to.
func ProjectDirectory(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	for directory := filepath.Dir(path); ; directory = filepath.Dir(directory) {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory, nil
		}
		if directory == filepath.Dir(directory) {
			return "", fmt.Errorf("no go.mod above %s", path)
		}
	}
}
