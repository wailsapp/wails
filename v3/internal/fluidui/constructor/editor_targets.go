package constructor

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/deploytargets"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// A target's settings are a page where the Pipeline and Console are, because they need
// the room and are not looked at while something is being set. The Deploy panel keeps
// the quick way through: the identity, what to make, and Package, which comes back to
// the Pipeline. Each setting comes from the project, then the person's defaults, then
// what is built in, and says which.

const (
	targetsPanel  = "targets"
	targetsNav    = "targets:nav"
	targetsScroll = "targets:scroll"
	targetsForm   = "targets:form"

	pageDefaults = "defaults"
	pageTools    = "tools"

	targetsNavTall   = 44.
	targetsNavWords  = 640. // narrower than this, Defaults and Tools are only their icons
	targetsInset     = 20.
	targetFieldLeast = 230. // the fields of a section split into columns at least this wide
	targetFieldGap   = 16.
	targetSectionGap = 26.
	targetActionWide = 22.
	targetAreaTall   = 76. // three lines, for defines
)

// targetsState is what the page shows, and what has been found out for it.
type targetsState struct {
	// e is the editor whose Deploy page this is, which its methods reach through it.
	e        *Editor
	page     string // a target's ID, pageDefaults, pageTools, or "" for the Pipeline
	dirty    bool
	width    float64
	focus    string          // a tool to bring into view
	install  map[string]bool // tools whose install steps are open
	report   deploytargets.Report
	checks   chan deploytargets.Status
	checking int
	started  bool
	pending  bool // something was found out, and the forms have yet to show it
}

// fieldMode is what editing a field changes.
type fieldMode int

const (
	editProject fieldMode = iota
	editDefaults
	editLocked
)

// mountTargets makes the page. It is withdrawn until there is something to show.
func (e *Editor) mountTargets(host string) error {
	for _, w := range []*fluidui.Widget{
		{ID: targetsNav, Parent: host, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, targetsNavTall)},
		{ID: targetsScroll, Parent: host, Kind: fluidui.ScrollAreaKind, ScrollArea: workspaces.Firm(), Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, targetsNavTall, 4, 4)},
		{ID: targetsForm, Parent: targetsScroll, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(4), Height: fluidui.Px(4)}},
	} {
		if err := e.add(w); err != nil {
			return err
		}
	}
	return nil
}

func (ts *targetsState) layout(b fluidui.Rect) {
	e := ts.e
	place(e.widgets[targetsNav], 0, 0, b.W, targetsNavTall)
	place(e.widgets[targetsScroll], 0, targetsNavTall, b.W, b.H-targetsNavTall)
	if b.W != ts.width {
		ts.width = b.W
		ts.dirty = true
	}
	// The designer's window has the height of the page, which the forms do not need.
	if tall := b.H - targetsNavTall; tall != e.dmg.height {
		e.dmg.height = tall
		ts.dirty = ts.dirty || ts.page == pageDiskImage
	}
}

// ShowTargets opens a page of the Deploy stage, or goes back to the Pipeline with "".
func (e *Editor) ShowTargets(page string) {
	t := &e.targets
	for _, target := range deploytargets.Targets() {
		if target.ID != page {
			continue
		}
		if target.Mobile && !phonesOffered {
			return // see phonesOffered
		}
		if _, gap := e.phoneHostGap(target); gap {
			return // a phone only a Mac builds for has no page here
		}
	}
	if t.page == page {
		return
	}
	t.page, t.dirty = page, true
	if e.stage == stageDeploy {
		e.syncStagePanels()
		e.geometryDirty = true
	}
	e.deployDirty = true
}

// showTool opens the help page at one tool.
func (ts *targetsState) showTool(id string) {
	e := ts.e
	e.ShowTargets(pageTools)
	ts.focus, ts.dirty = id, true
}

