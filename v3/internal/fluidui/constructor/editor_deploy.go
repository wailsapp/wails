package constructor

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/defaults"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	deployScroll  = "deploy:scroll"
	deployForm    = "deploy:form"
	deployActions = "deploy:actions" // Build and Package, at the foot of the panel
	deployBuild   = "deploy:build-app"
	deployPackage = "deploy:package-app"

	deployPanelWidth  = 340.
	deployInset       = 16.
	deployColumnLeast = 300. // the form splits into columns that stay at least this wide
	deployColumnMost  = 420. // and that stop at this, so that a field stays one thing to read
	deployColumnGap   = 28.
	deploySectionGap  = 20.
	deployRowGap      = 10.
	deployVersionWide = 96.
	deployFieldTall   = 32.
	deployTextTall    = 56. // two lines
	deployActionsTall = 56.
)

// mountDeploy makes the Deploy panel. What it holds is built when the workspace is
// shown, because the identity may have been changed outside Constructor since. Build
// and Package are at its foot, under what they make and out of the scroll, so they are
// there however far down the form has gone. Being the panel's, not the navbar's, the
// bar is the same on every stage.
func (e *Editor) mountDeploy(host string) error {
	if err := e.add(&fluidui.Widget{ID: deployScroll, Parent: host, Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, 4)}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: deployForm, Parent: deployScroll, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: &fluidui.FlexStyle{Width: fluidui.Px(4), Height: fluidui.Px(4)}}); err != nil {
		return err
	}
	if err := e.add(&fluidui.Widget{ID: deployActions, Parent: host, Kind: fluidui.CustomKind, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, 4), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
		r.Fill(fluidui.Rect{X: b.X, Y: b.Y, W: b.W, H: 1}, 0, r.Theme.Border)
	}}); err != nil {
		return err
	}
	for _, button := range []struct {
		id, text, icon string
		variant        fluidui.Variant
		action         func()
	}{
		{deployBuild, "Build", "hammer", fluidui.Outline, func() { e.ShowTargets(""); e.console.stopFirst("build", e.OnBuild) }},
		{deployPackage, "Package", "package", fluidui.Default, func() { e.ShowTargets(""); e.console.stopFirst("package", e.packageProject) }},
	} {
		action := button.action
		if err := e.add(&fluidui.Widget{ID: button.id, Parent: host, Kind: fluidui.ButtonKind, Text: button.text, Icon: button.icon, Tooltip: deployTips[button.id], Variant: button.variant, Bounds: fluidui.Rect{W: 4, H: 4}, Flex: absolute(0, 0, 4, 4), OnEvent: clicked(action)}); err != nil {
			return err
		}
	}
	return nil
}

// deployTips say what the panel's buttons make.
var deployTips = map[string]string{
	deployBuild:   "Build the app for this computer, without packaging it",
	deployPackage: "Make the app and what Package makes, above",
}

// layoutDeploy fits the panel, and asks for the form again if its width changed.
func (e *Editor) layoutDeploy(b fluidui.Rect) {
	foot := b.H - deployActionsTall
	place(e.widgets[deployScroll], 0, 0, b.W, foot)
	place(e.widgets[deployActions], 0, foot, b.W, deployActionsTall)
	// Two halves, Package the wider of them at the end, where the eye finishes.
	room := max(0, b.W-2*deployInset-8)
	build := min(room/2, max(room*.4, e.buttonWidth("Build")+30))
	place(e.widgets[deployBuild], deployInset, foot+(deployActionsTall-32)/2, build, 32)
	place(e.widgets[deployPackage], deployInset+build+8, foot+(deployActionsTall-32)/2, room-build, 32)
	if b.W != e.deployWidth {
		e.deployWidth = b.W
		e.deployDirty = true
	}
}

// tickDeploy rebuilds the form between events, and only for the workspace showing it.
func (e *Editor) tickDeploy() bool {
	if e.stage == stageDeploy && !e.targets.started {
		e.checkTools()
	}
	if !e.deployDirty || e.stage != stageDeploy || e.deployWidth <= 0 {
		return false
	}
	e.deployDirty = false
	focused := e.UI.Focused()
	root := &fluidui.Widget{ID: deployForm, Parent: deployScroll, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Width: fluidui.Px(e.deployWidth), Padding: fluidui.AllEdges(deployInset), Gap: deployColumnGap}}
	e.reportBuild(e.UI.Replace(deployForm, append([]*fluidui.Widget{root}, e.deployWidgets(e.deployWidth)...)...))
	e.widgets[deployForm] = root
	if strings.HasPrefix(focused, "settings:") {
		e.UI.RestoreFocus(focused)
	}
	return true
}

// deployIdentity is what the form shows and where its values live: wails.yaml or
// build/config.yml when the project has one, and the view's own settings otherwise.
func (e *Editor) deployIdentity() (configPath string, values map[string]string, settings viewdoc.ProjectSettings, problem string) {
	settings, err := e.Document.Project.Settings()
	if err != nil {
		return "", nil, settings, "Could not read project settings: " + err.Error()
	}
	configPath = buildConfigPath(e.Path)
	if configPath == "" {
		return "", nil, settings, ""
	}
	values, err = readBuildInfo(configPath)
	if err != nil {
		problem = "Could not read " + configName(configPath) + ": " + err.Error()
	}
	settings.Identity = viewdoc.AppIdentity{ProductName: values["productName"], CompanyName: values["companyName"], ProductIdentifier: values["productIdentifier"], Version: values["version"], Description: values["description"]}
	return configPath, values, settings, problem
}

