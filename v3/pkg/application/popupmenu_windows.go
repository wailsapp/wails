//go:build windows && !server

package application

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

const (
	MenuItemMsgID = w32.WM_APP + 1024

	// lastMenuCommandID is the highest command ID: WM_COMMAND carries it in
	// the low word of wParam.
	lastMenuCommandID = 0xFFFF
)

// menuCommandID is the command ID handed out last to a Win32Menu row.
var menuCommandID atomic.Uint32

// reserveMenuCommandIDs takes count consecutive command IDs above
// MenuItemMsgID in one step and returns the first. A block that would pass
// lastMenuCommandID starts again at MenuItemMsgID+1 instead, so a build's IDs
// never go round in the middle and builds running at once never interleave:
// each radio group keeps the ascending run of IDs CheckMenuRadioItem needs.
//
// IDs are not reused per menu or per rebuild. A WM_COMMAND still queued from
// a menu that was rebuilt, replaced or cleared, or one from a context menu,
// misses every row of later builds until the counter has gone round and
// handed its ID out again. A menu that stays alive that long, such as a
// window's menu, can then share an ID with a newer context menu, which the
// window procedure tries first: ruling that out would need the live IDs of
// every menu, not a counter.
func reserveMenuCommandIDs(count int) (int, error) {
	const available = lastMenuCommandID - MenuItemMsgID
	if count < 1 || count > available {
		return 0, fmt.Errorf("a menu of %d rows does not fit in the %d command IDs", count, available)
	}
	for {
		last := menuCommandID.Load()
		first := last + 1
		if first <= MenuItemMsgID || first+uint32(count)-1 > lastMenuCommandID {
			first = MenuItemMsgID + 1
		}
		if menuCommandID.CompareAndSwap(last, first+uint32(count)-1) {
			return int(first), nil
		}
	}
}

// countMenuRows counts the rows buildMenu gives a command ID: every item,
// hidden ones and those of submenus included.
func countMenuRows(menu *Menu) int {
	count := 0
	for _, item := range menu.items {
		count++
		if item.submenu != nil {
			count += countMenuRows(item.submenu)
		}
	}
	return count
}

type RadioGroupMember struct {
	ID       int
	MenuItem *MenuItem
}

type RadioGroup []*RadioGroupMember

func (r *RadioGroup) Add(id int, item *MenuItem) {
	*r = append(*r, &RadioGroupMember{
		ID:       id,
		MenuItem: item,
	})
}

func (r *RadioGroup) Bounds() (int, int) {
	p := *r
	return p[0].ID, p[len(p)-1].ID
}

func (r *RadioGroup) MenuID(item *MenuItem) int {
	for _, member := range *r {
		if member.MenuItem == item {
			return member.ID
		}
	}
	panic("RadioGroup.MenuID: item not found:")
}

type Win32Menu struct {
	isPopup       bool
	menu          w32.HMENU
	parentWindow  *windowsWebviewWindow
	parent        w32.HWND
	menuMapping   map[int]*MenuItem
	checkboxItems map[*MenuItem][]int
	radioGroups   map[*MenuItem][]*RadioGroup
	menuData      *Menu
	onMenuClose   func()
	onMenuOpen    func()
	isShowing     atomic.Bool // guards against concurrent TrackPopupMenuEx calls

	// showAboveCursor anchors the menu's bottom edge at the cursor: true for
	// tray menus (taskbar at the bottom), false for window context menus.
	showAboveCursor bool

	// updatePending records a rebuild requested while the popup was showing.
	// See requestUpdate.
	updatePending atomic.Bool
	destroyed     bool

	// nextID is the next command ID of the block reserved for the build in
	// progress. See reserveMenuCommandIDs.
	nextID int

	// bitmaps tracks HBITMAP handles allocated by SetMenuIcons during
	// buildMenu so they can be released when the menu is rebuilt or
	// destroyed. DestroyMenu does not free bitmaps set via
	// SetMenuItemBitmaps.
	bitmaps []w32.HBITMAP

	// detachedSubmenus owns submenu handles whose parent rows are hidden and
	// therefore are not part of the menu tree destroyed by DestroyMenu.
	detachedSubmenus detachedSubmenuSet
}

