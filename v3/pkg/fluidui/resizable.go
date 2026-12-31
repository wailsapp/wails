package fluidui

import (
	"fmt"
	"math"
	"strings"
)

// ResizablePanelOptions describes percentage shares of the group's space after
// its one-pixel separators. Size=0 is automatic; MaxSize=0 means 100. A collapsed
// panel uses CollapsedSize, and otherwise remains between MinSize and MaxSize.
type ResizablePanelOptions struct {
	Size, MinSize, MaxSize float64
	Collapsible, Collapsed bool
	CollapsedSize          float64
}

// ResizableOptions arranges the group's direct children as clipped panels.
// Panels is keyed by child ID; omitted children have equal automatic sizes and
// no constraints. Sizes survive group/window resizing as percentages. Separators
// support pointer dragging, arrows (KeyboardStep%, default 5), Home/End and
// Enter to collapse/restore the preceding panel. Escape cancels an active drag.
type ResizableOptions struct {
	Vertical, WithHandle bool
	KeyboardStep         float64
	Panels               map[string]ResizablePanelOptions
	sizes, expanded      map[string]float64
	order                []string
	initialized          bool
}

// ResizablePanelSize is one entry of the copied []ResizablePanelSize carried by
// Change and Commit events. Change follows a new layout; Commit ends a pointer
// or keyboard resize. CancelPointer/Escape restores the drag's original layout.
type ResizablePanelSize struct {
	ID        string
	Size      float64
	Collapsed bool
}

type resizableDrag struct {
	owner         string
	index         int
	start, extent float64
	sizes         []float64
	ids           []string
}

func panelLimits(p ResizablePanelOptions) (float64, float64) {
	maximum := p.MaxSize
	if maximum == 0 {
		maximum = 100
	}
	return p.MinSize, maximum
}

func validateResizable(w *Widget) error {
	if w.Resizable == nil {
		return nil
	}
	c := w.Resizable
	if !finite(c.KeyboardStep) || c.KeyboardStep < 0 || c.KeyboardStep > 100 {
		return fmt.Errorf("resizable KeyboardStep must be between 0 and 100")
	}
	for id, p := range c.Panels {
		if id == "" {
			return fmt.Errorf("resizable panel options require a child ID")
		}
		for _, size := range []float64{p.Size, p.MinSize, p.MaxSize, p.CollapsedSize} {
			if !finite(size) || size < 0 || size > 100 {
				return fmt.Errorf("resizable panel %q requires percentages between 0 and 100", id)
			}
		}
		minimum, maximum := panelLimits(p)
		if minimum > maximum || p.CollapsedSize > minimum || p.Collapsed && !p.Collapsible {
			return fmt.Errorf("resizable panel %q has inconsistent constraints", id)
		}
	}
	return resizableConstraintTotals(c.Panels)
}

func resizableConstraintTotals(options map[string]ResizablePanelOptions) error {
	if len(options) == 0 {
		return nil
	}
	minimum := 0.
	for _, p := range options {
		low, _ := panelLimits(p)
		if p.Collapsible {
			low = p.CollapsedSize
		}
		minimum += low
	}
	if minimum > 100+1e-7 {
		return fmt.Errorf("resizable panel constraints cannot fill 100 percent")
	}
	return nil
}

func (ui *UI) validateResizableLayout(w *Widget) error {
	if err := validateResizable(w); err != nil {
		return err
	}
	panels := ui.resizablePanels(w)
	if len(panels) == 0 {
		return nil
	}
	maximum := 0.
	for _, panel := range panels {
		_, high := panelLimits(w.Resizable.Panels[panel.ID])
		maximum += high
	}
	if maximum < 100-1e-7 {
		return fmt.Errorf("resizable panel maxima cannot fill the group")
	}
	_, sizes, constraints := ui.panelSizes(w)
	total := 0.
	for _, size := range normalizePanelSizes(sizes, constraints) {
		total += size
	}
	if math.Abs(total-100) > 1e-6 {
		return fmt.Errorf("resizable collapse and size constraints cannot fill the group")
	}
	return nil
}

