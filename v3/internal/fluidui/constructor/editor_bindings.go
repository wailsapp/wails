package constructor

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"slices"
	"strings"
)

// LoadViewManifest reads the manifest beside the open view. Without one the
// Bindings and Events sections stay hidden.
func (e *Editor) LoadViewManifest(directory string) {
	e.manifest, e.manifestErr = ReadViewManifest(directory)
	e.code.askUses()
	e.refresh() // what a control's menu offers depends on it
}

var bindingModes = []fluidui.SelectOption{{Value: viewdoc.BindingOneWay, Label: "One-way"}, {Value: viewdoc.BindingTwoWay, Label: "Two-way"}}

// noChoice stands for "nothing selected": Select options need a nonempty value,
// and it cannot collide with a manifest name, which is always model.member.
const noChoice = "(none)"

// bindingWidgets builds the Inspector's Bindings and Events sections.
func (e *Editor) bindingWidgets(parent string, node *viewdoc.Node, width float64, y *float64) []*fluidui.Widget {
	var defs []*fluidui.Widget
	if e.manifestErr != nil {
		e.addBindingHeading(&defs, parent, "inspector:bindings:title", "Bindings", width, y)
		e.addBindingError(&defs, parent, "inspector:bindings:manifest", e.manifestErr.Error(), width, y)
		return defs
	}
	if e.manifest == nil {
		return nil
	}
	targets, events := e.inspectorTargets(node), viewdoc.EventTargetsFor(node.Type)
	list := e.rowList(node.ID)
	issues := bindingIssues(node, e.manifest, e.viewNames(), list != nil || node.Type == "list")
	locked := e.Document.IsLocked(node.ID)
	if list != nil {
		// A row is built from its value, so it has fields where a control has bindings.
		e.addRowField(&defs, parent, node, list, locked, width, y)
	}
	if len(targets) == 0 && len(events) == 0 && len(issues) == 0 {
		return defs
	}
	bindings, bindingsErr := node.Bindings()
	nodeEvents, eventsErr := node.Events()
	if len(targets) > 0 || hasIssues(issues, "bindings") {
		e.addBindingHeading(&defs, parent, "inspector:bindings:title", "Bindings", width, y)
		e.addIssues(&defs, parent, "inspector:bindings:issue", issues, "bindings", "", width, y)
	}
	for _, target := range targets {
		e.addBindingRow(&defs, parent, node.ID, target, bindings[target.Name], locked || bindingsErr != nil, issues, width, y)
	}
	e.addLookOffer(&defs, parent, node, bindings, locked || bindingsErr != nil, width, y)
	e.addUnlistedIssues(&defs, parent, "bindings", issues, targetNames(targets), width, y)
	if node.Type == "list" {
		e.addTextListSteer(&defs, parent, node, locked, width, y)
	}
	if len(events) > 0 || hasIssues(issues, "events") {
		e.addBindingHeading(&defs, parent, "inspector:events:title", "Events", width, y)
		e.addIssues(&defs, parent, "inspector:events:issue", issues, "events", "", width, y)
	}
	for _, event := range events {
		e.addEventRow(&defs, parent, node.ID, event, nodeEvents[event.Name], locked || eventsErr != nil, issues, width, y)
	}
	e.addUnlistedIssues(&defs, parent, "events", issues, eventNames(events), width, y)
	*y += 10
	return defs
}

// inspectorTargets lists what a node can bind, in the order to offer it. A control
// in a row has its row's fields instead, and a list's records come before its text.
// State chooses among motion states, so it waits until the node has some.
func (e *Editor) inspectorTargets(node *viewdoc.Node) []viewdoc.BindingTarget {
	if e.rowList(node.ID) != nil {
		return nil
	}
	targets := viewdoc.BindingTargetsFor(node.Type)
	bindings, _ := node.Bindings()
	if motion, _ := node.Motion(); motion == nil || len(motion.States) == 0 {
		if _, bound := bindings["state"]; !bound {
			targets = slices.DeleteFunc(targets, func(t viewdoc.BindingTarget) bool { return t.Name == "state" })
		}
	}
	// How it looks is offered in one place, addLookOffer, until something is bound.
	targets = slices.DeleteFunc(targets, func(t viewdoc.BindingTarget) bool {
		_, bound := bindings[t.Name]
		return !bound && viewdoc.IsAppearanceTarget(t.Name, node.Type)
	})
	if node.Type == "list" {
		slices.SortStableFunc(targets, func(a, b viewdoc.BindingTarget) int { return listTargetRank(a.Name) - listTargetRank(b.Name) })
	}
	return targets
}