// tickTargets rebuilds the page between events.
func (e *Editor) tickTargets() bool {
	t := &e.targets
	changed := e.takeToolChecks()
	if t.pending && !e.fieldInUse() {
		t.pending, t.dirty, e.deployDirty = false, true, true
	}
	if !t.dirty || e.stage != stageDeploy || t.page == "" || t.width <= 0 {
		return changed
	}
	t.dirty = false
	focused := e.UI.Focused()
	nav := &fluidui.Widget{ID: targetsNav, Parent: e.Workspace.ContentID(targetsPanel), Kind: fluidui.FlexKind, Flex: e.widgets[targetsNav].Flex}
	nav.Flex.Direction, nav.Flex.AlignItems, nav.Flex.Gap = fluidui.Row, fluidui.AlignCenter, 2
	nav.Flex.Padding = fluidui.Edges{Left: targetsInset - 6, Right: 8}
	e.reportBuild(e.UI.Replace(targetsNav, append([]*fluidui.Widget{nav}, e.targetsNavWidgets()...)...))
	e.widgets[targetsNav] = nav
	root := &fluidui.Widget{ID: targetsForm, Parent: targetsScroll, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(t.width), Padding: fluidui.Edges{Left: targetsInset, Right: targetsInset, Top: 4, Bottom: targetsInset}, Gap: targetSectionGap}}
	var numbers []fluidui.Element
	defs := append([]*fluidui.Widget{root}, e.targetsPageWidgets(&numbers)...)
	e.reportBuild(e.UI.Replace(targetsForm, defs...))
	e.widgets[targetsForm] = root
	e.reportBuild(e.UI.AddTree(numbers...))
	if strings.HasPrefix(focused, "target:") {
		e.UI.RestoreFocus(focused)
	}
	e.scrollToTool()
	return true
}

// fieldInUse reports a field of the forms with someone in it. A form is rebuilt from
// what is saved, so what they have typed and a list they have open would go with it.
func (e *Editor) fieldInUse() bool {
	id := e.UI.Focused()
	if !strings.HasPrefix(id, "settings:") && !strings.HasPrefix(id, "target:") {
		return false
	}
	w, ok := e.UI.Lookup(id)
	return ok && (w.Kind == fluidui.InputKind || w.Kind == fluidui.TextareaKind || w.Kind == fluidui.SelectKind)
}

// targetsShown is what the page offers: the desktop targets always, and a phone to
// anything with a project to add it to.
func (e *Editor) targetsShown(configPath string) []deploytargets.Target {
	var shown []deploytargets.Target
	for _, target := range deploytargets.Targets() {
		if !target.Mobile || phonesOffered {
			shown = append(shown, target)
		}
	}
	return shown
}

func (e *Editor) targetsNavWidgets() []*fluidui.Widget {
	configPath := buildConfigPath(e.Path)
	var defs []*fluidui.Widget
	tab := func(page, label string) {
		variant := fluidui.Ghost
		// The disk image designer is part of macOS, whose tab leads back from it.
		if e.targets.page == page || e.targets.page == pageDiskImage && page == "darwin" {
			variant = fluidui.Secondary
		}
		defs = append(defs, &fluidui.Widget{ID: "target:nav:" + page, Parent: targetsNav, Kind: fluidui.ButtonKind, Text: label, Size: 12, Variant: variant, Flex: &fluidui.FlexStyle{Height: fluidui.Px(28), NoShrink: true}, OnEvent: clicked(func() { e.ShowTargets(page) })})
	}
	for _, target := range e.targetsShown(configPath) {
		tab(target.ID, target.Label)
		if _, gap := e.phoneHostGap(target); gap {
			// Only a Mac builds for it, so here it is shown and not offered.
			shown := defs[len(defs)-1]
			shown.Disabled, shown.Tooltip = true, target.Label+" apps are built on a Mac"
		}
	}
	defs = append(defs, &fluidui.Widget{ID: "target:nav:gap", Parent: targetsNav, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Grow: 1}})
	if e.targets.width >= targetsNavWords {
		tab(pageDefaults, "Defaults")
		tab(pageTools, "Tools")
	} else {
		// The platforms keep their names: there are five, and no picture says which.
		icon := func(page, tip string, glyph lucide.Icon) {
			tab(page, "")
			shown := defs[len(defs)-1]
			shown.Icons.Leading, shown.Tooltip, shown.Flex.Width = glyph, tip, fluidui.Px(28)
		}
		icon(pageDefaults, "Defaults", lucide.Settings2)
		icon(pageTools, "Tools", lucide.Wrench)
	}
	return append(defs, &fluidui.Widget{ID: "target:close", Parent: targetsNav, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: lucide.X}, Tooltip: "Back to the Pipeline", Flex: &fluidui.FlexStyle{Width: fluidui.Px(28), Height: fluidui.Px(28), NoShrink: true}, OnEvent: clicked(func() { e.ShowTargets("") })})
}

func (e *Editor) targetsPageWidgets(numbers *[]fluidui.Element) []*fluidui.Widget {
	switch e.targets.page {
	case pageTools:
		return e.toolsPageWidgets()
	case pageDefaults:
		return e.defaultsPageWidgets(numbers)
	case pageDiskImage:
		return e.dmg.pageWidgets(numbers)
	}
	for _, target := range deploytargets.Targets() {
		if target.ID == e.targets.page {
			return e.targetPageWidgets(target, numbers)
		}
	}
	return nil
}