// A splitter names the handles it makes by its own ID, this infix and a number.
const resizableHandleInfix = "::handle:"

func (ui *UI) validateResizableChild(w *Widget) error {
	// Reserve generated IDs before registration so a failed Add cannot leave a
	// half-created group or panel behind. Every Add comes through here, so only
	// a new splitter, which is rare, looks at all the widgets there are.
	if w.Kind == ResizableKind {
		for _, existing := range ui.widgets {
			if strings.HasPrefix(existing.ID, w.ID+resizableHandleInfix) {
				return fmt.Errorf("resizable handle ID %q already exists", existing.ID)
			}
		}
	}
	// An ID can only be one of a splitter's handle IDs if it holds the infix,
	// and then the splitter is named by what comes before it.
	for at := 0; ; at++ {
		i := strings.Index(w.ID[at:], resizableHandleInfix)
		if i < 0 {
			break
		}
		at += i
		if owner := ui.byID[w.ID[:at]]; owner != nil && owner.Kind == ResizableKind && !(w.Kind == resizableHandleKind && w.Parent == owner.ID) {
			return fmt.Errorf("resizable handle IDs are reserved")
		}
	}
	p := ui.byID[w.Parent]
	if p == nil || p.Kind != ResizableKind || w.Kind == resizableHandleKind {
		return nil
	}
	if strings.HasPrefix(w.ID, p.ID+resizableHandleInfix) {
		return fmt.Errorf("resizable handle IDs are reserved")
	}
	options := make(map[string]ResizablePanelOptions)
	for id, option := range p.Resizable.Panels {
		options[id] = option
	}
	for _, child := range ui.resizablePanels(p) {
		options[child.ID] = p.Resizable.Panels[child.ID]
	}
	options[w.ID] = p.Resizable.Panels[w.ID]
	return resizableConstraintTotals(options)
}

func (ui *UI) initResizable(w *Widget) error {
	if w.Resizable == nil {
		w.Resizable = &ResizableOptions{}
	}
	w.Resizable.sizes = make(map[string]float64)
	w.Resizable.expanded = make(map[string]float64)
	return nil
}

func resizableHandleID(w *Widget, index int) string {
	return fmt.Sprintf("%s%s%d", w.ID, resizableHandleInfix, index)
}

func (ui *UI) resizablePanels(w *Widget) []*Widget {
	var panels []*Widget
	for _, child := range ui.children(w.ID) {
		if !child.Hidden && child.Kind != resizableHandleKind && !isOverlay(child) {
			panels = append(panels, child)
		}
	}
	return panels
}

func (ui *UI) syncResizable(w *Widget) error {
	panels := ui.resizablePanels(w)
	for index := 0; index+1 < len(panels); index++ {
		id := resizableHandleID(w, index)
		if existing := ui.byID[id]; existing != nil {
			if existing.Kind != resizableHandleKind || existing.Parent != w.ID {
				return fmt.Errorf("resizable handle ID %q already exists", id)
			}
		} else if err := ui.Add(&Widget{ID: id, Kind: resizableHandleKind, Parent: w.ID, Value: float64(index)}); err != nil {
			return err
		}
	}
	for _, child := range ui.children(w.ID) {
		if child.Kind == resizableHandleKind {
			child.Hidden = int(child.Value)+1 >= len(panels)
		}
	}
	c := w.Resizable
	changed := len(panels) != len(c.order)
	for i, panel := range panels {
		if i >= len(c.order) || c.order[i] != panel.ID {
			changed = true
		}
	}
	if !changed {
		return nil
	}
	// Index-based retained handles can now represent different panel boundaries.
	// Rotate their native identities so old detached requests cannot resize them.
	ui.retireResizableBoundaryIDs(w)
	if ui.resizableDrag != nil && ui.resizableDrag.owner == w.ID {
		ui.resizableDrag = nil
	}
	values, constraints := make([]float64, len(panels)), make([]ResizablePanelOptions, len(panels))
	auto, used := 0, 0.
	for i, panel := range panels {
		p := c.Panels[panel.ID]
		constraints[i] = p
		value, retained := c.sizes[panel.ID]
		retained = retained && c.initialized
		if !retained {
			value = p.Size
			if p.Collapsed {
				value = p.CollapsedSize
				if p.Size > p.CollapsedSize {
					c.expanded[panel.ID] = p.Size
				}
			}
		}
		if !retained && value == 0 && !p.Collapsed {
			values[i] = -1
			auto++
		} else {
			values[i] = value
			used += value
		}
	}
	if auto > 0 && used >= 100 {
		share := 100 / float64(len(panels))
		for i := range values {
			if values[i] >= 0 {
				values[i] *= (100 - share*float64(auto)) / used
			}
		}
		used = 100 - share*float64(auto)
	}
	for i := range values {
		if values[i] < 0 {
			values[i] = max(0, 100-used) / float64(auto)
		}
	}
	values = normalizePanelSizes(values, constraints)
	c.order = c.order[:0]
	for i, panel := range panels {
		c.order = append(c.order, panel.ID)
		c.sizes[panel.ID] = values[i]
	}
	return nil
}

