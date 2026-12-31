package fluidui

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
)

func isOverlay(w *Widget) bool {
	if w == nil {
		return false
	}
	switch w.Kind {
	case DialogKind, PopoverKind, HoverCardKind, tooltipContentKind:
		return true
	}
	return isModalPanel(w)
}

func isDecoration(kind Kind) bool {
	switch kind {
	case TabsKind, TabsListKind:
		return true
	case ComboboxKind, ButtonGroupKind, ButtonGroupTextKind, ButtonGroupSeparatorKind, InputGroupKind, InputGroupAddonKind, InputGroupTextKind, tooltipContentKind:
		return true
	case FlexKind, CollapsibleKind, CollapsibleContentKind, ResizableKind, LabelKind, TextKind, BadgeKind, CardKind, SeparatorKind, ProgressKind, SkeletonKind, AlertKind, AvatarKind, CustomKind,
		KbdKind, SpinnerKind, EmptyKind, ItemKind, ImageKind, IconKind:
		return true
	}
	return false
}

func (ui *UI) validateParent(w *Widget) error {
	if w.Parent == "" {
		return nil
	}
	p := ui.byID[w.Parent]
	if p == nil || (p.Kind != ScrollAreaKind && !isFlexKind(p.Kind) && p.Kind != CarouselKind && p.Kind != ResizableKind && p.Kind != ContextMenuKind && !generatedChildAllowed(p, w) && !isOverlay(p)) {
		return fmt.Errorf("parent %q must be an existing flex container, carousel, scroll area or overlay", w.Parent)
	}
	return ui.validateTooltipContentChild(w)
}

func generatedChildAllowed(parent, child *Widget) bool {
	if child.Kind == tooltipContentKind {
		return parent.ID+"::tooltip" == child.ID
	}
	switch parent.Kind {
	case CalendarKind:
		return child.Kind == ButtonKind && (child.ID == calendarNavigationID(parent, -1) || child.ID == calendarNavigationID(parent, 1))
	case CommandKind:
		return child.Kind == InputKind && child.ID == parent.ID+"::input"
	case DatePickerKind:
		return child.Kind == PopoverKind && child.ID == parent.ID+"::popover"
	case ComboboxKind:
		return child.Kind == InputGroupKind && child.ID == parent.ID+"::group" ||
			child.Kind == PopoverKind && child.ID == parent.ID+"::popover"
	}
	return false
}

func (ui *UI) visible(w *Widget) bool {
	if ui.projectionHidden(w) {
		return false
	}
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if ui.skipLayout(w) || (isOverlay(w) && !w.Open) {
			return false
		}
		if w.Parent == "" {
			return true
		}
		w = ui.parentOf(w)
	}
	return false
}

func (ui *UI) enabled(w *Widget) bool {
	if w != nil && w.labelFor != "" {
		if target := ui.byID[w.labelFor]; target != nil && !ui.ancestorsEnabled(target) {
			return false
		}
	}
	return ui.ancestorsEnabled(w)
}

// Follow the labelled control's ancestors without recursively following label
// associations; malformed self/cyclic associations cannot recurse forever.
func (ui *UI) ancestorsEnabled(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Disabled || (w.Loading != nil && w.Loading.Active) {
			return false
		}
		if w.Parent == "" {
			return true
		}
		w = ui.parentOf(w)
	}
	return false
}

func (ui *UI) descendant(w *Widget, id string) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.ID == id {
			return true
		}
		w = ui.parentOf(w)
	}
	return false
}

func (ui *UI) available(w *Widget) bool {
	return ui.focusAvailable(w) && ui.carouselAvailable(w)
}

// Keyboard focus can reveal an offscreen carousel slide. Other visibility,
// disabled, inert, collapsed and modal restrictions still apply.
func (ui *UI) focusAvailable(w *Widget) bool {
	if !ui.focusEligible(w) {
		return false
	}
	if modal := ui.topModal(); modal != nil {
		return ui.descendant(w, modal.ID) || ui.inGuide(w)
	}
	return true
}