// sectionHead is a section's title, with whatever goes at its end.
func sectionHead(id, parent, title string, trailing ...*fluidui.Widget) []*fluidui.Widget {
	row := deployBox(id+":head", parent, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 8, Width: fluidui.Percent(100), Height: fluidui.Px(24), NoShrink: true})
	label := &fluidui.Widget{ID: id + ":title", Parent: row.ID, Kind: fluidui.TextKind, Text: title, Size: 13, Weight: 600, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}, Truncate: true}
	defs := []*fluidui.Widget{row, label}
	for _, w := range trailing {
		w.Parent = row.ID
		defs = append(defs, w)
	}
	return defs
}

// needsButton says what something lacks, and goes to how to get it.
func (ts *targetsState) needsButton(id string, missing deploytargets.Missing) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Kind: fluidui.ButtonKind, Text: missing.Reason, Size: 11, Variant: fluidui.Outline, Tone: fluidui.ToneWarning, Icons: fluidui.IconSlots{Leading: lucide.CircleAlert}, Tooltip: "How to install it", Flex: &fluidui.FlexStyle{Height: fluidui.Px(24), NoShrink: true}, OnEvent: clicked(func() { ts.showTool(missing.Tool) })}
}

// targetFacts is what a page needs to know about the project once.
type targetFacts struct {
	configPath, directory string
	wake                  bool
	document              map[string]any
	global                defaults.GlobalDefaults
	chosen                []string
	native, custom        bool
	// design is the disk image's design, when the manifest names one, and designed is
	// what its file keeps for the fields the manifest can then no longer hold.
	design   string
	designed map[string]string
	project  deploytargets.Project
	problem  string
}

func (e *Editor) readTargetFacts() targetFacts {
	facts := targetFacts{configPath: buildConfigPath(e.Path)}
	global, err := defaults.Load()
	if err != nil {
		facts.problem = "Could not read your defaults: " + firstLine(err.Error())
	}
	facts.global = global
	if facts.configPath == "" {
		return facts
	}
	facts.directory = configDirectory(facts.configPath)
	facts.wake = wakeConfig(facts.configPath)
	facts.chosen, _ = chosenFormats(facts.configPath)
	if !facts.wake {
		return facts
	}
	document, err := readTargetValues(facts.configPath)
	if err != nil {
		facts.problem = err.Error()
		return facts
	}
	facts.document = document
	facts.project = manifestProject(document)
	facts.native = facts.project.Native
	_, facts.custom = placeValue(document, deploytargets.Place{Block: []string{"packages", "nsis"}, Key: "template"})
	if template, _ := placeValue(document, deploytargets.Place{Block: dmgTemplateField.block, Key: dmgTemplateField.key}); template != nil {
		facts.design, _ = template.(string)
		facts.designed = designValues(facts.directory, facts.design)
	}
	return facts
}

// layered is a field as this project has it.
func (f targetFacts) layered(field deploytargets.Field) deploytargets.Layered {
	project, set := "", false
	global := f.global
	if key, kept := dmgKept[field.ID]; kept && f.design != "" {
		project, set = f.designed[key], f.designed[key] != ""
	} else if f.document != nil {
		project, set = projectValue(f.document, field)
	} else if f.configPath != "" && !field.Signing {
		// A Taskfile reads its own file and nothing else, so nothing is inherited.
		global = defaults.GlobalDefaults{}
		if values, err := readBuildInfo(f.configPath); err == nil && field.ID == "linux.maintainer" && values["maintainer"] != "" {
			project, set = values["maintainer"], true
		}
	}
	return deploytargets.Resolve(field, project, set, global)
}

// fieldLock is why a field cannot be used here, if it cannot.
func (e *Editor) fieldLock(facts targetFacts, field deploytargets.Field) string {
	if !facts.wake && !field.Task {
		return "Wake only"
	}
	if field.Web && facts.native {
		return "Not in a native app"
	}
	if field.Stock && facts.custom {
		return "Your script decides"
	}
	return ""
}

// fieldBlocked is what a field lacks. Its section says so, once, and links to help.
func (ts *targetsState) fieldBlocked(field deploytargets.Field) string {
	if missing := deploytargets.FieldNeeds(ts.report, field); len(missing) > 0 {
		return missing[0].Reason
	}
	return ""
}

