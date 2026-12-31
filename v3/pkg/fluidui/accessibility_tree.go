package fluidui

import (
	"context"
	"math"
	"runtime/trace"
	"strings"
)

// AccessibilityTree returns a detached snapshot in depth-first logical order,
// retaining insertion order between siblings. Hidden/inert subtrees and content
// outside the active modal are excluded. Disabled controls remain discoverable.
// Layout must be current; this method does not draw, reflow, or read GPU pixels.
func (ui *UI) AccessibilityTree() []AccessibilityNode {
	return ui.accessibilityTree(nil)
}

func (ui *UI) accessibilityTree(nodes []AccessibilityNode) []AccessibilityNode {
	if trace.IsEnabled() {
		defer trace.StartRegion(context.Background(), "fluidui.snapshot").End()
	}
	if ui.accessibility == nil {
		ui.accessibility = &accessibilityState{}
	}
	if ui.accessibility.building == nil {
		ui.accessibility.building = make(map[accessibilityChildKey]accessibilityChildEntry)
	}
	children := make(map[string][]*Widget)
	for _, w := range ui.widgets {
		children[w.Parent] = append(children[w.Parent], w)
	}
	// Composite controls can expose more semantic nodes than retained widgets.
	// Bound the initial allocation when a previously large tree shrinks.
	capacity := max(len(ui.widgets), min(ui.accessibility.snapshotNodeCount, 2*len(ui.widgets)))
	if nodes == nil || cap(nodes) < capacity {
		nodes = make([]AccessibilityNode, 0, capacity)
	}
	// Every clickable container asks for its children, for its name and role: index
	// them once for the snapshot, or a list of clickable rows is scanned once a row.
	ui.withChildIndex(func() { ui.appendAccessibilityNodes(children, "", 0, &nodes) })
	a := ui.accessibility
	a.children, a.building = a.building, a.children
	if len(a.building) > max(64, 2*len(a.children)) {
		a.building = nil
	} else {
		clear(a.building)
	}
	ui.accessibility.snapshotNodeCount = len(nodes)
	return nodes
}

func (ui *UI) appendAccessibilityNodes(children map[string][]*Widget, parent string, semanticParent AccessibilityID, nodes *[]AccessibilityNode) {
	kids := children[parent]
	if owner := ui.byID[parent]; owner != nil && owner.component != nil && owner.component.childOrder != nil {
		kids = owner.component.childOrder(kids)
	}
	for _, w := range kids {
		if !ui.accessibilityVisible(w) {
			continue
		}
		nextParent := semanticParent
		node, ok := ui.accessibilityNode(w)
		ownerIndex := len(*nodes)
		// The real search editor precedes built-in command results. Explicit
		// child providers retain the ordinary provider-before-widget ordering.
		resultsAfter := w.Kind == CommandKind && (w.Accessibility == nil || w.Accessibility.Children == nil)
		if ok {
			node.Parent = semanticParent
			*nodes = append(*nodes, node)
			nextParent = node.ID
			if !resultsAfter {
				ui.appendAccessibilityChildren(w, node, ownerIndex, nodes)
			}
		}
		ui.appendAccessibilityNodes(children, w.ID, nextParent, nodes)
		if ok && resultsAfter {
			ui.appendAccessibilityChildren(w, node, ownerIndex, nodes)
		}
	}
}

func (ui *UI) accessibilityVisible(w *Widget) bool {
	if !ui.visible(w) {
		return false
	}
	hidden := false
	for p, depth := w, 0; p != nil && depth <= len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		if p.Inert {
			return false
		}
		hidden = hidden || p.Accessibility != nil && p.Accessibility.Hidden
	}
	return ui.resizableAvailable(w) && !hidden
}