func clampPanelSize(value float64, p ResizablePanelOptions) float64 {
	minimum, maximum := panelLimits(p)
	if value < minimum {
		if p.Collapsible && value < (minimum+p.CollapsedSize)/2 {
			return p.CollapsedSize
		}
		return minimum
	}
	return min(maximum, value)
}

func normalizePanelSizes(values []float64, constraints []ResizablePanelOptions) []float64 {
	next := append([]float64{}, values...)
	total := 0.
	for _, value := range next {
		total += value
	}
	for i, value := range next {
		if total == 0 {
			value = 100 / float64(len(next))
		} else {
			value *= 100 / total
		}
		next[i] = clampPanelSize(value, constraints[i])
	}
	remainder := 100.
	for _, value := range next {
		remainder -= value
	}
	for i := range next {
		value := clampPanelSize(next[i]+remainder, constraints[i])
		remainder -= value - next[i]
		next[i] = value
		if math.Abs(remainder) < 1e-7 {
			break
		}
	}
	return next
}

func (ui *UI) panelSizes(w *Widget) ([]*Widget, []float64, []ResizablePanelOptions) {
	panels := ui.resizablePanels(w)
	values, constraints := make([]float64, len(panels)), make([]ResizablePanelOptions, len(panels))
	for i, panel := range panels {
		values[i], constraints[i] = w.Resizable.sizes[panel.ID], w.Resizable.Panels[panel.ID]
	}
	return panels, values, constraints
}

func resizableExtent(w *Widget, count int) float64 {
	extent := w.Bounds.W
	if w.Resizable.Vertical {
		extent = w.Bounds.H
	}
	return max(0, extent-float64(max(0, count-1)))
}

func (ui *UI) layoutResizable(w *Widget) {
	if err := ui.syncResizable(w); err != nil {
		return
	}
	panels, sizes, _ := ui.panelSizes(w)
	w.Resizable.initialized = true
	extent, at := resizableExtent(w, len(panels)), 0.
	for i, panel := range panels {
		size := extent * sizes[i] / 100
		panel.Bounds = Rect{at, 0, size, w.Bounds.H}
		if w.Resizable.Vertical {
			panel.Bounds = Rect{0, at, w.Bounds.W, size}
		}
		if isFlexContainer(panel) {
			ui.layoutFlex(panel)
		} else {
			ui.layoutRoot(panel, Rect{W: panel.Bounds.W, H: panel.Bounds.H}, false)
		}
		at += size
		if i+1 < len(panels) {
			handle := ui.byID[resizableHandleID(w, i)]
			hitSize := 4.
			if w.Resizable.WithHandle {
				hitSize = 12
			}
			handle.Bounds = Rect{at - (hitSize-1)/2, 0, hitSize, w.Bounds.H}
			if w.Resizable.Vertical {
				handle.Bounds = Rect{0, at - (hitSize-1)/2, w.Bounds.W, hitSize}
			}
			handle.Disabled = extent <= 0
			at++
		}
	}
}

