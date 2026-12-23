package fluidui

import (
	"slices"
)

func (v *pathBarView) pointer(p PointerEvent) bool {
	if p.Phase != PointerPress {
		return p.Phase == PointerRelease || p.Phase == PointerCancel
	}
	if v.model.OnSelect == nil || !v.paintedCurrent() || v.bounds.W != p.Bounds.W || v.bounds.H != p.Bounds.H ||
		p.X < 0 || p.Y < 0 || p.X >= p.Bounds.W || p.Y >= p.Bounds.H {
		return true
	}
	for i, box := range v.boxes {
		if box.X+box.W <= 0 || box.X >= p.Bounds.W {
			continue
		}
		if p.X < box.X+box.W+7 {
			v.activate(v.items[i].ID)
			return true
		}
	}
	return true
}

func (v *pathBarView) key(key Key, mods Modifiers) bool {
	if mods.Control || mods.Meta || mods.Alt {
		return false
	}
	if v.model.OnSelect == nil || len(v.model.Items) == 0 {
		return key == KeyEnter || key == KeySpace
	}
	index := slices.IndexFunc(v.model.Items, func(c PathStep) bool { return c.ID == v.cursorID() })
	switch key {
	case KeyLeft:
		index = max(0, index-1)
	case KeyRight:
		index = min(len(v.model.Items)-1, index+1)
	case KeyHome:
		index = 0
	case KeyEnd:
		index = len(v.model.Items) - 1
	case KeyEnter, KeySpace:
		v.activate(v.model.Items[index].ID)
		return true
	default:
		return false
	}
	v.cursor = v.model.Items[index].ID
	return true
}

func (v *pathBarView) activate(id string) bool {
	if v.app == nil || v.root == nil {
		return false
	}
	return v.app.InvokeAccessibilityChild(v.root.ID, breadcrumbKey(id), func() bool {
		if !v.ownsStep(id) {
			return false
		}
		v.cursor = id
		v.model.OnSelect(id)
		return true
	})
}

func (v *pathBarView) ownsStep(id string) bool {
	current, _ := v.app.Lookup(v.root.ID)
	return current == v.root && v.model.OnSelect != nil && slices.ContainsFunc(v.model.Items, func(c PathStep) bool { return c.ID == id })
}

func breadcrumbKey(id string) string { return "step:" + id }

func (v *pathBarView) AccessibilityChildren() []AccessibilityChild {
	parts := make([]AccessibilityChild, 0, len(v.model.Items))
	for i, c := range v.model.Items {
		n := AccessibilityNode{Role: AccessibilityLink, Name: c.Text, PositionInSet: i + 1, SetSize: len(v.model.Items),
			Selected: AccessibilityFalse, Focused: v.focused() && v.cursorID() == c.ID}
		if c.ID == v.model.Active {
			n.Selected = AccessibilityTrue
		}
		if v.app != nil && v.root != nil && v.paintedCurrent() && i < len(v.boxes) {
			n.Bounds, _ = v.app.PartBounds(v.root.ID, v.boxes[i])
		}
		if v.model.OnSelect != nil {
			n.Actions = AccessibilityFocus | AccessibilityActivate
		}
		parts = append(parts, AccessibilityChild{Key: breadcrumbKey(c.ID), Node: n})
	}
	return parts
}

func (v *pathBarView) PerformAccessibilityChildRequest(key string, request AccessibilityRequest) bool {
	if v.app == nil || v.root == nil || v.model.OnSelect == nil {
		return false
	}
	for _, c := range v.model.Items {
		if breadcrumbKey(c.ID) != key {
			continue
		}
		switch request.Action {
		case AccessibilityFocus:
			if !v.app.FocusWidget(v.root.ID) {
				return false
			}
			if !v.ownsStep(c.ID) || !v.app.FocusWidget(v.root.ID) || !v.ownsStep(c.ID) {
				return false
			}
			v.cursor = c.ID
			return true
		case AccessibilityActivate:
			return v.activate(c.ID)
		}
		return false
	}
	return false
}