// focusEligible checks the common, unprojected ancestry in one walk.
// Projection can call application code through PresentationBounds. Keep the
// original query order in that case, including the inert check before it.
func (ui *UI) focusEligible(w *Widget) bool {
	if w == nil {
		return false
	}
	eligible := true
	for child, depth := w, 0; child != nil && depth <= len(ui.widgets); depth++ {
		if child.Inert {
			return false
		}
		if child.Transform != nil || child.effects != nil && child.effects.transform.values[0].initialized {
			return !ui.inert(w) && ui.visible(w) && ui.enabled(w) && ui.resizableAvailable(w)
		}
		if child.Disabled || child.Loading != nil && child.Loading.Active || ui.skipLayout(child) || isOverlay(child) && !child.Open {
			eligible = false
		}
		if child.Parent == "" {
			if eligible && w.labelFor != "" {
				if target := ui.byID[w.labelFor]; target != nil {
					return ui.ancestorsEnabled(target)
				}
			}
			return eligible
		}
		parent := ui.parentOf(child)
		if parent != nil && parent.Kind == ResizableKind && child.Kind != resizableHandleKind && parent.Resizable.sizes[child.ID] <= 0 {
			eligible = false
		}
		child = parent
	}
	return false
}

// inGuide reports a widget in a root marked Guide.
func (ui *UI) inGuide(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Parent == "" {
			return w.Guide
		}
		w = ui.parentOf(w)
	}
	return false
}

// guides lists the roots marked Guide, in the order they paint.
func (ui *UI) guides() []*Widget {
	var guides []*Widget
	for _, w := range ui.children("") {
		if w.Guide && !isOverlay(w) {
			guides = append(guides, w)
		}
	}
	return guides
}

func (ui *UI) drawGuides(r *Renderer) {
	for _, w := range ui.guides() {
		if ui.paintVisible(w) {
			r.WithTextEffect(nil, func() { r.WithTextTint(nil, func() { ui.drawNode(r, w) }) })
		}
	}
}

func (ui *UI) inert(w *Widget) bool {
	for depth := 0; w != nil && depth <= len(ui.widgets); depth++ {
		if w.Inert {
			return true
		}
		w = ui.parentOf(w)
	}
	return false
}

// Bounds returns a widget's screen-aligned bounding rectangle after scrolling,
// animation and transforms. Rotated hit testing uses the actual rotated shape.
// Child Bounds are relative to their parent's content origin.
func (ui *UI) Bounds(id string) (Rect, bool) {
	w := ui.byID[id]
	if w == nil {
		return Rect{}, false
	}
	return ui.screenBounds(w), true
}

// PartBounds maps a painted part's local rectangle to logical screen-aligned
// bounds. Local coordinates start at the widget's untransformed top-left;
// scrolling, presentation offsets and ancestor transforms are included. It does
// not clip the rectangle. Semantic providers can intersect it with their
// owner's VisibleBounds, as the shared accessibility-child adapter does.
func (ui *UI) PartBounds(id string, local Rect) (Rect, bool) {
	w := ui.byID[id]
	if w == nil {
		return Rect{}, false
	}
	bounds := ui.worldBounds(w)
	local.X += bounds.X
	local.Y += bounds.Y
	return transformedBounds(local, ui.widgetMatrix(w, nil)), true
}

func (ui *UI) worldBounds(w *Widget) Rect {
	b := ui.baseWorldBounds(w)
	for p, depth := w, 0; p != nil && depth <= len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		dx, dy := ui.presenceOffset(p)
		b.X += dx
		b.Y += dy
		if isModalPanel(p) || p.Kind == HoverCardKind || p.Kind == tooltipContentKind || anchoredPopover(p) {
			break
		}
	}
	return b
}

