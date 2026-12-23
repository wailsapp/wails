package fluidui

import (
	"fmt"
	"runtime"
)

// SourceLocation identifies authored code. It is metadata, not a compiler
// source map; generators may supply it and hand-written trees may use AtSource.
type SourceLocation struct {
	File         string
	Line, Column int
	Function     string
}

func (s SourceLocation) String() string {
	if s.File == "" {
		return "Source location not supplied"
	}
	if s.Line > 0 {
		return fmt.Sprintf("%s:%d", s.File, s.Line)
	}
	return s.File
}
func (e Element) WithSource(source SourceLocation) Element {
	if e.Widget != nil {
		e.Widget.Source = source
	}
	return e
}

// AtSource records this call site without enabling global stack capture.
func (e Element) AtSource() Element {
	pc, file, line, ok := runtime.Caller(1)
	if !ok {
		return e
	}
	source := SourceLocation{File: file, Line: line}
	if function := runtime.FuncForPC(pc); function != nil {
		source.Function = function.Name()
	}
	return e.WithSource(source)
}

type InspectionIssue struct {
	WidgetID, Code, Message string
}

// ElementInspection contains detached layout and semantics. Editable text,
// callback closures and document contents are deliberately absent.
type ElementInspection struct {
	ID, Parent                    string
	Kind                          Kind
	Bounds, Screen, VisibleBounds Rect
	Visible, Enabled, Focused     bool
	Children                      []string
	Source                        SourceLocation
	SourceOwner                   string
	Flex                          *FlexStyle
	Grid                          *GridStyle
	GridCell                      GridCell
	FontFamily                    FontFamily
	FontSize                      float64
	FontWeight                    int
	ScrollX, ScrollY              float64
	Role                          AccessibilityRole
	AccessibleName                string
	Issues                        []InspectionIssue
}

func (ui *UI) InspectElement(id string) (ElementInspection, error) {
	if ui == nil || ui.byID[id] == nil {
		return ElementInspection{}, fmt.Errorf("unknown element %q", id)
	}
	ui.childIndexOn()
	defer ui.childIndexOff()
	return ui.inspectElement(ui.byID[id]), nil
}
func (ui *UI) inspectElement(w *Widget) ElementInspection {
	result := ElementInspection{ID: w.ID, Parent: w.Parent, Kind: w.Kind, Bounds: w.Bounds, Screen: ui.screenBounds(w), VisibleBounds: ui.dragViewport(w), Visible: ui.visible(w), Enabled: ui.enabled(w), Focused: ui.focused == w.ID, Source: w.Source, Grid: cloneGrid(w.Grid), GridCell: w.GridCell, FontFamily: w.FontFamily, FontSize: w.Size, FontWeight: w.Weight, ScrollX: w.ScrollX, ScrollY: w.ScrollY, Role: accessibilityRole(w)}
	for owner := w; owner != nil; owner = ui.byID[owner.Parent] {
		if owner.Source.File != "" {
			result.Source, result.SourceOwner = owner.Source, owner.ID
			break
		}
	}
	if metrics, ok := ui.widgetBaselineMetrics(w); ok {
		result.FontFamily = widgetFontFamily(w)
		result.FontSize = metrics.Size
		if result.FontSize == 0 {
			result.FontSize = 14
		}
		result.FontSize *= ui.TextScale()
		result.FontWeight = metrics.Weight
		if result.FontWeight == 0 {
			result.FontWeight = 400
		}
	}
	if w.Flex != nil {
		style := *w.Flex
		result.Flex = &style
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		result.VisibleBounds = intersectAccessibilityBounds(result.VisibleBounds, ui.Viewport)
	}
	for _, child := range ui.children(w.ID) {
		result.Children = append(result.Children, child.ID)
	}
	result.AccessibleName, _ = ui.accessibilityText(w)
	if w.Password {
		result.AccessibleName = ""
		if w.Accessibility != nil && w.Accessibility.Label != nil {
			result.AccessibleName = *w.Accessibility.Label
		}
	}
	issue := func(code, message string) {
		result.Issues = append(result.Issues, InspectionIssue{WidgetID: w.ID, Code: code, Message: message})
	}
	if result.Visible && ui.tabStop(w) {
		if result.AccessibleName == "" {
			issue("accessible-name", "Interactive element has no accessible name.")
		}
		if result.Bounds.W <= 0 || result.Bounds.H <= 0 {
			issue("empty-target", "Interactive element has no laid-out hit area.")
		}
	}
	if err := validateSurface(w.Surface); err != nil {
		issue("surface", err.Error())
	}
	return result
}

// InspectTree retains logical tree order and includes hidden elements. Inspection
// is an explicit snapshot: it neither lays out nor changes application state.
func (ui *UI) InspectTree(root string) ([]ElementInspection, error) {
	if ui == nil {
		return nil, fmt.Errorf("cannot inspect nil UI")
	}
	if root != "" && ui.byID[root] == nil {
		return nil, fmt.Errorf("unknown inspection root %q", root)
	}
	ui.childIndexOn()
	defer ui.childIndexOff()
	var result []ElementInspection
	var visit func(*Widget)
	visit = func(w *Widget) {
		result = append(result, ui.inspectElement(w))
		for _, child := range ui.children(w.ID) {
			visit(child)
		}
	}
	if root != "" {
		visit(ui.byID[root])
	} else {
		for _, w := range ui.children("") {
			visit(w)
		}
	}
	return result, nil
}