// ResizableLayout returns current percentages in visible panel order.
func (ui *UI) ResizableLayout(id string) ([]ResizablePanelSize, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != ResizableKind {
		return nil, fmt.Errorf("%q is not a resizable group", id)
	}
	if err := ui.syncResizable(w); err != nil {
		return nil, err
	}
	var layout []ResizablePanelSize
	for _, panel := range ui.resizablePanels(w) {
		size, p := w.Resizable.sizes[panel.ID], w.Resizable.Panels[panel.ID]
		layout = append(layout, ResizablePanelSize{panel.ID, size, p.Collapsible && math.Abs(size-p.CollapsedSize) < 1e-7})
	}
	return layout, nil
}

// SetResizableLayout normalises the supplied shares and enforces panel limits.
// The map must contain exactly the visible panel IDs. It emits Change on change.
func (ui *UI) SetResizableLayout(id string, sizes map[string]float64) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ResizableKind {
		return fmt.Errorf("%q is not a resizable group", id)
	}
	panels, _, constraints := ui.panelSizes(w)
	if len(sizes) != len(panels) {
		return fmt.Errorf("resizable layout requires all visible panel IDs")
	}
	values := make([]float64, len(panels))
	for i, panel := range panels {
		value, ok := sizes[panel.ID]
		if !ok || !finite(value) || value < 0 {
			return fmt.Errorf("invalid resizable share for %q", panel.ID)
		}
		values[i] = value
	}
	next := normalizePanelSizes(values, constraints)
	total := 0.
	for _, value := range next {
		total += value
	}
	if len(next) > 0 && math.Abs(total-100) > 1e-6 {
		return fmt.Errorf("resizable constraints cannot satisfy the requested layout")
	}
	if ui.resizableDrag != nil && ui.resizableDrag.owner == w.ID {
		ui.resizableDrag = nil
	}
	w.Resizable.initialized = true
	ui.applyPanelSizes(w, panels, next)
	return nil
}

func (ui *UI) applyPanelSizes(w *Widget, panels []*Widget, sizes []float64) bool {
	changed := false
	for i, panel := range panels {
		old, p := w.Resizable.sizes[panel.ID], w.Resizable.Panels[panel.ID]
		if math.Abs(old-sizes[i]) > 1e-7 {
			changed = true
			if p.Collapsible && old > p.CollapsedSize && sizes[i] == p.CollapsedSize {
				w.Resizable.expanded[panel.ID] = old
			}
			w.Resizable.sizes[panel.ID] = sizes[i]
		}
	}
	if changed {
		ui.layoutResizable(w)
		ui.layoutDatePickers()
		ui.layoutComboboxes()
		ui.layoutPopovers()
		ui.dismissResizableContent(w)
		layout, _ := ui.ResizableLayout(w.ID)
		ui.emit(w, Change, layout)
	}
	return changed
}