// releaseMenuBitmaps frees every HBITMAP in bitmaps and every runtime-
// SetBitmap handle reachable via mapping, clearing impl.bitmap to 0 as it
// goes. Ownership invariant: the two collections must be disjoint — bitmaps
// holds handles allocated by SetMenuIcons during buildMenu/processMenu, while
// impl.bitmap holds handles allocated by MenuItem.SetBitmap after the build.
// If a handle ever ended up in both, this function would double-free it
// (undefined behaviour on Win32 GDI), so callers must preserve the split.
func releaseMenuBitmaps(bitmaps []w32.HBITMAP, mapping map[int]*MenuItem) {
	for _, h := range bitmaps {
		w32.DeleteObject(w32.HGDIOBJ(h))
	}
	for _, item := range mapping {
		impl, ok := item.impl.(*windowsMenuItem)
		if !ok || impl.bitmap == 0 {
			continue
		}
		w32.DeleteObject(w32.HGDIOBJ(impl.bitmap))
		impl.bitmap = 0
	}
}

func (p *Win32Menu) freeBitmaps() {
	releaseMenuBitmaps(p.bitmaps, p.menuMapping)
	p.bitmaps = nil
}

// takeRuntimeBitmaps moves the HBITMAP handles MenuItem.SetBitmap allocated
// after the build off the item impls and into the menu's own list.
//
// It exists for the same reason Update does the equivalent inline: building a
// menu reassigns item.impl, so any handle still hanging off the old impl
// becomes unreachable through this menu's mapping and would never be freed.
// A caller replacing one Win32Menu with another has to take them before the
// new build, and can then Destroy the old one afterwards.
func (p *Win32Menu) takeRuntimeBitmaps() {
	for _, item := range p.menuMapping {
		if impl, ok := item.impl.(*windowsMenuItem); ok && impl.bitmap != 0 {
			p.bitmaps = append(p.bitmaps, impl.bitmap)
			impl.bitmap = 0
		}
	}
}

func (p *Win32Menu) newMenu() w32.HMENU {
	if p.isPopup {
		return w32.NewPopupMenu()
	}
	return w32.CreateMenu()
}