// targetPageWidgets is everything about one target: what it makes, and how.
func (e *Editor) targetPageWidgets(target deploytargets.Target, numbers *[]fluidui.Element) []*fluidui.Widget {
	facts := e.readTargetFacts()
	var defs []*fluidui.Widget
	if facts.problem != "" {
		defs = append(defs, deployNote("target:problem", targetsForm, facts.problem, deployProblem))
	}
	if target.Mobile {
		lead, whole := e.phoneLead(target, facts)
		if defs = append(defs, lead...); whole {
			return defs
		}
	}
	if facts.configPath != "" && !facts.wake {
		defs = append(defs, deployNote("target:task-note", targetsForm, "This project builds with a Taskfile, which uses only what is not greyed out here. A new project from wails3 init builds with Wake.", deployMuted))
	}
	if target.ID != runtime.GOOS && !target.Mobile {
		defs = append(defs, e.crossPackageWidgets(target, facts)...)
	}
	columns := targetColumns(e.targets.width)
	for _, section := range target.Sections {
		id := "target:section:" + target.ID + ":" + section.ID
		box := deployBox(id, targetsForm, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)})
		defs = append(defs, box)
		defs = append(defs, sectionHead(id, box.ID, section.Title, e.targets.sectionTrailing(section, facts)...)...)
		if section.Note != "" {
			defs = append(defs, deployNote(id+":note", box.ID, section.Note, deployMuted))
		}
		fields := section.Fields
		switch {
		case section.Format == "dmg" && diskImageOffered(facts):
			// The designer is the one place the window is set, so its numbers and its
			// picture are not fields here as well.
			defs = append(defs, e.dmg.widgets(box.ID, facts)...)
			fields = slices.DeleteFunc(slices.Clone(fields), func(field deploytargets.Field) bool { return slices.Contains(dmgDesigned, field.ID) })
		case section.Format == "dmg" && facts.configPath != "":
			defs = append(defs, e.backdropWidgets(box.ID, facts.directory)...)
		}
		defs = append(defs, e.fieldGrid(id, box.ID, fields, facts, columns, numbers)...)
		defs = append(defs, e.stepWidgets(id+":step", box.ID, section.Steps)...)
	}
	if facts.configPath != "" {
		defs = append(defs, deployNote("target:saved", targetsForm, "Saved to "+configName(facts.configPath)+" as you leave a field.", deployMuted))
	}
	return defs
}

// sectionTrailing is the switch for a format, and what stops it being made.
func (ts *targetsState) sectionTrailing(section deploytargets.Section, facts targetFacts) []*fluidui.Widget {
	e := ts.e
	if section.Format == "" || facts.configPath == "" {
		for _, field := range section.Fields {
			if missing := deploytargets.FieldNeeds(ts.report, field); len(missing) > 0 {
				return []*fluidui.Widget{ts.needsButton("target:section:"+section.ID+":needs", missing[0])}
			}
		}
		return nil
	}
	format := section.Format
	manages := facts.wake && slices.Contains(wakePackageFormats, format) || !facts.wake && slices.Contains(allPackageFormats, format) && taskfileChoosesFormats(facts.directory)
	if !manages {
		return nil
	}
	id := "target:format:" + format
	on := slices.Contains(facts.chosen, format)
	var trailing []*fluidui.Widget
	// What the whole platform lacks is said once, at the top of the page.
	if missing := deploytargets.FormatNeeds(ts.report, e.toolSystem(), format, facts.project); len(missing) > 0 {
		trailing = append(trailing, ts.needsButton(id+":needs", missing[0]))
	}
	blocked := len(deploytargets.Needs(ts.report, e.toolSystem(), format, facts.project)) > 0
	return append(trailing, e.formatSwitch(id, format, on, blocked && !on, facts.configPath))
}

// formatSwitch chooses a format. One that cannot be made here can be turned off and
// not on: the file may be for another computer, and that choice is still the person's.
func (e *Editor) formatSwitch(id, format string, on, disabled bool, configPath string) *fluidui.Widget {
	flag := &fluidui.Widget{ID: id, Kind: fluidui.SwitchKind, Checked: on, Disabled: disabled, Flex: &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(18), NoShrink: true}}
	flag.OnEvent = func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		on, _ := ev.Value.(bool)
		label := "Turn off " + format
		if on {
			label = "Turn on " + format
		}
		err := e.recordConfig(label, configPath, func() error {
			if err := setFormat(configPath, format, on); err != nil {
				return err
			}
			return e.syncSigning(configPath)
		})
		if err != nil {
			e.report(err)
			return
		}
		e.Status = "Saved " + configName(configPath)
		e.deployDirty, e.targets.dirty = true, true
	}
	return flag
}