func (ui *UI) baseWorldBounds(w *Widget) Rect {
	b := ui.presentationBounds(w)
	if isModalPanel(w) || w.Kind == HoverCardKind || w.Kind == tooltipContentKind || anchoredPopover(w) {
		return b
	}
	for p, depth := ui.parentOf(w), 0; p != nil && depth < len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		parentBounds := ui.presentationBounds(p)
		b.X += parentBounds.X
		b.Y += parentBounds.Y
		if anchoredPopover(p) || p.Kind == tooltipContentKind {
			break
		}
		if p.Kind == HoverCardKind {
			b.X++
			b.Y++
			break
		}
		if isModalPanel(p) {
			dx, dy := modalBorderOffset(p)
			b.X += dx
			b.Y += dy
			break
		}
		if p.Kind == DialogKind {
			b.X++
			b.Y++
		}
		if p.Kind == ScrollAreaKind {
			inset := scrollInset(p)
			offset := ui.scrollDrawnOffset(p)
			b.X += inset - offset.X
			b.Y += inset - offset.Y
		}
	}
	return b
}

func (ui *UI) pointVisible(w *Widget, x, y float64) bool {
	lx, ly := ui.inputPoint(w, x, y)
	if glassSurface(w) && !glassContains(ui.worldBounds(w), *w.Glass, lx, ly) {
		return false
	}
	if isOverlay(w) || sharedMorphActive(w) {
		return true
	}
	if !ui.carouselPointVisible(w, x, y) || !ui.resizablePointVisible(w, x, y) {
		return false
	}
	for p, depth := ui.parentOf(w), 0; p != nil && depth < len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		if isOverlay(p) {
			// An overlay escapes the clips around it, not its own.
			if p.ClipContent {
				lx, ly := ui.inputPoint(p, x, y)
				return ui.clipContains(p, lx, ly)
			}
			break
		}
		if !ui.contentPointVisible(p, x, y) {
			return false
		}
		if sharedMorphActive(p) {
			break
		}
	}
	return true
}

// contentPointVisible applies one container's content boundary. Overlay escape
// and ancestor traversal remain the caller's responsibility.
func (ui *UI) contentPointVisible(w *Widget, x, y float64) bool {
	clipped := w.component != nil && w.component.clip
	glass := glassSurface(w)
	if !clipped && !glass && !w.ClipContent && w.Kind != CommandKind && w.Kind != CollapsibleContentKind && w.Kind != ScrollAreaKind {
		return true
	}
	x, y = ui.inputPoint(w, x, y)
	if clipped && !ui.clipBounds(w).Contains(x, y) {
		return false
	}
	if w.ClipContent && !ui.clipContains(w, x, y) {
		return false
	}
	if glass && !glassContains(ui.worldBounds(w), *w.Glass, x, y) {
		return false
	}
	switch w.Kind {
	case CommandKind, CollapsibleContentKind:
		return ui.worldBounds(w).Contains(x, y)
	case ScrollAreaKind:
		return ui.dialogScrollStill(w) || ui.scrollViewport(w).Contains(x, y)
	}
	return true
}

// clipBounds is the area a clipping component keeps, in the world.
func (ui *UI) clipBounds(w *Widget) Rect {
	b := ui.worldBounds(w)
	if w.component == nil || w.component.clipArea == nil {
		return b
	}
	area := *w.component.clipArea
	return Rect{X: b.X - w.Bounds.X + area.X, Y: b.Y - w.Bounds.Y + area.Y, W: area.W, H: area.H}
}

func (ui *UI) children(parent string) []*Widget {
	if ui.kids.on > 0 {
		return ui.indexedChildrenOf(parent)
	}
	var result, closeButtons []*Widget
	for _, w := range ui.widgets {
		if w.Parent != parent {
			continue
		}
		if w.Kind == dialogCloseKind {
			closeButtons = append(closeButtons, w)
		} else {
			result = append(result, w)
		}
	}
	return append(result, closeButtons...)
}

func (ui *UI) paintOrder() []*Widget { return ui.treeOrder(true) }
func (ui *UI) focusOrder() []*Widget { return ui.treeOrder(false) }

// Input-group addons are the only current kind with an implicit flex order.
// Keep their normalisation authoritative without resolving unrelated dimensions,
// direction and text scaling for every ordinary sibling comparison.
func paintOrderValue(w *Widget) int {
	if w.Kind == InputGroupAddonKind {
		return flexStyle(w).Order
	}
	if w.Flex != nil {
		return w.Flex.Order
	}
	return 0
}

