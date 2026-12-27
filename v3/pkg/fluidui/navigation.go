package fluidui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

type MenubarMenu struct {
	ID, Label string
	Disabled  bool
	Items     []SelectOption
}
type MenubarOptions struct {
	ID, Parent string
	Bounds     Rect
	Flex       *FlexStyle
	Menus      []MenubarMenu
	OnAction   func(string)
	OnChange   func(MenuChange)
}
type Menubar struct {
	ui     *UI
	root   *Widget
	menus  []*Widget
	id     string
	ids    []string
	active int
}

func (m *Menubar) Root() *Widget { return m.root }
func (ui *UI) AddMenubar(options MenubarOptions) (*Menubar, error) {
	return addMounted[*Menubar](ui, idNewMenubar(options.ID, options))
}

// NewMenubar is an application menu bar. Options.ID is replaced by id. Use Into
// to reach its *Menubar.
func NewMenubar(options MenubarOptions) Element {
	return idNewMenubar(placeholderID(), options)
}

// idNewMenubar is NewMenubar with the ID it is given.
func idNewMenubar(id string, options MenubarOptions) Element {
	options.ID = id
	m, tree, err := buildMenubar(&Widget{ID: id, Parent: options.Parent, Bounds: options.Bounds}, options)
	if err != nil {
		return failedElement(id, err)
	}
	return mounted(tree, m, nil, func(ui *UI) error {
		m.attach(ui)
		return nil
	})
}

// AdoptMenubar makes root a menubar and returns the widgets beneath it, parents
// first, for a tree that is added whole. The bar finds them once they are mounted.
func AdoptMenubar(_ uihost.Key, root *Widget, options MenubarOptions) (*Menubar, []*Widget, error) {
	options.ID = root.ID
	m, tree, err := buildMenubar(root, options)
	if err != nil {
		return nil, nil, err
	}
	children, err := flatWidgets(tree)
	return m, children, err
}

// flatWidgets lists what lies beneath an element, parents first.
func flatWidgets(tree Element) ([]*Widget, error) {
	var entries []elementEntry
	if err := flattenElements(tree.Children, tree.Widget.ID, &entries, make(map[*Widget]bool)); err != nil {
		return nil, err
	}
	widgets := make([]*Widget, len(entries))
	for i, entry := range entries {
		entry.widget.Parent = entry.parent
		widgets[i] = entry.widget
	}
	return widgets, nil
}

// attach resolves the live widgets, which differ from the definitions it was built from.
func (m *Menubar) attach(ui *UI) {
	if m.ui == ui && m.root != nil && ui.byID[m.root.ID] == m.root {
		return
	}
	m.ui = ui
	if root := ui.byID[m.id]; root != nil {
		m.root = root
		m.menus = m.menus[:0]
		for _, id := range m.ids {
			m.menus = append(m.menus, ui.byID[id])
		}
	}
}

func buildMenubar(root *Widget, options MenubarOptions) (*Menubar, Element, error) {
	if len(options.Menus) == 0 {
		return nil, Element{}, fmt.Errorf("menubar requires at least one menu")
	}
	m := &Menubar{ui: unmounted, id: options.ID, active: -1}
	style := FlexStyle{Direction: Row, Gap: 2, Padding: AllEdges(4), Height: Px(40), NoShrink: true}
	if options.Flex != nil {
		style = *options.Flex
	}
	root.Kind, root.Flex, root.Variant = FlexKind, &style, Outline
	root.Accessibility = withAccessibilityRole(root.Accessibility, AccessibilityMenuBar) // accessibility_roles.go
	root.component = &componentHooks{key: m.key, pointer: m.pointer}
	tree := Element{Widget: root}
	for i, item := range options.Menus {
		if item.ID == "" {
			return nil, Element{}, fmt.Errorf("menubar menu requires an ID")
		}
		if m.active < 0 && !item.Disabled {
			m.active = i
		}
		w := &Widget{ID: options.ID + "::" + item.ID, Kind: DropdownKind, Text: item.Label, Options: cloneSelectOptions(item.Items), Disabled: item.Disabled, Variant: Ghost, Flex: &FlexStyle{AlignSelf: AlignStretch, NoShrink: true}}
		w.Accessibility = &AccessibilityOptions{Role: AccessibilityMenuBarItem}
		w.component = &componentHooks{tabStop: func(ui *UI, _ *Widget) bool {
			m.attach(ui)
			return i == navigationTabIndex(ui, m.menus, m.active)
		}}
		w.OnEvent = func(e Event) {
			if e.Type == Focus {
				m.active = i
			}
			if e.Type == Click && e.Value != nil && options.OnAction != nil {
				if value, ok := e.Value.(string); ok {
					options.OnAction(value)
				}
			}
			if e.Type == Change && options.OnChange != nil {
				if change, ok := e.Value.(MenuChange); ok {
					options.OnChange(change)
				}
			}
		}
		tree.Children = append(tree.Children, Element{Widget: w})
		m.ids = append(m.ids, w.ID)
	}
	m.active = max(0, m.active)
	return m, tree, nil
}

