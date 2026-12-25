//go:build windows && !server

package application

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/icons"

	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

const (
	wmUserSystray = w32.WM_USER + 1
)

type windowsSystemTray struct {
	parent *SystemTray

	menu *Win32Menu

	cancelTheme func()
	uid         uint32
	hwnd        w32.HWND

	// iconLock guards the icon handles below and every write to hwnd. SetIcon and
	// SetDarkModeIcon run on the caller's goroutine (see anyThreadIconSetter) and
	// the SystemThemeChanged listener on its own goroutine, so this state is not
	// only touched by the main thread. Shell_NotifyIcon has no thread requirement
	// and icon handles belong to the process, not to the thread that made them.
	//
	// The lock is held across each Shell_NotifyIcon call that passes an icon
	// handle, and every DestroyIcon is made under it, so no goroutine can destroy
	// a handle another is about to give to the shell. The cost is that a
	// Shell_NotifyIcon that never returns keeps the lock, so the main thread must
	// never wait for it: run takes it before any update can reach the shell
	// (updateIcon skips the shell until hwnd is set), while reshow and destroy
	// use TryLock and finish on a goroutine when it is busy. Main-thread reads of
	// hwnd need no lock because only the main thread writes it.
	iconLock sync.Mutex

	lightModeIcon      w32.HICON
	lightModeIconOwned bool
	darkModeIcon       w32.HICON
	darkModeIconOwned  bool
	currentIcon        w32.HICON
	currentIconOwned   bool

	// lightSeq and darkSeq number each setIcon / setDarkModeIcon call, in call
	// order. A call made on the main thread is applied on a goroutine, so an
	// older call can reach iconLock after a newer one; lightApplied and
	// darkApplied (guarded by iconLock) let it see that and drop itself.
	lightSeq     atomic.Uint64
	darkSeq      atomic.Uint64
	lightApplied uint64
	darkApplied  uint64

	// lightPending and darkPending hold the newest main-thread update for each
	// mode while one worker applies them, so a long Shell_NotifyIcon stall
	// costs one goroutine and one icon handle per mode, not one per call.
	lightPending pendingIcon
	darkPending  pendingIcon

	// destroyed is set before destroy deletes the icon, so a TaskbarCreated
	// re-add still queued behind iconLock does not add it back.
	destroyed atomic.Bool
}

// pendingIcon is the newest icon update queued from the main thread for one
// mode (see queueIcon).
type pendingIcon struct {
	mu      sync.Mutex
	icon    []byte
	seq     uint64
	pending bool
	running bool
}

// queueIcon hands a main-thread icon update to a worker goroutine. It keeps a
// copy of icon, because the caller may reuse its buffer once this returns, and
// only the newest update: a worker still waiting for iconLock picks up the
// latest icon when it gets there. At most one worker runs per mode.
func queueIcon(p *pendingIcon, icon []byte, seq uint64, apply func(icon []byte, seq uint64)) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.icon = append([]byte(nil), icon...)
	p.seq = seq
	p.pending = true
	if p.running {
		return
	}
	p.running = true
	go func() {
		for {
			p.mu.Lock()
			if !p.pending {
				p.running = false
				p.mu.Unlock()
				return
			}
			icon, seq := p.icon, p.seq
			p.icon, p.pending = nil, false
			p.mu.Unlock()
			apply(icon, seq)
		}
	}()
}

// destroyIcon is w32.DestroyIcon; a variable so tests can see which handles
// are destroyed.
var destroyIcon = w32.DestroyIcon

// shellNotifyIcon is w32.ShellNotifyIcon for updateIcon; a variable so tests
// can make NIM_MODIFY succeed or fail.
var shellNotifyIcon = w32.ShellNotifyIcon

// releaseIcon destroys an icon handle only when we own it and no new handle reuses it.
// Shared handles (e.g. from LoadIcon/LoadIconWithResourceID) must not be passed to DestroyIcon per https://learn.microsoft.com/windows/win32/api/winuser/nf-winuser-destroyicon.
func (s *windowsSystemTray) releaseIcon(handle w32.HICON, owned bool, keep ...w32.HICON) {
	if !owned || handle == 0 {
		return
	}
	for _, k := range keep {
		if handle == k {
			return
		}
	}
	destroyIcon(handle)
}

