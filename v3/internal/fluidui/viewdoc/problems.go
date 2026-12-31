package viewdoc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The severities of a problem. Only an error means the design will not work; a
// warning is something it asks for that will not happen, or that some people cannot
// use, and a note is worth knowing but changes nothing. The Problems panel folds
// notes away until they are asked for.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
	SeverityInfo    = "info"
)

// The groups the Problems panel lists problems under, in its order.
const (
	GroupLogic         = "Logic"
	GroupDatabase      = "Database"
	GroupAccessibility = "Accessibility"
	GroupLayout        = "Layout and rendering"
	GroupBuild         = "Build"
)

// ProblemGroups lists every group in the Problems panel's order.
var ProblemGroups = []string{GroupLogic, GroupDatabase, GroupAccessibility, GroupLayout, GroupBuild}

// Problem is one thing a design check found. Code names its kind and does not
// change between releases, so a script can act on it; Message says it to a person.
type Problem struct {
	// ID tells this problem from every other one in the project, as long as it is
	// still reported. A fix names the problem it fixes by it.
	ID       string `json:"id"`
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Group    string `json:"group"`
	Window   string `json:"window,omitempty"`
	Node     string `json:"node,omitempty"`
	Property string `json:"property,omitempty"`
	Message  string `json:"message"`
	// Fixes are the changes that would resolve it. A problem with more than one
	// reasonable remedy, and none clearly best, has none.
	Fixes []Fix `json:"fixes,omitempty"`
}

// Fix is one change that resolves a problem. Applying it is one edit of the
// project, which Constructor undoes in one step.
type Fix struct {
	// ID names the kind of change, such as set-alt, and does not change between
	// releases.
	ID    string `json:"id"`
	Title string `json:"title"`
	// Property is the property the fix sets, which an editor shows for a person to
	// type into when the fix needs a value.
	Property string `json:"property,omitempty"`
	// Value is set when the fix needs words only a person or an agent can give, such
	// as what an image shows. ApplyFix refuses such a fix without them.
	Value *FixValue `json:"value,omitempty"`
	// All says that the fix needs no value and is safe to apply to every problem of
	// the same code that offers it, at once.
	All    bool `json:"all,omitempty"`
	action fixAction
}

// FixValue describes the words a fix needs.
type FixValue struct {
	Label string `json:"label"`
	// Suggestion is a reasonable start, which a fix that adds a component uses when
	// it is given nothing.
	Suggestion string `json:"suggestion,omitempty"`
}

// Fix IDs. Each names a kind of change.
const (
	FixSetLabel        = "set-label"         // set a control's label (value)
	FixSetTitle        = "set-title"         // set an icon button's title (value)
	FixSetText         = "set-text"          // set a link's or heading's text (value)
	FixSetAlt          = "set-alt"           // set an image's alternative text (value)
	FixSetHeadingLevel = "set-heading-level" // close a gap in the outline of headings, keeping the size
	FixAddHeading      = "add-heading"       // put a heading at the top of a window (value)
	FixSetTextColour   = "set-text-colour"   // use the nearest text colour with enough contrast
	FixUseIcon         = "use-icon"          // write the name a retired icon became
)

// DesignOptions say how a project is checked.
type DesignOptions struct {
	// Theme is what contrast is checked against. Nil is the project's own theme,
	// over the light neutral one.
	Theme *fluidui.Theme
	// Views marks a project that a Wails application loads: what it does not honour,
	// such as a label's for, counts for nothing.
	Views bool
	// Compile builds a window's widgets as a running application shows them, which is
	// what assistive technology is given. Nil compiles it with BuildWidgetsWithOptions
	// in the checked theme. A check that needs a window's widgets asks the context,
	// which compiles each window once.
	Compile func(*Window) ([]*fluidui.Widget, []Issue, error)
	// Window, when set, checks that window alone, which compiles one window where a
	// check of the project compiles them all. The project is still validated whole.
	Window string
	// Data is the folder the view file is in, whose data folder holds the data files
	// its data-sources name, for the checks of what a view asks of them. Nil checks
	// none of that.
	Data fs.FS
}

// DesignContext is what a design check is given beside the project.
type DesignContext struct {
	Options  DesignOptions
	Theme    fluidui.Theme
	compiled map[string]compiledWindow
}

type compiledWindow struct {
	widgets []*fluidui.Widget
	issues  []Issue
	err     error
}