func (ui *UI) orderPaintChildren(parent string, children []*Widget) []*Widget {
	p := ui.byID[parent]
	if p == nil || len(children) < 2 {
		return children
	}
	if p.Kind == ResizableKind {
		sort.SliceStable(children, func(i, j int) bool {
			return children[i].Kind != resizableHandleKind && children[j].Kind == resizableHandleKind
		})
	}
	if isFlexContainer(p) {
		slices.SortStableFunc(children, func(a, b *Widget) int { return cmp.Compare(paintOrderValue(a), paintOrderValue(b)) })
	}
	if ui.scenes[parent] != nil {
		// A page coming in draws over the one leaving, whichever comes first.
		slices.SortStableFunc(children, func(a, b *Widget) int {
			return cmp.Compare(boolInt(!ui.sceneLeavingPane(parent, a.ID)), boolInt(!ui.sceneLeavingPane(parent, b.ID)))
		})
	}
	return children
}

// The snapshot lives for one traversal, so direct Parent/Order changes and
// controller reordering remain observable without a separate invalidation API.
//
// The map and its lists are kept for the next traversal, since hosts walk the tree on
// every update. release ends the use of them; one traversal inside another gets its own.
func (ui *UI) indexedChildren() (index map[string][]*Widget, release func()) {
	index = ui.orderIndex
	if index == nil {
		index = make(map[string][]*Widget)
	}
	ui.orderIndex = nil
	release = func() {
		for parent, list := range index {
			if len(list) == 0 { // a parent that has gone, or lost its children
				delete(index, parent)
				continue
			}
			clear(list) // widgets that are removed must not be held here
			index[parent] = list[:0]
		}
		ui.orderIndex = index
	}
	for _, w := range ui.widgets {
		if w.Kind != dialogCloseKind {
			index[w.Parent] = append(index[w.Parent], w)
		}
	}
	for _, w := range ui.widgets {
		if w.Kind == dialogCloseKind {
			index[w.Parent] = append(index[w.Parent], w)
		}
	}
	return index, release
}

func (ui *UI) treeOrder(visual bool) []*Widget {
	index, release := ui.indexedChildren()
	defer release()
	result := make([]*Widget, 0, len(ui.widgets))
	var walk func(string, int)
	walk = func(parent string, depth int) {
		if depth > len(ui.widgets) {
			return
		}
		children := index[parent]
		if visual {
			children = ui.orderPaintChildren(parent, children)
		} else if owner := ui.byID[parent]; owner != nil && owner.Kind == CarouselKind {
			// Generated controls precede slides in insertion order, but follow
			// the slide contents in shadcn's DOM and keyboard order.
			sort.SliceStable(children, func(i, j int) bool { return !ui.carouselControl(children[i]) && ui.carouselControl(children[j]) })
		}
		for _, w := range children {
			if isOverlay(w) || parent == "" && w.Guide {
				continue
			}
			if !visual && w.Kind == CalendarKind {
				// The calendar itself is the roving day-grid stop, after its
				// month buttons in DOM/logical order (also in RTL).
				walk(w.ID, depth+1)
				result = append(result, w)
				continue
			}
			result = append(result, w)
			walk(w.ID, depth+1)
		}
	}
	walk("", 0)
	if visual {
		result = ui.elevateSharedMorphs(result)
	}
	for _, id := range ui.overlays {
		if w := ui.byID[id]; ui.visible(w) {
			start := len(result)
			result = append(result, w)
			walk(id, 0)
			if visual {
				result = append(result[:start], ui.elevateSharedMorphs(result[start:])...)
			}
		}
	}
	for _, w := range index[""] {
		if w.Guide && !isOverlay(w) {
			result = append(result, w)
			walk(w.ID, 1)
		}
	}
	return result
}

func (ui *UI) drawTree(r *Renderer, parent string) {
	r.skin = ui.skin // every path that paints widgets comes through here or drawControl
	if w := ui.byID[parent]; w != nil && w.ClipContent && w.Kind != ScrollAreaKind {
		ui.clipContent(r, w, func() { ui.drawChildren(r, parent) })
		return
	}
	ui.drawChildren(r, parent)
}