// resizePanelShares transfers space from the panels on one side of a separator
// to those on the other, walking outward when an adjacent panel hits its limit.
// Collapsible panels snap at their midpoint; both sides must still sum to 100.
func resizePanelShares(initial []float64, constraints []ResizablePanelOptions, index int, delta float64, keyboard bool) []float64 {
	if index < 0 || index+1 >= len(initial) || math.Abs(delta) < 1e-9 {
		return initial
	}
	grow, shrink, growStep, shrinkStep := index, index+1, -1, 1
	if delta < 0 {
		grow, shrink, growStep, shrinkStep = index+1, index, 1, -1
	}
	amount := math.Abs(delta)
	growOptions, shrinkOptions := constraints[grow], constraints[shrink]
	if keyboard {
		if growOptions.Collapsible && initial[grow] == growOptions.CollapsedSize {
			amount = max(amount, growOptions.MinSize-initial[grow])
		}
		if shrinkOptions.Collapsible && initial[shrink] == shrinkOptions.MinSize {
			amount = max(amount, initial[shrink]-shrinkOptions.CollapsedSize)
		}
	} else if growOptions.Collapsible && initial[grow] < growOptions.MinSize {
		gap := growOptions.MinSize - growOptions.CollapsedSize
		if amount < gap/2 {
			return initial
		}
		amount = max(amount, gap)
	}
	capacity := 0.
	for i := grow; i >= 0 && i < len(initial); i += growStep {
		_, maximum := panelLimits(constraints[i])
		capacity += maximum - initial[i]
	}
	amount = min(amount, max(0, capacity))
	next := append([]float64{}, initial...)
	transferred := 0.
	for i := shrink; i >= 0 && i < len(initial); i += shrinkStep {
		next[i] = clampPanelSize(initial[i]-(amount-transferred), constraints[i])
		transferred += initial[i] - next[i]
		if transferred >= amount-1e-7 {
			break
		}
	}
	remaining := transferred
	for i := grow; i >= 0 && i < len(initial); i += growStep {
		next[i] = clampPanelSize(initial[i]+remaining, constraints[i])
		remaining -= next[i] - initial[i]
		if math.Abs(remaining) < 1e-7 {
			break
		}
	}
	if math.Abs(remaining) > 1e-6 {
		return initial
	}
	return next
}

func (ui *UI) resizePanel(w *Widget, index int, delta float64, keyboard bool) bool {
	panels, sizes, constraints := ui.panelSizes(w)
	return ui.applyPanelSizes(w, panels, resizePanelShares(sizes, constraints, index, delta, keyboard))
}

// CollapsePanel collapses a configured collapsible child, redistributing space.
func (ui *UI) CollapsePanel(id, panelID string) error { return ui.setPanelCollapsed(id, panelID, true) }

// ExpandPanel restores the panel's previous expanded share, or its minimum.
func (ui *UI) ExpandPanel(id, panelID string) error { return ui.setPanelCollapsed(id, panelID, false) }

func (ui *UI) setPanelCollapsed(id, panelID string, collapsed bool) error {
	w := ui.byID[id]
	if w == nil || w.Kind != ResizableKind {
		return fmt.Errorf("%q is not a resizable group", id)
	}
	panels, sizes, constraints := ui.panelSizes(w)
	for i, panel := range panels {
		if panel.ID != panelID {
			continue
		}
		p := constraints[i]
		if !p.Collapsible {
			return fmt.Errorf("panel %q is not collapsible", panelID)
		}
		target := p.CollapsedSize
		if !collapsed {
			target = max(p.MinSize, w.Resizable.expanded[panelID])
			if target <= p.CollapsedSize {
				target = 30
			}
			_, maximum := panelLimits(p)
			target = min(target, maximum)
		}
		index, delta := i, target-sizes[i]
		if i == len(panels)-1 {
			index, delta = i-1, -delta
		}
		next := resizePanelShares(sizes, constraints, index, delta, true)
		if math.Abs(next[i]-target) > 1e-6 {
			return fmt.Errorf("neighbouring panel limits prevent requested size")
		}
		if ui.resizableDrag != nil && ui.resizableDrag.owner == w.ID {
			ui.resizableDrag = nil
		}
		ui.applyPanelSizes(w, panels, next)
		return nil
	}
	return fmt.Errorf("%q is not a visible panel of %q", panelID, id)
}

func (ui *UI) resizablePointerDown(x, y float64) bool {
	handle := ui.hit(x, y)
	if handle == nil || handle.Kind != resizableHandleKind {
		return false
	}
	w := ui.byID[handle.Parent]
	panels, sizes, _ := ui.panelSizes(w)
	extent := resizableExtent(w, len(panels))
	if extent <= 0 {
		return false
	}
	ui.setFocus(handle, false)
	if !ui.available(handle) {
		return true
	}
	ui.captured = ""
	x, y = ui.inputPoint(w, x, y)
	start := x
	if w.Resizable.Vertical {
		start = y
	}
	drag := &resizableDrag{owner: w.ID, index: int(handle.Value), start: start, extent: extent, sizes: sizes}
	for _, panel := range panels {
		drag.ids = append(drag.ids, panel.ID)
	}
	ui.resizableDrag = drag
	return true
}

