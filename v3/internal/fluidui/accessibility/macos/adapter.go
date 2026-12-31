// Package macos publishes FluidUI semantics into an explicitly supplied NSView.
// It is opt-in; it does not discover windows or install a rendering backend.
package macos

import (
	"errors"
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"sync/atomic"
)

var ErrUnsupported = errors.New("native accessibility adapter requires macOS")
var ErrMainThread = errors.New("native accessibility publication requires the AppKit main thread")
var ErrClosed = errors.New("accessibility adapter is closed")

type request struct {
	id      fluidui.AccessibilityID
	action  fluidui.AccessibilityAction
	command *fluidui.AccessibilityRequest
	alive   *atomic.Bool
}

// Adapter owns native semantic elements, but never owns the UI or renderer.
// New, Publish, FocusedElement and Close belong on the AppKit main thread.
// DrainActions belongs on the UI update goroutine. Call Close before destroying the supplied view.
type Adapter struct {
	wake          atomic.Pointer[func()]
	native        *nativeAdapter
	pending       chan request
	closed        atomic.Bool
	keyboardFocus atomic.Uint64
	announced     fluidui.AccessibilityAnnouncementCursor
}

// New requires a live NSView address with no existing accessibility children.
// The caller must keep its host alive until Close. Invalid nonzero addresses
// cannot be validated safely; only pass a handle obtained from the native host.
func New(view uintptr) (*Adapter, error) {
	a := &Adapter{pending: make(chan request, 128)}
	n, err := newNativeAdapter(a, view)
	if err != nil {
		return nil, err
	}
	a.native = n
	return a, nil
}

// Publish publishes a detached UI snapshot in parent-before-child order.
// Invalid snapshots are rejected before the native tree is changed. Native
// objects keep their identity while the semantic ID survives. Snapshot storage
// is copied; the caller may reuse it after Publish returns.
func (a *Adapter) Publish(nodes []fluidui.AccessibilityNode) error {
	if a.closed.Load() {
		return ErrClosed
	}
	if err := validateSnapshot(nodes); err != nil {
		return err
	}
	return a.native.publish(nodes)
}

// FocusedElement returns native keyboard focus, or zero when none exists. A
// focused outline row keeps keyboard focus on its focusable tree container;
// row navigation is exposed through selection. Hosts use this method in
// accessibilityFocusedUIElement. Call on the AppKit main thread.
// The address is borrowed: do not release it or store it across Publish/Close.
// The host remains responsible for deciding whether its view has keyboard focus.
func (a *Adapter) FocusedElement() (uintptr, error) {
	if a.closed.Load() {
		return 0, ErrClosed
	}
	return a.native.focusedElement()
}

// DrainActions processes only the requests pending at entry and returns how
// many the current provider accepted. Removed/hidden/disabled widgets are
// revalidated by the provider. A native callback never invokes Go UI code.
// Call this once per update before taking the next semantic snapshot.
func (a *Adapter) DrainActions(provider fluidui.AccessibilityProvider) int {
	accepted := 0
	for remaining := len(a.pending); remaining > 0; remaining-- {
		r := <-a.pending
		command := fluidui.AccessibilityRequest{ID: r.id, Action: r.action}
		if r.command != nil {
			command = *r.command
		}
		if !a.closed.Load() && (r.alive == nil || r.alive.Load()) && provider != nil && fluidui.DispatchAccessibilityRequest(provider, command) {
			accepted++
		}
	}
	return accepted
}

// Close detaches and releases owned native objects. It is idempotent on the
// AppKit main thread. Retained stale native objects can no longer enqueue work.
func (a *Adapter) Close() error { return a.native.close() }

func (a *Adapter) enqueue(id fluidui.AccessibilityID, action fluidui.AccessibilityAction) bool {
	if a.closed.Load() {
		return false
	}
	select {
	case a.pending <- request{id: id, action: action}:
		a.wakePending()
		return true
	default:
		return false
	}
}

func validateSnapshot(nodes []fluidui.AccessibilityNode) error {
	seen := make(map[fluidui.AccessibilityID]bool, len(nodes))
	for _, n := range nodes {
		if err := n.Scroll.Validate(); err != nil {
			return err
		}
		if err := n.Text.Validate(); err != nil {
			return err
		}
		if n.ID == 0 || seen[n.ID] || (n.Parent != 0 && !seen[n.Parent]) {
			return fmt.Errorf("invalid accessibility ID or parent for %q", n.WidgetID)
		}
		if nativeRole(n) == "" {
			return fmt.Errorf("unsupported accessibility role %q", n.Role)
		}
		if err := validateGeometry(n); err != nil {
			return err
		}
		seen[n.ID] = true
	}
	return nil
}

// AXValue uses 0/1/2 for unchecked, checked and mixed checkboxes.
func checkedValue(value fluidui.AccessibilityBoolean) float64 {
	switch value {
	case fluidui.AccessibilityTrue:
		return 1
	case fluidui.AccessibilityMixed:
		return 2
	default:
		return 0
	}
}

