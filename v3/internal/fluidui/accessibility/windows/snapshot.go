package windows

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"slices"
)

// Keep the detached nodes contiguous in reading order. A map of these
// large values allocates a separate object per row when virtual IDs change.
type snapshot struct {
	order    []fluidui.AccessibilityNode
	index    map[fluidui.AccessibilityID]int
	children map[fluidui.AccessibilityID][]fluidui.AccessibilityID
}

func emptySnapshot() *snapshot {
	return &snapshot{index: make(map[fluidui.AccessibilityID]int), children: make(map[fluidui.AccessibilityID][]fluidui.AccessibilityID)}
}

// The synthetic root and absent IDs have no node.
func (s *snapshot) node(id fluidui.AccessibilityID) fluidui.AccessibilityNode {
	if i, ok := s.index[id]; ok {
		return s.order[i]
	}
	return fluidui.AccessibilityNode{}
}

func makeSnapshot(nodes []fluidui.AccessibilityNode) (*snapshot, error) {
	return buildSnapshot(nodes, nil)
}

// Only a retired snapshot can be reused. Its validated IDs and parents also
// establish uniqueness and parent-before-child order for an unchanged tree.
func (s *snapshot) matchesTree(nodes []fluidui.AccessibilityNode) bool {
	if s == nil || len(s.order) != len(nodes) {
		return false
	}
	for i := range nodes {
		if s.order[i].ID != nodes[i].ID || s.order[i].Parent != nodes[i].Parent {
			return false
		}
	}
	return true
}

func buildSnapshot(nodes []fluidui.AccessibilityNode, s *snapshot) (*snapshot, error) {
	reuse := s.matchesTree(nodes)
	if !reuse {
		if s == nil || cap(s.order) > max(64, 2*len(nodes)) {
			s = emptySnapshot()
		}
		clear(s.children)
		clear(s.index)
		clear(s.order)
		s.order = slices.Grow(s.order[:0], len(nodes))[:len(nodes)]
	}
	for i, n := range nodes {
		if err := n.Scroll.Validate(); err != nil {
			return nil, err
		}
		if err := n.Text.Validate(); err != nil {
			return nil, err
		}
		if !reuse {
			_, duplicate := s.index[n.ID]
			_, parent := s.index[n.Parent]
			if n.ID == 0 || duplicate || n.Parent != 0 && !parent {
				return nil, fmt.Errorf("invalid accessibility ID or parent for %q", n.WidgetID)
			}
			s.children[n.Parent] = append(s.children[n.Parent], n.ID)
			s.index[n.ID] = i
		}
		if controlType(n.Role) == 0 {
			return nil, fmt.Errorf("unsupported accessibility role %q", n.Role)
		}
		for _, r := range []fluidui.Rect{n.Bounds, n.VisibleBounds} {
			if !finite(r.X, r.Y, r.W, r.H) || r.W < 0 || r.H < 0 {
				return nil, fmt.Errorf("invalid accessibility bounds for %q", n.WidgetID)
			}
		}
		for i, b := range []fluidui.AccessibilityBoolean{n.Checked, n.Pressed, n.Expanded, n.Selected} {
			mixedCheckbox := i == 0 && n.Role == fluidui.AccessibilityCheckbox && b == fluidui.AccessibilityMixed
			if b != "" && b != fluidui.AccessibilityFalse && b != fluidui.AccessibilityTrue && !mixedCheckbox {
				return nil, fmt.Errorf("invalid accessibility state for %q", n.WidgetID)
			}
		}
		if r := n.Range; r != nil {
			if !finite(r.Min, r.Max, r.Value) || r.Max < r.Min || r.Value < r.Min || r.Value > r.Max {
				return nil, fmt.Errorf("invalid accessibility range for %q", n.WidgetID)
			}
		}
		s.order[i] = n.Clone()
	}
	return s, nil
}

func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func booleanState(b fluidui.AccessibilityBoolean) int32 {
	if b == fluidui.AccessibilityTrue {
		return 1
	}
	return 0
}

func toggleState(n fluidui.AccessibilityNode) int32 {
	if n.Pressed != "" {
		return booleanState(n.Pressed)
	}
	if n.Checked == fluidui.AccessibilityMixed {
		return 2 // ToggleState_Indeterminate.
	}
	return booleanState(n.Checked)
}