func (s *windowsSystemTray) openMenu() {
	if s.menu == nil {
		return
	}
	// Get the system tray bounds
	trayBounds, err := s.bounds()
	if err != nil || trayBounds == nil {
		// Shell_NotifyIconGetRect can fail while the icon lives in the
		// overflow flyout; fall back to the cursor instead of dropping
		// the menu silently.
		if x, y, ok := w32.GetCursorPos(); ok {
			s.menu.ShowAt(x, y)
		}
		return
	}

	// Show the menu at the tray bounds
	s.menu.ShowAt(trayBounds.X, trayBounds.Y)
}

func (s *windowsSystemTray) positionWindow(window Window, offset int) error {
	// Get the current screen trayBounds
	currentScreen, err := s.getScreen()
	if err != nil {
		return err
	}

	screenBounds := currentScreen.WorkArea
	windowBounds := window.Bounds()

	newX := screenBounds.Width - windowBounds.Width - offset
	newY := screenBounds.Height - windowBounds.Height - offset

	// systray icons in windows can either be in the taskbar
	// or in a flyout menu.
	var iconIsInTrayBounds bool
	iconIsInTrayBounds, err = s.iconIsInTrayBounds()
	if err != nil {
		return err
	}

	var trayBounds *Rect
	var centerAlignX, centerAlignY int

	// we only need the traybounds if the icon is in the tray
	if iconIsInTrayBounds {
		trayBounds, err = s.bounds()
		if err != nil {
			return err
		}
		if trayBounds == nil {
			return errors.New("failed to get system tray bounds")
		}
		*trayBounds = PhysicalToDipRect(*trayBounds)
		centerAlignX = trayBounds.X + (trayBounds.Width / 2) - (windowBounds.Width / 2)
		centerAlignY = trayBounds.Y + (trayBounds.Height / 2) - (windowBounds.Height / 2)
	}

	taskbarBounds := w32.GetTaskbarPosition()
	if taskbarBounds == nil {
		return errors.New("failed to get taskbar position")
	}

	// Set the window position based on the icon location
	// if the icon is in the taskbar (traybounds) then we need
	// to adjust the position so the window is centered on the icon
	switch taskbarBounds.UEdge {
	case w32.ABE_LEFT:
		if iconIsInTrayBounds && centerAlignY <= newY {
			newY = centerAlignY
		}
		newX = screenBounds.X + offset
	case w32.ABE_TOP:
		if iconIsInTrayBounds && centerAlignX <= newX {
			newX = centerAlignX
		}
		newY = screenBounds.Y + offset
	case w32.ABE_RIGHT:
		if iconIsInTrayBounds && centerAlignY <= newY {
			newY = centerAlignY
		}
	case w32.ABE_BOTTOM:
		if iconIsInTrayBounds && centerAlignX <= newX {
			newX = centerAlignX
		}
	}
	newPos := currentScreen.relativeToAbsoluteDipPoint(Point{X: newX, Y: newY})
	windowBounds.X = newPos.X
	windowBounds.Y = newPos.Y
	window.SetBounds(windowBounds)
	return nil
}

func (s *windowsSystemTray) bounds() (*Rect, error) {
	if s.hwnd == 0 {
		return nil, errors.New("system tray window handle not initialized")
	}

	bounds, err := w32.GetSystrayBounds(s.hwnd, s.uid)
	if err != nil {
		return nil, err
	}
	if bounds == nil {
		return nil, errors.New("GetSystrayBounds returned nil")
	}

	monitor := w32.MonitorFromWindow(s.hwnd, w32.MONITOR_DEFAULTTONEAREST)
	if monitor == 0 {
		return nil, errors.New("failed to get monitor")
	}

	return &Rect{
		X:      int(bounds.Left),
		Y:      int(bounds.Top),
		Width:  int(bounds.Right - bounds.Left),
		Height: int(bounds.Bottom - bounds.Top),
	}, nil
}