func (ui *UI) accessibilityNode(w *Widget) (AccessibilityNode, bool) {
	if modal := ui.topModal(); modal != nil && !ui.descendant(w, modal.ID) && !ui.inGuide(w) {
		return AccessibilityNode{}, false
	}
	role := accessibilityRole(w)
	// A button's contents are presentation to many screen readers, so a pressable
	// container with controls of its own stays a group that can be activated,
	// unless the application chose its role.
	if role == AccessibilityButton && w.pressableContainer() && (w.Accessibility == nil || w.Accessibility.Role == "") {
		if _, controls := ui.containerContent(w); controls {
			role = AccessibilityGroup
		}
	}
	if role == "" || role == AccessibilityPresentation {
		return AccessibilityNode{}, false
	}
	n := AccessibilityNode{
		ID: w.accessibilityID, WidgetID: w.ID, Role: role,
		Bounds: ui.screenBounds(w), VisibleBounds: ui.dragViewport(w),
		Disabled: !ui.enabled(w), Focused: ui.focused == w.ID, Invalid: w.Invalid,
		Actions: ui.accessibilityActions(w),
	}
	if ui.Viewport.W > 0 && ui.Viewport.H > 0 {
		n.VisibleBounds = intersectAccessibilityBounds(n.VisibleBounds, ui.Viewport)
	}
	n.Offscreen = n.VisibleBounds.W <= 0 || n.VisibleBounds.H <= 0
	n.Name, n.Description = ui.accessibilityText(w)
	if role == AccessibilityHeading {
		n.Level = typographyHeading(w)
	}
	if role == AccessibilityTextField || role == AccessibilityTextArea || role == AccessibilityComboBox {
		n.Placeholder = w.Placeholder
	}

	if w.Kind == SpinnerKind || w.Loading != nil && w.Loading.Active || w.Accessibility != nil && w.Accessibility.Busy {
		n.Busy = true
	}
	if w.Kind == CheckboxKind || w.Kind == SwitchKind || w.Kind == RadioKind {
		n.Checked = accessibilityBoolean(w.Checked)
		if w.Kind == CheckboxKind && w.Indeterminate && role == AccessibilityCheckbox {
			n.Checked = AccessibilityMixed
		}
	}
	if w.Kind == ToggleKind || w.Kind == ToggleGroupKind {
		n.Pressed = accessibilityBoolean(w.Checked)
	}
	n.Expanded = ui.accessibilityExpanded(w)
	if w.Kind == DropdownKind {
		n.Popup = AccessibilityMenu
	}
	n.Range, n.ValueText = accessibilityValue(w)
	if list, ok := w.StateProvider.(*VirtualList); ok {
		n.SetSize = list.Count()
	}
	ui.accessibilityEditingState(w, &n)
	if w.Kind == resizableHandleKind {
		ui.resizableAccessibility(w, &n)
	}
	if w.custom != nil {
		ui.customAccessibility(w, &n)
	}
	if w.component != nil && w.component.accessible != nil {
		// Keep the indirect call's pointer local to this branch. Passing
		// &n would put every widget's node on the heap, even plain labels.
		componentNode := n
		w.component.accessible(ui, w, &componentNode)
		n = componentNode
	}
	// A current breadcrumb remains readable, including caller role overrides,
	// but has no actions even if Checked changed after it received focus.
	if w.Kind == BreadcrumbKind && w.Checked {
		n.Actions = 0
	}
	return n, true
}

