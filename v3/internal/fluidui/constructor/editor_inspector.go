package constructor

import (
	"cmp"
	"encoding/json"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// buildInspectorPage builds the page; buildInspector shows why when it cannot.
func (e *Editor) buildInspectorPage() error {
	if viewdoc.IsViewFile(e.Path) && (e.inspectorTab == "Logic" || e.inspectorTab == "Database") {
		e.inspectorTab = "Properties"
	}
	e.keepComponentTab()
	parent := inspectorBody
	e.inspectorHead = 0
	width := e.panelWidth("inspector")
	if page, ok := e.addedInspectorPage(e.inspectorTab); ok {
		return e.buildAddedInspector(page, parent, width)
	}
	if len(e.Document.SelectedIDs()) > 1 && e.inspectorTab != "Project" && e.inspectorTab != "History" && e.inspectorTab != componentTabLabel {
		return e.buildMultiInspector(parent, width)
	}
	if e.inspectorTab == "Project" {
		return e.buildProjectInspector(parent, width)
	}
	if e.inspectorTab == componentTabLabel {
		return e.buildComponentInspector(parent, width)
	}
	if e.inspectorTab == "Logic" {
		return e.buildLogicInspector(parent, width)
	}
	if e.inspectorTab == "Database" {
		return e.buildDatabaseInspector(parent, width)
	}
	if e.inspectorTab == "History" {
		return e.buildHistoryInspector(parent, width)
	}
	if e.ProjectAnalysis != nil && (e.inspectorTab == "Analysis" || e.Document.Node(e.Document.Selected) == nil) {
		return e.buildAnalysisInspector(parent, width)
	}
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	node := e.Document.Node(e.Document.Selected)
	if node == nil {
		root.Flex.Height = fluidui.Px(1)
		return e.installInspector(defs)
	}
	title := node.Name
	if title == "" {
		title = node.Type
	}
	// Not shown, as the canvas shows what is selected, but automation reads them.
	defs = append(defs, &fluidui.Widget{ID: "inspector:title", Parent: root.ID, Kind: fluidui.TextKind, Text: title, Hidden: true, Size: 17, Weight: 600, Flex: absolute(0, 0, width, 26)}, &fluidui.Widget{ID: "inspector:type", Parent: root.ID, Kind: fluidui.TextKind, Text: node.Type + " · " + node.ID, Hidden: true, Size: 11, Flex: absolute(0, 28, width, 20)})
	y := 0.0
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	defs = append(defs, e.inspectorFields(root.ID, node, width, &y)...)
	for i, issue := range e.Issues {
		if issue.NodeID == node.ID {
			defs = append(defs, &fluidui.Widget{ID: fmt.Sprintf("inspector:issue:%d", i), Parent: root.ID, Kind: fluidui.TextKind, Text: issue.Message, Size: 11, Flex: absolute(0, y, width, 42)})
			y += 46
		}
	}
	root.Bounds.X = 0
	root.Flex.Width = fluidui.Percent(100)
	fitInspectorFields(defs[1:])
	root.Flex.Height = fluidui.Px(y + 16)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

func (e *Editor) buildProjectInspector(parent string, width float64) error {
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	addText := func(id, text string, size float64, height float64, weight int) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, y, width, height)})
		y += height + 3
	}
	y = 0
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	settings, settingsErr := e.Document.Project.Settings()
	update := func(label string, change func(*viewdoc.ProjectSettings)) {
		err := e.Document.UpdateSettings(label, change)
		e.report(err)
		if err == nil {
			e.sceneDirty = true
		}
	}
	addInput := func(id, label, value string, kind fluidui.Kind, change func(string)) {
		defs = append(defs, &fluidui.Widget{ID: id + ":label", Parent: root.ID, Kind: fluidui.TextKind, Text: label, Size: 11, Weight: 500, Flex: absolute(0, y, width, 18)})
		y += 21
		height := 32.0
		if kind == fluidui.TextareaKind {
			height = 76
		}
		field := &fluidui.Widget{ID: id, Parent: root.ID, Kind: kind, Text: value, Flex: absolute(0, y, width, height)}
		field.OnEvent = func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				change(fmt.Sprint(ev.Value))
			}
		}
		defs = append(defs, field)
		y += height + 14
	}
	// addCommitted is addInput for a value that takes effect as a whole. Restyling
	// rebuilds this panel, which would take half-typed text out of the field.
	addCommitted := func(id, label, value string, kind fluidui.Kind, commit func(string)) {
		addInput(id, label, value, kind, func(string) {})
		shown := value
		defs[len(defs)-1].OnEvent = func(ev fluidui.Event) {
			field, ok := e.UI.Lookup(id)
			if ok && (ev.Type == fluidui.Commit || ev.Type == fluidui.Blur) && field.Text != shown {
				shown = field.Text
				e.inspectorFocus = e.UI.Focused()
				commit(field.Text)
			}
		}
	}
	// restyle is update for what the canvas draws with.
	restyle := func(label string, change func(*viewdoc.ProjectSettings)) {
		update(label, change)
		if _, err := e.reloadStyle(); err != nil {
			e.Status = err.Error()
		}
	}
	if settingsErr != nil {
		addText("settings:error", "Could not read project settings: "+settingsErr.Error(), 11, 42, 400)
	} else {
		configPath := buildConfigPath(e.Path)
		if e.stagesAvailable() {
			addText("settings:identity-moved", "The app's name, version and identifier are in Deploy.", 11, 34, 400) // two lines at the narrowest
			defs = append(defs, &fluidui.Widget{ID: "settings:open-deploy", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Open Deploy", Variant: fluidui.Outline, Flex: absolute(0, y, width, 32), OnEvent: func(ev fluidui.Event) {
				if ev.Type == fluidui.Click {
					e.ShowStage(stageDeploy)
				}
			}})
			y += 46
		} else {
			// A project of this kind has no Deploy workspace to hold these.
			addText("settings:identity", "Application", 12, 24, 600)
			for _, field := range identityFields {
				addInput(field.id, field.label, *field.value(&settings.Identity), field.kind, func(value string) {
					update(field.undo, func(s *viewdoc.ProjectSettings) { *field.value(&s.Identity) = value })
				})
			}
		}
		// What these would say is declared in build/config.yml for a view's project.
		if configPath == "" {
			addText("settings:associations", "Opened files and links", 12, 24, 600)
			addAssociationList := func(id, label, addLabel string, values []string, apply func(*viewdoc.ProjectSettings, []string)) {
				rows := make([][]string, len(values))
				items := make([]any, len(values))
				for i, value := range values {
					rows[i] = []string{value}
					items[i] = value
				}
				defs = append(defs, &fluidui.Widget{ID: id + ":label", Parent: root.ID, Kind: fluidui.TextKind, Text: fmt.Sprintf("%s · %d", label, len(values)), Size: 11, Weight: 500, Flex: absolute(0, y, width, 18)})
				y += 21
				fields := fluidui.ListEditorWidgets(id, root.ID, fluidui.ListEditorOptions{Columns: []string{label}, Rows: rows, AddLabel: addLabel, OnChange: func(edit fluidui.ListEdit) {
					next, focus, err := editPropertyList(items, false, edit)
					if err == nil {
						converted := make([]string, len(next))
						for i, item := range next {
							converted[i] = fmt.Sprint(item)
						}
						update("Edit "+label, func(s *viewdoc.ProjectSettings) { apply(s, converted) })
					} else {
						e.report(err)
					}
					if err != nil || edit.Action == fluidui.ListCellChange {
						return
					}
					if focus < 0 {
						e.inspectorFocus = id + ":add"
					} else {
						e.inspectorFocus = fmt.Sprintf("%s:row:%d:cell:0", id, focus)
					}
					e.inspectorDirty = true
				}})
				fields[0].Flex = absolute(0, y, width, fluidui.ListEditorHeight(len(values)))
				fields[0].Flex.Direction, fields[0].Flex.Gap = fluidui.Column, 8
				defs = append(defs, fields...)
				y += fluidui.ListEditorHeight(len(values)) + 14
			}
			addAssociationList("settings:fileAssociations", "Extension", "Add file extension", settings.Identity.FileAssociations, func(s *viewdoc.ProjectSettings, values []string) {
				s.Identity.FileAssociations = values
			})
			addAssociationList("settings:urlSchemes", "Scheme", "Add URL scheme", settings.Identity.URLSchemes, func(s *viewdoc.ProjectSettings, values []string) {
				s.Identity.URLSchemes = values
			})
		}
		addText("settings:theme", "Theme", 12, 24, 600)
		defs = append(defs, &fluidui.Widget{ID: "settings:family:label", Parent: root.ID, Kind: fluidui.TextKind, Text: "Look", Size: 11, Weight: 500, Flex: absolute(0, y, width, 18)})
		y += 21
		defs = append(defs, e.bindingSelect(root.ID, "settings:family", cmp.Or(settings.Theme.Family, skins.Borealis), "Choose a look", e.familyOptions(settings.Theme.Family), false, width, &y, func(family string) error {
			restyle("Set look", func(s *viewdoc.ProjectSettings) { s.Theme.Family = family })
			return nil
		}))
		y += 8
		if file := e.themeFilePath(settings.Theme.Family); file != "" {
			defs = append(defs, e.themeFileWidgets(root.ID, file, width, &y, func() {
				if current, err := e.Document.Project.Settings(); err == nil && (current.Theme.Primary != "" || current.Theme.Radius != nil) {
					update("Follow the theme file", func(s *viewdoc.ProjectSettings) { s.Theme.Primary, s.Theme.Radius = "", nil })
				}
			})...)
		} else {
			defs = append(defs, &fluidui.Widget{ID: "settings:primary:label", Parent: root.ID, Kind: fluidui.TextKind, Text: "Primary colour", Size: 11, Weight: 500, Flex: absolute(0, y, width, 18)})
			y += 21
			initial, ok := viewdoc.ParseColor(settings.Theme.Primary, e.designTheme())
			if !ok {
				initial = e.designTheme().Primary
			}
			picker := fluidui.NewColorPicker(fluidui.ColorPickerOptions{Color: initial, Compact: true, OnCommit: func(c color.NRGBA) {
				value := fluidui.FormatHexColor(c, false)
				restyle("Set primary colour", func(s *viewdoc.ProjectSettings) { s.Theme.Primary = value })
			}})
			fields := picker.Widgets(e.UI, "settings:primary", root.ID)
			fields[0].Flex = absolute(0, y, width, 32)
			fields[0].Flex.Direction, fields[0].Flex.Gap = fluidui.Row, 6
			defs = append(defs, fields...)
			y += 46
			radius := ""
			if settings.Theme.Radius != nil {
				radius = strconv.FormatFloat(*settings.Theme.Radius, 'f', -1, 64)
			}
			addCommitted("settings:radius", "Corner radius", radius, fluidui.InputKind, func(value string) {
				if strings.TrimSpace(value) == "" {
					restyle("Clear corner radius", func(s *viewdoc.ProjectSettings) { s.Theme.Radius = nil })
					return
				}
				number, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
				if err != nil || !viewdoc.Finite(number) || number < 0 || number > 16384 {
					e.Status = "Corner radius: enter a finite number between 0 and 16384"
					return
				}
				restyle("Set corner radius", func(s *viewdoc.ProjectSettings) { s.Theme.Radius = &number })
			})
			defs[len(defs)-1].Placeholder = strconv.FormatFloat(e.familyRadius(settings.Theme.Family), 'f', -1, 64)
		}
		defs = append(defs, e.lightWidgets(root.ID, settings.Theme, width, &y)...)
		addText("settings:note", "Unknown config and theme fields are preserved.", 10, 32, 400)
		for i, issue := range settings.Diagnostics() {
			addText(fmt.Sprintf("settings:issue:%d", i), issue, 11, 36, 400)
		}
	}
	defs = append(defs, e.projectFileWidgets(root.ID, width, &y)...)
	e.addUnusedMembers(&defs, root.ID, width, &y)
	defs = append(defs, e.windowSizeInspectorWidgets(root.ID, width, &y)...)
	root.Bounds.X = 0
	root.Flex.Width = fluidui.Percent(100)
	fitInspectorFields(defs[1:])
	root.Flex.Height = fluidui.Px(y + 16)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus(e.inspectorFocus)
		e.inspectorFocus = ""
	}
	return nil
}