func (s *windowsSystemTray) iconIsInTrayBounds() (bool, error) {
	if s.hwnd == 0 {
		return false, errors.New("system tray window handle not initialized")
	}

	bounds, err := w32.GetSystrayBounds(s.hwnd, s.uid)
	if err != nil {
		return false, err
	}
	if bounds == nil {
		return false, errors.New("GetSystrayBounds returned nil")
	}

	taskbarRect := w32.GetTaskbarPosition()
	if taskbarRect == nil {
		return false, errors.New("failed to get taskbar position")
	}

	inTasksBar := w32.RectInRect(bounds, &taskbarRect.Rc)
	if inTasksBar {
		return true, nil
	}

	return false, nil
}

func (s *windowsSystemTray) getScreen() (*Screen, error) {
	if s.hwnd == 0 {
		return nil, errors.New("system tray window handle not initialized")
	}
	// Get the screen for this systray
	return getScreenForWindowHwnd(s.hwnd)
}

func (s *windowsSystemTray) setMenu(menu *Menu) {
	s.updateMenu(menu)
}

func (s *windowsSystemTray) run() {
	// Safe to wait for on the main thread: until hwnd is set below, an icon
	// update holds iconLock only briefly and never calls Shell_NotifyIcon.
	s.iconLock.Lock()
	if s.destroyed.Load() {
		// Destroy ran between SystemTray.Run setting the implementation and
		// this call reaching the main thread: create nothing.
		s.iconLock.Unlock()
		return
	}
	s.hwnd = w32.CreateWindowEx(
		0,
		w32.MustStringToUTF16Ptr(globalApplication.options.Windows.WndClass),
		nil,
		0,
		0,
		0,
		0,
		0,
		w32.HWND_MESSAGE,
		0,
		0,
		nil)
	if s.hwnd == 0 {
		s.iconLock.Unlock()
		globalApplication.fatal("failed to create tray window: %s", syscall.GetLastError())
		return
	}

	s.uid = uint32(s.parent.id)

	// Resolve the base icons once so we can reuse them for light/dark modes
	defaultIcon := w32.LoadIconWithResourceID(w32.GetModuleHandle(""), w32.RT_ICON)

	// Priority: custom icon > default app icon > built-in icon. A SetIcon that
	// ran between impl being set and this lock already holds the newest icon
	// (it no longer waits for the main thread), so keep it. A slot that only
	// holds the handle the other setter copied into it (not owned) is not a
	// configured icon: the icon configured before Run still wins there.
	if (s.lightModeIcon == 0 || !s.lightModeIconOwned) && s.parent.icon != nil {
		icon, err := w32.CreateSmallHIconFromImage(s.parent.icon)
		if err == nil {
			s.lightModeIcon = icon
			s.lightModeIconOwned = true
		} else {
			globalApplication.warning("failed to create systray icon: %v", err)
		}
	}

	if s.lightModeIcon == 0 && defaultIcon != 0 {
		s.lightModeIcon = defaultIcon
		s.lightModeIconOwned = false
	}

	if s.lightModeIcon == 0 {
		icon, err := w32.CreateSmallHIconFromImage(icons.SystrayLight)
		if err != nil {
			globalApplication.warning("failed to create systray icon: %v", err)
			s.lightModeIcon = 0
			s.lightModeIconOwned = false
		} else {
			s.lightModeIcon = icon
			s.lightModeIconOwned = true
		}
	}

	if (s.darkModeIcon == 0 || !s.darkModeIconOwned) && s.parent.darkModeIcon != nil {
		icon, err := w32.CreateSmallHIconFromImage(s.parent.darkModeIcon)
		if err == nil {
			s.darkModeIcon = icon
			s.darkModeIconOwned = true
		} else {
			globalApplication.warning("failed to create systray dark mode icon: %v", err)
		}
	}

	if s.darkModeIcon == 0 && s.parent.icon != nil && s.lightModeIcon != 0 {
		s.darkModeIcon = s.lightModeIcon
		s.darkModeIconOwned = false
	}

	if s.darkModeIcon == 0 && defaultIcon != 0 {
		s.darkModeIcon = defaultIcon
		s.darkModeIconOwned = false
	}

	if s.darkModeIcon == 0 {
		icon, err := w32.CreateSmallHIconFromImage(icons.SystrayDark)
		if err != nil {
			globalApplication.warning("failed to create systray dark mode icon: %v", err)
			s.darkModeIcon = 0
			s.darkModeIconOwned = false
		} else {
			s.darkModeIcon = icon
			s.darkModeIconOwned = true
		}
	}

	if _, err := s.show(); err != nil {
		// Initial systray add can fail when the shell is not available. This is handled downstream via TaskbarCreated message.
		globalApplication.warning("initial systray add failed: %v", err)
	}
	s.iconLock.Unlock()

	if s.parent.menu != nil {
		s.updateMenu(s.parent.menu)
	}

	// Set Default Callbacks
	if s.parent.clickHandler == nil {
		s.parent.clickHandler = func() {
			globalApplication.debug("Left Button Clicked")
		}
	}

	if s.parent.rightClickHandler == nil {
		s.parent.rightClickHandler = func() {
			if s.menu != nil {
				s.openMenu()
			}
		}
	}

	// Listen for dark mode changes
	// Application event listeners run on their own goroutine, so lock like SetIcon.
	s.cancelTheme = globalApplication.Event.OnApplicationEvent(events.Windows.SystemThemeChanged, func(event *ApplicationEvent) {
		s.iconLock.Lock()
		defer s.iconLock.Unlock()
		s.updateIcon()
	})

	// Register the system tray
	getNativeApplication().registerSystemTray(s)
}