// crossPackageWidgets makes what is chosen for another platform, from this computer.
func (e *Editor) crossPackageWidgets(target deploytargets.Target, facts targetFacts) []*fluidui.Widget {
	if !facts.wake || e.OnPackageTarget == nil {
		return nil
	}
	var formats []string
	for _, format := range facts.chosen {
		if deploytargets.FormatFor[format] == target.ID {
			formats = append(formats, format)
		}
	}
	id := "target:package"
	row := deployBox(id+":row", targetsForm, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 10, Width: fluidui.Percent(100), Height: fluidui.Px(30), NoShrink: true})
	var missing []deploytargets.Missing
	for _, format := range formats {
		missing = append(missing, deploytargets.Needs(e.targets.report, e.toolSystem(), format, facts.project)...)
	}
	button := &fluidui.Widget{ID: id, Parent: row.ID, Kind: fluidui.ButtonKind, Text: "Package for " + target.Label, Icons: fluidui.IconSlots{Leading: lucide.Package}, Variant: fluidui.Outline, Disabled: len(formats) == 0 || len(missing) > 0, Flex: &fluidui.FlexStyle{Height: fluidui.Px(30), NoShrink: true}, OnEvent: clicked(func() {
		e.ShowTargets("")
		e.console.stopFirst("package", func() { e.OnPackageTarget(targetArchitecture(target.ID), formats) })
	})}
	defs := []*fluidui.Widget{row, button}
	switch {
	case len(formats) == 0:
		button.Tooltip = "Turn on something to make, below"
	case len(missing) > 0:
		needs := e.targets.needsButton(id+":needs", missing[0])
		needs.Parent = row.ID
		defs = append(defs, needs)
	}
	return defs
}

// targetArchitecture is the one a cross build is for. Most people's Windows and Linux
// are x64, and phones arm64, whatever this computer is.
func targetArchitecture(target string) string {
	switch target {
	case "windows", "linux":
		return target + "/amd64"
	case "ios", "android":
		return target + "/arm64"
	}
	return target + "/" + runtime.GOARCH
}

// targetColumns is how many fields fit across a section.
func targetColumns(width float64) int {
	room := width - 2*targetsInset
	return max(1, min(3, int((room+targetFieldGap)/(targetFieldLeast+targetFieldGap))))
}

// fieldGrid lays fields out in rows of columns. Something that needs more than a line
// has a row of its own.
func (e *Editor) fieldGrid(id, parent string, fields []deploytargets.Field, facts targetFacts, columns int, numbers *[]fluidui.Element) []*fluidui.Widget {
	var defs []*fluidui.Widget
	var row *fluidui.Widget
	used, rows := 0, 0
	// An unfilled row keeps its fields the width of the rest.
	finish := func() {
		for ; row != nil && used < columns; used++ {
			defs = append(defs, deployBox(fmt.Sprintf("%s:pad:%d", row.ID, used), row.ID, fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}))
		}
	}
	begin := func() {
		finish()
		row = deployBox(fmt.Sprintf("%s:row:%d", id, rows), parent, fluidui.FlexStyle{Gap: targetFieldGap, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart})
		defs = append(defs, row)
		rows++
		used = 0
	}
	for _, field := range fields {
		wide := field.Kind == deploytargets.Pairs
		if row == nil || used >= columns || wide && used > 0 {
			begin()
		}
		style := fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}
		mode := editProject
		layered := facts.layered(field)
		lock, blocked := e.fieldLock(facts, field), e.targets.fieldBlocked(field)
		switch {
		case lock != "" || blocked != "":
			mode = editLocked
		case facts.configPath == "" || !facts.wake && field.Signing:
			mode = editDefaults
		}
		defs = append(defs, e.fieldWidgets(row.ID, layered, mode, lock, blocked, facts, style, numbers)...)
		used++
		if wide {
			used = columns
		}
	}
	finish()
	return defs
}

// sourceMark says where a value in force comes from, in the fewest words.
func sourceMark(layered deploytargets.Layered, mode fieldMode) string {
	if mode == editDefaults {
		if layered.Global != "" {
			return "Your default"
		}
		return ""
	}
	switch layered.Source {
	case deploytargets.FromProject:
		return "This project"
	case deploytargets.FromDefaults:
		return "From your defaults"
	}
	return ""
}

// inherited is what shows in an empty field: what would be used without it.
func inherited(layered deploytargets.Layered) string {
	if layered.Global != "" {
		return choiceLabel(layered.Field, layered.Global)
	}
	return choiceLabel(layered.Field, layered.Field.BuiltIn)
}