// buildMenu populates parentMenu from inputMenu. Any native AppendMenu or
// SetMenuIcons failure returns an error; recursive submenu builds propagate
// the error so the outer Update can back out cleanly instead of attaching a
// half-built submenu via MF_POPUP.
func (p *Win32Menu) buildMenu(parentMenu w32.HMENU, inputMenu *Menu) error {
	currentRadioGroup := RadioGroup{}
	for _, item := range inputMenu.items {
		itemID := p.nextID
		p.nextID++
		p.menuMapping[itemID] = item

		menuItemImpl := newMenuItemImpl(item, parentMenu, itemID)
		menuItemImpl.parent = inputMenu
		menuItemImpl.detachedSubmenus = p.detachedSubmenus
		item.impl = menuItemImpl

		if item.Hidden() {
			if item.accelerator != nil {
				if p.parentWindow != nil {
					// Remove the accelerator from the keybindings
					p.parentWindow.parent.removeMenuBinding(item.accelerator)
				} else {
					// Remove the global keybindings
					globalApplication.KeyBinding.removeMenuBinding(item)
				}
			}
		}

		flags := uint32(w32.MF_STRING)
		if item.disabled {
			flags = flags | w32.MF_GRAYED
		}
		if item.checked {
			flags = flags | w32.MF_CHECKED
		}
		if item.IsSeparator() {
			flags = flags | w32.MF_SEPARATOR
		}

		if item.checked && item.IsRadio() {
			flags = flags | w32.MFT_RADIOCHECK
		}

		if item.IsCheckbox() {
			p.checkboxItems[item] = append(p.checkboxItems[item], itemID)
		}
		if item.IsRadio() {
			currentRadioGroup.Add(itemID, item)
		} else {
			if len(currentRadioGroup) > 0 {
				for _, radioMember := range currentRadioGroup {
					currentRadioGroup := currentRadioGroup
					p.radioGroups[radioMember.MenuItem] = append(p.radioGroups[radioMember.MenuItem], &currentRadioGroup)
				}
				currentRadioGroup = RadioGroup{}
			}
		}

		if item.submenu != nil {
			flags = flags | w32.MF_POPUP
			newSubmenu := p.newMenu()
			if err := p.buildMenu(newSubmenu, item.submenu); err != nil {
				// Submenu was allocated but never attached via AppendMenu, so
				// the outer DestroyMenu on parentMenu won't reach it. Free it
				// here to avoid leaking the HMENU.
				w32.DestroyMenu(newSubmenu)
				return err
			}
			itemID = int(newSubmenu)
			menuItemImpl.submenu = newSubmenu
		}

		var menuText = item.Label()
		if item.accelerator != nil {
			menuText = menuText + "\t" + item.accelerator.String()
			if !item.Hidden() && item.callback != nil {
				if p.parentWindow != nil {
					p.parentWindow.parent.addMenuBinding(item.accelerator, item)
				} else {
					globalApplication.KeyBinding.addMenuBinding(item)
				}
			}
		}

		// If the item is hidden, don't append
		if item.Hidden() {
			p.detachedSubmenus.add(menuItemImpl.submenu)
			continue
		}

		ok := w32.AppendMenu(parentMenu, flags, uintptr(itemID), w32.MustStringToUTF16Ptr(menuText))
		if !ok {
			return fmt.Errorf("AppendMenu failed for %q: %v", menuText, syscall.GetLastError())
		}
		if item.submenu != nil {
			// The append above passed the submenu HMENU as uIDNewItem, so this
			// item currently has no command ID. Restore it, otherwise runtime
			// updates to the submenu item itself are silently dropped.
			if err := assignCommandID(parentMenu, menuItemImpl.id); err != nil {
				return fmt.Errorf("assigning a command ID failed for %q: %w", menuText, err)
			}
		}
		if item.bitmap != nil {
			// Address the row by its command ID: itemID holds the child HMENU
			// for submenu items, and SetMenuIcons looks up by MF_BYCOMMAND.
			handles, err := w32.SetMenuIcons(parentMenu, menuItemImpl.id, item.bitmap, nil)
			if err != nil {
				return fmt.Errorf("SetMenuIcons failed for %q: %w", menuText, err)
			}
			p.bitmaps = append(p.bitmaps, handles...)
		}
	}
	if len(currentRadioGroup) > 0 {
		for _, radioMember := range currentRadioGroup {
			currentRadioGroup := currentRadioGroup
			p.radioGroups[radioMember.MenuItem] = append(p.radioGroups[radioMember.MenuItem], &currentRadioGroup)
		}
		currentRadioGroup = RadioGroup{}
	}
	return nil
}