// familyOptions lists the looks the project can choose. A name that no longer
// resolves stays, because a Select must hold its value and the status bar says why.
func (e *Editor) familyOptions(current string) []fluidui.SelectOption {
	names := skins.Families(os.DirFS(filepath.Dir(e.Path)), ".")
	if current != "" && !slices.Contains(names, current) {
		names = append(names, current)
	}
	options := make([]fluidui.SelectOption, len(names))
	for i, name := range names {
		options[i] = fluidui.SelectOption{Value: name, Label: capitalized(name)}
	}
	return options
}

// familyRadius is the corner radius the family has of its own, which is what an
// empty field means.
func (e *Editor) familyRadius(name string) float64 {
	family, err := skins.Resolve(os.DirFS(filepath.Dir(e.Path)), ".", name)
	if err != nil {
		return e.designTheme().Radius
	}
	return family.Light.Radius
}

func (e *Editor) buildAnalysisInspector(parent string, width float64) error {
	a := e.ProjectAnalysis
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	add := func(id, text string, size float64, height float64, weight int) {
		defs = append(defs, &fluidui.Widget{ID: id, Parent: root.ID, Kind: fluidui.TextKind, Text: text, Size: size, Weight: weight, Flex: absolute(0, y, width, height)})
		y += height + 3
	}
	// With nothing selected this is what shows on any tab, and the strip says so.
	asked := e.inspectorTab
	e.inspectorTab = "Analysis"
	defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	e.inspectorTab = asked
	if e.Document.Node(e.Document.Selected) != nil {
		defs = append(defs, &fluidui.Widget{ID: "analysis:design", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Design inspector", Variant: fluidui.Ghost, Flex: absolute(0, y, width, 28), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.inspectorTab = "Properties"
				e.inspectorFocus = "inspector:tab:Properties"
				e.inspectorDirty = true
			}
		}})
		y += 31
	}
	add("analysis:directory-label", "Project directory", 10, 18, 500)
	defs = append(defs, &fluidui.Widget{ID: "analysis:directory", Parent: root.ID, Kind: fluidui.InputKind, Text: e.AnalysisDirectory, Tooltip: "Path to the existing Wails project to inspect", Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.AnalysisDirectory = fmt.Sprint(ev.Value)
		}
	}})
	y += 34
	add("analysis:module", "Module: "+analysisValue(a.ModulePath), 11, 24, 500)
	add("analysis:wails", "Wails: "+analysisValue(a.WailsVersion), 11, 24, 500)
	add("analysis:scan", fmt.Sprintf("Scanned %d files · read only", a.FilesScanned), 11, 24, 500)
	for _, config := range a.ConfigFiles {
		add("analysis:config:"+config, "Config: "+config, 11, 24, 500)
	}
	configKeys := make([]string, 0, len(a.AppConfig))
	for key := range a.AppConfig {
		configKeys = append(configKeys, key)
	}
	sort.Strings(configKeys)
	for _, key := range configKeys {
		add("analysis:config-value:"+key, key+": "+a.AppConfig[key], 10, 22, 400)
	}
	add("analysis:services-title", fmt.Sprintf("Services (%d)", len(a.Services)), 13, 24, 600)
	for i, service := range a.Services {
		add(fmt.Sprintf("analysis:service:%d", i), service.Name+" · "+service.Package, 12, 24, 500)
		for j, method := range service.Methods {
			add(fmt.Sprintf("analysis:service:%d:method:%d", i, j), fmt.Sprintf("  %s · %s:%d", method.Name, method.SourceFile, method.Line), 10, 22, 400)
		}
	}
	add("analysis:events-title", fmt.Sprintf("Events (%d)", len(a.Events)), 13, 24, 600)
	for i, event := range a.Events {
		add(fmt.Sprintf("analysis:event:%d", i), fmt.Sprintf("%s · %s:%d · %s", event.Name, event.SourceFile, event.Line, event.Kind), 10, 22, 500)
		for j, usage := range event.Usages {
			add(fmt.Sprintf("analysis:event:%d:usage:%d", i, j), fmt.Sprintf("  %s · %s:%d", usage.Kind, usage.SourceFile, usage.Line), 9, 20, 400)
		}
	}
	if len(a.Warnings) > 0 {
		add("analysis:warnings-title", fmt.Sprintf("Warnings (%d)", len(a.Warnings)), 13, 24, 600)
	}
	for i, warning := range a.Warnings {
		add(fmt.Sprintf("analysis:warning:%d", i), warning, 10, 32, 400)
	}
	defs = append(defs, &fluidui.Widget{ID: "analysis:import", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Import service and event references", Variant: fluidui.Outline, Flex: absolute(0, y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Click {
			return
		}
		err := e.Document.edit("Import Wails project references", func(next *Document) error { return ImportProjectAnalysis(next.Project, a) })
		e.report(err)
		e.inspectorDirty = true
	}})
	y += 38
	if e.OnAnalyze != nil {
		defs = append(defs, &fluidui.Widget{ID: "analysis:rescan", Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Analyse directory", Variant: fluidui.Ghost, Flex: absolute(0, y, width, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.OnAnalyze(e.AnalysisDirectory)
			}
		}})
		y += 34
	}
	root.Flex.Width = fluidui.Percent(100)
	root.Flex.Height = fluidui.Px(y + 12)
	if err := e.installInspector(defs); err != nil {
		return err
	}
	if e.inspectorFocus != "" {
		e.UI.RestoreFocus("analysis:directory")
		e.inspectorFocus = ""
	}
	return nil
}