var controlTypes = map[fluidui.AccessibilityRole]int32{
	fluidui.AccessibilityTextField:        50004,
	fluidui.AccessibilityTextArea:         50004,
	fluidui.AccessibilityTab:              50019,
	fluidui.AccessibilityRadioGroup:       50026,
	fluidui.AccessibilityTabList:          50018,
	fluidui.AccessibilityTabPanel:         50026,
	fluidui.AccessibilityDialog:           50032,
	fluidui.AccessibilityAlert:            50026,
	fluidui.AccessibilityMenu:             50009,
	fluidui.AccessibilityMenuItem:         50011,
	fluidui.AccessibilityMenuItemCheckbox: 50011,
	fluidui.AccessibilityMenuItemRadio:    50011,
	fluidui.AccessibilityComboBox:         50003,
	fluidui.AccessibilityList:             50008,
	fluidui.AccessibilityListItem:         50007,
	fluidui.AccessibilityTree:             50023,
	fluidui.AccessibilityTreeItem:         50024,
	fluidui.AccessibilityTable:            50036,
	fluidui.AccessibilityRow:              50029,
	fluidui.AccessibilityCell:             50029,
	fluidui.AccessibilityColumnHeader:     50035,
	fluidui.AccessibilityGrid:             50028,
	fluidui.AccessibilityLink:             50005,
	fluidui.AccessibilityImage:            50006,
	fluidui.AccessibilitySeparator:        50038,
	fluidui.AccessibilityButton:           50000,
	fluidui.AccessibilityCheckbox:         50002,
	fluidui.AccessibilitySwitch:           50002,
	fluidui.AccessibilityProgress:         50012,
	fluidui.AccessibilityRadio:            50013,
	fluidui.AccessibilitySlider:           50015,
	fluidui.AccessibilitySpinButton:       50016,
	fluidui.AccessibilityText:             50020,
	fluidui.AccessibilityGroup:            50026,
	fluidui.AccessibilityHeading:          50020, // Text, with its HeadingLevel
	fluidui.AccessibilityMenuBar:          50010,
	fluidui.AccessibilityMenuBarItem:      50011, // MenuItem, with ExpandCollapse
	fluidui.AccessibilityListBox:          50008,
	fluidui.AccessibilityOption:           50007,
	fluidui.AccessibilityStatus:           50017, // StatusBar
}

func controlType(role fluidui.AccessibilityRole) int32 {
	return controlTypes[role]
}

// headingLevel is a node's UIA HeadingLevel property: HeadingLevel1 (80051)
// to HeadingLevel9 for a heading, and HeadingLevel_None (80050) otherwise.
func headingLevel(n fluidui.AccessibilityNode) int32 {
	if n.Role != fluidui.AccessibilityHeading || n.Level < 1 {
		return 80050
	}
	return 80050 + int32(min(9, n.Level))
}

// liveSetting is a node's UIA LiveSetting property: Off (0), Polite (1) or
// Assertive (2).
func liveSetting(n fluidui.AccessibilityNode) int32 {
	switch n.Live {
	case fluidui.AccessibilityLivePolite:
		return 1
	case fluidui.AccessibilityLiveAssertive:
		return 2
	}
	return 0
}

func (s *snapshot) navigate(id fluidui.AccessibilityID, direction uint32) (fluidui.AccessibilityID, bool) {
	switch direction {
	case 0: // Parent: ID zero is the synthetic HWND fragment root.
		if id == 0 {
			return 0, false
		}
		return s.node(id).Parent, true
	case 1, 2: // NextSibling / PreviousSibling.
		if id == 0 {
			return 0, false
		}
		siblings := s.children[s.node(id).Parent]
		i := slices.Index(siblings, id)
		if direction == 1 {
			i++
		} else {
			i--
		}
		if i >= 0 && i < len(siblings) {
			return siblings[i], true
		}
	case 3, 4: // FirstChild / LastChild.
		children := s.children[id]
		if len(children) != 0 {
			if direction == 3 {
				return children[0], true
			}
			return children[len(children)-1], true
		}
	}
	return 0, false
}

func (s *snapshot) hit(x, y float64) (fluidui.AccessibilityID, bool) {
	// Snapshot order follows paint/reading order; a descendant or later sibling
	// wins over its ancestor. VisibleBounds excludes rectangular clipping.
	for i := len(s.order) - 1; i >= 0; i-- {
		n := &s.order[i]
		r := n.VisibleBounds
		if !n.Offscreen && r.W > 0 && r.H > 0 && x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H {
			return n.ID, true
		}
	}
	return 0, false
}

func (s *snapshot) focused() (fluidui.AccessibilityID, bool) {
	for i := range s.order {
		n := &s.order[i]
		if n.Focused && !n.Disabled && n.Actions&fluidui.AccessibilityFocus != 0 {
			return n.ID, true
		}
	}
	return 0, false
}

func sameStructure(a, b *snapshot) bool {
	if len(a.order) != len(b.order) {
		return false
	}
	for i := range a.order {
		if a.order[i].ID != b.order[i].ID || a.order[i].Parent != b.order[i].Parent {
			return false
		}
	}
	return true
}