func (p *Win32Menu) Update() {
	// Take the command IDs of the whole build in one block, so that no radio
	// group's IDs go round in the middle or mix with another build's.
	firstID := 0
	if rows := countMenuRows(p.menuData); rows > 0 {
		var err error
		if firstID, err = reserveMenuCommandIDs(rows); err != nil {
			globalApplication.error("menu rebuild failed, keeping previous menu: %v", err)
			return
		}
	}
	p.nextID = firstID

	// Stage the rebuild into a fresh HMENU and fresh maps, only swapping the
	// old state out once buildMenu returns successfully. On failure, the
	// previous menu (if any) stays displayed and usable. Note: buildMenu
	// replaces item.impl during the build, so on failure any MenuItem that
	// was processed before the failure point will hold a stale impl pointing
	// at the destroyed partial HMENU. Runtime mutations like SetBitmap on
	// such items will no-op until the next successful Update — acceptable
	// for a path that only triggers on Win32 resource exhaustion.
	newHMENU := p.newMenu()
	oldHMENU := p.menu
	oldMapping := p.menuMapping
	oldCheckboxes := p.checkboxItems
	oldRadios := p.radioGroups
	oldBitmaps := p.bitmaps
	oldDetachedSubmenus := p.detachedSubmenus

	// Transfer runtime SetBitmap handles off the old impls now, before
	// buildMenu reassigns item.impl and makes them unreachable via the
	// mapping walk. Every handle lives in oldBitmaps from here on.
	for _, item := range oldMapping {
		if impl, ok := item.impl.(*windowsMenuItem); ok && impl.bitmap != 0 {
			oldBitmaps = append(oldBitmaps, impl.bitmap)
			impl.bitmap = 0
		}
	}

	p.menu = newHMENU
	p.menuMapping = make(map[int]*MenuItem)
	p.checkboxItems = make(map[*MenuItem][]int)
	p.radioGroups = make(map[*MenuItem][]*RadioGroup)
	p.bitmaps = nil
	p.detachedSubmenus = make(detachedSubmenuSet)

	if err := p.buildMenu(newHMENU, p.menuData); err != nil {
		globalApplication.error("menu rebuild failed, keeping previous menu: %v", err)
		// Release bitmaps allocated during the partial build, destroy the
		// partial HMENU, then restore the previous state.
		p.freeBitmaps()
		p.detachedSubmenus.destroyAll()
		w32.DestroyMenu(newHMENU)
		p.menu = oldHMENU
		p.menuMapping = oldMapping
		p.checkboxItems = oldCheckboxes
		p.radioGroups = oldRadios
		p.bitmaps = oldBitmaps
		p.detachedSubmenus = oldDetachedSubmenus
		return
	}

	// Success: release the previous menu's bitmaps and HMENU tree.
	oldDetachedSubmenus.destroyAll()
	if oldHMENU != 0 {
		releaseMenuBitmaps(oldBitmaps, oldMapping)
		w32.DestroyMenu(oldHMENU)
	}
	p.updateRadioGroups()
}

func NewPopupMenu(parent w32.HWND, inputMenu *Menu) *Win32Menu {
	result := &Win32Menu{
		isPopup:       true,
		parent:        parent,
		menuData:      inputMenu,
		checkboxItems: make(map[*MenuItem][]int),
		radioGroups:   make(map[*MenuItem][]*RadioGroup),
	}
	result.Update()
	return result
}
func NewApplicationMenu(parent *windowsWebviewWindow, inputMenu *Menu) *Win32Menu {
	result := &Win32Menu{
		parentWindow:  parent,
		parent:        parent.hwnd,
		menuData:      inputMenu,
		checkboxItems: make(map[*MenuItem][]int),
		radioGroups:   make(map[*MenuItem][]*RadioGroup),
	}
	result.Update()
	return result
}

func (p *Win32Menu) ShowAt(x int, y int) {
	// Prevent concurrent menu displays - TrackPopupMenuEx is blocking and
	// calling it while another popup is showing causes "TrackPopupMenu failed"
	if !p.isShowing.CompareAndSwap(false, true) {
		return
	}
	defer func() {
		p.isShowing.Store(false)
		if p.updatePending.Swap(false) {
			// TrackPopupMenuEx has already posted the WM_COMMAND for the
			// clicked row, numbered against the current menuMapping. Post the
			// rebuild behind it (from a goroutine, as InvokeAsync runs inline
			// on the main thread) so that command is dispatched first.
			go InvokeAsync(p.requestUpdate)
		}
	}()

	w32.SetForegroundWindow(p.parent)

	if p.onMenuOpen != nil {
		p.onMenuOpen()
	}

	// Tray menus open upwards from the taskbar, so anchor their bottom edge at
	// the cursor. Window context menus anchor their top-left corner at the
	// cursor and let Windows flip them near the screen edges.
	menuFlags := uint32(w32.TPM_LEFTALIGN)

	if p.showAboveCursor {
		menuFlags |= uint32(w32.TPM_BOTTOMALIGN)

		// Get the dimensions of the monitor containing the menu position, which
		// may differ from the monitor of the owner window.
		monitor := w32.MonitorFromPoint(x, y, w32.MONITOR_DEFAULTTONEAREST)
		var monitorInfo w32.MONITORINFO
		monitorInfo.CbSize = uint32(unsafe.Sizeof(monitorInfo))
		if !w32.GetMonitorInfo(monitor, &monitorInfo) {
			globalApplication.fatal("GetMonitorInfo failed")
		}

		// Check if we're close to the right edge of the screen
		// If so, right-align the menu with some padding
		if x > int(monitorInfo.RcWork.Right)-200 { // Assuming 200px as a reasonable menu width
			menuFlags = uint32(w32.TPM_RIGHTALIGN | w32.TPM_BOTTOMALIGN)
			// Add a small padding (10px) from the right edge
			x = int(monitorInfo.RcWork.Right) - 10
		}
	}

	if !w32.TrackPopupMenuEx(p.menu, menuFlags, int32(x), int32(y), p.parent, nil) {
		// TrackPopupMenuEx can fail if called during menu transitions or rapid clicks.
		// This is not fatal - just skip this menu display attempt.
		globalApplication.debug("TrackPopupMenu failed - menu may already be showing")
		return
	}

	if p.onMenuClose != nil {
		p.onMenuClose()
	}

	if !w32.PostMessage(p.parent, w32.WM_NULL, 0, 0) {
		globalApplication.fatal("PostMessage failed")
	}

}