func analysisValue(value string) string {
	if value == "" {
		return "not found"
	}
	return value
}

func (e *Editor) propertyWidget(parent string, node *viewdoc.Node, spec viewdoc.PropertySpec, value any, style bool, y *float64, width float64) []*fluidui.Widget {
	id := "property:" + spec.Key
	if style {
		id = "style:" + spec.Key
	}
	if spec.Type == "list" && !style {
		return e.listPropertyWidgets(parent, node, spec, value, y, width)
	}
	if spec.Key == "rowKey" && !style {
		if defs := e.rowKeyWidgets(parent, node, spec, value, y, width); defs != nil {
			return defs
		}
	}
	if (spec.Key == viewdoc.PropVisibleWhen || spec.Key == viewdoc.PropEnabledWhen) && !style {
		if defs := e.conditionWidgets(parent, node, spec, value, y, width); defs != nil { // editor_condition_picker.go
			return defs
		}
	}
	if spec.Key == "slot" && !style {
		if defs := e.slotWidgets(parent, node, spec, value, y, width); defs != nil {
			return defs
		}
	}
	if spec.Type == "color" || style && (spec.Key == "color" || spec.Key == "background" || spec.Key == "border-color") {
		return e.colorPropertyWidgets(parent, node, spec, value, style, y, width)
	}
	nodeID := node.ID
	typed := func(ev fluidui.Event) {
		if ev.Type == fluidui.Change {
			e.setProperty(nodeID, spec, style, ev.Value)
		}
	}
	if spec.Type == "number" || spec.Type == "css" {
		set := func(text string) { e.setProperty(nodeID, spec, style, text) }
		return e.numberWidgets(parent, id, spec, propertyText(value), e.Document.IsLocked(nodeID), y, width, set, typed)
	}
	label := &fluidui.Widget{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: spec.Label, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)}
	*y += 21
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.InputKind, Text: propertyText(value), Tooltip: spec.Help, Flex: absolute(0, *y, width, 32)}
	switch spec.Type {
	case "bool":
		w.Kind = fluidui.SwitchKind
		w.Text = ""
		w.Checked, _ = value.(bool)
		w.Flex = absolute(width-38, *y-20, 36, 20)
		*y -= 18
	case "select":
		w.Kind = fluidui.SelectKind
		w.Choice = selectChoice(spec.Options, w.Text)
		w.Options = selectOptions(spec.Options, w.Text)
	case "text", "json":
		w.Kind = fluidui.TextareaKind
		w.Flex.Height = fluidui.Px(76)
		*y += 44
	}
	w.OnEvent = typed
	*y += 46
	return []*fluidui.Widget{label, w}
}
func propertyText(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case []any, map[string]any:
		raw, _ := json.MarshalIndent(v, "", "  ")
		return string(raw)
	default:
		return fmt.Sprint(v)
	}
}
func parseProperty(spec viewdoc.PropertySpec, value any) (any, error) {
	switch spec.Type {
	case "number":
		n, err := strconv.ParseFloat(fmt.Sprint(value), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("enter a finite number")
		}
		if spec.Min != nil && n < *spec.Min || spec.Max != nil && n > *spec.Max {
			return nil, fmt.Errorf("value outside allowed range")
		}
		return n, nil
	case "list", "json":
		var parsed any
		if err := json.Unmarshal([]byte(fmt.Sprint(value)), &parsed); err != nil {
			return nil, fmt.Errorf("enter valid JSON")
		}
		if spec.Type == "list" {
			if _, ok := parsed.([]any); !ok {
				return nil, fmt.Errorf("enter a JSON array")
			}
		}
		return parsed, nil
	case "bool":
		b, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("expected a boolean")
		}
		return b, nil
	default:
		return fmt.Sprint(value), nil
	}
}