func choiceLabel(field deploytargets.Field, value string) string {
	for _, option := range field.Options {
		if option.Value == value {
			return option.Label
		}
	}
	return value
}

func fieldWidgetID(id string) string { return "target:field:" + id }

// fieldWidgets is one setting: its name, where its value comes from and what can be
// done about that, and the control itself.
func (e *Editor) fieldWidgets(parent string, layered deploytargets.Layered, mode fieldMode, lock, blocked string, facts targetFacts, style fluidui.FlexStyle, numbers *[]fluidui.Element) []*fluidui.Widget {
	field := layered.Field
	mark := cmpOr(lock, sourceMark(layered, mode))
	lock = cmpOr(lock, blocked)
	id := fieldWidgetID(field.ID)
	style.Direction, style.Gap = fluidui.Column, 3
	box := deployBox(id+":box", parent, style)
	head := deployBox(id+":head", box.ID, fluidui.FlexStyle{AlignItems: fluidui.AlignCenter, Gap: 6, Width: fluidui.Percent(100), Height: fluidui.Px(22), NoShrink: true})
	label := &fluidui.Widget{ID: id + ":label", Parent: head.ID, Kind: fluidui.TextKind, Text: field.Label, Size: 11, Weight: 500, Tooltip: cmpOr(lock, field.Tip), Truncate: true, Flex: &fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)}}
	defs := []*fluidui.Widget{box, head, label}
	if mark != "" {
		defs = append(defs, &fluidui.Widget{ID: id + ":source", Parent: head.ID, Kind: fluidui.TextKind, Text: mark, Size: 10, Tone: fluidui.ToneMuted, Flex: &fluidui.FlexStyle{NoShrink: true}})
	}
	for _, action := range e.fieldActions(layered, mode, facts) {
		action.Parent = head.ID
		defs = append(defs, action)
	}
	shown := layered.Project
	if mode == editDefaults {
		shown = layered.Global
	}
	commit := func(text string) { e.commitField(field, mode, facts, text) }
	disabled := mode == editLocked
	control := fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(deployFieldTall), NoShrink: true}
	placeholder := inherited(layered)
	if mode == editDefaults {
		placeholder = choiceLabel(field, field.BuiltIn)
	}
	switch field.Kind {
	case deploytargets.Choice:
		options := make([]fluidui.SelectOption, len(field.Options))
		for i, option := range field.Options {
			options[i] = fluidui.SelectOption{Value: option.Value, Label: option.Label}
		}
		element := fluidui.NewSelect(fluidui.SelectProps{Value: shown, Placeholder: placeholder, Options: options, Disabled: disabled, OnChange: commit}).ID(id)
		element.Widget.Parent, element.Widget.Flex, element.Widget.Tooltip = box.ID, &control, cmpOr(lock, field.Tip)
		defs = append(defs, element.Widget)
	case deploytargets.Switch:
		on := layered.Value == "true"
		if mode == editDefaults {
			on = layered.Global == "true"
		}
		flag := &fluidui.Widget{ID: id, Parent: head.ID, Kind: fluidui.SwitchKind, Checked: on, Disabled: disabled, Tooltip: cmpOr(lock, field.Tip), Flex: &fluidui.FlexStyle{Width: fluidui.Px(32), Height: fluidui.Px(18), NoShrink: true}}
		flag.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				commit(strconv.FormatBool(ev.Value == true))
			}
		}
		defs = append(defs, flag)
	case deploytargets.Number:
		options := fluidui.NumberInputOptions{ID: id, Parent: box.ID, Label: field.Label, Placeholder: placeholder, Tooltip: cmpOr(lock, field.Tip), Disabled: disabled, AllowEmpty: true, Value: fluidui.NumberValue{Empty: true}, Min: fluidui.NumberLimit(float64(field.Min)), Max: fluidui.NumberLimit(float64(field.Max)), Flex: &control}
		if number, err := strconv.Atoi(shown); err == nil {
			options.Value = fluidui.NumberValue{Number: float64(number)}
		}
		if number, err := strconv.Atoi(field.BuiltIn); err == nil {
			options.Default = float64(number)
		} else if field.Min > 0 {
			options.Default = float64(field.Min)
		}
		options.OnCommit = func(next fluidui.NumberValue) {
			if next.Empty {
				commit("")
				return
			}
			commit(strconv.Itoa(int(next.Number)))
		}
		*numbers = append(*numbers, fluidui.NewNumberInput(options).ID(id))
	default:
		kind, height := fluidui.InputKind, deployFieldTall
		if field.Kind == deploytargets.Pairs {
			kind, height = fluidui.TextareaKind, targetAreaTall
		}
		control.Height = fluidui.Px(height)
		kept := shown
		input := &fluidui.Widget{ID: id, Parent: box.ID, Kind: kind, Text: shown, Placeholder: placeholder, Disabled: disabled, Invalid: missingFile(field, shown, facts), Tooltip: cmpOr(lock, field.Tip), Flex: &control}
		input.OnEvent = func(ev fluidui.Event) {
			w, ok := e.UI.Lookup(id)
			if !ok || ev.Type != fluidui.Commit && ev.Type != fluidui.Blur || w.Text == kept {
				return
			}
			kept = w.Text
			commit(w.Text)
		}
		defs = append(defs, input)
	}
	return defs
}