// deployColumns is how many columns of the form fit a panel, and how wide each is. The
// stage's own arrangement has one; the others are for a panel someone has widened.
func deployColumns(width float64) (int, float64) {
	room := width - 2*deployInset
	count := int((room + deployColumnGap) / (deployColumnLeast + deployColumnGap))
	count = max(1, min(count, 3))
	return count, max(1, min(deployColumnMost, (room-float64(count-1)*deployColumnGap)/float64(count)))
}

// deployBox is a flexible container in the form.
func deployBox(id, parent string, style fluidui.FlexStyle) *fluidui.Widget {
	return &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.FlexKind, Flex: &style}
}

// deployNote is a line of the form that may need more than one when the panel is
// narrow or the words are someone's error, which are not cut off.
func deployNote(id, parent, content string, ink func(fluidui.Theme) color.NRGBA) *fluidui.Widget {
	const size, leading = 11., 16.
	note := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, Text: content, Size: size, Weight: 400, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), MinHeight: fluidui.Px(leading)}}
	note.MeasureWrappedText(size, 400, leading, fluidui.Edges{})
	note.Paint = func(r *fluidui.Renderer, b fluidui.Rect) {
		for i, line := range r.WrapText(note.Text, b.W, size, 400) {
			r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*leading, W: b.W, H: leading}, line, size, 400, ink(r.Theme), false)
		}
	}
	return note
}

func deployMuted(t fluidui.Theme) color.NRGBA   { return t.MutedForeground }
func deployWarning(t fluidui.Theme) color.NRGBA { return t.Foreground } // read before the muted notes under it
func deployProblem(t fluidui.Theme) color.NRGBA { return t.Destructive }

// deployWidgets is the form, in the order a person goes through it: what the app is
// called and looks like, what Package makes of it, and the details that are set once.
func (e *Editor) deployWidgets(width float64) []*fluidui.Widget {
	configPath, values, settings, problem := e.deployIdentity()
	count, across := deployColumns(width)
	var defs []*fluidui.Widget
	columns := make([]string, count)
	for i := range columns {
		columns[i] = fmt.Sprintf("deploy:column:%d", i)
		defs = append(defs, deployBox(columns[i], deployForm, fluidui.FlexStyle{Direction: fluidui.Column, Gap: deploySectionGap, Width: fluidui.Px(across), NoShrink: true}))
	}
	first, second, third := columns[0], columns[min(1, count-1)], columns[0]
	if count == 3 {
		third = columns[2]
	}
	// Each section is one child of a column, so that the gap between sections is the
	// column's and a section can go on being moved between columns as a whole.
	identity := deployBox("deploy:identity", first, fluidui.FlexStyle{Direction: fluidui.Column, Gap: deployRowGap, Width: fluidui.Percent(100)})
	details := deployBox("deploy:details", third, fluidui.FlexStyle{Direction: fluidui.Column, Gap: deployRowGap, Width: fluidui.Percent(100)})
	issues := identityIssues(settings)
	field := func(key string, parent string, style fluidui.FlexStyle) []*fluidui.Widget {
		for _, f := range identityFields {
			if f.key != key {
				continue
			}
			shown := ""
			if configPath != "" {
				shown = values[f.key]
			} else if f.value != nil {
				shown = *f.value(&settings.Identity)
			}
			return e.deployField(parent, f, shown, configPath, style, slices.ContainsFunc(issues, func(issue string) bool { return strings.HasPrefix(issue, "config."+f.key) }))
		}
		return nil
	}
	whole := fluidui.FlexStyle{Width: fluidui.Percent(100)}
	names := deployBox("deploy:names", identity.ID, fluidui.FlexStyle{Direction: fluidui.Column, Gap: deployRowGap, Grow: 1, MinWidth: fluidui.Px(0)})
	if configPath != "" {
		// The icon beside the names it goes with: the one thing here that is a picture.
		top := deployBox("deploy:top", identity.ID, fluidui.FlexStyle{Gap: 14, Width: fluidui.Percent(100)})
		names.Parent = top.ID
		defs = append(defs, identity, top)
		defs = append(defs, e.iconWidgets(top.ID, configDirectory(configPath))...)
	} else {
		defs = append(defs, identity)
	}
	defs = append(defs, names)
	defs = append(defs, field("productName", names.ID, whole)...)
	company := field("companyName", names.ID, whole)
	if global, err := defaults.Load(); err == nil && len(company) > 0 {
		// What a project leaves out comes from the person's defaults, as for a target.
		company[len(company)-1].Placeholder = global.Author.Company
	}
	defs = append(defs, company...)
	ids := deployBox("deploy:ids", identity.ID, fluidui.FlexStyle{Gap: deployRowGap, Width: fluidui.Percent(100)})
	defs = append(defs, ids)
	defs = append(defs, field("productIdentifier", ids.ID, fluidui.FlexStyle{Grow: 1, MinWidth: fluidui.Px(0)})...)
	defs = append(defs, field("version", ids.ID, fluidui.FlexStyle{Width: fluidui.Px(deployVersionWide), NoShrink: true})...)
	if problem != "" {
		defs = append(defs, deployNote("settings:config-error", identity.ID, problem, deployProblem))
	}
	for i, issue := range issues {
		defs = append(defs, deployNote(fmt.Sprintf("settings:issue:%d", i), identity.ID, issue, deployProblem))
	}
	if configPath != "" {
		if notes := e.iconNotes(identity.ID, configDirectory(configPath)); notes != nil {
			defs = append(defs, notes...)
		}
		defs = append(defs, e.packageWidgets(second, configDirectory(configPath), configPath, e.toolSystem())...)
	}
	defs = append(defs, details, &fluidui.Widget{ID: "settings:details", Parent: details.ID, Kind: fluidui.TextKind, Text: "Details", Size: 12, Weight: 600})
	defs = append(defs, field("description", details.ID, whole)...)
	if configPath != "" {
		defs = append(defs, deployNote("settings:saved-note", details.ID, "Saved to "+configName(configPath)+" as you leave a field.", deployMuted))
	}
	return defs
}