// lookLabel names a choice or style value that sets how a component looks.
func lookLabel(target string) string {
	if key, style := strings.CutPrefix(target, viewdoc.StyleBindingPrefix); style {
		return "Style: " + key
	}
	return capitalized(target)
}

// addLookOffer offers to bind how a component looks, its variant or a style value,
// in one choice rather than a row each. A bound one has its row with the others.
func (e *Editor) addLookOffer(defs *[]*fluidui.Widget, parent string, node *viewdoc.Node, bindings map[string]viewdoc.Binding, disabled bool, width float64, y *float64) {
	if e.rowList(node.ID) != nil {
		return
	}
	options := []fluidui.SelectOption{{Value: noChoice, Label: "Choose what"}}
	for _, target := range viewdoc.AppearanceTargets(node.Type) {
		if _, bound := bindings[target.Name]; !bound {
			options = append(options, fluidui.SelectOption{Value: target.Name, Label: lookLabel(target.Name)})
		}
	}
	if len(options) == 1 {
		return
	}
	id, nodeID := "inspector:binding:look", node.ID
	e.addBindingLabel(defs, parent, id, "How it looks · bind to Go", width, y)
	*defs = append(*defs, e.bindingSelect(parent, id, noChoice, "Choose what", options, disabled, width, y, func(target string) error {
		if target != "" {
			e.requestQuickFrom(id, nodeID, target, false)
		}
		return nil
	}))
}

// kindLabel says what a kind holds, for the two that are not Go.
func kindLabel(kind string) string {
	switch kind {
	case viewdoc.KindRows:
		return "records"
	case viewdoc.KindRow:
		return "a record"
	}
	return kind
}

// listTargetRank puts a list's records first.
func listTargetRank(name string) int {
	if i := slices.Index([]string{"rows", "selected", "items", "value"}, name); i >= 0 {
		return i
	}
	return 4
}

// propertiesFor lists what a target can bind. A list's selected holds what its rows
// are made of, so a Note's rows offer no Task.
func (e *Editor) propertiesFor(nodeID string, target viewdoc.BindingTarget) []string {
	names := e.manifest.propertiesOf(target.Kind)
	if target.Name != "selected" {
		return names
	}
	want, _ := e.rowFields(e.Document.Node(nodeID))
	if want == "" {
		return nil
	}
	return slices.DeleteFunc(names, func(name string) bool {
		property, _ := e.manifest.property(name)
		return property.Type != want
	})
}

func (e *Editor) addBindingRow(defs *[]*fluidui.Widget, parent, nodeID string, target viewdoc.BindingTarget, binding viewdoc.Binding, disabled bool, issues []bindingIssue, width float64, y *float64) {
	id := "inspector:binding:" + target.Name
	e.addBindingLabel(defs, parent, id, fmt.Sprintf("%s · %s", capitalized(target.Name), kindLabel(target.Kind)), width, y)
	options := e.offerNew(nameOptions("Not bound", e.propertiesFor(nodeID, target), binding.Source, func(name string) string {
		if property, ok := e.manifest.property(name); ok {
			return fmt.Sprintf("%s (%s)", name, property.Type)
		}
		return name + " (missing)"
	}))
	*defs = append(*defs, e.bindingSelect(parent, id, nameChoice(binding.Source), "Not bound", options, disabled, width, y, func(source string) error {
		if source == newChoice {
			e.requestQuickFrom(id, nodeID, target.Name, false)
			return nil
		}
		return e.applyBinding(nodeID, target.Name, source, nextBindingMode(target, binding))
	}))
	// A hand-written two-way on a one-way target still needs a way out.
	if binding.Source != "" && (target.TwoWay || binding.Mode != viewdoc.BindingOneWay) {
		*defs = append(*defs, e.bindingSelect(parent, id+":mode", binding.Mode, "Choose a mode", modeOptions(target, binding.Mode), disabled, width, y, func(mode string) error {
			return e.Document.SetBinding(nodeID, target.Name, binding.Source, mode)
		}))
	}
	e.addIssues(defs, parent, id+":issue", issues, "bindings", target.Name, width, y)
}