func (ui *UI) resizablePointerMove(x, y float64) bool {
	drag := ui.resizableDrag
	if drag == nil {
		return false
	}
	w := ui.byID[drag.owner]
	if !ui.available(w) {
		ui.cancelResizablePointer()
		return true
	}
	panels, _, constraints := ui.panelSizes(w)
	if len(panels) != len(drag.ids) {
		ui.cancelResizablePointer()
		return true
	}
	for i, panel := range panels {
		if panel.ID != drag.ids[i] {
			ui.cancelResizablePointer()
			return true
		}
	}
	x, y = ui.inputPoint(w, x, y)
	at := x
	if w.Resizable.Vertical {
		at = y
	}
	next := resizePanelShares(drag.sizes, constraints, drag.index, (at-drag.start)/drag.extent*100, false)
	ui.applyPanelSizes(w, panels, next)
	return true
}

func (ui *UI) resizablePointerUp(x, y float64) bool {
	drag := ui.resizableDrag
	if drag == nil {
		return false
	}
	ui.resizablePointerMove(x, y)
	if ui.resizableDrag != drag {
		return true
	}
	ui.resizableDrag = nil
	w := ui.byID[drag.owner]
	layout, _ := ui.ResizableLayout(w.ID)
	ui.emit(w, Commit, layout)
	return true
}

func (ui *UI) cancelResizablePointer() {
	drag := ui.resizableDrag
	if drag == nil {
		return
	}
	ui.resizableDrag = nil
	w := ui.byID[drag.owner]
	panels := ui.resizablePanels(w)
	if len(panels) != len(drag.ids) {
		return
	}
	for i, panel := range panels {
		if panel.ID != drag.ids[i] {
			return
		}
	}
	ui.applyPanelSizes(w, panels, drag.sizes)
}

func (ui *UI) resizableKey(key Key, shift bool) bool {
	if ui.resizableDrag != nil && key == KeyEscape {
		ui.cancelResizablePointer()
		return true
	}
	handle := ui.byID[ui.focused]
	if handle == nil || handle.Kind != resizableHandleKind || !ui.available(handle) {
		return false
	}
	w := ui.byID[handle.Parent]
	index := int(handle.Value)
	step := w.Resizable.KeyboardStep
	if step == 0 {
		step = 5
	}
	delta := 0.
	switch key {
	case KeyLeft:
		if !w.Resizable.Vertical {
			delta = -step
		}
	case KeyRight:
		if !w.Resizable.Vertical {
			delta = step
		}
	case KeyUp:
		if w.Resizable.Vertical {
			delta = -step
		}
	case KeyDown:
		if w.Resizable.Vertical {
			delta = step
		}
	case KeyHome:
		delta = -100
	case KeyEnd:
		delta = 100
	case KeyEnter:
		panels, sizes, options := ui.panelSizes(w)
		if index < len(panels) && options[index].Collapsible {
			_ = ui.setPanelCollapsed(w.ID, panels[index].ID, sizes[index] != options[index].CollapsedSize)
		}
	default:
		return false
	}
	ui.focusVisible = true
	ui.resizePanel(w, index, delta, true)
	layout, _ := ui.ResizableLayout(w.ID)
	ui.emit(w, Commit, layout)
	return true
}

func (ui *UI) resizableAvailable(w *Widget) bool {
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		parent := ui.parentOf(child)
		if parent != nil && parent.Kind == ResizableKind && child.Kind != resizableHandleKind && parent.Resizable.sizes[child.ID] <= 0 {
			return false
		}
		child = parent
	}
	return true
}

func (ui *UI) resizablePointVisible(w *Widget, x, y float64) bool {
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		if isOverlay(child) || sharedMorphActive(child) {
			break
		}
		parent := ui.parentOf(child)
		if parent != nil && parent.Kind == ResizableKind {
			// Panel clips belong to the splitter, before the panel's own transform.
			lx, ly := ui.inputPoint(parent, x, y)
			if !ui.worldBounds(parent).Contains(lx, ly) || child.Kind != resizableHandleKind && !ui.worldBounds(child).Contains(lx, ly) {
				return false
			}
		}
		child = parent
	}
	return true
}