// offeredProps lists the properties to show for a component. A view file only
// offers what a running application honours.
func (e *Editor) offeredProps(typeName string) []viewdoc.PropertySpec {
	spec, _ := viewdoc.Component(typeName)
	if viewdoc.IsViewFile(e.Path) {
		return viewdoc.RuntimeProps(spec)
	}
	return spec.Props
}

func (e *Editor) inspectorFields(parent string, node *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	var defs []*fluidui.Widget
	if e.inspectorTab == "Style" {
		defs = append(defs, e.styleWidgets(parent, node, width, y)...) // editor_style_groups.go
	} else if e.inspectorTab == "Motion" {
		defs = append(defs, e.motionWidgets(parent, node, width, y)...)
	} else {
		// What a control says is usually what comes to change, so it leads.
		props := e.offeredProps(node.Type)
		content, leads := contentSpec(props)
		if leads {
			defs = append(defs, e.componentField(parent, node, content, width, y)...)
		}
		led := inspectorLeads(props)
		for _, field := range led {
			defs = append(defs, e.componentField(parent, node, field, width, y)...)
		}
		defs = append(defs, e.bindingWidgets(parent, node, width, y)...)
		for _, field := range []viewdoc.PropertySpec{{Key: "$name", Label: "Name", Type: "string", Help: "What Constructor calls this component in its panels. Left empty, it goes by its type"}, {Key: "$tooltip", Label: "Tooltip", Type: "string"}, {Key: "$hidden", Label: "Hidden in preview", Type: "bool"}, {Key: "$locked", Label: "Lock component", Type: "bool"}} {
			var value any
			switch field.Key {
			case "$name":
				value = node.Name
			case "$tooltip":
				value = node.Tooltip
			case "$hidden":
				value = node.Hidden
			case "$locked":
				value = node.Locked
			}
			// A component can have a Name of its own, as a data source does. Two fields
			// called Name cannot be told apart, so this one says it is the Layers name.
			if field.Key == "$name" && slices.ContainsFunc(props, func(p viewdoc.PropertySpec) bool { return p.Label == field.Label }) {
				field.Label = "Layer name"
			}
			defs = append(defs, e.propertyWidget(parent, node, field, value, false, y, width)...)
		}
		for _, field := range props {
			if leads && field.Key == content.Key || slices.ContainsFunc(led, func(l viewdoc.PropertySpec) bool { return l.Key == field.Key }) || rowsReplace(node, field.Key) || boundReplaces(node, field.Key) {
				continue
			}
			defs = append(defs, e.componentField(parent, node, field, width, y)...)
		}
	}
	return defs
}

