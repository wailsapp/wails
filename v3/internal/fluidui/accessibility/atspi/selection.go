package atspi

import (
	"github.com/godbus/dbus/v5"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const selectionInterface = "org.a11y.atspi.Selection"

type selectionObject struct {
	a    *Adapter
	path dbus.ObjectPath
}

func selectionContainer(role fluidui.AccessibilityRole) bool {
	switch role {
	case fluidui.AccessibilityList, fluidui.AccessibilityListBox, fluidui.AccessibilityTree, fluidui.AccessibilityTable, fluidui.AccessibilityGrid, fluidui.AccessibilityTabList, fluidui.AccessibilityRadioGroup:
		return true
	}
	return false
}

// Caller holds the snapshot lock.
func (a *Adapter) selectedChildren(e entry) []dbus.ObjectPath {
	var paths []dbus.ObjectPath
	var visit func(entry)
	visit = func(parent entry) {
		for _, path := range parent.children {
			child := a.entries[path]
			if child.node.Selected == fluidui.AccessibilityTrue {
				paths = append(paths, path)
			} else if child.node.Selected == "" {
				visit(child)
			}
		}
	}
	visit(e)
	return paths
}

func (o *selectionObject) GetSelectedChild(index int32) (reference, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return nullReference, err
	}
	paths := o.a.selectedChildren(e)
	if index < 0 || int(index) >= len(paths) {
		return nullReference, nil
	}
	return o.a.ref(paths[index]), nil
}
func (o *selectionObject) SelectChild(index int32) (bool, *dbus.Error) {
	child, err := (&accessible{o.a, o.path}).GetChildAtIndex(index)
	if err != nil {
		return false, err
	}
	return o.a.enqueueRequest(child.Path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySelect})
}
func (o *selectionObject) IsChildSelected(index int32) (bool, *dbus.Error) {
	o.a.mu.RLock()
	defer o.a.mu.RUnlock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		return false, err
	}
	if index < 0 || int(index) >= len(e.children) {
		return false, invalidArgument()
	}
	return o.a.entries[e.children[index]].node.Selected == fluidui.AccessibilityTrue, nil
}
func (o *selectionObject) SelectAll() (bool, *dbus.Error) {
	o.a.mu.RLock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		o.a.mu.RUnlock()
		return false, err
	}
	if !e.node.MultiSelectable {
		o.a.mu.RUnlock()
		return false, nil
	}
	paths := append([]dbus.ObjectPath(nil), e.children...)
	o.a.mu.RUnlock()
	accepted := true
	for _, path := range paths {
		ok, err := o.a.enqueueRequest(path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilitySelect})
		if err != nil {
			return false, err
		}
		accepted = accepted && ok
	}
	return accepted, nil
}
func (o *selectionObject) ClearSelection() (bool, *dbus.Error) {
	o.a.mu.RLock()
	e, err := o.a.lookup(o.path)
	if err != nil {
		o.a.mu.RUnlock()
		return false, err
	}
	paths := o.a.selectedChildren(e)
	o.a.mu.RUnlock()
	accepted := true
	for _, path := range paths {
		ok, err := o.a.enqueueRequest(path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityDeselect})
		if err != nil {
			return false, err
		}
		accepted = accepted && ok
	}
	return accepted, nil
}
func (o *selectionObject) DeselectChild(index int32) (bool, *dbus.Error) {
	child, err := (&accessible{o.a, o.path}).GetChildAtIndex(index)
	if err != nil {
		return false, err
	}
	return o.a.enqueueRequest(child.Path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityDeselect})
}
func (o *selectionObject) DeselectSelectedChild(index int32) (bool, *dbus.Error) {
	child, err := o.GetSelectedChild(index)
	if err != nil {
		return false, err
	}
	return o.a.enqueueRequest(child.Path, fluidui.AccessibilityRequest{Action: fluidui.AccessibilityDeselect})
}