// updateIcon must be called with iconLock held.
func (s *windowsSystemTray) updateIcon() {
	if s.hwnd == 0 {
		// Not running yet, or destroyed. NIM_MODIFY would fail and roll back
		// anyway; skipping it keeps iconLock clear of the shell until run.
		return
	}
	var newIcon w32.HICON
	if w32.IsSystemCurrentlyDarkMode() {
		newIcon = s.darkModeIcon
	} else {
		newIcon = s.lightModeIcon
	}
	if s.currentIcon == newIcon {
		return
	}

	// Store the old icon to destroy it after updating
	oldIcon := s.currentIcon
	oldIconOwned := s.currentIconOwned

	s.currentIcon = newIcon
	nid := s.newNotifyIconData()
	// Under NOTIFYICON_VERSION_4 the shell stops showing the standard tooltip
	// after an icon update that leaves out NIF_SHOWTIP.
	nid.UFlags = w32.NIF_ICON | w32.NIF_SHOWTIP
	if s.currentIcon != 0 {
		nid.HIcon = s.currentIcon
	}

	if !shellNotifyIcon(w32.NIM_MODIFY, &nid) {
		// The icon isn't currently registered with the shell. This happens
		// transiently when Explorer / the taskbar restarts and our icon is
		// dropped before the TaskbarCreated handler (reshowSystrays) re-adds it.
		// Previously this called panic(syscall.GetLastError()); when the thread's
		// last-error is 0 that is panic(nil), which on Go 1.21+ surfaces as
		// "panic called with nil argument" and crashes the host app.
		//
		// Match the other NIM_MODIFY callers (Show/Hide/updateTooltip): log and
		// return. Roll back currentIcon so the next updateIcon retries once the
		// icon is registered again; keep the old handle (do not release it).
		globalApplication.warning("ShellNotifyIcon NIM_MODIFY failed in updateIcon (icon not registered): %v", syscall.GetLastError())
		s.currentIcon = oldIcon
		return
	}

	// Track ownership of the current icon so we know if we can destroy it later
	currentOwned := false
	if newIcon != 0 {
		if newIcon == s.lightModeIcon && s.lightModeIconOwned {
			currentOwned = true
		} else if newIcon == s.darkModeIcon && s.darkModeIconOwned {
			currentOwned = true
		}
	}
	s.currentIconOwned = currentOwned

	// Destroy the old icon handle if it exists, we owned it, and nothing else references it
	s.releaseIcon(oldIcon, oldIconOwned, s.lightModeIcon, s.darkModeIcon)
}