func (ui *UI) accessibilityEditingState(w *Widget, n *AccessibilityNode) {
	if w.Kind == ScrollAreaKind {
		view, limits := ui.scrollViewport(w), ui.scrollLimits(w)
		n.Scroll = &AccessibilityScroll{X: clamp(w.ScrollX, 0, limits.X), Y: clamp(w.ScrollY, 0, limits.Y), MaxX: limits.X, MaxY: limits.Y, ViewWidth: max(0, view.W), ViewHeight: max(0, view.H)}
	}
	if w.Kind == TextareaKind && !w.Password {
		p := ui.textPresentationFor(w)
		limit := max(0, float64(len(p.rows))*p.lineHeight-p.contentHeight(w))
		n.Scroll = &AccessibilityScroll{Y: clamp(p.scrollY, 0, limit), MaxY: limit, ViewWidth: p.contentWidth(w), ViewHeight: p.contentHeight(w)}
	}
	if n.Scroll != nil && ui.available(w) {
		n.Actions |= AccessibilitySetScroll | AccessibilityScrollBy
	}
	if ui.available(w) {
		for p, depth := ui.parentOf(w), 0; p != nil && depth <= len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
			if p.Kind == ScrollAreaKind {
				n.Actions |= AccessibilityScrollIntoView
				break
			}
		}
	}
	n.Text = ui.accessibilityTextValue(w)
	if n.Text != nil && n.Text.Multiline && (w.Accessibility == nil || w.Accessibility.Role == "") {
		n.Role = AccessibilityTextArea
	}
	if n.Text != nil && ui.focusAvailable(w) {
		n.Actions |= AccessibilitySetSelection | AccessibilityScrollIntoView | AccessibilityCopyText
		if !n.Text.ReadOnly {
			n.Actions |= AccessibilitySetText | AccessibilityReplaceText | AccessibilityCutText | AccessibilityPasteText
		}
		if w.Accessibility != nil {
			// A text view is a preview and a terminal's screen is output: there
			// is no selection for a screen reader to set or copy.
			switch w.Accessibility.TextSource.(type) {
			case textViewReading, terminalReading:
				n.Actions &^= AccessibilitySetSelection | AccessibilityCopyText
			}
		}
		if n.Text.Protected {
			n.Actions &^= AccessibilitySetSelection | AccessibilityReplaceText | AccessibilityCopyText | AccessibilityCutText | AccessibilityPasteText
		}
	}
	if n.Expanded != "" && ui.focusAvailable(w) {
		n.Actions |= AccessibilityExpand | AccessibilityCollapse
	}
	if w.Kind == CalendarKind && w.Calendar != nil {
		n.MultiSelectable = w.Calendar.Mode == CalendarMultiple
		n.SelectionRequired = w.Calendar.Required
	}
	if w.Kind == TabsListKind {
		n.SelectionRequired = true
	}
	if w.Kind == TabKind || w.Kind == RadioKind || w.Kind == BreadcrumbKind || w.Kind == PaginationKind || w.Kind == ButtonKind && n.Role == AccessibilityListItem {
		n.Selected = accessibilityBoolean(w.Checked)
	}
	if w.Kind == DialogKind || w.Kind == SheetKind || w.Kind == AlertDialogKind {
		n.Modal = true
	}
	if (n.Role == AccessibilityTab || n.Role == AccessibilityRadio || w.Kind == BreadcrumbKind || w.Kind == PaginationKind) && ui.focusAvailable(w) {
		n.Actions |= AccessibilitySelect
	}
}

