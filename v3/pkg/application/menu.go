package application

import "sync/atomic"

type menuImpl interface {
	update()
}

type ContextMenu struct {
	*Menu
	name string
}

func NewContextMenu(name string) *ContextMenu {
	result := &ContextMenu{
		Menu: NewMenu(),
		name: name,
	}
	result.Update()
	return result
}

func (m *ContextMenu) Update() {
	m.Menu.Update()
	if app := globalApplication; app != nil {
		app.ContextMenu.Add(m.name, m)
	}
}

func (m *ContextMenu) Destroy() {
	if app := globalApplication; app != nil {
		app.ContextMenu.Remove(m.name)
	}
}

type Menu struct {
	items []*MenuItem
	label string

	// retiredIDs holds the IDs of items removed by Clear. See Clear.
	retiredIDs []uint
	// displayed is set while a native menu built from this Menu is on screen
	// and reports when it closes (the macOS systray).
	displayed atomic.Bool

	impl menuImpl
}

func NewMenu() *Menu {
	return &Menu{}
}

func (m *Menu) Add(label string) *MenuItem {
	result := NewMenuItem(label)
	m.items = append(m.items, result)
	return result
}

func (m *Menu) AddSeparator() {
	result := NewMenuItemSeparator()
	m.items = append(m.items, result)
}

// AddSectionHeader adds a native, non-interactive section heading on macOS 14+.
// It is a no-op on older macOS versions and all other platforms.
func (m *Menu) AddSectionHeader(label string) {
	if !menuSectionHeadersSupported() {
		return
	}
	item := NewMenuItem(label)
	item.itemType = sectionHeader
	item.disabled = true
	m.items = append(m.items, item)
}

func (m *Menu) AddCheckbox(label string, enabled bool) *MenuItem {
	result := NewMenuItemCheckbox(label, enabled)
	m.items = append(m.items, result)
	return result
}

func (m *Menu) AddRadio(label string, enabled bool) *MenuItem {
	result := NewMenuItemRadio(label, enabled)
	m.items = append(m.items, result)
	return result
}

func (m *Menu) Update() {
	app := globalApplication
	if app == nil {
		return
	}
	app.runLock.Lock()
	running := app.running
	app.runLock.Unlock()
	if !running {
		return
	}

	update := func() {
		m.processRadioGroups()
		if m.impl == nil {
			m.impl = makeMenuImpl(m)
		}
		m.impl.update()
	}

	// Dispatch native menu creation and updates onto the main thread when the
	// platform app is running (#6649), while still running inline in unit
	// tests that mark app.running without starting a platform app.
	if app.platformAppReady() {
		InvokeSync(update)
		return
	}
	update()
}

// Clear all menu items
func (m *Menu) Clear() {
	// A rendered menu can still be on screen showing the cleared items, e.g. a
	// systray menu updated while it is open (#4719). Keep their IDs resolvable
	// so a click on a stale row still reaches its handler instead of failing
	// with "MenuItem #N not found": while the menu is displayed, keep every
	// retired ID; otherwise keep only the previous generation, which covers a
	// click dispatched just after the menu closed.
	if !m.displayed.Load() {
		m.releaseRetiredIDs()
	}
	for _, item := range m.items {
		if m.impl == nil {
			removeMenuItemByID(item.id)
		} else {
			m.retiredIDs = append(m.retiredIDs, item.id)
		}
	}
	m.items = nil
}

func (m *Menu) releaseRetiredIDs() {
	for _, id := range m.retiredIDs {
		removeMenuItemByID(id)
	}
	m.retiredIDs = nil
}

func (m *Menu) Destroy() {
	m.releaseRetiredIDs()
	for _, item := range m.items {
		item.Destroy()
	}
	m.items = nil
}

func (m *Menu) AddSubmenu(s string) *Menu {
	result := NewSubMenuItem(s)
	m.items = append(m.items, result)
	return result.submenu
}

func (m *Menu) AddRole(role Role) *Menu {
	result := NewRole(role)
	if result != nil {
		m.items = append(m.items, result)
	}
	return m
}

func (m *Menu) processRadioGroups() {
	var radioGroup []*MenuItem

	closeOutRadioGroups := func() {
		if len(radioGroup) > 0 {
			for _, item := range radioGroup {
				item.radioGroupMembers = radioGroup
			}
			radioGroup = []*MenuItem{}
		}
	}

	for _, item := range m.items {
		if item.itemType != radio {
			closeOutRadioGroups()
		}
		if item.itemType == submenu {
			item.submenu.processRadioGroups()
			continue
		}
		if item.itemType == radio {
			radioGroup = append(radioGroup, item)
		}
	}
	closeOutRadioGroups()
}

func (m *Menu) SetLabel(label string) {
	m.label = label
}

func (m *Menu) setContextData(data *ContextMenuData) {
	for _, item := range m.items {
		item.setContextData(data)
	}
}

// FindByLabel recursively searches for a menu item with the given label
// and returns the first match, or nil if not found.
func (m *Menu) FindByLabel(label string) *MenuItem {
	for _, item := range m.items {
		if item.label == label {
			return item
		}
		if item.submenu != nil {
			found := item.submenu.FindByLabel(label)
			if found != nil {
				return found
			}
		}
	}
	return nil
}

// FindByRole recursively searches for a menu item with the given role
// and returns the first match, or nil if not found.
func (m *Menu) FindByRole(role Role) *MenuItem {
	for _, item := range m.items {
		if item.role == role {
			return item
		}
		if item.submenu != nil {
			found := item.submenu.FindByRole(role)
			if found != nil {
				return found
			}
		}
	}
	return nil
}

func (m *Menu) RemoveMenuItem(target *MenuItem) {
	for i, item := range m.items {
		if item == target {
			// Remove the item from the slice
			m.items = append(m.items[:i], m.items[i+1:]...)
			break
		}
		if item.submenu != nil {
			item.submenu.RemoveMenuItem(target)
		}
	}
}

// ItemAt returns the menu item at the given index, or nil if the index is out of bounds.
func (m *Menu) ItemAt(index int) *MenuItem {
	if index < 0 || index >= len(m.items) {
		return nil
	}
	return m.items[index]
}

// Clone recursively clones the menu and all its submenus.
func (m *Menu) Clone() *Menu {
	result := &Menu{
		label: m.label,
	}
	for _, item := range m.items {
		result.items = append(result.items, item.Clone())
	}
	return result
}

// Append menu to an existing menu
func (m *Menu) Append(in *Menu) {
	if in == nil {
		return
	}
	m.items = append(m.items, in.items...)
}

// Prepend menu before an existing menu
func (m *Menu) Prepend(in *Menu) {
	m.items = append(in.items, m.items...)
}

func (a *App) NewMenu() *Menu {
	return a.Menu.New()
}

func NewMenuFromItems(item *MenuItem, items ...*MenuItem) *Menu {
	result := &Menu{
		items: []*MenuItem{item},
	}
	result.items = append(result.items, items...)
	return result
}

func NewSubmenu(s string, items *Menu) *MenuItem {
	result := NewSubMenuItem(s)
	result.submenu = items
	return result
}

// suppressesApplicationMenuItem applies only to a window that removed its bar.
func suppressesApplicationMenuItem(window Window, menu *Menu, item *MenuItem) bool {
	w, ok := window.(*WebviewWindow)
	return ok && w.menuRemoved && menuContainsItem(menu, item)
}

func menuContainsItem(menu *Menu, target *MenuItem) bool {
	if menu == nil {
		return false
	}
	for _, item := range menu.items {
		if item == target || menuContainsItem(item.submenu, target) {
			return true
		}
	}
	return false
}
