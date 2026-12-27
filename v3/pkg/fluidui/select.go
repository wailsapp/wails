package fluidui

import (
	"fmt"
)

// SelectOption separates the value delivered to Go from its displayed label.
type SelectOption struct {
	Value, Label string
	// Icons occupies the label row; selection marks, shortcuts and submenu arrows retain their own slots.
	Icons    IconSlots
	Disabled bool
	Kind     MenuItemKind
	Checked  bool
	Group    string
	Variant  Variant
	// Children turn an action into a submenu trigger. Values are unique across
	// the whole menu tree so Click and Change identify a single item.
	Children     []SelectOption
	SubmenuWidth float64
	// Shortcut is shown at the item's end, "Ctrl+N" or "⌘⇧S"; while the menu is
	// open, pressing it chooses the item (menu_shortcut.go).
	Shortcut string
	Inset    bool
	// Detail is muted secondary text after the label, such as the
	// expression a preset writes (menu_detail.go). Filtering and walkthrough
	// paths read Label only.
	Detail string
}

type MenuItemKind string

const (
	MenuItem MenuItemKind = ""
	// MenuCheckbox toggles without dismissing the menu. Call UI.CloseSelect in
	// an event callback to dismiss it explicitly.
	MenuCheckbox  MenuItemKind = "checkbox"
	MenuRadio     MenuItemKind = "radio"
	MenuSeparator MenuItemKind = "separator"
	MenuLabel     MenuItemKind = "label"
)

// MenuChange identifies a checkable dropdown item whose state changed.
type MenuChange struct {
	Value, Group string
	Checked      bool
}

func optionSelectable(option SelectOption) bool {
	return !option.Disabled && option.Kind != MenuSeparator && option.Kind != MenuLabel
}

func (ui *UI) menuFontSize(w *Widget) float64 {
	if w.Size > 0 {
		return w.Size
	}
	if ui.skin != nil {
		if size := ui.skin.Metrics().MenuFontSize; size > 0 {
			return size
		}
	}
	return menuLabelStyle.fontSize
}

func optionHeight(option SelectOption) float64 {
	if option.Kind == MenuSeparator {
		return 9
	}
	return 32
}
func menuHeight(w *Widget) float64 { return menuOptionsHeight(w.Options) }

func menuOptionsHeight(options []SelectOption) float64 {
	height := 10.
	for _, option := range options {
		height += optionHeight(option)
	}
	return height
}

type menuPanel struct {
	presence tween
	typeaheadSearch
	filter  string // a FilterMenu level's typed filter (menu_filter.go)
	trigger int
	active  int
	scroll  float64
}

type selectMenu struct {
	menuPanel
	owner                    string
	levels                   []menuPanel
	focusDepth, captureDepth int
	captureValue             string
	context                  bool
	anchorX, anchorY         float64
	returnFocus              string
	hoverDepth, hoverIndex   int
	hoverAt                  float64
	hoverPending             bool
	lastX, lastY             float64
	hasPointer               bool
	graceUntil               float64
	graceX, graceY           float64
}

func (m *selectMenu) panel(depth int) *menuPanel {
	if depth == 0 {
		return &m.menuPanel
	}
	return &m.levels[depth-1]
}

func (m *selectMenu) options(w *Widget, depth int) []SelectOption {
	options := m.filtered(w, w.Options, 0)
	for i := 0; i < depth; i++ {
		index := m.levels[i].trigger
		if index < 0 || index >= len(options) {
			return nil
		}
		options = m.filtered(w, options[index].Children, i+1)
	}
	return options
}