func (s *windowsSystemTray) newNotifyIconData() w32.NOTIFYICONDATA {
	nid := w32.NOTIFYICONDATA{
		UID:  s.uid,
		HWnd: s.hwnd,
	}
	nid.CbSize = uint32(unsafe.Sizeof(nid))
	return nid
}

// setIcon updates the light mode icon. On the main thread (a tray click
// handler, for example) it hands the update to a goroutine, so the main
// thread never waits for iconLock or for Shell_NotifyIcon.
func (s *windowsSystemTray) setIcon(icon []byte) {
	seq := s.lightSeq.Add(1)
	if onMainThread() {
		queueIcon(&s.lightPending, icon, seq, s.applyIcon)
		return
	}
	s.applyIcon(icon, seq)
}

func (s *windowsSystemTray) applyIcon(icon []byte, seq uint64) {
	newIcon, err := w32.CreateSmallHIconFromImage(icon)
	if err != nil {
		globalApplication.error("failed to create systray light mode icon: %v", err)
		return
	}

	s.iconLock.Lock()
	defer s.iconLock.Unlock()
	if seq < s.lightApplied || s.destroyed.Load() {
		destroyIcon(newIcon) // a newer SetIcon got here first, or the tray is gone
		return
	}
	s.lightApplied = seq

	oldLight := s.lightModeIcon
	oldLightOwned := s.lightModeIconOwned
	oldDark := s.darkModeIcon
	oldDarkOwned := s.darkModeIconOwned

	s.lightModeIcon = newIcon
	s.lightModeIconOwned = true

	// Keep dark mode in sync when both modes shared the same handle (or dark was unset).
	if s.darkModeIcon == 0 || s.darkModeIcon == oldLight {
		s.darkModeIcon = newIcon
		s.darkModeIconOwned = false
	}

	// Only free previous handles we own that are no longer referenced.
	// The handle the shell is showing (currentIcon) is kept here: updateIcon
	// releases it once NIM_MODIFY has moved the shell off it, or keeps
	// showing it if that call fails.
	s.releaseIcon(oldLight, oldLightOwned, s.lightModeIcon, s.darkModeIcon, s.currentIcon)
	if oldDark != s.darkModeIcon {
		s.releaseIcon(oldDark, oldDarkOwned, s.lightModeIcon, s.darkModeIcon, s.currentIcon)
	}

	s.updateIcon()
}

// setDarkModeIcon updates the dark mode icon, handing off from the main
// thread like setIcon.
func (s *windowsSystemTray) setDarkModeIcon(icon []byte) {
	seq := s.darkSeq.Add(1)
	if onMainThread() {
		queueIcon(&s.darkPending, icon, seq, s.applyDarkModeIcon)
		return
	}
	s.applyDarkModeIcon(icon, seq)
}

func (s *windowsSystemTray) applyDarkModeIcon(icon []byte, seq uint64) {
	newIcon, err := w32.CreateSmallHIconFromImage(icon)
	if err != nil {
		globalApplication.error("failed to create systray dark mode icon: %v", err)
		return
	}

	s.iconLock.Lock()
	defer s.iconLock.Unlock()
	if seq < s.darkApplied || s.destroyed.Load() {
		destroyIcon(newIcon) // a newer SetDarkModeIcon got here first, or the tray is gone
		return
	}
	s.darkApplied = seq

	oldDark := s.darkModeIcon
	oldDarkOwned := s.darkModeIconOwned
	oldLight := s.lightModeIcon
	oldLightOwned := s.lightModeIconOwned

	s.darkModeIcon = newIcon
	s.darkModeIconOwned = true

	lightReplaced := false

	// Keep light mode in sync when both modes shared the same handle (or light was unset).
	if s.lightModeIcon == 0 || s.lightModeIcon == oldDark {
		s.lightModeIcon = newIcon
		s.lightModeIconOwned = false
		lightReplaced = true
	}

	// Only free the previous handle if nothing else keeps a reference to it.
	// The handle the shell is showing (currentIcon) is kept here: updateIcon
	// releases it once NIM_MODIFY has moved the shell off it, or keeps
	// showing it if that call fails.
	s.releaseIcon(oldDark, oldDarkOwned, s.lightModeIcon, s.darkModeIcon, s.currentIcon)
	if lightReplaced {
		s.releaseIcon(oldLight, oldLightOwned, s.lightModeIcon, s.darkModeIcon, s.currentIcon)
	}

	s.updateIcon()
}