// missingFile reports a path that leads nowhere, which is better said here than by a
// build. A file of the person's own may be somewhere only a build machine has it, so
// this marks the field and stops nothing.
func missingFile(field deploytargets.Field, value string, facts targetFacts) bool {
	if field.Kind != deploytargets.Path || value == "" {
		return false
	}
	if !filepath.IsAbs(value) {
		if facts.directory == "" {
			return false
		}
		value = filepath.Join(facts.directory, filepath.FromSlash(value))
	}
	_, err := os.Stat(value)
	return err != nil
}

func cmpOr(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// fieldActions is what can be done about where a value comes from. There is no more
// than a person can use: an inherited value can be pinned to the project, and a project
// value can go back, or become the default for every project.
func (e *Editor) fieldActions(layered deploytargets.Layered, mode fieldMode, facts targetFacts) []*fluidui.Widget {
	if mode != editProject {
		return nil
	}
	field := layered.Field
	id := fieldWidgetID(field.ID)
	action := func(name string, icon lucide.Icon, tip string, do func()) *fluidui.Widget {
		return &fluidui.Widget{ID: id + ":" + name, Kind: fluidui.ButtonKind, Variant: fluidui.Ghost, Icons: fluidui.IconSlots{Leading: icon}, Tooltip: tip, Flex: &fluidui.FlexStyle{Width: fluidui.Px(targetActionWide), Height: fluidui.Px(22), NoShrink: true}, OnEvent: clicked(do)}
	}
	var actions []*fluidui.Widget
	switch layered.Source {
	case deploytargets.FromDefaults:
		actions = append(actions, action("pin", lucide.Pin, "Set in this project, so that changing your defaults leaves it", func() { e.commitField(field, mode, facts, layered.Global) }))
	case deploytargets.FromProject:
		back := "Use what is built in"
		if layered.Global != "" {
			back = "Use your default: " + choiceLabel(field, layered.Global)
		}
		actions = append(actions, action("inherit", lucide.Undo2, back, func() { e.clearField(field, facts) }))
		if len(field.Global) > 0 && layered.Project != layered.Global {
			actions = append(actions, action("default", lucide.BookmarkPlus, "Save as your default for all projects", func() { e.saveDefault(field, facts, layered.Project) }))
		}
	}
	return actions
}

func (e *Editor) commitField(field deploytargets.Field, mode fieldMode, facts targetFacts, text string) {
	e.targets.dirty, e.deployDirty = true, true
	if mode == editDefaults {
		e.saveDefault(field, facts, text)
		return
	}
	if strings.TrimSpace(text) == "" {
		e.clearField(field, facts)
		return
	}
	var err error
	switch key, kept := dmgKept[field.ID]; {
	case kept && facts.design != "":
		if err = setDesignValue(facts.directory, facts.design, key, text); err == nil {
			e.Status = "Saved " + facts.design
			return
		}
	case facts.wake:
		err = e.recordConfig("Set "+field.Label, facts.configPath, func() error { return setTargetValue(facts.configPath, field, text) })
	default:
		err = e.recordConfig("Set "+field.Label, facts.configPath, func() error { return writeBuildInfo(facts.configPath, "maintainer", text) })
	}
	if err != nil {
		e.report(err)
		return
	}
	e.Status = "Saved " + configName(facts.configPath)
}

func (e *Editor) clearField(field deploytargets.Field, facts targetFacts) {
	e.targets.dirty, e.deployDirty = true, true
	var err error
	switch key, kept := dmgKept[field.ID]; {
	case kept && facts.design != "":
		if err = setDesignValue(facts.directory, facts.design, key, ""); err == nil {
			e.Status = "Saved " + facts.design
			return
		}
	case facts.wake:
		err = e.recordConfig("Clear "+field.Label, facts.configPath, func() error { return clearTargetValue(facts.configPath, field) })
	default:
		err = e.recordConfig("Clear "+field.Label, facts.configPath, func() error { return writeBuildInfo(facts.configPath, "maintainer", "") })
	}
	if err != nil {
		e.report(err)
		return
	}
	e.Status = "Saved " + configName(facts.configPath)
}

// saveDefault puts a value in the person's defaults, or takes it out when there is
// nothing to save. A file named from a project is named in full, because the defaults
// are read from every project.
func (e *Editor) saveDefault(field deploytargets.Field, facts targetFacts, text string) {
	e.targets.dirty, e.deployDirty = true, true
	var value any
	if strings.TrimSpace(text) != "" {
		var err error
		if value, err = deploytargets.ValueOf(field.Kind, text); err != nil {
			e.report(err)
			return
		}
		if path, isPath := value.(string); isPath && field.Kind == deploytargets.Path && !filepath.IsAbs(path) && !strings.HasPrefix(path, "~/") && facts.directory != "" {
			value = filepath.Join(facts.directory, filepath.FromSlash(path))
		}
	}
	if err := defaults.SetValue(value, field.Global...); err != nil {
		e.report(err)
		return
	}
	e.Status = "Saved to your defaults"
}

// defaultsPageWidgets is every default in one place, with what is built in beneath it.
func (e *Editor) defaultsPageWidgets(numbers *[]fluidui.Element) []*fluidui.Widget {
	facts := e.readTargetFacts()
	var defs []*fluidui.Widget
	if facts.problem != "" {
		defs = append(defs, deployNote("target:problem", targetsForm, facts.problem, deployProblem))
	}
	path, _ := defaults.GetDefaultsPath()
	if home, err := os.UserHomeDir(); err == nil {
		if rest, found := strings.CutPrefix(path, home+string(filepath.Separator)); found {
			path = "~/" + filepath.ToSlash(rest)
		}
	}
	defs = append(defs, deployNote("target:defaults-note", targetsForm, "For every project, unless a project sets its own. Saved to "+path, deployMuted))
	columns := targetColumns(e.targets.width)
	identity := deploytargets.Target{ID: "identity", Label: "You", Sections: []deploytargets.Section{{Fields: deploytargets.Identity}}}
	for _, target := range append([]deploytargets.Target{identity}, deploytargets.Targets()...) {
		var fields []deploytargets.Field
		for _, section := range target.Sections {
			for _, field := range section.Fields {
				if len(field.Global) > 0 {
					fields = append(fields, field)
				}
			}
		}
		id := "target:defaults:" + target.ID
		box := deployBox(id, targetsForm, fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Width: fluidui.Percent(100)})
		defs = append(defs, box)
		defs = append(defs, sectionHead(id, box.ID, target.Label)...)
		for i, chunk := range chunkFields(fields, columns) {
			defs = append(defs, e.defaultsRow(fmt.Sprintf("%s:row:%d", id, i), box.ID, chunk, facts, columns, numbers)...)
		}
	}
	return defs
}