func validateSelect(w *Widget) error {
	if w.Kind == ContextMenuKind && (!finite(w.PopupBounds.W) || !finite(w.PopupBounds.H) || w.PopupBounds.W < 0 || w.PopupBounds.H < 0) {
		return fmt.Errorf("context menu dimensions must be finite and nonnegative")
	}
	seen := make(map[string]bool, len(w.Options)) // sized: pickers can list thousands
	submenus := map[string]bool{}
	var validate func([]SelectOption, int) error
	validate = func(options []SelectOption, depth int) error {
		if depth > 32 {
			return fmt.Errorf("menu nesting exceeds 32 levels")
		}
		for _, option := range options {
			switch option.Kind {
			case MenuItem, MenuCheckbox, MenuRadio, MenuSeparator, MenuLabel:
			default:
				return fmt.Errorf("invalid menu item kind %q", option.Kind)
			}
			if !finite(option.SubmenuWidth) || option.SubmenuWidth < 0 {
				return fmt.Errorf("submenu width must be finite and nonnegative")
			}
			// A Select's option opens a submenu of choices as an action
			// does (select_nested.go).
			if len(option.Children) > 0 && option.Kind != MenuItem {
				return fmt.Errorf("only menu actions can contain submenus")
			}
			if option.Kind == MenuSeparator || option.Kind == MenuLabel {
				continue
			}
			if option.Value == "" || seen[option.Value] {
				return fmt.Errorf("select options require unique, nonempty values")
			}
			seen[option.Value] = true
			if len(option.Children) > 0 {
				submenus[option.Value] = true
			}
			if err := validate(option.Children, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := validate(w.Options, 0); err != nil {
		return err
	}
	if w.Kind == SelectKind && w.Choice != "" && !seen[w.Choice] {
		return fmt.Errorf("select value %q has no option", w.Choice)
	}
	if w.Kind == SelectKind && submenus[w.Choice] {
		return fmt.Errorf("select value %q opens a submenu; choose one of its options", w.Choice)
	}
	return nil
}

func selectLabel(w *Widget) string {
	if label, ok := selectPathLabel(w.Options, w.Choice); ok { // select_nested.go
		return label
	}
	return w.Placeholder
}

// OpenSelect opens an enabled select's list. PopupBounds can override its default
// placement below the trigger; options are displayed in 32px rows.
func (ui *UI) OpenSelect(id string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != SelectKind {
		return fmt.Errorf("unknown select %q", id)
	}
	if !ui.available(w) {
		return fmt.Errorf("select %q is unavailable", id)
	}
	ui.openSelect(w)
	return nil
}

// OpenMenu opens a dropdown menu. Items share keyboard, wheel and collision
// handling with Select; action items emit Click with their value string.
func (ui *UI) OpenMenu(id string) error {
	w := ui.byID[id]
	if w == nil || w.Kind != DropdownKind || !ui.available(w) {
		return fmt.Errorf("unavailable dropdown menu %q", id)
	}
	ui.openSelect(w)
	return nil
}

func (ui *UI) openSelect(w *Widget) {
	if ui.selectMenu != nil && ui.selectMenu.owner == w.ID {
		return
	}
	ui.openMenuState(w, &selectMenu{owner: w.ID})
}

func (ui *UI) openMenuState(w *Widget, menu *selectMenu) {
	ui.CloseSelect()
	// Closing/focus callbacks may open another menu. Their choice owns the
	// interaction; do not overwrite it when this older request resumes.
	if ui.selectMenu != nil || !ui.available(w) {
		return
	}
	ui.CancelPointer()
	// Cancelling a drag can run application callbacks too. Preserve any menu
	// they open rather than replacing it with the older request.
	if ui.selectMenu != nil || !ui.available(w) {
		return
	}
	if w.MenuOptions != nil {
		options := w.MenuOptions()
		if err := validateSelect(&Widget{Kind: w.Kind, Options: options}); err != nil {
			return
		}
		w.Options = options
	}
	w.selectSearch = nil
	active := -1
	chosen := -1
	if w.Kind == SelectKind {
		chosen = selectChoiceIndex(w) // the row a nested choice is under (select_nested.go)
	}
	for i, option := range w.Options {
		if optionSelectable(option) && (active < 0 || i == chosen) {
			active = i
		}
	}
	if menu.context && !ui.focusVisible {
		active = -1
	}
	menu.active = active
	ui.startMenuPresence(w, menu)
	ui.selectMenu = menu
	if !menu.context {
		ui.setFocus(w, ui.focusVisible)
	}
	if ui.selectMenu != menu {
		return
	}
	ui.emit(w, OpenChange, true)
	if ui.selectMenu == menu {
		ui.revealSelectOption()
	}
}

// CloseSelect dismisses the menu without changing its value and keeps focus on
// the trigger. Escape and an outside pointer press call this method too.
// SelectOpen reports whether id's menu is showing.
func (ui *UI) SelectOpen(id string) bool {
	return ui.selectMenu != nil && ui.selectMenu.owner == id
}

func (ui *UI) CloseSelect() {
	if ui.selectMenu == nil {
		return
	}
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	ui.captureMenuExits(-1)
	ui.selectMenu = nil
	ui.notePopup()
	if menu.context && ui.focused != menu.returnFocus {
		previous := ui.byID[menu.returnFocus]
		if previous == nil || ui.available(previous) {
			ui.setFocus(previous, ui.focusVisible)
		}
	}
	if w != nil {
		ui.emit(w, OpenChange, false)
	}
}

// SelectValue reads the chosen value, including the empty placeholder value.
func (ui *UI) SelectValue(id string) (string, bool) {
	w := ui.byID[id]
	if w == nil || w.Kind != SelectKind {
		return "", false
	}
	return w.Choice, true
}

func selectBounds(w *Widget) Rect {
	if w.PopupBounds.W > 0 && w.PopupBounds.H > 0 {
		return w.PopupBounds
	}
	return Rect{w.Bounds.X, w.Bounds.Y + w.Bounds.H + 4, max(128, w.Bounds.W+2), menuHeight(w)}
}

func selectItemBounds(b Rect, index int) Rect {
	return Rect{b.X + 5, b.Y + 5 + float64(index)*32, b.W - 10, 32}
}

func (ui *UI) selectBounds(w *Widget) Rect {
	if ui.selectMenu != nil && ui.selectMenu.owner == w.ID && ui.selectMenu.context {
		return ui.contextMenuBounds(w)
	}
	copy := *w
	copy.Bounds = ui.screenBounds(w)
	if ui.menuFilters(w) {
		copy.Options = ui.selectMenu.options(w, 0) // a filtered menu is as tall as its rows
	}
	b := selectBounds(&copy)
	if w.PopupBounds.H <= 0 {
		b.H = ui.menuOptionsHeight(w.Options)
	}
	if w.Kind == DropdownKind && (w.PopupBounds.W <= 0 || w.PopupBounds.H <= 0) {
		b.W = max(b.W, ui.menuNaturalWidth(w.Options, ui.menuFontSize(w)))
	}
	b.W = ui.selectMenuFitWidth(w, b.W) // as wide as its labels (select_menu_fit.go)
	view := ui.Viewport
	if view.W <= 0 || view.H <= 0 {
		return b
	}
	below := max(0, view.Y+view.H-8-b.Y)
	above := max(0, copy.Bounds.Y-view.Y-12)
	if b.H > below && above > below {
		b.H = min(b.H, above)
		b.Y = copy.Bounds.Y - 4 - b.H
	} else {
		b.H = min(b.H, below)
	}
	b.W = min(b.W, max(0, view.W-16))
	b.X = clamp(b.X, view.X+8, view.X+view.W-8-b.W)
	return b
}

func (ui *UI) selectRow(b Rect, index int) Rect {
	return ui.menuOptionRow(b, ui.byID[ui.selectMenu.owner].Options, index, ui.selectMenu.scroll)
}

func (ui *UI) scrollSelect(delta float64) {
	ui.scrollMenuPanel(0, delta)
}

func (ui *UI) revealSelectOption() {
	if ui.selectMenu == nil {
		return
	}
	menu := ui.selectMenu
	depth := menu.focusDepth
	panel := menu.panel(depth)
	options := menu.options(ui.byID[menu.owner], depth)
	if panel.active < 0 || panel.active >= len(options) {
		return
	}
	b := ui.menuPanelBounds(depth)
	row := ui.menuOptionRow(b, options, panel.active, panel.scroll)
	if row.Y < b.Y+5 {
		ui.scrollMenuPanel(depth, row.Y-b.Y-5)
	}
	if row.Y+row.H > b.Y+b.H-5 {
		ui.scrollMenuPanel(depth, row.Y+row.H-b.Y-b.H+5)
	}
}

func (ui *UI) selectHit(x, y float64) int {
	_, index := ui.menuHit(x, y)
	return index
}

func (ui *UI) hoverSelect(x, y float64) {
	ui.hoverMenu(x, y)
}

func (ui *UI) selectPointerDown(x, y float64) {
	ui.menuPointer = true
	depth, index := ui.menuHit(x, y)
	ui.menuCapture = index
	ui.selectMenu.captureDepth = depth
	ui.selectMenu.captureValue = ""
	if index >= 0 {
		ui.selectMenu.captureValue = ui.selectMenu.options(ui.byID[ui.selectMenu.owner], depth)[index].Value
	}
	ui.selectMenu.hoverPending = false
	if depth < 0 {
		ui.CloseSelect()
	}
}

func (ui *UI) selectPointerUp(x, y float64) {
	ui.menuPointer = false
	if ui.selectMenu != nil && ui.menuCapture >= 0 {
		depth, index := ui.menuHit(x, y)
		if depth == ui.selectMenu.captureDepth && index == ui.menuCapture && index >= 0 && ui.selectMenu.options(ui.byID[ui.selectMenu.owner], depth)[index].Value == ui.selectMenu.captureValue {
			ui.selectMenu.focusDepth = depth
			ui.chooseSelect(index)
		}
	}
}

func (ui *UI) chooseSelect(index int) {
	menu := ui.selectMenu
	if menu == nil {
		return
	}
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		ui.CloseSelect()
		return
	}
	options := menu.options(w, menu.focusDepth)
	if index < 0 || index >= len(options) || !optionSelectable(options[index]) {
		return
	}
	if len(options[index].Children) > 0 {
		ui.openSubmenu(menu.focusDepth, index, true)
		return
	}
	ui.invokeAccessibilityPart(w, menuAccessibilityKey(menu.focusDepth, index, options[index]), func() bool {
		ui.commitSelectChoice(w, options, index)
		return true
	})
}
func (ui *UI) commitSelectChoice(w *Widget, options []SelectOption, index int) {
	if w.Kind != SelectKind {
		ui.chooseMenu(w, options, index)
		return
	}
	old := w.Choice
	w.Choice = options[index].Value
	// Callbacks see the committed choice and the dismissed menu together.
	ui.CloseSelect()
	if w.Choice != old {
		ui.emit(w, Change, w.Choice)
	}
}

func (ui *UI) selectKey(key Key, modifiers Modifiers) {
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		ui.CloseSelect()
		return
	}
	ui.trimMenuPath()
	menu.hoverPending = false
	if ui.menuShortcut(key, modifiers) {
		return
	}
	if ui.menuFilters(w) && ui.menuFilterKey(key) {
		return
	}
	panel := menu.panel(menu.focusDepth)
	switch key {
	case KeyEscape:
		ui.CloseSelect()
	case KeyEnter:
		ui.chooseSelect(panel.active)
	case KeySpace:
		if !panel.typeaheadSearch.active(ui.typeaheadTime()) {
			ui.chooseSelect(panel.active)
		}
	case KeyRight:
		ui.openSubmenu(menu.focusDepth, panel.active, true)
	case KeyLeft:
		if menu.focusDepth > 0 {
			ui.trimAnimatedMenu(menu.focusDepth - 1)
			menu.focusDepth--
		}
	case KeyUp, KeyDown, KeyHome, KeyEnd:
		ui.moveSelect(key)
	case KeyPageUp:
		ui.scrollMenuPanel(menu.focusDepth, -ui.menuPanelBounds(menu.focusDepth).H)
	case KeyPageDown:
		ui.scrollMenuPanel(menu.focusDepth, ui.menuPanelBounds(menu.focusDepth).H)
	}
}

func (ui *UI) closedSelectKey(w *Widget, key Key) {
	if key == KeySpace && w.selectSearch.active(ui.typeaheadTime()) {
		return
	}
	switch key {
	case KeyDown, KeyUp, KeyEnter, KeySpace:
		ui.openSelect(w)
	}
}

func (ui *UI) moveSelect(key Key) {
	menu := ui.selectMenu
	panel := menu.panel(menu.focusDepth)
	options := menu.options(ui.byID[menu.owner], menu.focusDepth)
	start, direction := panel.active, 1
	if key == KeyUp || key == KeyEnd {
		direction = -1
	}
	if key == KeyHome {
		start = -1
	}
	if key == KeyEnd || key == KeyUp && start < 0 {
		start = len(options)
	}
	for i := start + direction; i >= 0 && i < len(options); i += direction {
		if optionSelectable(options[i]) {
			panel.active = i
			ui.trimAnimatedMenu(menu.focusDepth)
			ui.revealSelectOption()
			return
		}
	}
}

func (ui *UI) selectTypeahead(text string) {
	if text == "" {
		return
	}
	menu := ui.selectMenu
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		ui.CloseSelect()
		return
	}
	ui.trimMenuPath()
	if ui.menuFilters(w) {
		ui.menuFilterText(text)
		return
	}
	panel := menu.panel(menu.focusDepth)
	menu.hoverPending = false
	if index := panel.typeaheadSearch.match(menu.options(w, menu.focusDepth), panel.active, text, ui.typeaheadTime()); index >= 0 {
		panel.active = index
		ui.trimAnimatedMenu(menu.focusDepth)
		ui.revealSelectOption()
	}
}