func (ui *UI) drawChildren(r *Renderer, parent string) {
	ui.drawSelections(r, parent)
	for _, w := range ui.paintChildren(parent) {
		if !isOverlay(w) && !sharedMorphActive(w) && !(parent == "" && w.Guide) && ui.paintVisible(w) {
			// A parent's text effect and tint style its own text, not
			// descendant widgets. A child that wants them installs its own in
			// drawStyledNode.
			r.WithTextEffect(nil, func() { r.WithTextTint(nil, func() { ui.drawNode(r, w) }) })
		}
	}
}

func (ui *UI) drawNode(r *Renderer, w *Widget) {
	if p := ui.repaint.partial; p != nil {
		if !p.allow(ui, w) {
			return
		}
	} else if ui.repaint.track {
		r.inkBegin()
		defer ui.noteInk(r, w)
	}
	if w.component != nil && w.component.clip {
		bounds := ui.clipBounds(w)
		if bounds.W <= 0 || bounds.H <= 0 {
			return
		}
		draw := func() {
			r.clip(bounds, 0, func() {
				r.withWidgetText(w, func() { r.withSurface(widgetSurface(w), func() { ui.drawStyledNode(r, w) }) })
			})
		}
		if ui.repaint.partial != nil || ui.repaint.track {
			draw()
			return
		}
		r.reusable(ui, w, draw)
		return
	}
	r.withWidgetText(w, func() {
		if !ui.scrollClipsNode(r, w) {
			draw := func() { r.withSurface(widgetSurface(w), func() { ui.drawStyledNode(r, w) }) }
			if ui.repaint.partial != nil || ui.repaint.track {
				draw()
				return
			}
			r.reusable(ui, w, draw)
		}
	})
}

// Without an explicit paint extent only cull leaves with known bounds.
// Container children may overflow and Paint callbacks may draw portals.
func (ui *UI) scrollClipsNode(r *Renderer, w *Widget) bool {
	// A picture has been moved to the corner of a layer, out of any scroll view.
	if ui.takingPicture || ui.sharedMorphOwner(w) != nil {
		return false
	}
	margin, textual := ui.scrollPaintMargin(w)
	if margin <= 0 {
		return false
	}
	b := ui.worldBounds(w)
	bounds := b.Inset(-margin) // Retain shadows, focus rings and glyph overhangs at clip edges.
	measured := !textual
	for p, depth := ui.parentOf(w), 0; p != nil && depth < len(ui.widgets); p, depth = ui.parentOf(p), depth+1 {
		if isOverlay(p) {
			break // Portals are painted outside the clipping chain of their anchor.
		}
		// Bounds take no account of a transform, so under one they say nothing about
		// where this ends up: zoomed out, what lies far below a viewport is inside it.
		if !ui.presentationTransform(p).identity() {
			return false
		}
		if p.Kind != ScrollAreaKind {
			continue
		}
		viewport := ui.scrollViewport(p)
		if rectsOverlap(bounds, viewport) {
			continue
		}
		if !measured {
			// Button labels are not clipped to their border box. Account for a
			// long/multiline label before rejecting a horizontally clipped button.
			width, height := r.Measure(w.Text, 14, 500)
			bounds = Rect{b.X - max(0, width-b.W)/2, b.Y - max(0, height-b.H)/2, max(b.W, width), max(b.H, height)}.Inset(-16)
			measured = true
		}
		if !rectsOverlap(bounds, viewport) {
			return true
		}
	}
	return false
}

// A zero margin means the subtree's ink is unbounded. For controls with
// labels the caller must also account for text outside the border box.
func (ui *UI) scrollPaintMargin(w *Widget) (margin float64, textual bool) {
	if w.CullMargin > 0 {
		if isOverlay(w) || !ui.presentationTransform(w).identity() {
			return 0, false
		}
		return w.CullMargin, false
	}
	if w.Paint != nil {
		return 0, false
	}
	switch w.Kind {
	case ButtonKind, DropdownKind, ToggleKind, ToggleGroupKind, PaginationKind:
		return 16, true
	case ImageKind, CardKind, SeparatorKind, ProgressKind, SkeletonKind, CheckboxKind, SwitchKind, RadioKind:
		return 16, false
	case CustomKind:
		if w.component != nil {
			if _, ok := w.component.state.(*typographyWrapCache); ok {
				return 16, false
			}
		}
	}
	return 0, false
}