// Compiled returns a window's widgets and the notes compiling it gave, compiling it
// the first time it is asked for.
func (c *DesignContext) Compiled(w *Window) ([]*fluidui.Widget, []Issue, error) {
	if done, ok := c.compiled[w.ID]; ok {
		return done.widgets, done.issues, done.err
	}
	compile := c.Options.Compile
	if compile == nil {
		compile = func(w *Window) ([]*fluidui.Widget, []Issue, error) {
			theme := c.Theme
			return BuildWidgetsWithOptions(w, "", RenderOptions{Theme: &theme})
		}
	}
	widgets, issues, err := compile(w)
	c.compiled[w.ID] = compiledWindow{widgets, issues, err}
	return widgets, issues, err
}

// CheckDesign runs every registered design check over a project, and returns what
// they found in a stable order: by window, then in the order the checks report.
// Each problem gets its ID. A project CheckProject refuses has nothing checked.
func CheckDesign(project *Project, options DesignOptions) []Problem {
	if CheckProject(project) != nil {
		return []Problem{}
	}
	if options.Window != "" {
		only := slices.IndexFunc(project.Windows, func(w *Window) bool { return w.ID == options.Window })
		if only < 0 {
			return []Problem{}
		}
		one := *project
		one.Windows = project.Windows[only : only+1]
		project = &one
	}
	context := &DesignContext{Options: options, Theme: designTheme(project, options), compiled: map[string]compiledWindow{}}
	found := []Problem{}
	for _, registered := range designChecks {
		found = append(found, registered.check(project, context)...)
	}
	windows := map[string]int{}
	for i, w := range project.Windows {
		windows[w.ID] = i
	}
	slices.SortStableFunc(found, func(a, b Problem) int { return windows[a.Window] - windows[b.Window] })
	seen := map[string]int{}
	for i := range found {
		p := &found[i]
		if p.Severity == "" {
			p.Severity = SeverityWarning
		}
		key := problemKey(*p)
		seen[key]++
		if n := seen[key]; n > 1 {
			key += "#" + strconv.Itoa(n)
		}
		p.ID = key
	}
	return found
}

// designTheme is the theme a project is checked in: its own, in light, since a check
// never asks the desktop.
func designTheme(project *Project, options DesignOptions) fluidui.Theme {
	if options.Theme != nil {
		return *options.Theme
	}
	theme := fluidui.NeutralLight()
	if settings, err := project.Settings(); err == nil {
		if applied, err := settings.Theme.Apply(theme); err == nil {
			theme = applied
		}
	}
	return theme
}

// problemKey names a problem by what it is about, not by what it says, so that its ID
// stays while it is still reported, whatever else changes around it, even its words.
// Problems about the same thing are told apart by their order (see CheckDesign).
func problemKey(p Problem) string {
	parts := []string{p.Code}
	for _, part := range []string{p.Window, p.Node, p.Property} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, ":")
}

// ErrStaleProblem means a fix named a problem that is no longer reported: the
// project changed, or the problem is already fixed.
var ErrStaleProblem = errors.New("the problem is no longer reported")

// FixRequest chooses a fix. Name the problem by its ID, or by the node or window it
// is about when exactly one problem there offers the fix.
type FixRequest struct {
	Problem string `json:"problem,omitempty"`
	Node    string `json:"node,omitempty"`
	Window  string `json:"window,omitempty"`
	Fix     string `json:"fix"`
	Value   string `json:"value,omitempty"`
	// All applies the fix to every problem of the same code that offers it with All.
	All bool `json:"all,omitempty"`
}

// FixResult says what a fix did.
type FixResult struct {
	Problem string `json:"problem"`
	Fix     string `json:"fix"`
	Title   string `json:"title"`
	// Applied counts the problems fixed: one, or more with All. Skipped counts those
	// All could not fix, such as one on a locked component.
	Applied int `json:"applied"`
	Skipped int `json:"skipped,omitempty"`
	// Node is the component the fix added, if it added one.
	Node string `json:"node,omitempty"`
}

// fixAction makes one fix's change on a copy of the project. It checks everything
// before it changes anything, so an error leaves the copy as it was. It returns the
// ID of a component it added.
type fixAction interface {
	apply(project *Project, value string) (string, error)
}