func (m *Menubar) next(delta int) int {
	for n := 1; n <= len(m.menus); n++ {
		i := (m.active + delta*n + len(m.menus)*2) % len(m.menus)
		if m.ui.available(m.menus[i]) {
			return i
		}
	}
	return m.active
}
func navigationTabIndex(ui *UI, widgets []*Widget, active int) int {
	if active >= 0 && active < len(widgets) && ui.byID[widgets[active].ID] == widgets[active] && ui.available(widgets[active]) {
		return active
	}
	for i, w := range widgets {
		if ui.byID[w.ID] == w && ui.available(w) {
			return i
		}
	}
	return -1
}

func (m *Menubar) ownsOpenMenu() bool {
	if m.ui.selectMenu == nil {
		return false
	}
	for _, w := range m.menus {
		if m.ui.selectMenu.owner == w.ID && m.ui.byID[w.ID] == w {
			return true
		}
	}
	return false
}

func (m *Menubar) key(ui *UI, _ *Widget, key Key, mods Modifiers) bool {
	m.attach(ui)
	if !ui.descendant(ui.byID[ui.focused], m.root.ID) {
		return false
	}
	open := m.ownsOpenMenu()
	if ui.selectMenu != nil && !open {
		return false
	}
	if open && key == KeyTab {
		ui.CloseSelect()
		ui.tab(mods.Shift)
		return true
	}
	if key != KeyLeft && key != KeyRight && key != KeyHome && key != KeyEnd {
		return false
	}
	if open {
		if key == KeyHome || key == KeyEnd {
			return false
		}
		if ui.selectMenu.focusDepth > 0 {
			return false
		}
		if key == KeyRight {
			menu := ui.selectMenu
			options := m.menus[m.active].Options
			if menu.active >= 0 && menu.active < len(options) && optionSelectable(options[menu.active]) && len(options[menu.active].Children) > 0 {
				return false
			}
		}
	}
	delta := 1
	if key == KeyLeft {
		delta = -1
	}
	if key == KeyHome {
		m.active = len(m.menus) - 1
		delta = 1
	}
	if key == KeyEnd {
		m.active = 0
		delta = -1
	}
	m.active = m.next(delta)
	ui.CloseSelect()
	if ui.byID[m.root.ID] != m.root || !ui.available(m.menus[m.active]) {
		return true
	}
	ui.setFocus(m.menus[m.active], true)
	if open {
		ui.openSelect(m.menus[m.active])
	}
	return true
}
func (m *Menubar) pointer(ui *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	m.attach(ui)
	if phase != pointerMove || !m.ownsOpenMenu() {
		return false
	}
	if depth, _ := ui.menuHit(x, y); depth >= 0 {
		return false
	}
	for i, w := range m.menus {
		if ui.selectMenu.owner != w.ID && ui.available(w) && ui.hit(x, y) == w {
			m.active = i
			ui.CloseSelect()
			if ui.byID[m.root.ID] != m.root || !ui.available(w) {
				return true
			}
			ui.setFocus(w, false)
			ui.openSelect(w)
			return true
		}
	}
	return false
}

type NavigationItem struct {
	ID, Label string
	// Choice is copied to the trigger, for a host reading it from the Click event.
	Choice   string
	Disabled bool
	Content  []Element
	OnClick  func()
}
type NavigationMenuOptions struct {
	ID, Parent   string
	Bounds       Rect
	Flex         *FlexStyle
	Items        []NavigationItem
	ContentWidth float64
}
type NavigationMenu struct {
	ui               *UI
	root             *Widget
	triggers, popups []*Widget
	id               string
	itemIDs          []string
	active           int
	width            float64
}