// iconSettersRunOnAnyThread marks setIcon and setDarkModeIcon as safe off the
// main thread: they lock iconLock themselves.
func (s *windowsSystemTray) iconSettersRunOnAnyThread() {}

// onMainThread reports whether the caller is the main (message loop) thread.
// False before the main loop exists, when there is no message loop to block.
func onMainThread() bool {
	if globalApplication == nil {
		return false
	}
	app, ok := globalApplication.impl.(*windowsApp)
	return ok && app != nil && app.mainThreadID != 0 && app.isOnMainThread()
}

func newSystemTrayImpl(parent *SystemTray) systemTrayImpl {
	return &windowsSystemTray{
		parent: parent,
	}
}

func (s *windowsSystemTray) wndProc(msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmUserSystray:
		msg := lParam & 0xffff
		switch msg {
		case w32.WM_LBUTTONUP:
			if s.parent.clickHandler != nil {
				s.parent.clickHandler()
			}
		case w32.WM_RBUTTONUP, w32.WM_CONTEXTMENU:
			// NOTIFYICON_VERSION_4 delivers a right-click as WM_CONTEXTMENU,
			// not WM_RBUTTONUP (see NOTIFYICONDATAW docs); without this case
			// the tray menu never opens on Windows.
			if s.parent.rightClickHandler != nil {
				s.parent.rightClickHandler()
			}
		case w32.WM_LBUTTONDBLCLK:
			if s.parent.doubleClickHandler != nil {
				s.parent.doubleClickHandler()
			}
		case w32.WM_RBUTTONDBLCLK:
			if s.parent.rightDoubleClickHandler != nil {
				s.parent.rightDoubleClickHandler()
			}
		case w32.NIN_POPUPOPEN:
			if s.parent.mouseEnterHandler != nil {
				s.parent.mouseEnterHandler()
			}
		case w32.NIN_POPUPCLOSE:
			if s.parent.mouseLeaveHandler != nil {
				s.parent.mouseLeaveHandler()
			}
		}
		// println(w32.WMMessageToString(msg))

	// Menu processing
	case w32.WM_COMMAND:
		cmdMsgID := int(wParam & 0xffff)
		if s.menu != nil {
			s.menu.ProcessCommand(cmdMsgID)
		}
	default:
		// msg := int(wParam & 0xffff)
		// println(w32.WMMessageToString(uintptr(msg)))
	}

	return w32.DefWindowProc(s.hwnd, msg, wParam, lParam)
}

func (s *windowsSystemTray) updateMenu(menu *Menu) {
	if s.menu != nil && menu != nil {
		// Rebuild in place rather than destroying the popup: it may be open.
		s.menu.menuData = menu
		s.menu.requestUpdate()
		return
	}
	if s.menu != nil {
		s.menu.Destroy()
	}
	s.menu = NewPopupMenu(s.hwnd, menu)
	s.menu.showAboveCursor = true
	s.menu.onMenuOpen = s.parent.onMenuOpen
	s.menu.onMenuClose = s.parent.onMenuClose
}

// refreshSystemTrayMenus rebuilds every tray popup built from menu. The tray
// popup is a separate Win32Menu from the one Menu.Update rebuilds, so without
// this a tray never shows changes made with Menu.Update (#4719).
func refreshSystemTrayMenus(menu *Menu) {
	if globalApplication == nil {
		return
	}
	app, ok := globalApplication.impl.(*windowsApp)
	if !ok || app == nil {
		return
	}
	InvokeSync(func() {
		app.systrayMapLock.RLock()
		var popups []*Win32Menu
		for _, tray := range app.systrayMap {
			if tray.menu != nil && tray.menu.menuData == menu {
				popups = append(popups, tray.menu)
			}
		}
		app.systrayMapLock.RUnlock()
		for _, popup := range popups {
			popup.requestUpdate()
		}
	})
}

