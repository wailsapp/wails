package fluidui

import (
	"fmt"
	"math"
)

func (ui *UI) retireResizableBoundaryIDs(w *Widget) {
	for _, child := range ui.children(w.ID) {
		if child.Kind == resizableHandleKind {
			child.accessibilityID = AccessibilityID(accessibilitySequence.Add(1))
		}
	}
}

// A generated handle names a boundary in the last arranged panel order. Do not
// reinterpret a queued native action while public panel membership is changing.
func (ui *UI) resizableSemanticOwner(handle *Widget) (*Widget, int) {
	w := ui.byID[handle.Parent]
	if w == nil || w.Kind != ResizableKind || w.Resizable == nil || validateResizable(w) != nil ||
		!finite(handle.Value) || handle.Value != math.Trunc(handle.Value) {
		return nil, 0
	}
	panels := ui.resizablePanels(w)
	index := int(handle.Value)
	if index < 0 || index+1 >= len(panels) || len(panels) != len(w.Resizable.order) || handle.ID != resizableHandleID(w, index) {
		return nil, 0
	}
	for i, panel := range panels {
		value := w.Resizable.sizes[panel.ID]
		if panel.ID != w.Resizable.order[i] || !finite(value) || value != clampPanelSize(value, w.Resizable.Panels[panel.ID]) {
			return nil, 0
		}
	}
	return w, index
}

func separatorPosition(sizes []float64, index int) float64 {
	position := 0.
	for _, size := range sizes[:index+1] {
		position += size
	}
	return position
}

func (ui *UI) resizableAccessibility(handle *Widget, node *AccessibilityNode) {
	w, index := ui.resizableSemanticOwner(handle)
	if w == nil {
		node.Actions = 0
		return
	}
	if handle.Text == "" && (handle.Accessibility == nil || handle.Accessibility.Label == nil) {
		referenced := false
		if handle.Accessibility != nil {
			_, referenced = ui.accessibilityReferencedText(handle.Accessibility.LabelledBy)
		}
		if !referenced {
			node.Name = fmt.Sprintf(ui.Locale().Text("resize-panels"), ui.Locale().Number(index+1))
		}
	}
	_, sizes, constraints := ui.panelSizes(w)
	low := separatorPosition(resizePanelShares(sizes, constraints, index, -100, true), index)
	high := separatorPosition(resizePanelShares(sizes, constraints, index, 100, true), index)
	node.Range = &AccessibilityRange{Min: low, Max: high, Value: separatorPosition(sizes, index)}
	if constraints[index].Collapsible {
		node.Expanded = accessibilityBoolean(sizes[index] != constraints[index].CollapsedSize)
	}
	if !ui.available(handle) || ui.resizableDrag != nil {
		return
	}
	if high > low {
		node.Actions |= AccessibilityIncrement | AccessibilityDecrement | AccessibilitySetValue
	}
	if constraints[index].Collapsible {
		node.Actions |= AccessibilityActivate | AccessibilityExpand | AccessibilityCollapse
	}
}

func (ui *UI) resizableAccessibilityRequest(handle *Widget, request AccessibilityRequest) bool {
	w, index := ui.resizableSemanticOwner(handle)
	if w == nil || !ui.available(handle) || ui.resizableDrag != nil {
		return false
	}
	_, sizes, _ := ui.panelSizes(w)
	position := separatorPosition(sizes, index)
	step := w.Resizable.KeyboardStep
	if step == 0 {
		step = 5
	}
	ownerID, handleID := w.accessibilityID, handle.accessibilityID
	switch request.Action {
	case AccessibilityActivate, AccessibilityExpand, AccessibilityCollapse:
		panel := w.Resizable.order[index]
		collapsed := request.Action == AccessibilityCollapse
		if request.Action == AccessibilityActivate {
			collapsed = sizes[index] != w.Resizable.Panels[panel].CollapsedSize
		}
		if ui.setPanelCollapsed(w.ID, panel, collapsed) != nil {
			return false
		}
	case AccessibilityIncrement:
		ui.resizePanel(w, index, step, true)
	case AccessibilityDecrement:
		ui.resizePanel(w, index, -step, true)
	case AccessibilitySetValue:
		node := AccessibilityNode{}
		ui.resizableAccessibility(handle, &node)
		if !finite(request.Value) || request.Value < node.Range.Min || request.Value > node.Range.Max {
			return false
		}
		ui.resizePanel(w, index, request.Value-position, true)
	default:
		return false
	}
	// Change callbacks may remove or replace the owner or its panel boundary.
	if ui.byID[w.ID] == w && w.accessibilityID == ownerID && ui.byID[handle.ID] == handle && handle.accessibilityID == handleID {
		if current, _ := ui.resizableSemanticOwner(handle); current == w {
			layout, _ := ui.ResizableLayout(w.ID)
			ui.emit(w, Commit, layout)
		}
	}
	return true
}