func (n *NavigationMenu) Root() *Widget { return n.root }
func (n *NavigationMenu) Close() {
	for _, p := range n.popups {
		if p != nil && n.ui.byID[p.ID] == p {
			_ = n.ui.CloseOverlay(p.ID)
		}
	}
}

func (ui *UI) AddNavigationMenu(options NavigationMenuOptions) (*NavigationMenu, error) {
	return addMounted[*NavigationMenu](ui, idNewNavigationMenu(options.ID, options))
}

// NewNavigationMenu is a row of links and panels. Options.ID is replaced by id.
// Use Into to reach its *NavigationMenu.
func NewNavigationMenu(options NavigationMenuOptions) Element {
	return idNewNavigationMenu(placeholderID(), options)
}

// idNewNavigationMenu is NewNavigationMenu with the ID it is given.
func idNewNavigationMenu(id string, options NavigationMenuOptions) Element {
	options.ID = id
	n, tree, err := buildNavigationMenu(&Widget{ID: id, Parent: options.Parent, Bounds: options.Bounds}, options)
	if err != nil {
		return failedElement(id, err)
	}
	return mounted(tree, n, nil, func(ui *UI) error {
		n.attach(ui)
		return nil
	})
}

// AdoptNavigationMenu makes root a navigation menu and returns the widgets beneath
// it, parents first, for a tree that is added whole. The menu finds them once they
// are mounted.
func AdoptNavigationMenu(_ uihost.Key, root *Widget, options NavigationMenuOptions) (*NavigationMenu, []*Widget, error) {
	options.ID = root.ID
	n, tree, err := buildNavigationMenu(root, options)
	if err != nil {
		return nil, nil, err
	}
	children, err := flatWidgets(tree)
	return n, children, err
}

// attach resolves the live widgets, which differ from the definitions it was built from.
func (n *NavigationMenu) attach(ui *UI) {
	if n.ui == ui && n.root != nil && ui.byID[n.root.ID] == n.root {
		return
	}
	n.ui = ui
	if root := ui.byID[n.id]; root != nil {
		n.root = root
		n.triggers, n.popups = n.triggers[:0], n.popups[:0]
		for _, id := range n.itemIDs {
			n.triggers = append(n.triggers, ui.byID[id])
			n.popups = append(n.popups, ui.byID[id+"::popup"])
		}
	}
}