func (ui *UI) dismissResizableContent(w *Widget) {
	focus := ui.byID[ui.focused]
	restore := ui.inCollapsedPanel(focus, w)
	closing := append([]string{}, ui.overlays...)
	for i := len(closing) - 1; i >= 0; i-- {
		popup := ui.byID[closing[i]]
		if ui.inCollapsedPanel(popup, w) {
			_ = ui.CloseOverlay(popup.ID)
		}
	}
	if ui.selectMenu != nil && ui.inCollapsedPanel(ui.byID[ui.selectMenu.owner], w) {
		ui.CloseSelect()
	}
	if ui.inCollapsedPanel(ui.byID[ui.captured], w) || ui.inCollapsedPanel(ui.byID[ui.textSelecting], w) {
		ui.CancelPointer()
	}
	if ui.drag != nil && (ui.inCollapsedPanel(ui.byID[ui.drag.event.Source], w) || ui.inCollapsedPanel(ui.byID[ui.drag.event.Target], w)) {
		ui.CancelDrag()
	}
	if restore {
		for _, child := range ui.children(w.ID) {
			if child.Kind == resizableHandleKind && ui.available(child) {
				ui.setFocus(child, true)
				return
			}
		}
		ui.setFocus(nil, false)
	}
}

func (ui *UI) inCollapsedPanel(w, owner *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); w, depth = ui.portalOwner(w), depth+1 {
		if ui.descendant(w, owner.ID) && !ui.resizableAvailable(w) {
			return true
		}
	}
	return false
}

func (ui *UI) drawResizable(r *Renderer, w *Widget) {
	r.clip(ui.worldBounds(w), 0, func() {
		for _, panel := range ui.resizablePanels(w) {
			b := ui.worldBounds(panel)
			if b.W > 0 && b.H > 0 {
				r.clip(b, 0, func() { ui.drawNode(r, panel) })
			}
		}
	})
	for _, handle := range ui.children(w.ID) {
		if handle.Kind == resizableHandleKind && !handle.Hidden {
			ui.drawResizableHandle(r, w, handle)
		}
	}
}

func (ui *UI) drawResizableHandle(r *Renderer, w, handle *Widget) {
	b := ui.worldBounds(handle)
	line := Rect{b.X + (b.W-1)/2, b.Y, 1, b.H}
	if w.Resizable.Vertical {
		line = Rect{b.X, b.Y + (b.H-1)/2, b.W, 1}
	}
	grip := Rect{line.X - 5.5, line.Y + (line.H-16)/2, 12, 16}
	if w.Resizable.Vertical {
		grip = Rect{line.X + (line.W-16)/2, line.Y - 5.5, 16, 12}
	}
	if !w.Resizable.WithHandle {
		grip = Rect{}
	}
	focused := ui.focused == handle.ID && ui.focusVisible
	if ui.skinPart(r, &PartPaint{Kind: PartResizeHandle, Bounds: line, Grip: grip, Vertical: w.Resizable.Vertical,
		State: State{Focused: focused, Hovered: ui.hover == handle.ID}}) {
		return
	}
	r.Fill(line, 0, r.Theme.Border)
	if focused {
		r.Border(line.Inset(-2), 0, 1, r.Theme.Ring)
	}
	if !w.Resizable.WithHandle {
		return
	}
	r.box(grip, 2, r.Theme.Border, r.Theme.Border)
	for _, x := range []float64{9, 15} {
		for _, y := range []float64{5, 12, 19} {
			px, py := (x-12)*10/24, (y-12)*10/24
			if w.Resizable.Vertical {
				px, py = -py, px
			}
			cx, cy := grip.X+grip.W/2+px, grip.Y+grip.H/2+py
			r.Fill(Rect{cx - 5./6, cy - 5./6, 5. / 3, 5. / 3}, 5./6, r.Theme.Foreground)
		}
	}
}