func chunkFields(fields []deploytargets.Field, size int) [][]deploytargets.Field {
	var chunks [][]deploytargets.Field
	var row []deploytargets.Field
	flush := func() {
		if len(row) > 0 {
			chunks = append(chunks, row)
			row = nil
		}
	}
	for _, field := range fields {
		if field.Kind == deploytargets.Pairs {
			flush()
			chunks = append(chunks, []deploytargets.Field{field})
			continue
		}
		if row = append(row, field); len(row) == size {
			flush()
		}
	}
	flush()
	return chunks
}

func (e *Editor) defaultsRow(id, parent string, fields []deploytargets.Field, facts targetFacts, columns int, numbers *[]fluidui.Element) []*fluidui.Widget {
	row := deployBox(id, parent, fluidui.FlexStyle{Gap: targetFieldGap, Width: fluidui.Percent(100), AlignItems: fluidui.AlignStart})
	defs := []*fluidui.Widget{row}
	style := fluidui.FlexStyle{Grow: 1, Basis: fluidui.Px(0), MinWidth: fluidui.Px(0)}
	for _, field := range fields {
		layered := deploytargets.Resolve(field, "", false, facts.global)
		defs = append(defs, e.fieldWidgets(row.ID, layered, editDefaults, "", "", facts, style, numbers)...)
	}
	for used := len(fields); used < columns && fields[0].Kind != deploytargets.Pairs; used++ {
		defs = append(defs, deployBox(fmt.Sprintf("%s:pad:%d", id, used), row.ID, style))
	}
	return defs
}
