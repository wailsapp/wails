package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

type elementNotice struct {
	id   fluidui.AccessibilityID
	name string
}

// Collect semantic changes before delivering any native notification. The map
// retains unchanged objects too; its value coalesces changed descendants.
type publicationChanges struct {
	branches                                             map[fluidui.AccessibilityID]bool
	notices                                              []elementNotice
	layout                                               []fluidui.AccessibilityID
	selectedRows                                         map[fluidui.AccessibilityID]bool
	focused                                              fluidui.AccessibilityID
	modalClosed, modalPresent, modalOpened, focusChanged bool
}

func (c *publicationChanges) add(before, after fluidui.AccessibilityNode, orderChanged bool) {
	changed := orderChanged
	for _, name := range notificationNames(before, after) {
		if name == "AXLayoutChanged" {
			changed = true
		} else {
			c.notices = append(c.notices, elementNotice{after.ID, name})
		}
	}
	c.modalOpened = c.modalOpened || after.Modal && !before.Modal
	c.modalClosed = c.modalClosed || before.Modal && !after.Modal
	c.modalPresent = c.modalPresent || after.Modal
	c.focusChanged = c.focusChanged || after.Focused && !before.Focused
	if c.focused == 0 && after.Focused && !after.Disabled && after.Actions&fluidui.AccessibilityFocus != 0 {
		c.focused = after.ID
	}
	c.selection(before, after)
	parentChanged := c.branches[after.Parent]
	c.branches[after.ID] = parentChanged || changed
	if changed && !parentChanged {
		c.layout = append(c.layout, after.ID)
	}
}

func (c *publicationChanges) remove(before fluidui.AccessibilityNode) {
	c.modalClosed = c.modalClosed || before.Modal
	c.selection(before, fluidui.AccessibilityNode{})
}

func (c *publicationChanges) selection(before, after fluidui.AccessibilityNode) {
	for _, parent := range rowSelectionParents(before, after) {
		if parent != 0 {
			if c.selectedRows == nil {
				c.selectedRows = make(map[fluidui.AccessibilityID]bool)
			}
			c.selectedRows[parent] = true
		}
	}
}

// Zero identifies the surviving host. A layout notice can move VoiceOver to its
// first item, so preserve simultaneous focus moves except for new modal context.
func (c *publicationChanges) layoutTargets(hostChanged bool) []fluidui.AccessibilityID {
	if !hostChanged && len(c.layout) == 0 {
		return nil
	}
	if c.focused != 0 && (c.modalClosed && !c.modalPresent || c.focusChanged && !c.modalOpened) {
		return []fluidui.AccessibilityID{c.focused}
	}
	if len(c.layout) == 0 {
		return []fluidui.AccessibilityID{0}
	}
	return c.layout
}