// ApplyFix applies a fix to a copy of the project and returns the copy. The project
// itself is not changed: the caller saves the copy, or keeps it as one edit.
func ApplyFix(project *Project, options DesignOptions, request FixRequest) (*Project, FixResult, error) {
	problems := CheckDesign(project, options)
	chosen, fix, err := chooseFix(problems, request)
	if err != nil {
		return nil, FixResult{}, err
	}
	value := strings.TrimSpace(request.Value)
	if fix.Value != nil && value == "" {
		return nil, FixResult{}, fmt.Errorf("fix %q needs a value: %s", fix.ID, fix.Value.Label)
	}
	if fix.Value == nil && value != "" {
		return nil, FixResult{}, fmt.Errorf("fix %q takes no value", fix.ID)
	}
	next, err := cloneProject(project)
	if err != nil {
		return nil, FixResult{}, err
	}
	result := FixResult{Problem: chosen.ID, Fix: fix.ID, Title: fix.Title}
	if request.All && !fix.All {
		return nil, FixResult{}, fmt.Errorf("fix %q needs a value or a choice for each problem, so it cannot be applied to all of them", fix.ID)
	}
	// With All, the design is checked again after each fix, as one can change what the
	// next should be: closing up one heading moves those after it.
	tried := map[string]bool{}
	for target := &chosen; target != nil; target = nextTarget(next, options, chosen.Code, fix.ID, tried, request.All) {
		tried[target.ID] = true
		i := slices.IndexFunc(target.Fixes, func(f Fix) bool { return f.ID == fix.ID })
		if target.Node != "" && lockedNode(next, target.Node) {
			if !request.All {
				return nil, FixResult{}, fmt.Errorf("component %q is locked: unlock it to fix it", target.Node)
			}
			result.Skipped++
			continue
		}
		added, err := target.Fixes[i].action.apply(next, value)
		if err != nil {
			if !request.All {
				return nil, FixResult{}, err
			}
			result.Skipped++
			continue
		}
		result.Applied++
		if added != "" {
			result.Node = added
		}
	}
	if result.Applied == 0 {
		return nil, result, fmt.Errorf("fix %q changed nothing", fix.ID)
	}
	if err := CheckProject(next); err != nil {
		return nil, FixResult{}, fmt.Errorf("fix %q would break the project: %w", fix.ID, err)
	}
	return next, result, nil
}

// nextTarget is the next problem All fixes: one of the same code, offering the fix to
// all, that has not been tried. It is nil when there is none, or without All.
func nextTarget(project *Project, options DesignOptions, code, fix string, tried map[string]bool, all bool) *Problem {
	if !all {
		return nil
	}
	for _, p := range CheckDesign(project, options) {
		if p.Code == code && !tried[p.ID] && slices.ContainsFunc(p.Fixes, func(f Fix) bool { return f.ID == fix && f.All }) {
			return &p
		}
	}
	return nil
}

// chooseFix finds the problem and fix a request names.
func chooseFix(problems []Problem, request FixRequest) (Problem, Fix, error) {
	if request.Fix == "" {
		return Problem{}, Fix{}, errors.New("name the fix to apply")
	}
	var matches []Problem
	for _, p := range problems {
		switch {
		case request.Problem != "":
			if p.ID != request.Problem {
				continue
			}
		case request.Node != "":
			if p.Node != request.Node {
				continue
			}
		case request.Window != "":
			if p.Window != request.Window || p.Node != "" {
				continue
			}
		default:
			return Problem{}, Fix{}, errors.New("name the problem, or the node or window it is about")
		}
		if slices.ContainsFunc(p.Fixes, func(f Fix) bool { return f.ID == request.Fix }) {
			matches = append(matches, p)
		}
	}
	switch {
	case len(matches) == 0 && request.Problem != "" && !slices.ContainsFunc(problems, func(p Problem) bool { return p.ID == request.Problem }):
		return Problem{}, Fix{}, fmt.Errorf("%w: %s", ErrStaleProblem, request.Problem)
	case len(matches) == 0:
		return Problem{}, Fix{}, fmt.Errorf("no problem there offers fix %q", request.Fix)
	case len(matches) > 1 && !request.All:
		ids := make([]string, len(matches))
		for i, p := range matches {
			ids[i] = p.ID
		}
		return Problem{}, Fix{}, fmt.Errorf("%d problems there offer fix %q: name one by its ID (%s)", len(matches), request.Fix, strings.Join(ids, ", "))
	}
	chosen := matches[0]
	i := slices.IndexFunc(chosen.Fixes, func(f Fix) bool { return f.ID == request.Fix })
	return chosen, chosen.Fixes[i], nil
}