func (p *Win32Menu) ShowAtCursor() {
	x, y, ok := w32.GetCursorPos()
	if !ok {
		// GetCursorPos fails when the process is not on the interactive input
		// desktop (locked / secure desktop). A context menu simply cannot be
		// shown then - skip it, do NOT kill the app. Matches the graceful
		// handling in windowsMenu.ShowAtCursor.
		globalApplication.debug("GetCursorPos failed - cannot show context menu at cursor")
		return
	}

	p.ShowAt(x, y)
}

func (p *Win32Menu) ProcessCommand(cmdMsgID int) bool {
	item := p.menuMapping[cmdMsgID]
	if item == nil {
		return false
	}
	if item.IsRadio() {
		if item.checked {
			return true
		}
		item.checked = true
		p.updateRadioGroup(item)
	}
	if item.callback != nil {
		item.handleClick()
	}
	return true
}

// requestUpdate rebuilds the menu from menuData, or defers the rebuild until
// the popup closes if it is showing: TrackPopupMenuEx is still tracking the
// current HMENU and Update would destroy it (#4719). Must run on the main
// thread.
func (p *Win32Menu) requestUpdate() {
	if p.destroyed {
		return
	}
	if p.isShowing.Load() {
		p.updatePending.Store(true)
		return
	}
	p.Update()
}

func (p *Win32Menu) Destroy() {
	p.destroyed = true
	p.freeBitmaps()
	p.detachedSubmenus.destroyAll()
	w32.DestroyMenu(p.menu)
}

func (p *Win32Menu) UpdateMenuItem(item *MenuItem) {
	if item.IsCheckbox() {
		for _, itemID := range p.checkboxItems[item] {
			var checkState uint = w32.MF_UNCHECKED
			if item.checked {
				checkState = w32.MF_CHECKED
			}
			w32.CheckMenuItem(p.menu, uintptr(itemID), checkState)
		}
		return
	}
	if item.IsRadio() && item.checked == true {
		p.updateRadioGroup(item)
	}
}

func (p *Win32Menu) updateRadioGroups() {
	for menuItem := range p.radioGroups {
		if menuItem.checked {
			p.updateRadioGroup(menuItem)
		}
	}
}

func (p *Win32Menu) updateRadioGroup(item *MenuItem) {
	for _, radioGroup := range p.radioGroups[item] {
		thisMenuID := radioGroup.MenuID(item)
		startID, endID := radioGroup.Bounds()
		w32.CheckRadio(p.menu, startID, endID, thisMenuID)

	}
}

func (p *Win32Menu) OnMenuOpen(fn func()) {
	p.onMenuOpen = fn
}

func (p *Win32Menu) OnMenuClose(fn func()) {
	p.onMenuClose = fn
}