// rowsReplace leaves out what only a list of text reads, once a list repeats a child.
func rowsReplace(node *viewdoc.Node, key string) bool {
	return node.Type == "list" && len(node.Children) > 0 && slices.Contains([]string{"items", "ordered", "selectable"}, key)
}

// inspectorLeads picks out what comes up on nearly every use of a control, which
// otherwise sits below everything that any control has.
func inspectorLeads(props []viewdoc.PropertySpec) []viewdoc.PropertySpec {
	var led []viewdoc.PropertySpec
	for _, key := range []string{"variant", "required"} {
		if i := slices.IndexFunc(props, func(p viewdoc.PropertySpec) bool { return p.Key == key }); i >= 0 {
			led = append(led, props[i])
		}
	}
	return led
}

// componentField builds the field for one of a component's own properties.
func (e *Editor) componentField(parent string, node *viewdoc.Node, field viewdoc.PropertySpec, width float64, y *float64) []*fluidui.Widget {
	value, ok := node.Props[field.Key]
	if !ok {
		value = field.Default
	}
	if field.Type == "dbtable" {
		schema, err := e.Document.Project.Database()
		if err == nil {
			field.Type = "select"
			field.Options = []string{""}
			for _, table := range schema.Tables {
				if table != nil && table.Key() != "" {
					field.Options = append(field.Options, table.Key())
				}
			}
		}
	}
	return e.propertyWidget(parent, node, field, value, false, y, width)
}