// setTooltip and setLabel both show SystemTray.tooltipOrLabel rather than their
// argument: an explicit tooltip wins, and clearing it falls back to the label. The
// value is read when the dispatched call runs, so rapid SetLabel/SetTooltip calls
// cannot leave an older value on the icon.
func (s *windowsSystemTray) setTooltip(string) { s.updateTooltip() }

func (s *windowsSystemTray) setLabel(string) { s.updateTooltip() }

func (s *windowsSystemTray) updateTooltip() {
	// Create a new NOTIFYICONDATA structure
	nid := s.newNotifyIconData()
	nid.UFlags = w32.NIF_TIP | w32.NIF_SHOWTIP

	// Ensure the tooltip length is within the limit (128 characters including null terminate characters for szTip for Windows 2000 and later)
	// https://learn.microsoft.com/en-us/windows/win32/api/shellapi/ns-shellapi-notifyicondataw
	tooltipUTF16, err := w32.StringToUTF16(truncateUTF16(s.parent.tooltipOrLabel(), 127))
	if err != nil {
		return
	}

	copy(nid.SzTip[:], tooltipUTF16)

	// Modify the tray icon with the new tooltip
	if !w32.ShellNotifyIcon(w32.NIM_MODIFY, &nid) {
		return
	}
}

// ---- Unsupported ----
func (s *windowsSystemTray) setTemplateIcon(_ []byte) {
	// Unsupported - do nothing
}

func (s *windowsSystemTray) setIconPosition(position IconPosition) {
	// Unsupported - do nothing
}

func (s *windowsSystemTray) destroy() {
	// SystemTray.Destroy calls this on every call. A deferred cleanup keeps
	// hwnd at the destroyed window's handle, so only the first call may act.
	if s.destroyed.Swap(true) {
		return
	}
	if s.cancelTheme != nil {
		s.cancelTheme()
		s.cancelTheme = nil
	}
	// Remove and delete the system tray
	getNativeApplication().unregisterSystemTray(s)
	if s.menu != nil {
		s.menu.Destroy()
	}

	// destroy the notification icon
	nid := s.newNotifyIconData()
	if !w32.ShellNotifyIcon(w32.NIM_DELETE, &nid) {
		// Pass the error as an arg rather than calling .Error() on it: when the
		// thread's last-error is 0, syscall.GetLastError() returns a nil error,
		// and nil.Error() would nil-deref panic (mirrors the updateIcon fix).
		globalApplication.debug("ShellNotifyIcon NIM_DELETE failed", "error", syscall.GetLastError())
	}

	hwnd := s.hwnd
	if s.iconLock.TryLock() {
		s.releaseIcons()
		s.hwnd = 0
		s.iconLock.Unlock()
	} else {
		// An icon update or a TaskbarCreated re-add holds iconLock, maybe stuck in
		// Shell_NotifyIcon. Waiting here would freeze the main thread and hang
		// Quit, so finish once it returns: delete the icon again in case a re-add
		// in flight put it back after the delete above, then free the handles.
		// hwnd keeps its value because only the main thread may write it; later
		// calls on this tray fail harmlessly.
		go func() {
			s.iconLock.Lock()
			defer s.iconLock.Unlock()
			w32.ShellNotifyIcon(w32.NIM_DELETE, &nid)
			s.releaseIcons()
		}()
	}

	w32.DestroyWindow(hwnd)
}