// nextBindingMode keeps a valid mode, and defaults a control that can write back
// to doing so: that is what a value or checked binding is usually for.
func nextBindingMode(target viewdoc.BindingTarget, binding viewdoc.Binding) string {
	if binding.Mode == viewdoc.BindingOneWay || binding.Mode == viewdoc.BindingTwoWay && target.TwoWay {
		return binding.Mode
	}
	if target.TwoWay {
		return viewdoc.BindingTwoWay
	}
	return viewdoc.BindingOneWay
}

func (e *Editor) addEventRow(defs *[]*fluidui.Widget, parent, nodeID string, event viewdoc.EventTarget, action string, disabled bool, issues []bindingIssue, width float64, y *float64) {
	id := "inspector:event:" + event.Name
	e.addBindingLabel(defs, parent, id, capitalized(event.Name), width, y)
	actions := e.actionsFor(nodeID)
	if event.Name == "click" {
		actions = append(actions, e.viewActions()...)
	}
	options := e.offerNew(nameOptions("No action", actions, action, func(name string) string { return name + " (missing)" }))
	*defs = append(*defs, e.bindingSelect(parent, id, nameChoice(action), "No action", options, disabled, width, y, func(action string) error {
		if action == newChoice {
			e.requestQuickFrom(id, nodeID, event.Name, true)
			return nil
		}
		return e.Document.SetEvent(nodeID, event.Name, action)
	}))
	if _, opens := viewdoc.OpenedView(action); action != "" && !opens && e.goCode() {
		*defs = append(*defs, &fluidui.Widget{ID: id + ":code", Parent: parent, Kind: fluidui.ButtonKind, Text: "Edit code", Variant: fluidui.Outline, Disabled: disabled, Flex: absolute(0, *y, width, 30), OnEvent: func(ev fluidui.Event) {
			if ev.Type == fluidui.Click {
				e.openCode(action)
			}
		}})
		*y += 36
	}
	if action != "" && event.Name == "change" {
		e.addValueOffer(defs, parent, nodeID, id, disabled, width, y)
	}
	e.addIssues(defs, parent, id+":issue", issues, "events", event.Name, width, y)
}

// addValueOffer points out a List whose code hears about a change but cannot read
// which row it was. Naming the value is the person's to do, so this only offers.
func (e *Editor) addValueOffer(defs *[]*fluidui.Widget, parent, nodeID, id string, disabled bool, width float64, y *float64) {
	node := e.Document.Node(nodeID)
	if node == nil || node.Type != "list" {
		return
	}
	bindings, _ := node.Bindings()
	if bindings["value"].Source != "" || bindings["selected"].Source != "" {
		return
	}
	target, label := "value", "Bind value (the chosen text)…"
	if bindings["rows"].Source != "" || bindings["items"].Source == "" {
		target, label = "selected", "Bind selected (the chosen record)…"
	}
	if target == "selected" && bindings["rows"].Source == "" {
		target, label = "rows", "Bind rows (records)…"
	}
	if !e.goCode() {
		*defs = append(*defs, &fluidui.Widget{ID: id + ":value", Parent: parent, Kind: fluidui.TextKind, Text: "Bind selected too, to read the chosen row.", Size: 11, Flex: absolute(0, *y, width, 20)})
		*y += 24
		return
	}
	*defs = append(*defs, &fluidui.Widget{ID: id + ":value", Parent: parent, Kind: fluidui.ButtonKind, Text: label, Variant: fluidui.Outline, Disabled: disabled, Flex: absolute(0, *y, width, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type == fluidui.Click {
			e.requestQuickFrom(id+":value", nodeID, target, false)
		}
	}})
	*y += 36
}

// modeOptions offers the modes a target allows, plus a current mode it does not:
// a Select must hold its value, and the error beside it explains the problem.
func modeOptions(target viewdoc.BindingTarget, current string) []fluidui.SelectOption {
	options := slices.Clone(bindingModes)
	if !target.TwoWay {
		options = options[:1]
	}
	if current != "" && !slices.ContainsFunc(options, func(o fluidui.SelectOption) bool { return o.Value == current }) {
		options = append(options, fluidui.SelectOption{Value: current, Label: current + " (not allowed)"})
	}
	return options
}

func nameChoice(name string) string {
	if name == "" {
		return noChoice
	}
	return name
}