const (
	inspectorInset        = 12
	inspectorTabGap       = 4
	inspectorTabTitle     = "inspector:tab-title" // with the tabs, these place themselves
	inspectorTabHighlight = "inspector:tab-highlight"
)

// inspectorTabs is the tab strip and, under it, the chosen tab's word. Each tab is an
// icon and all are one width, so a tab is in the same place whichever is chosen.
// inspectorTabLabels are the Inspector's tabs, in order, for what is open.
func (e *Editor) inspectorTabLabels() []string {
	labels := []string{"Properties", "Style", "Motion", "Logic", "Database", "Project", "History"}
	if viewdoc.IsViewFile(e.Path) {
		// These edit constructor.json data that only that file format carries.
		labels = []string{"Properties", "Style", "Motion", "Project", "History"}
	}
	if e.stage == stageComponent {
		labels = []string{"Properties", "Style", "Motion", componentTabLabel, "History"}
	}
	if e.ProjectAnalysis != nil {
		labels = append(labels, "Analysis")
	}
	return e.withAddedInspectorPages(labels)
}

// inspectorTabWidth is each of n tabs across a strip width wide.
func inspectorTabWidth(width float64, n int) float64 {
	return (width - float64(n-1)*inspectorTabGap) / float64(n)
}

// placeInspectorTabs fits the strip that is up to the panel's width now, in the layout
// that resizes the panel. Left to the strip being built again on the next Tick, it
// would be a frame late and then ease to its width after the panel had got there.
func (e *Editor) placeInspectorTabs(width float64) {
	labels := e.inspectorTabLabels()
	each := inspectorTabWidth(width, len(labels))
	for i, tab := range labels {
		w, ok := e.UI.Lookup("inspector:tab:" + tab)
		if !ok || w.Flex == nil {
			return
		}
		w.Flex.Left, w.Flex.Width = fluidui.Px(inspectorInset+float64(i)*(each+inspectorTabGap)), fluidui.Px(each)
	}
	for _, id := range []string{inspectorTabHighlight, inspectorTabTitle} {
		if w, ok := e.UI.Lookup(id); ok && w.Flex != nil {
			w.Flex.Width = fluidui.Px(width)
		}
	}
}