// releaseIcons destroys the icon handles the tray owns, each exactly once.
// Call with iconLock held.
//
// A handle can sit in several slots with only one of them owning it (for
// example SetDarkModeIcon with no light icon leaves the light slot an
// unowned copy of the dark handle), so ownership is decided per handle:
// it is destroyed when any slot holding it owns it.
func (s *windowsSystemTray) releaseIcons() {
	slots := [...]struct {
		handle w32.HICON
		owned  bool
	}{
		{s.lightModeIcon, s.lightModeIconOwned},
		{s.darkModeIcon, s.darkModeIconOwned},
		{s.currentIcon, s.currentIconOwned},
	}
	for i, slot := range slots {
		if slot.handle == 0 {
			continue
		}
		owned, seen := slot.owned, false
		for j, other := range slots {
			if other.handle != slot.handle {
				continue
			}
			if j < i {
				seen = true // handled with the earlier slot
			}
			owned = owned || other.owned
		}
		if !seen && owned {
			destroyIcon(slot.handle)
		}
	}

	s.lightModeIcon = 0
	s.lightModeIconOwned = false
	s.darkModeIcon = 0
	s.darkModeIconOwned = false
	s.currentIcon = 0
	s.currentIconOwned = false
}

func (s *windowsSystemTray) Show() {
	if s.hwnd == 0 {
		return
	}

	nid := s.newNotifyIconData()
	nid.UFlags = w32.NIF_STATE
	nid.DwStateMask = w32.NIS_HIDDEN
	nid.DwState = 0
	if !w32.ShellNotifyIcon(w32.NIM_MODIFY, &nid) {
		globalApplication.debug("ShellNotifyIcon NIM_MODIFY show failed", "error", syscall.GetLastError())
	}
}

func (s *windowsSystemTray) Hide() {
	if s.hwnd == 0 {
		return
	}

	nid := s.newNotifyIconData()
	nid.UFlags = w32.NIF_STATE
	nid.DwStateMask = w32.NIS_HIDDEN
	nid.DwState = w32.NIS_HIDDEN
	if !w32.ShellNotifyIcon(w32.NIM_MODIFY, &nid) {
		globalApplication.debug("ShellNotifyIcon NIM_MODIFY hide failed", "error", syscall.GetLastError())
	}
}

// reshow adds the icon again after Explorer restarts (TaskbarCreated). It runs
// on the main thread, so it does not wait for iconLock: when an icon update
// holds it, maybe stuck in Shell_NotifyIcon on the old taskbar, the icon is
// added from a goroutine once that update returns.
func (s *windowsSystemTray) reshow() {
	add := func() {
		if s.hwnd == 0 || s.destroyed.Load() {
			return // destroyed in the meantime
		}
		if _, err := s.show(); err != nil {
			globalApplication.warning("failed to re-add system tray icon: %v", err)
		}
	}
	if s.iconLock.TryLock() {
		defer s.iconLock.Unlock()
		add()
		return
	}
	go func() {
		s.iconLock.Lock()
		defer s.iconLock.Unlock()
		add()
	}()
}

// show adds the icon to the notification area. Call with iconLock held.
func (s *windowsSystemTray) show() (w32.NOTIFYICONDATA, error) {
	nid := s.newNotifyIconData()
	nid.UFlags = w32.NIF_ICON | w32.NIF_MESSAGE
	nid.HIcon = s.currentIcon
	nid.UCallbackMessage = wmUserSystray

	if !w32.ShellNotifyIcon(w32.NIM_ADD, &nid) {
		err := syscall.GetLastError()
		return nid, fmt.Errorf("ShellNotifyIcon NIM_ADD failed: %w", err)
	}

	nid.UVersion = w32.NOTIFYICON_VERSION_4
	if !w32.ShellNotifyIcon(w32.NIM_SETVERSION, &nid) {
		err := syscall.GetLastError()
		return nid, fmt.Errorf("ShellNotifyIcon NIM_SETVERSION failed: %w", err)
	}

	s.updateIcon()

	// A label set before Run has to reach the tooltip too, see updateTooltip.
	if s.parent.tooltipOrLabel() != "" {
		s.updateTooltip()
	}

	return nid, nil
}

func truncateUTF16(s string, maxUnits int) string {
	var units int
	for i, r := range s {
		var u int

		// check if rune will take 2 UTF-16 units
		if r > 0xFFFF {
			u = 2
		} else {
			u = 1
		}

		if units+u > maxUnits {
			return s[:i]
		}
		units += u
	}

	return s
}
