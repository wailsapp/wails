package constructor

import (
	"cmp"
	"fmt"
	"image/color"
	"runtime/debug"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// An Inspector page that cannot be built. A page can panic, return an error, or define
// a widget the toolkit refuses, and then UI.Replace keeps the tree it had: the Inspector
// went on showing the last component's page as though it were this one's, and editing
// it changed the wrong component. Now the page is replaced by a short panel that names
// the page and what went wrong, keeps the tab strip so that another page is one press
// away, and offers the details to copy for a report. The design is untouched: only the
// page could not be drawn. The failure goes to the Console once, and to the status line.

const (
	inspectorFailureTitle   = "inspector:failure:title"
	inspectorFailureMessage = "inspector:failure:message"
	inspectorFailureCopy    = "inspector:failure:copy"
)

// inspectorState is what the Inspector keeps between builds that its pages do not hold
// themselves.
type inspectorState struct {
	// failureLogged is the failure last written to the Console, so that a page rebuilt
	// with the same failure is not written again until a page builds.
	failureLogged string
	// styleOpen is the Style page's groups the person has opened or closed, by name
	// (editor_style_groups.go).
	styleOpen map[string]bool
	// styleSetOnly shows only the style properties that have a value, and styleListing
	// is what that list is showing.
	styleSetOnly bool
	styleListing styleListing
	// nav is each page's scroll offset (editor_inspector_nav.go).
	nav inspectorNav
}

// inspectorFailure is a page that failed to build, and why.
type inspectorFailure struct {
	// Page names it, as "the Properties page of Title (heading · heading)", and Message
	// is the first line of the failure.
	Page, Message string
	// Details is what Copy details copies: the page, the failure, and for a panic where
	// it happened.
	Details string
}

// inspectorPanic is a panic in a page's builder, and where it happened.
type inspectorPanic struct {
	value any
	stack []byte
}

func (p *inspectorPanic) Error() string { return fmt.Sprintf("panic: %v", p.value) }

// recoverInspectorBuild runs build and turns a panic into an error.
func recoverInspectorBuild(build func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = &inspectorPanic{value: r, stack: debug.Stack()}
		}
	}()
	return build()
}

// inspectorPageBuild builds the Inspector's page. Tests replace it to make one fail.
var inspectorPageBuild = (*Editor).buildInspectorPage

// buildInspector builds the page for what is selected and the tab that is chosen, or
// shows why it could not. The error it returns is for the status line.
func (e *Editor) buildInspector() error {
	e.leaveInspectorPage()
	err := recoverInspectorBuild(func() error { return inspectorPageBuild(e) })
	if err == nil {
		e.inspectorState.failureLogged = ""
		e.enterInspectorPage()
		return nil
	}
	failure := e.describeInspectorFailure(err)
	e.inspectorFocus = ""
	e.showInspectorFailure(failure)
	e.logInspectorFailure(failure)
	return fmt.Errorf("Couldn't show %s: %s. The details are in the Console", failure.Page, strings.TrimSuffix(failure.Message, "."))
}

// describeInspectorFailure names the page that failed, and the failure.
func (e *Editor) describeInspectorFailure(err error) inspectorFailure {
	tab := cmp.Or(e.inspectorTab, "Properties")
	page := "the " + tab + " page"
	added := isAddedInspectorPage(tab)
	switch ids := e.Document.SelectedIDs(); {
	case added || tab == "Project" || tab == "History" || tab == "Analysis" || tab == componentTabLabel:
	case len(ids) > 1:
		page += fmt.Sprintf(" of %d selected components", len(ids))
	default:
		if node := e.Document.Node(e.Document.Selected); node != nil {
			page += fmt.Sprintf(" of %s (%s · %s)", cmp.Or(node.Name, node.Type), node.Type, node.ID)
		}
	}
	whole := strings.TrimSpace(err.Error())
	message := whole
	if first, _, cut := strings.Cut(whole, "\n"); cut {
		message = first + " …"
	}
	var details strings.Builder
	fmt.Fprintf(&details, "Constructor couldn't build an Inspector page\nPage: %s\nError: %s\n", page, whole)
	if e.Path != "" {
		fmt.Fprintf(&details, "File: %s\n", e.Path)
	}
	if p, ok := err.(*inspectorPanic); ok {
		fmt.Fprintf(&details, "\n%s", p.stack)
	}
	return inspectorFailure{Page: page, Message: message, Details: details.String()}
}