func rectsOverlap(a, b Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

func (ui *UI) drawStyledNode(r *Renderer, w *Widget) {
	previousTheme := r.Theme
	r.Theme = ui.widgetTheme(w, previousTheme)
	defer func() { r.Theme = previousTheme }()
	opacity := ui.presenceAmount(w)
	opacity *= ui.componentOpacity(w)
	if motionOpacity, ok := ui.motionOpacity(w); ok {
		opacity *= motionOpacity
	}
	if isModal(w) && !ui.presentationTransform(w).identity() {
		r.Fill(ui.modalViewport(r), 0, alpha(rgb(0), .5*opacity))
	}
	draw := func() {
		ui.drawLoading(r, w, func() { ui.drawNodeSurface(r, w) })
		if p := ui.elementPick; p != nil && p.hover == w {
			r.Border(ui.worldBounds(w).Inset(1), 3, 2, r.Theme.Primary)
		}
	}
	paint := func() { ui.composeWidget(r, w, Rect{}, opacity, draw) }
	if effect := ui.textEffect(w); effect != nil {
		inner := paint
		paint = func() { r.WithTextEffect(effect, inner) }
	}
	if tint, ok := ui.motionTextColor(w); ok {
		inner := paint
		paint = func() { r.WithTextTint(tint, inner) }
	}
	paint()
}

func (ui *UI) composeWidget(r *Renderer, w *Widget, bounds Rect, alpha float64, draw func()) {
	t := ui.presentationTransform(w)
	if t.BackfaceCulled() {
		return
	}
	matrix := ui.sharedMorphMatrix(w)
	wipe := ui.motionWipe(w)
	filter, hasFilter := ui.motionFilter(w)
	alpha, wipe, filter, shader := w.componentComposition(alpha, wipe, filter)
	if w.scene != nil {
		alpha, wipe, filter, shader = ui.sceneComposition(w, alpha, wipe, filter, shader)
	}
	hasFilter = hasFilter || !filter.Identity()
	if alpha >= 1 && t.identity() && matrix == (affine{a: 1, d: 1}) && wipe == nil && !hasFilter && shader == nil {
		draw()
		return
	}
	if alpha > 0 {
		if bounds == (Rect{}) {
			bounds = ui.effectBounds(w)
		}
		options := Composition{Opacity: alpha, Matrix: matrix.values(), Transform: transformForCapture(t, ui.worldBounds(w), bounds), Wipe: wipe, Filter: filter, Shader: shader}
		if matrix.projective() {
			options.Matrix = [6]float64{}
			options.Projection = matrix.projectiveValues()
		}
		_ = r.WithComposition(bounds, options, draw)
	}
}

func (ui *UI) drawNodeContent(r *Renderer, w *Widget) {
	b := ui.worldBounds(w)
	switch w.Kind {
	case TabsListKind:
		if w.Paint != nil {
			w.Paint(r, b)
		} else {
			ui.drawPanel(r, w, b, func() {
				if !ui.skinSurface(r, &SurfacePaint{Kind: SurfaceTabsList, Bounds: b, Variant: w.Variant}) {
					r.TabsList(b, w.Variant)
				}
			})
		}
		ui.drawTree(r, w.ID)
	case ComboboxKind:
		ui.drawTree(r, w.ID)
	case ContextMenuKind:
		ui.drawControl(r, w)
		ui.drawTree(r, w.ID)
	case ButtonGroupKind:
		ui.drawButtonGroup(r, w)
	case InputGroupKind:
		ui.drawInputGroup(r, w)
	case InputGroupAddonKind:
		ui.drawTree(r, w.ID)
	case HoverCardKind:
		ui.drawHoverCard(r, w)
	case CommandKind:
		r.clip(b, r.Theme.Corner(RadiusMD), func() { ui.drawControl(r, w); ui.drawTree(r, w.ID) })
	case ResizableKind:
		ui.drawResizable(r, w)
	case SheetKind, AlertDialogKind:
		ui.drawModalPanel(r, w)
	case CarouselKind:
		ui.drawCarousel(r, w)
	case FlexKind, CollapsibleKind, CollapsibleContentKind, TabsKind, TabsContentKind:
		if w.Variant == Outline && ui.skinsPanel(w) {
			ui.drawPanel(r, w, b, func() { ui.paintCard(r, b) })
		}
		switch {
		case w.Paint == nil:
		case !w.PaintsPanel || glassSurface(w):
			w.Paint(r, b)
		case ui.skinsPanel(w):
			ui.drawPanel(r, w, b, func() { w.Paint(r, b) })
		}
		if w.component != nil && w.component.paint != nil {
			w.component.paint(r, w, b)
		}
		ui.drawPressable(r, w, b)
		ui.drawTree(r, w.ID)
	case ScrollAreaKind:
		if ui.focused == w.ID && ui.focusVisible {
			r.Border(b.Inset(-3), r.Theme.Corner(RadiusMD)+3, 3, alpha(r.Theme.Ring, .5))
		}
		if w.Variant == Outline {
			r.box(b, r.Theme.Corner(RadiusMD), transparent(), r.Theme.Border)
		}
		if ui.dialogScrollStill(w) {
			ui.clipContent(r, w, func() { ui.drawTree(r, w.ID) })
			break
		}
		ui.clipContent(r, w, func() { ui.drawScrollContent(r, w) })
		ui.drawScrollBars(r, w)
	case DialogKind:
		if isModalPanel(w) {
			ui.drawModalPanel(r, w)
			break
		}
		if ui.presentationTransform(w).identity() {
			ui.drawScrim(r)
		}
		if ui.drawPanelSurface(r, w, b) {
			r.dialogText(b, w.Text, w.Content)
		} else {
			ui.drawPanel(r, w, b, func() {
				if !ui.skinSurface(r, &SurfacePaint{Kind: SurfaceDialog, Bounds: b, Title: w.Text, Description: w.Content}) {
					r.DialogContent(b, w.Text, w.Content)
				}
			})
		}
		ui.drawTree(r, w.ID)
	case PopoverKind:
		if ui.drawComboboxPopup(r, w) {
			break
		}
		r.portal(func() {
			if ui.drawPanelSurface(r, w, b) {
				r.popoverText(b, w.Text, w.Content)
			} else {
				ui.drawPanel(r, w, b, func() {
					if !ui.skinSurface(r, &SurfacePaint{Kind: SurfacePopover, Bounds: b, Title: w.Text, Description: w.Content}) {
						r.Popover(b, w.Text, w.Content)
					}
				})
			}
			ui.drawTree(r, w.ID)
		})
	default:
		ui.drawControl(r, w)
	}
}

// drawPressable draws the hover and press wash and the focus ring of a pressable
// container, over its panel and under its children.
func (ui *UI) drawPressable(r *Renderer, w *Widget, b Rect) {
	if !w.pressableContainer() || !ui.enabled(w) {
		return
	}
	hovered, focused := ui.hover == w.ID, ui.focused == w.ID && ui.focusVisible
	pressed := hovered && ui.captured == w.ID && ui.pointerPressed
	if shown := w.ShowAs; shown != nil {
		hovered, pressed, focused = shown.Hovered, shown.Pressed, shown.Focused
	}
	if !hovered && !pressed && !focused {
		return
	}
	radius := ui.pressableRadius(r, w, b)
	if hovered || pressed {
		wash := .05
		if pressed {
			wash = .1
		}
		r.Fill(b, radius, alpha(r.Theme.Foreground, wash))
	}
	if focused {
		r.Border(b.Inset(-3), radius+3, 3, alpha(r.Theme.Ring, .5))
	}
}

// pressableRadius is the corner radius of what a pressable container paints, for
// its wash and focus ring to follow: glass, the application's surface, or the
// panel as its painter left it. A container that paints no box has small corners.
func (ui *UI) pressableRadius(r *Renderer, w *Widget, b Rect) float64 {
	if glassSurface(w) {
		return glassRadius(b, *w.Glass)
	}
	if surface := ui.componentSurface(w); surface != nil && (!hasPanel(w) || w.shownParts()&SurfaceRadius != 0) {
		return surface.Radius
	}
	// A painter that never drew the box itself leaves nothing to follow.
	if skin := w.panelSkin; hasPanel(w) && skin != nil && (skin.Fill != (Paint{}) || skin.BorderWidth > 0) {
		return w.clipShape.radius
	}
	return r.Theme.Corner(RadiusSM)
}

func (ui *UI) drawDecoration(r *Renderer, w *Widget, s State) {
	b := w.Bounds
	switch w.Kind {
	case LabelKind:
		r.Label(b, w.Text)
	case TextKind:
		size, weight := w.textSize(), w.Weight
		if size == 0 {
			size = 14
		}
		if weight == 0 {
			weight = 400
		}
		if w.Flex != nil {
			pad := flexPadding(w, w.Flex.Padding)
			b = Rect{b.X + pad.Left, b.Y + pad.Top, max(0, b.W-pad.Left-pad.Right), max(0, b.H-pad.Top-pad.Bottom)}
		}
		opacity := s.DisabledOpacity(w.skinSize(func(m Metrics) float64 { return m.DisabledOpacity }, .5))
		r.WithOpacity(opacity, func() { ui.paintText(r, w, b, size, weight, w.textColor(r, r.Theme.Foreground)) })
	case BadgeKind:
		r.BadgeWithIcons(b, w.Text, w.Variant, w.componentIcons())
	case CardKind:
		if ui.skinsPanel(w) {
			ui.drawPanel(r, w, b, func() { ui.paintCard(r, b) })
		}
	case SeparatorKind:
		r.Separator(b)
	case ProgressKind:
		r.Progress(b, w.Value)
	case SkeletonKind:
		r.Skeleton(b, 0)
	case AlertKind:
		variant := w.Variant
		if _, toned := w.accent(r.Theme); toned {
			variant = Destructive // paints in the (recoloured) destructive slot
		}
		r.AlertWithIcons(b, w.Text, w.Content, variant, w.componentIcons())
	case AvatarKind:
		if width, _ := w.Image.Size(); width == 0 {
			r.Avatar(b, w.Text)
		} else if err := r.DrawBitmap(b, w.Image, w.ImageFit, min(b.W, b.H)/2); err != nil {
			panic(err)
		}
	case IconKind:
		if err := r.DrawIcon(b, w.Glyph, w.IconOptions); err != nil {
			panic(err)
		}
	case ImageKind:
		if w.Image == nil && w.ImageSource != "" {
			r.paintImagePlaceholder(b, w.ImageRadius, w.Text)
		} else if w.Image != nil && w.Image.svg != nil {
			if err := ui.paintSVGImage(r, w, b); err != nil {
				panic(err)
			}
		} else if err := r.DrawBitmap(b, w.Image, w.ImageFit, w.ImageRadius); err != nil {
			panic(err)
		}
	case KbdKind:
		r.Kbd(b, w.Text)
	case SpinnerKind:
		phase := w.Value
		if !ui.ReducedMotion {
			phase += ui.AnimationTime
		}
		r.Spinner(b, phase)
	case EmptyKind:
		r.EmptyWithIcons(b, w.Text, w.Content, w.componentIcons())
	case ItemKind:
		hovered, pressed := s.Hovered, s.Hovered && ui.captured == w.ID && ui.pointerPressed
		if shown := w.ShowAs; shown != nil && !s.Disabled {
			hovered, pressed = shown.Hovered, shown.Pressed
		}
		if w.pressableItem() && (hovered || pressed) {
			wash := .05
			if pressed {
				wash = .1
			}
			r.Fill(b, r.Theme.Corner(RadiusSM), alpha(r.Theme.Foreground, wash))
		}
		r.ItemWithIcons(b, w.Text, w.Content, w.Variant, w.componentIcons())
	case CustomKind:
		if w.component != nil && w.component.paint != nil {
			w.component.paint(r, w, b)
		} else if w.Paint != nil {
			w.Paint(r, b)
		}
	case dialogCloseKind:
		r.DialogClose(b, s)
	}
}