var nativeRoles = map[fluidui.AccessibilityRole]string{
	fluidui.AccessibilityTextField:        "AXTextField",
	fluidui.AccessibilityTextArea:         "AXTextArea",
	fluidui.AccessibilityTab:              "AXRadioButton",
	fluidui.AccessibilityRadioGroup:       "AXRadioGroup",
	fluidui.AccessibilityTabList:          "AXTabGroup",
	fluidui.AccessibilityTabPanel:         "AXGroup",
	fluidui.AccessibilityDialog:           "AXGroup",
	fluidui.AccessibilityAlert:            "AXGroup",
	fluidui.AccessibilityMenu:             "AXMenu",
	fluidui.AccessibilityMenuItem:         "AXMenuItem",
	fluidui.AccessibilityMenuItemCheckbox: "AXMenuItem",
	fluidui.AccessibilityMenuItemRadio:    "AXMenuItem",
	fluidui.AccessibilityComboBox:         "AXPopUpButton",
	fluidui.AccessibilityList:             "AXList",
	fluidui.AccessibilityListItem:         "AXRow",
	fluidui.AccessibilityTree:             "AXOutline",
	fluidui.AccessibilityTreeItem:         "AXRow",
	fluidui.AccessibilityTable:            "AXTable",
	fluidui.AccessibilityRow:              "AXRow",
	fluidui.AccessibilityCell:             "AXCell",
	fluidui.AccessibilityColumnHeader:     "AXColumn",
	fluidui.AccessibilityGrid:             "AXTable",
	fluidui.AccessibilityLink:             "AXLink",
	fluidui.AccessibilityImage:            "AXImage",
	fluidui.AccessibilitySeparator:        "AXSplitter",
	fluidui.AccessibilityButton:           "AXButton",
	fluidui.AccessibilityRadio:            "AXRadioButton",
	fluidui.AccessibilityCheckbox:         "AXCheckBox",
	fluidui.AccessibilitySwitch:           "AXCheckBox",
	fluidui.AccessibilitySlider:           "AXSlider",
	fluidui.AccessibilitySpinButton:       "AXIncrementor",
	fluidui.AccessibilityProgress:         "AXProgressIndicator",
	fluidui.AccessibilityText:             "AXStaticText",
	fluidui.AccessibilityGroup:            "AXGroup",
	// AppKit has no public heading role; WebKit publishes this one, with the
	// level as the value, and VoiceOver's heading rotor uses it.
	fluidui.AccessibilityHeading:     "AXHeading",
	fluidui.AccessibilityMenuBar:     "AXMenuBar",
	fluidui.AccessibilityMenuBarItem: "AXMenuBarItem",
	// A select is a pop-up button, whose list AppKit publishes as a menu.
	fluidui.AccessibilityListBox: "AXMenu",
	fluidui.AccessibilityOption:  "AXMenuItem",
	// A live region is a group with WebKit's live-region subrole.
	fluidui.AccessibilityStatus: "AXGroup",
}

func nativeRole(n fluidui.AccessibilityNode) string {
	if n.Role == fluidui.AccessibilityButton && n.Popup == fluidui.AccessibilityMenu {
		return "AXMenuButton" // VoiceOver: "menu button", and AXExpanded while its menu is open
	}
	if n.Role == fluidui.AccessibilityButton && n.Expanded != "" {
		return "AXDisclosureTriangle"
	}
	return nativeRoles[n.Role]
}

func validateGeometry(n fluidui.AccessibilityNode) error {
	for _, b := range []fluidui.Rect{n.Bounds, n.VisibleBounds} {
		if !finiteNumbers(b.X, b.Y, b.W, b.H) || b.W < 0 || b.H < 0 {
			return fmt.Errorf("invalid accessibility bounds for %q", n.WidgetID)
		}
	}
	if r := n.Range; r != nil && (!finiteNumbers(r.Min, r.Max, r.Value) || r.Max < r.Min || r.Value < r.Min || r.Value > r.Max) {
		return fmt.Errorf("invalid accessibility range for %q", n.WidgetID)
	}
	return nil
}
func finiteNumbers(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// SetWake installs a thread-safe notification for accepted native requests.
// The callback runs outside adapter locks; it must only schedule a UI update.
// Passing nil clears it. The callback may be replaced while native readers run.
func (a *Adapter) SetWake(wake func()) {
	if wake == nil {
		a.wake.Store(nil)
	} else {
		a.wake.Store(&wake)
	}
}
func (a *Adapter) wakePending() {
	if callback := a.wake.Load(); callback != nil {
		(*callback)()
	}
}

// Embedded application dialogs are groups with the Core-AAM dialog subrole.
func nativeSubrole(node fluidui.AccessibilityNode) string {
	if node.Text != nil && node.Text.Protected {
		return "AXSecureTextField"
	}
	if node.Role == fluidui.AccessibilityDialog || node.Modal {
		return "AXApplicationDialog"
	}
	if node.Role == fluidui.AccessibilityTreeItem {
		return "AXOutlineRow"
	}
	// Live regions, as WebKit publishes role="status" and role="alert".
	switch node.Role {
	case fluidui.AccessibilityStatus:
		return "AXApplicationStatus"
	case fluidui.AccessibilityAlert:
		return "AXApplicationAlert"
	}
	return ""
}

// nativeRoleDescription names the roles AppKit cannot describe by itself,
// because their AppKit role is a plain group or one AppKit does not define.
// Empty leaves AppKit's own description.
func nativeRoleDescription(node fluidui.AccessibilityNode) string {
	switch node.Role {
	case fluidui.AccessibilityHeading:
		return "heading"
	case fluidui.AccessibilityStatus:
		return "status"
	case fluidui.AccessibilityAlert:
		return "alert"
	}
	return ""
}

// headingValue is a heading's AXValue: its level, as WebKit publishes it, or
// zero when it has none.
func headingValue(node fluidui.AccessibilityNode) int {
	if node.Role == fluidui.AccessibilityHeading {
		return node.Level
	}
	return 0
}