// showInspectorFailure puts the failure panel where the page would be: with the tab
// strip, or without it when the strip is what fails, or else an empty Inspector.
// Whatever happens, the last page does not stay.
func (e *Editor) showInspectorFailure(failure inspectorFailure) {
	parent := inspectorBody
	width := e.panelWidth("inspector")
	for _, tabs := range []bool{true, false} {
		if recoverInspectorBuild(func() error { return e.installInspector(e.inspectorFailureWidgets(parent, width, failure, tabs)) }) == nil {
			return
		}
	}
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Percent(100), Height: fluidui.Px(1)}}
	e.reportBuild(e.UI.Replace(root.ID, root))
}

// inspectorFailureWidgets is the panel: the tab strip when tabs is true, what failed,
// and Copy details.
func (e *Editor) inspectorFailureWidgets(parent string, width float64, failure inspectorFailure, tabs bool) []*fluidui.Widget {
	e.inspectorHead = 0
	root := &fluidui.Widget{ID: "editor:inspector", Parent: parent, Kind: fluidui.FlexKind, Bounds: fluidui.Rect{X: 12, Y: 10, W: width}, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(width)}}
	defs := []*fluidui.Widget{root}
	y := 0.0
	if tabs {
		defs = append(defs, e.inspectorTabs(root.ID, width, &y)...)
	}
	defs = append(defs, &fluidui.Widget{ID: inspectorFailureTitle, Parent: root.ID, Kind: fluidui.TextKind, Text: "This page couldn't be shown", Size: 13, Weight: 600, Flex: absolute(0, y, width, 20)})
	y += 26
	text := fmt.Sprintf("Constructor couldn't build %s: %s. The design is unchanged. Choose another tab or component, or copy the details to report it.", failure.Page, strings.TrimSuffix(failure.Message, "."))
	height := paragraphHeight(text, width-2*inspectorInset, 11)
	defs = append(defs, &fluidui.Widget{ID: inspectorFailureMessage, Parent: root.ID, Kind: fluidui.CustomKind, Text: text, Size: 11, Flex: absolute(0, y, width, height), Paint: e.paragraph(text, 11, 400, func() color.NRGBA { return e.Theme.MutedForeground }),
		Accessibility: &fluidui.AccessibilityOptions{Role: fluidui.AccessibilityText, Label: &text}})
	y += height + 10
	details := failure.Details
	defs = append(defs, &fluidui.Widget{ID: inspectorFailureCopy, Parent: root.ID, Kind: fluidui.ButtonKind, Text: "Copy details", Size: 12, Variant: fluidui.Outline, Icons: fluidui.IconSlots{Leading: lucide.Copy}, Tooltip: "Copy what failed, and where, to report it", Flex: absolute(0, y, 140, 30), OnEvent: func(ev fluidui.Event) {
		if ev.Type != fluidui.Click {
			return
		}
		if e.UI.Clipboard == nil {
			e.Status = "There is no clipboard here: the details are in the Console"
			return
		}
		if err := e.UI.Clipboard.WriteText(details); err != nil {
			e.Status = "Clipboard: " + err.Error()
			return
		}
		e.Status = "Copied what failed"
	}})
	y += 30
	root.Bounds.X = 0
	root.Flex.Width = fluidui.Percent(100)
	fitInspectorFields(defs[1:])
	if button := defs[len(defs)-1]; button.Flex != nil {
		// A button is as wide as it says, not the panel.
		button.Flex.Right, button.Flex.Width = fluidui.Length{}, fluidui.Px(140)
	}
	root.Flex.Height = fluidui.Px(y + 16)
	return defs
}

// logInspectorFailure writes the failure to the Console once.
func (e *Editor) logInspectorFailure(failure inspectorFailure) {
	key := failure.Page + "\x00" + failure.Message
	if e.inspectorState.failureLogged == key {
		return
	}
	e.inspectorState.failureLogged = key
	// The whole failure, and where a panic happened, for whoever has no clipboard.
	e.ConsolePrint(time.Now().Format(time.TimeOnly) + "  The Inspector couldn't build " + failure.Page + ": " + failure.Message)
	e.ConsolePrint(strings.Split(strings.TrimRight(failure.Details, "\n"), "\n")...)
}