func (e *Editor) inspectorTabs(parent string, width float64, y *float64) []*fluidui.Widget {
	labels := e.inspectorTabLabels()
	at := max(0, slices.Index(labels, e.inspectorTab))
	selected := labels[at]
	each := inspectorTabWidth(width, len(labels))
	e.tabSlide.head(selected, float64(at)*(each+inspectorTabGap), time.Now())
	// The highlight is under the tabs and its own, so that it can be between two of them.
	// On a track, as the Library's tabs and the stages are, so that the chosen tab is
	// raised from something and not an outline on the panel's own colour.
	defs := []*fluidui.Widget{{ID: inspectorTabHighlight, Parent: parent, Kind: fluidui.CustomKind, Flex: absolute(inspectorInset, *y, width, segmentTrackHeight), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
		paintSegmentTrack(r, b)
		if box, ok := e.inspectorHighlight(time.Now()); ok {
			box = box.Inset(segmentTrackInset)
			corner := r.Theme.Corner(fluidui.RadiusMD)
			r.Shadow(fluidui.Rect{X: box.X, Y: box.Y + 1, W: box.W, H: box.H}, corner, 3, color.NRGBA{A: 26})
			r.Fill(box, corner, r.Theme.Card)
			r.Border(box, corner, 1, mixInk(r.Theme.Border, r.Theme.Background, .25))
		}
	}}}
	for i, tab := range labels {
		x := inspectorInset + float64(i)*(each+inspectorTabGap)
		defs = append(defs, &fluidui.Widget{ID: "inspector:tab:" + tab, Parent: parent, Kind: fluidui.TabKind, Group: "editor:inspector-tabs", Choice: tab, Text: tab, Tooltip: tab, Checked: tab == selected, Variant: fluidui.Line, PaintControl: paintInspectorTab(tab), Flex: absolute(x, *y, each, segmentTrackHeight), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Change {
				e.inspectorTab = tab
				e.inspectorFocus = "inspector:tab:" + tab
				e.inspectorDirty = true
				e.inspectorState.nav.byTab = true
			}
		}})
	}
	*y += segmentTrackHeight + 10
	defs = append(defs, &fluidui.Widget{ID: inspectorTabTitle, Parent: parent, Kind: fluidui.TextKind, Text: selected, Size: 13, Weight: 600, Flex: absolute(inspectorInset, *y, width, 20)})
	*y += 20 + 10
	e.inspectorHead = *y
	return defs
}