// identityIssues keeps what is wrong with the identity beside it. Everything else
// Diagnostics finds is about the theme, which stays in the Inspector.
func identityIssues(settings viewdoc.ProjectSettings) []string {
	var issues []string
	for _, issue := range settings.Diagnostics() {
		if strings.HasPrefix(issue, "config.productName") || strings.HasPrefix(issue, "config.companyName") ||
			strings.HasPrefix(issue, "config.productIdentifier") || strings.HasPrefix(issue, "config.version") {
			issues = append(issues, issue)
		}
	}
	return issues
}

// deployField is one value, written as a whole when the field is left or Enter is
// pressed, so that half-typed text never reaches a file.
func (e *Editor) deployField(parent string, field identityField, value, configPath string, style fluidui.FlexStyle, invalid bool) []*fluidui.Widget {
	height := deployFieldTall
	if field.kind == fluidui.TextareaKind {
		height = deployTextTall
	}
	style.Direction, style.Gap = fluidui.Column, 3
	box := deployBox(field.id+":box", parent, style)
	label := &fluidui.Widget{ID: field.id + ":label", Parent: box.ID, Kind: fluidui.TextKind, Text: field.label, Size: 11, Weight: 500, Flex: &fluidui.FlexStyle{Height: fluidui.Px(16), NoShrink: true}}
	shown := value
	input := &fluidui.Widget{ID: field.id, Parent: box.ID, Kind: field.kind, Text: value, Invalid: invalid, Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Px(height), NoShrink: true}, OnEvent: func(ev fluidui.Event) {
		w, ok := e.UI.Lookup(field.id)
		if !ok || ev.Type != fluidui.Commit && ev.Type != fluidui.Blur || w.Text == shown {
			return
		}
		shown = w.Text
		e.commitIdentity(field, w.Text, configPath)
	}}
	return []*fluidui.Widget{box, label, input}
}

func (e *Editor) commitIdentity(field identityField, value, configPath string) {
	e.deployDirty = true
	if field.key == "productName" {
		e.tour.mark("named")
	}
	if configPath != "" {
		old := ""
		if values, err := readBuildInfo(configPath); err == nil {
			old = values[field.key]
		}
		if err := e.recordConfig(field.undo, configPath, func() error { return writeBuildInfo(configPath, field.key, value) }); err != nil {
			e.report(err)
			return
		}
		renamed := field.key == "productName" && e.windowsFollowName(old, value)
		e.Status = "Saved " + configName(configPath)
		if renamed {
			e.Status += " · the window is called " + value + " too"
		}
		return
	}
	if field.value != nil {
		e.report(e.Document.UpdateSettings(field.undo, func(s *viewdoc.ProjectSettings) { *field.value(&s.Identity) = value }))
	}
}

// windowsFollowName renames the windows of the open view still called by the product's
// old name, which is how a new project names its window: the name people see goes on
// the window too. A window given a name of its own keeps it. The view is saved with the
// name, as the name is, unless it has other unsaved changes, which Save then saves.
func (e *Editor) windowsFollowName(old, name string) bool {
	if old == "" || old == name || e.start != nil || !viewdoc.IsViewFile(e.Path) {
		return false
	}
	doc := e.Document
	clean := !doc.Dirty()
	renamed := false
	for _, window := range doc.Project.Windows {
		if window.Title != old {
			continue
		}
		if err := doc.SetWindowTitle(window.ID, name); err != nil {
			e.report(err)
			return renamed
		}
		renamed = true
	}
	if renamed && clean {
		if err := e.SaveProject(e.Path); err != nil {
			e.report(err)
		}
	}
	if renamed {
		e.sceneDirty, e.inspectorDirty = true, true
	}
	return renamed
}