func accessibilityRole(w *Widget) AccessibilityRole {
	if w.Accessibility != nil && w.Accessibility.Role != "" {
		return w.Accessibility.Role
	}
	switch w.StateProvider.(type) {
	case *VirtualList:
		return AccessibilityList
	case *TreeView:
		return AccessibilityTree
	case *VirtualGrid:
		return AccessibilityGrid
	}
	if w.Accessibility != nil && w.Accessibility.TextSource != nil {
		return AccessibilityTextField
	}
	// Typography is painted as a custom widget but is prose to a reader. A custom
	// element speaks for itself, and blank text has nothing to say.
	if w.Kind == CustomKind && w.custom == nil && isTypography(w) && strings.TrimSpace(w.Text) != "" {
		if typographyHeading(w) > 0 {
			return AccessibilityHeading
		}
		return AccessibilityText
	}
	switch w.Kind {
	case InputKind, InputOTPKind, TimePickerKind:
		return AccessibilityTextField
	case TextareaKind:
		return AccessibilityTextArea
	case TabsListKind:
		return AccessibilityTabList
	case TabKind:
		return AccessibilityTab
	case TabsContentKind:
		return AccessibilityTabPanel
	case DialogKind, SheetKind, AlertDialogKind:
		return AccessibilityDialog
	case AlertKind:
		return AccessibilityAlert
	case SelectKind, ComboboxKind, DatePickerKind:
		return AccessibilityComboBox
	case DropdownKind, AccordionKind:
		return AccessibilityButton
	case CalendarKind:
		return AccessibilityGrid
	// A chart is a picture of its data, which its description reads out.
	case ImageKind, AvatarKind, ChartKind:
		return AccessibilityImage
	case SeparatorKind, resizableHandleKind:
		return AccessibilitySeparator
	case ButtonKind, ToggleKind, ToggleGroupKind, InputGroupButtonKind, dialogCloseKind:
		return AccessibilityButton
	case BreadcrumbKind, PaginationKind:
		return AccessibilityLink
	case CheckboxKind:
		return AccessibilityCheckbox
	case RadioKind:
		return AccessibilityRadio
	case SliderKind:
		return AccessibilitySlider
	// A spinner is progress of an unknown amount.
	case ProgressKind, SpinnerKind:
		return AccessibilityProgress
	case SwitchKind:
		return AccessibilitySwitch
	case ItemKind:
		if w.pressableItem() {
			return AccessibilityButton
		}
		return AccessibilityText
	case FlexKind:
		if w.pressableContainer() {
			return AccessibilityButton
		}
		return AccessibilityGroup
	case TextKind, LabelKind, BadgeKind, KbdKind, EmptyKind, ButtonGroupTextKind, InputGroupTextKind:
		return AccessibilityText
	case CardKind, ScrollAreaKind, CollapsibleKind, CollapsibleContentKind, ButtonGroupKind, ForceGraphKind, honeycombKind, ResizableKind, CommandKind:
		return AccessibilityGroup
	}
	return ""
}

func accessibilityName(w *Widget) string {
	if w.Accessibility != nil && w.Accessibility.TextSource != nil {
		return ""
	}
	// Editable contents are values, never inferred names.
	switch w.Kind {
	case InputKind, TextareaKind, InputOTPKind, TimePickerKind:
		return ""
	}
	return w.Text
}

func intersectAccessibilityBounds(a, b Rect) Rect {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return Rect{x, y, max(0, min(a.X+a.W, b.X+b.W)-x), max(0, min(a.Y+a.H, b.Y+b.H)-y)}
}

// Keep numeric and formatted values in the same snapshot, and never pass
// malformed numbers or editable field contents to an application formatter.
// Progress is always determinate with a [0,1] range, and its displayed value is
// clamped like the renderer's own fraction.
func accessibilityValue(w *Widget) (*AccessibilityRange, string) {
	if w.number != nil {
		return w.number.accessibilityValue()
	}
	var value *AccessibilityRange
	switch w.Kind {
	case SliderKind:
		if !accessibilitySliderValid(w) {
			return nil, ""
		}
		value = &AccessibilityRange{Min: w.Min, Max: w.Max, Value: w.Value}
	case ProgressKind:
		if w.Indeterminate {
			return nil, ""
		}
		progress := w.Value
		if math.IsNaN(progress) {
			progress = 0
		}
		value = &AccessibilityRange{Min: 0, Max: 1, Value: clamp(progress, 0, 1)}
	default:
		return nil, ""
	}
	text := ""
	if a := w.Accessibility; a != nil && a.FormatValue != nil {
		text = a.FormatValue(value.Value)
	}
	return value, text
}

func (ui *UI) accessibilityExpanded(w *Widget) AccessibilityBoolean {
	if w.Kind == SelectKind || w.Kind == DropdownKind {
		return accessibilityBoolean(ui.selectMenu != nil && ui.selectMenu.owner == w.ID)
	}
	if w.Kind == AccordionKind {
		return accessibilityBoolean(w.Open)
	}
	// A row can be a collapsible's trigger too, as a ToolCall's header is.
	if target := ui.byID[w.Trigger]; (w.Kind == ButtonKind || w.Kind == FlexKind) && target != nil && target.Kind == CollapsibleKind {
		return accessibilityBoolean(target.Open)
	}
	return ""
}