func (ui *UI) drawSelectMenu(r *Renderer) {
	menu := ui.selectMenu
	if menu == nil {
		return
	}
	w := ui.byID[menu.owner]
	if !ui.available(w) {
		return
	}
	previousTheme := r.Theme
	r.Theme = ui.widgetTheme(w, previousTheme)
	defer func() { r.Theme = previousTheme }()
	r.portal(func() {
		for depth := 0; depth <= len(menu.levels); depth++ {
			openIndex := -1
			if depth < len(menu.levels) {
				openIndex = menu.levels[depth].trigger
			}
			box := ui.menuPanelBounds(depth)
			r.drawMenuPanel(ui.skin, box, *menu.panel(depth), menu.options(w, depth), w.Kind, w.Choice, depth > 0, openIndex, ui.menuFontSize(w), ui.popupStyle(w), ui.popupSideFor(w, depth, box))
		}
	})
}

func (ui *UI) chooseMenu(w *Widget, options []SelectOption, index int) {
	option := &options[index]
	checkable := option.Kind == MenuCheckbox || option.Kind == MenuRadio
	if option.Kind == MenuCheckbox {
		option.Checked = !option.Checked
		menu := ui.selectMenu
		menu.panel(menu.focusDepth).active = index
		menu.levels = menu.levels[:menu.focusDepth]
	}
	if option.Kind == MenuRadio {
		for i := range options {
			if options[i].Kind == MenuRadio && options[i].Group == option.Group {
				options[i].Checked = i == index
			}
		}
	}
	change := MenuChange{option.Value, option.Group, option.Checked}
	value := option.Value
	if option.Kind != MenuCheckbox {
		ui.CloseSelect()
	}
	if checkable {
		ui.emit(w, Change, change)
	}
	ui.emit(w, Click, value)
}