// cloneProject is a copy that shares nothing with the project.
func cloneProject(project *Project) (*Project, error) {
	data, err := json.Marshal(project)
	if err != nil {
		return nil, err
	}
	var next Project
	if err := json.Unmarshal(data, &next); err != nil {
		return nil, err
	}
	return &next, nil
}

func lockedNode(project *Project, id string) bool {
	n, _ := findProjectNode(project, id)
	return n != nil && n.Locked
}

// findProjectNode finds a node and its window.
func findProjectNode(project *Project, id string) (*Node, *Window) {
	for _, w := range project.Windows {
		var found *Node
		w.Root.Walk(func(n *Node) bool {
			if found == nil && n.ID == id {
				found = n
			}
			return found == nil
		})
		if found != nil {
			return found, w
		}
	}
	return nil, nil
}

// setPropFix sets one property of a node, to the value given or to its own.
// SetPropFix is a fix that sets one property of a node to value, which a check
// outside this package offers. all says that it is safe to apply to every problem of
// its code at once.
func SetPropFix(id, title, node, property string, value any, all bool) Fix {
	return Fix{ID: id, Title: title, Property: property, All: all, action: setPropFix{node: node, key: property, value: value}}
}

type setPropFix struct {
	node, key string
	value     any // nil takes the caller's value
}

func (f setPropFix) apply(project *Project, value string) (string, error) {
	n, _ := findProjectNode(project, f.node)
	if n == nil {
		return "", fmt.Errorf("component %q is gone", f.node)
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	if f.value != nil {
		n.Props[f.key] = f.value
	} else {
		n.Props[f.key] = value
	}
	return "", nil
}

// setStyleFix sets one style value of a node.
type setStyleFix struct{ node, key, value string }

func (f setStyleFix) apply(project *Project, _ string) (string, error) {
	n, _ := findProjectNode(project, f.node)
	if n == nil {
		return "", fmt.Errorf("component %q is gone", f.node)
	}
	if n.Style == nil {
		n.Style = map[string]string{}
	}
	n.Style[f.key] = f.value
	return "", nil
}

// headingLevelFix moves a heading to another level of the outline, and keeps how big
// it looks by giving it the size it had.
type headingLevelFix struct {
	node  string
	level int
	size  float64
}

func (f headingLevelFix) apply(project *Project, _ string) (string, error) {
	n, _ := findProjectNode(project, f.node)
	if n == nil || n.Type != "heading" {
		return "", fmt.Errorf("heading %q is gone", f.node)
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	n.Props["level"] = float64(f.level)
	if n.Style == nil {
		n.Style = map[string]string{}
	}
	if n.Style["font-size"] == "" {
		n.Style["font-size"] = strconv.FormatFloat(f.size, 'f', -1, 64) + "px"
	}
	return "", nil
}

// addHeadingFix puts a heading first in a window, saying what the caller gives.
type addHeadingFix struct{ window string }

func (f addHeadingFix) apply(project *Project, value string) (string, error) {
	i := slices.IndexFunc(project.Windows, func(w *Window) bool { return w.ID == f.window })
	if i < 0 {
		return "", fmt.Errorf("window %q is gone", f.window)
	}
	root := project.Windows[i].Root
	if !CanContain(root.Type, "heading") {
		return "", fmt.Errorf("a %s cannot hold a heading", root.Type)
	}
	n, err := NewNode("heading", freeNodeID(project, "heading"))
	if err != nil {
		return "", err
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	n.Props["text"] = value
	n.Props["level"] = float64(1)
	root.Children = append([]*Node{n}, root.Children...)
	return n.ID, nil
}

// freeNodeID is an ID no node of the project has: prefix, or prefix and a number.
func freeNodeID(project *Project, prefix string) string {
	used := map[string]bool{}
	for _, w := range project.Windows {
		w.Root.Walk(func(n *Node) bool {
			used[n.ID] = true
			return true
		})
	}
	if !used[prefix] {
		return prefix
	}
	for i := 2; ; i++ {
		if id := prefix + "-" + strconv.Itoa(i); !used[id] {
			return id
		}
	}
}