// tabSlide is the Inspector's highlight, which goes from one tab to the next.
type tabSlide struct {
	tab      string
	from, to float64 // its left edge, from the first tab's
	since    time.Time
}

const tabSlideTime = 160 * time.Millisecond

// head sets it off for a tab at left. It only slides between tabs: a strip that is new,
// or another width, has it where it belongs.
func (s *tabSlide) head(tab string, left float64, now time.Time) {
	switch {
	case s.tab == "" || s.tab == tab:
		*s = tabSlide{tab: tab, from: left, to: left}
	default:
		*s = tabSlide{tab: tab, from: s.at(now), to: left, since: now}
	}
}

func (s *tabSlide) at(now time.Time) float64 {
	t := min(1, max(0, float64(now.Sub(s.since))/float64(tabSlideTime)))
	return s.to + (s.from-s.to)*(1-t)*(1-t)*(1-t)
}

func (s *tabSlide) moving(now time.Time, reduced bool) bool {
	if reduced {
		s.from = s.to
	}
	return s.from != s.to && now.Sub(s.since) < tabSlideTime
}

// inspectorHighlight is where the highlight is now.
func (e *Editor) inspectorHighlight(now time.Time) (fluidui.Rect, bool) {
	box, ok := e.UI.Bounds("inspector:tab:" + e.tabSlide.tab)
	box.X += e.tabSlide.at(now) - e.tabSlide.to
	return box, ok
}

var inspectorTabIcons = map[string]lucide.Icon{
	"Properties": lucide.SlidersHorizontal, "Style": lucide.Paintbrush, "Motion": lucide.Sparkles, "Logic": lucide.Workflow,
	"Database": lucide.Database, "Project": lucide.Settings, componentTabLabel: lucide.Puzzle, "History": lucide.Clock, "Analysis": lucide.ScanSearch,
}

// paintInspectorTab draws a tab's icon. Its word is its name, its tooltip and, when it
// is the chosen one, the heading under the strip.
func paintInspectorTab(label string) func(*fluidui.Renderer, *fluidui.Widget, fluidui.ControlState) bool {
	return func(r *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
		b := w.Bounds
		ink := r.Theme.MutedForeground
		if w.Checked || state.Hovered || state.Pressed {
			ink = r.Theme.Foreground
		}
		if state.Focused {
			r.Border(b, r.Theme.Corner(fluidui.RadiusMD), 1, r.Theme.Ring)
		}
		_ = r.DrawIcon(fluidui.Rect{X: b.X + (b.W-15)/2, Y: b.Y + (b.H-15)/2, W: 15, H: 15}, inspectorTabIcon(label), fluidui.IconOptions{Color: ink, StrokeWidth: 1.75, AbsoluteStrokeWidth: true})
		return true
	}
}

// switchLabelClearance is what a switch's label stops short of the panel's edge by: the
// switch shares the row, and words that ran under it would be hidden and take the press
// meant for it.
const switchLabelClearance = 36 + 8

func fitInspectorFields(defs []*fluidui.Widget) {
	switches := map[string]bool{}
	for _, w := range defs {
		if w.Kind == fluidui.SwitchKind {
			switches[w.ID+":label"] = true
		}
	}
	for _, w := range defs {
		if w.Parent != "editor:inspector" || w.Kind == fluidui.TabKind || strings.HasPrefix(w.ID, "inspector:tab-") || strings.HasPrefix(w.ID, "inspector:multi:align:") {
			continue
		}
		switch {
		// A row of lights keeps its buttons' places and sizes.
		case strings.HasPrefix(w.ID, "settings:lights:chip:") || w.ID == "settings:lights:add":
			w.Flex.Left = fluidui.Px(inspectorInset + w.Flex.Left.Value)
		case w.Kind == fluidui.SwitchKind:
			w.Flex.Left = fluidui.Length{}
			w.Flex.Right = fluidui.Px(inspectorInset)
		default:
			w.Flex.Left = fluidui.Px(inspectorInset)
			w.Flex.Right = fluidui.Px(inspectorInset)
			if switches[w.ID] {
				w.Flex.Right = fluidui.Px(inspectorInset + switchLabelClearance)
			}
			w.Flex.Width = fluidui.Length{}
		}
	}
}