func buildNavigationMenu(root *Widget, options NavigationMenuOptions) (*NavigationMenu, Element, error) {
	if len(options.Items) == 0 {
		return nil, Element{}, fmt.Errorf("navigation menu requires items")
	}
	if !finite(options.ContentWidth) || options.ContentWidth < 0 {
		return nil, Element{}, fmt.Errorf("navigation content width must be finite and nonnegative")
	}
	n := &NavigationMenu{id: options.ID, active: -1, width: componentLength(options.ContentWidth, 360)}
	style := FlexStyle{Direction: Row, Gap: 4, NoShrink: true}
	if options.Flex != nil {
		style = *options.Flex
	}
	root.Kind, root.Flex = FlexKind, &style
	root.component = &componentHooks{afterLayout: n.layout, key: n.key, pointer: n.pointer}
	tree := Element{Widget: root}
	for i, item := range options.Items {
		if item.ID == "" {
			return nil, Element{}, fmt.Errorf("navigation item requires an ID")
		}
		if n.active < 0 && !item.Disabled {
			n.active = i
		}
		id := options.ID + "::" + item.ID
		n.itemIDs = append(n.itemIDs, id)
		button := &Widget{ID: id, Kind: ButtonKind, Text: item.Label, Choice: item.Choice, Disabled: item.Disabled, Variant: Ghost, Flex: &FlexStyle{Height: Px(36), NoShrink: true}}
		button.component = &componentHooks{tabStop: func(ui *UI, _ *Widget) bool {
			n.attach(ui)
			return i == navigationTabIndex(ui, n.triggers, n.active)
		}}
		button.OnEvent = func(e Event) {
			if e.Type == Focus {
				n.active = i
			}
			if e.Type == Click {
				if len(item.Content) > 0 {
					n.open(i)
				} else if item.OnClick != nil {
					n.Close()
					item.OnClick()
				}
			}
		}
		tree.Children = append(tree.Children, Element{Widget: button})
		if len(item.Content) > 0 {
			content := Element{Widget: &Widget{ID: id + "::body", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Gap: 12, Width: Px(max(0, n.width-32))}}, Children: item.Content}
			viewport := idScrollArea(id+"::viewport", content).WithBounds(Rect{16, 16, 300, 200})
			viewport.Widget.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return false }}
			tree.Children = append(tree.Children, Element{Widget: &Widget{ID: id + "::popup", Kind: PopoverKind, Bounds: Rect{W: n.width, H: 180}}, Children: []Element{viewport}})
		}
	}
	n.active = max(0, n.active)
	return n, tree, nil
}
func (n *NavigationMenu) layout(ui *UI, _ *Widget) {
	n.attach(ui)
	base := ui.worldBounds(n.root)
	for i, p := range n.popups {
		if p == nil || ui.byID[p.ID] != p || ui.byID[n.triggers[i].ID] != n.triggers[i] {
			continue
		}
		trigger := ui.worldBounds(n.triggers[i])
		width := min(n.width, max(1, ui.Viewport.W-16))
		body := ui.byID[n.triggers[i].ID+"::body"]
		view := ui.byID[n.triggers[i].ID+"::viewport"]
		if body == nil || view == nil {
			continue
		}
		body.Flex.Width = Px(max(1, width-32))
		_, height := ui.intrinsic(body, width-32, ui.Viewport.H)
		height += 32
		x := clamp(trigger.X, ui.Viewport.X+8, ui.Viewport.X+ui.Viewport.W-width-8)
		y := trigger.Y + trigger.H + 6
		if y+height > ui.Viewport.Y+ui.Viewport.H {
			y = max(ui.Viewport.Y+8, trigger.Y-height-6)
		}
		p.Bounds = Rect{x - base.X, y - base.Y, width, min(height, max(1, ui.Viewport.H-16))}
		view.Bounds = Rect{16, 16, max(0, width-32), max(0, p.Bounds.H-32)}
		ui.layoutRoot(body, Rect{W: view.Bounds.W, H: view.Bounds.H}, false)
		ui.clampScroll(view)
	}
}
func (n *NavigationMenu) open(i int) {
	if n.popups[i] == nil || !n.ui.available(n.triggers[i]) {
		return
	}
	wasOpen := n.popups[i].Open
	n.Close()
	if n.ui.byID[n.root.ID] != n.root || !n.ui.available(n.triggers[i]) {
		return
	}
	n.active = i
	if !wasOpen {
		n.ui.setFocus(n.triggers[i], n.ui.focusVisible)
		_ = n.ui.OpenOverlay(n.popups[i].ID)
	}
}
func (n *NavigationMenu) key(ui *UI, _ *Widget, key Key, _ Modifiers) bool {
	n.attach(ui)
	if !ui.descendant(ui.byID[ui.focused], n.root.ID) {
		return false
	}
	if ui.selectMenu != nil {
		return false
	}
	if key == KeyDown && ui.focused == n.triggers[n.active].ID {
		if n.popups[n.active] == nil {
			return false
		}
		if !n.popups[n.active].Open {
			n.open(n.active)
		} else {
			for _, child := range ui.focusOrder() {
				if ui.descendant(child, n.popups[n.active].ID) && ui.tabStop(child) {
					ui.setFocus(child, true)
					break
				}
			}
		}
		return true
	}
	if key != KeyLeft && key != KeyRight && key != KeyHome && key != KeyEnd {
		return false
	}
	if ui.focused != n.triggers[n.active].ID {
		return false
	}
	delta := 1
	if key == KeyLeft {
		delta = -1
	}
	if key == KeyHome {
		n.active = len(n.triggers) - 1
	}
	if key == KeyEnd {
		n.active = 0
		delta = -1
	}
	for step := 1; step <= len(n.triggers); step++ {
		i := (n.active + delta*step + len(n.triggers)*2) % len(n.triggers)
		if ui.available(n.triggers[i]) {
			n.Close()
			n.active = i
			ui.setFocus(n.triggers[i], true)
			break
		}
	}
	return true
}
func (n *NavigationMenu) pointer(ui *UI, _ *Widget, phase pointerPhase, x, y float64) bool {
	n.attach(ui)
	if phase != pointerMove || ui.selectMenu != nil {
		return false
	}
	open := false
	for _, p := range n.popups {
		open = open || p != nil && p.Open
	}
	if !open {
		return false
	}
	if top := ui.topOverlay(); top != nil && top != n.popups[n.active] {
		return false
	}
	for i, w := range n.triggers {
		if i != n.active && n.popups[i] != nil && ui.available(w) && ui.hit(x, y) == w {
			n.open(i)
			return true
		}
	}
	return false
}