// nameOptions keeps the current name selectable even when it is no longer
// offered, so showing a stale reference never rewrites it.
func nameOptions(none string, names []string, current string, stale func(string) string) []fluidui.SelectOption {
	options := make([]fluidui.SelectOption, 0, len(names)+2)
	options = append(options, fluidui.SelectOption{Value: noChoice, Label: none})
	found := current == ""
	for _, name := range names {
		options = append(options, fluidui.SelectOption{Value: name, Label: name})
		found = found || name == current
	}
	if !found {
		options = append(options, fluidui.SelectOption{Value: current, Label: stale(current)})
	}
	return options
}

func (e *Editor) bindingSelect(parent, id, choice, placeholder string, options []fluidui.SelectOption, disabled bool, width float64, y *float64, apply func(string) error) *fluidui.Widget {
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.SelectKind, Choice: choice, Placeholder: placeholder, Options: options, Disabled: disabled, Flex: absolute(0, *y, width, 32), OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Change {
			return
		}
		value := fmt.Sprint(ev.Value)
		if value == noChoice {
			value = ""
		}
		e.report(apply(value))
		e.inspectorFocus = id
		e.inspectorDirty = true
	}}
	*y += 38
	return w
}

func (e *Editor) addBindingHeading(defs *[]*fluidui.Widget, parent, id, text string, width float64, y *float64) {
	*y += 6
	*defs = append(*defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 12, Weight: 600, Flex: absolute(0, *y, width, 22)})
	*y += 26
}

func (e *Editor) addBindingLabel(defs *[]*fluidui.Widget, parent, id, text string, width float64, y *float64) {
	*defs = append(*defs, &fluidui.Widget{ID: id + ":label", Parent: parent, Kind: fluidui.TextKind, Text: text, Size: 11, Weight: 500, Flex: absolute(0, *y, width, 18)})
	*y += 21
}

// addBindingError paints a wrapped message in the theme's destructive colour,
// which the plain text widget cannot do.
func (e *Editor) addBindingError(defs *[]*fluidui.Widget, parent, id, message string, width float64, y *float64) {
	const size, weight, lineHeight = 11, 500, 16
	measured := float64(len(message)) * 5.8
	if e.UI.MeasureWidget != nil {
		measured, _ = e.UI.MeasureWidget(&fluidui.Widget{Kind: fluidui.TextKind, Text: message, Size: size, Weight: weight})
	}
	// Breaking at spaces leaves some of each line unused.
	height := math.Ceil(measured*1.15/max(1, width)) * lineHeight
	*defs = append(*defs, &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CustomKind, Text: message, Size: size, Flex: absolute(0, *y, width, height), Paint: func(r *fluidui.Renderer, b fluidui.Rect) {
		for i, line := range r.WrapText(message, b.W, size, weight) {
			r.Text(fluidui.Rect{X: b.X, Y: b.Y + float64(i)*lineHeight, W: b.W, H: lineHeight}, line, size, weight, r.Theme.Destructive, false)
		}
	}})
	*y += height + 8
}

func (e *Editor) addIssues(defs *[]*fluidui.Widget, parent, id string, issues []bindingIssue, field, name string, width float64, y *float64) {
	index := 0
	for _, issue := range issues {
		if issue.Field == field && issue.Name == name {
			e.addBindingError(defs, parent, fmt.Sprintf("%s:%d", id, index), issue.Message, width, y)
			index++
		}
	}
}

// addUnlistedIssues shows entries that have no row of their own, such as a
// binding on a property this component does not have.
func (e *Editor) addUnlistedIssues(defs *[]*fluidui.Widget, parent, field string, issues []bindingIssue, listed []string, width float64, y *float64) {
	for i, issue := range issues {
		if issue.Field == field && issue.Name != "" && !slices.Contains(listed, issue.Name) {
			e.addBindingError(defs, parent, fmt.Sprintf("inspector:%s:unlisted:%d", field, i), issue.Message, width, y)
		}
	}
}

func capitalized(name string) string {
	return strings.ToUpper(name[:1]) + name[1:]
}

func hasIssues(issues []bindingIssue, field string) bool {
	for _, issue := range issues {
		if issue.Field == field {
			return true
		}
	}
	return false
}

func targetNames(targets []viewdoc.BindingTarget) []string {
	names := make([]string, len(targets))
	for i, target := range targets {
		names[i] = target.Name
	}
	return names
}

func eventNames(events []viewdoc.EventTarget) []string {
	names := make([]string, len(events))
	for i, event := range events {
		names[i] = event.Name
	}
	return names
}
