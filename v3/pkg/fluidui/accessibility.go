package fluidui

import (
	"slices"
	"sync/atomic"
)

// AccessibilityRole is the initial shared vocabulary for native adapters.
// These semantics alone do not expose controls to an operating-system reader.
type AccessibilityRole string

const (
	AccessibilityButton           AccessibilityRole = "button"
	AccessibilityCheckbox         AccessibilityRole = "checkbox"
	AccessibilityRadio            AccessibilityRole = "radio"
	AccessibilitySwitch           AccessibilityRole = "switch"
	AccessibilitySlider           AccessibilityRole = "slider"
	AccessibilitySpinButton       AccessibilityRole = "spin-button"
	AccessibilityProgress         AccessibilityRole = "progress"
	AccessibilityText             AccessibilityRole = "text"
	AccessibilityLink             AccessibilityRole = "link"
	AccessibilityGroup            AccessibilityRole = "group"
	AccessibilityPresentation     AccessibilityRole = "presentation"
	AccessibilityTextField        AccessibilityRole = "text-field"
	AccessibilityTextArea         AccessibilityRole = "text-area"
	AccessibilityTab              AccessibilityRole = "tab"
	AccessibilityTabList          AccessibilityRole = "tab-list"
	AccessibilityRadioGroup       AccessibilityRole = "radio-group"
	AccessibilityTabPanel         AccessibilityRole = "tab-panel"
	AccessibilityDialog           AccessibilityRole = "dialog"
	AccessibilityAlert            AccessibilityRole = "alert"
	AccessibilityMenu             AccessibilityRole = "menu"
	AccessibilityMenuItem         AccessibilityRole = "menu-item"
	AccessibilityMenuItemCheckbox AccessibilityRole = "menu-item-checkbox"
	AccessibilityMenuItemRadio    AccessibilityRole = "menu-item-radio"
	AccessibilityComboBox         AccessibilityRole = "combo-box"
	AccessibilityList             AccessibilityRole = "list"
	AccessibilityListItem         AccessibilityRole = "list-item"
	AccessibilityTree             AccessibilityRole = "tree"
	AccessibilityTreeItem         AccessibilityRole = "tree-item"
	AccessibilityTable            AccessibilityRole = "table"
	AccessibilityRow              AccessibilityRole = "row"
	AccessibilityCell             AccessibilityRole = "cell"
	AccessibilityColumnHeader     AccessibilityRole = "column-header"
	AccessibilityGrid             AccessibilityRole = "grid"
	AccessibilityImage            AccessibilityRole = "image"
	AccessibilitySeparator        AccessibilityRole = "separator"
	// AccessibilityHeading is a title that screen readers can move between.
	// AccessibilityNode.Level gives its depth, from 1.
	AccessibilityHeading AccessibilityRole = "heading"
)

// AccessibilityOptions overrides a widget's inferred semantics. A nil Label
// uses visible Text; a pointer to "" deliberately clears the literal name.
// Existing LabelledBy references take precedence over either. Tooltips
// are never substituted for accessible labels. Hidden excludes the subtree;
// Presentation omits only this node and retains its accessible descendants.
type AccessibilityOptions struct {
	// TextSource supplies editing semantics for controller-owned editors.
	TextSource  AccessibilityTextSource
	Children    AccessibilityChildrenSource
	Role        AccessibilityRole
	Label       *string
	Description string
	// FormatValue optionally describes a valid slider value, e.g. "50 percent".
	// Called synchronously during snapshot/action queries on the UI goroutine.
	// It must be side-effect-free and must not mutate the UI. Nil or an empty
	// result leaves numeric presentation to the adapter. Ignored for other kinds.
	FormatValue func(float64) string
	// Busy marks an operation as in progress. It is combined with an active
	// Loading effect; either source reports the node as busy.
	Busy bool
	// Ordered widget IDs. Existing references take precedence over Label/Description.
	// References read literal text/labels, never other references or editable values.
	LabelledBy, DescribedBy []string
	Hidden                  bool
}

// AccessibilityID identifies one retained widget incarnation. Zero is absent.
// IDs survive layout and state changes, but replacement/reinsertion creates a
// new ID even when the application reuses a widget's string ID or pointer.
type AccessibilityID uint64

var accessibilitySequence atomic.Uint64

// AccessibilityBoolean distinguishes an unsupported state from false.
// AccessibilityMixed is supported only for a checkbox's Checked state.
type AccessibilityBoolean string

const (
	AccessibilityFalse AccessibilityBoolean = "false"
	AccessibilityTrue  AccessibilityBoolean = "true"
	AccessibilityMixed AccessibilityBoolean = "mixed"
)

// AccessibilityAction is one requested action, or a mask of supported actions.
type AccessibilityAction uint32

const (
	AccessibilityFocus AccessibilityAction = 1 << iota
	AccessibilityActivate
	AccessibilityIncrement
	AccessibilityDecrement
	AccessibilitySetText
	AccessibilitySetSelection
	AccessibilityReplaceText
	AccessibilitySetValue
	AccessibilityExpand
	AccessibilityCollapse
	AccessibilitySelect
	AccessibilityScrollIntoView
	AccessibilityDeselect
	AccessibilityCopyText
	AccessibilityCutText
	AccessibilityPasteText
	AccessibilitySetScroll
	AccessibilityScrollBy
)

// AccessibilityScroll contains detached logical offsets, limits and viewport size.
type AccessibilityScroll struct {
	X, Y, MaxX, MaxY, ViewWidth, ViewHeight float64
}

// AccessibilityRange is a detached numeric slider value and its limits.
// Adapters can use it only when AccessibilityNode.Range is non-nil.
type AccessibilityRange struct {
	Min, Max, Value float64
}

// AccessibilityNode contains no live widget pointers or callbacks. Bounds are
// logical screen-aligned rectangles, before OS window positioning/Retina scale.
// VisibleBounds approximates transformed/rounded clipping with rectangles;
// offscreen nodes remain in reading order so focus can reveal them.
type AccessibilityNode struct {
	ID, Parent        AccessibilityID
	WidgetID          string
	Role              AccessibilityRole
	Name, Description string
	// Placeholder is an editable field's hint, shown while it is empty.
	Placeholder string
	// ValueText is a detached formatted slider value; empty means numeric fallback.
	ValueText                string
	Bounds, VisibleBounds    Rect
	Disabled, Focused        bool
	Offscreen, Invalid, Busy bool
	Checked, Pressed         AccessibilityBoolean
	// Expanded is supported by buttons whose Trigger names a collapsible.
	// Empty means unsupported; false is a supported, collapsed disclosure.
	Expanded AccessibilityBoolean
	// Popup is the role of what the control opens, as aria-haspopup: AccessibilityMenu
	// for a dropdown menu's button. Empty opens nothing.
	Popup                                        AccessibilityRole
	Scroll                                       *AccessibilityScroll
	Range                                        *AccessibilityRange
	Actions                                      AccessibilityAction
	Text                                         *AccessibilityTextSnapshot
	Selected                                     AccessibilityBoolean
	Level, PositionInSet, SetSize                int
	RowIndex, ColumnIndex, RowCount, ColumnCount int
	Modal                                        bool
	MultiSelectable, SelectionRequired           bool
}

// Clone keeps native threads isolated from mutable application storage.
func (n AccessibilityNode) Clone() AccessibilityNode {
	if n.Scroll != nil {
		value := *n.Scroll
		n.Scroll = &value
	}
	if n.Range != nil {
		r := *n.Range
		n.Range = &r
	}
	if n.Text != nil {
		t := n.Text.Clone()
		n.Text = &t
	}
	return n
}

// AccessibilityText uses Unicode rune offsets, independently of each OS's
// encoding. Protected text never contains the value or character geometry.
type AccessibilityTextSnapshot struct {
	Value                          string
	Content                        *AccessibilityTextContent
	Anchor, Caret                  int
	ReadOnly, Protected, Multiline bool
	Boxes                          []AccessibilityTextBox
	Runs                           []AccessibilityTextRun
}
type AccessibilityTextBox struct {
	Start, End int
	Bounds     Rect
}
type AccessibilityTextRun struct {
	Start, End int
	Attributes map[string]string
}

func (t AccessibilityTextSnapshot) Clone() AccessibilityTextSnapshot {
	if t.Protected {
		t.Value = ""
		t.Content = nil
		t.Anchor = 0
		t.Caret = 0
		t.Boxes = nil
		t.Runs = nil
		return t
	}
	t.Boxes = slices.Clone(t.Boxes)
	t.Runs = slices.Clone(t.Runs)
	for i := range t.Runs {
		attrs := make(map[string]string, len(t.Runs[i].Attributes))
		for k, v := range t.Runs[i].Attributes {
			attrs[k] = v
		}
		t.Runs[i].Attributes = attrs
	}
	return t
}

// AccessibilityRequest carries one mutation; providers validate it again on
// the UI goroutine. Start/End are rune offsets; selection may run backwards.
type AccessibilityRequest struct {
	ID         AccessibilityID
	Action     AccessibilityAction
	Text       string
	Start, End int
	Value      float64
	// X/Y are logical scroll offsets (SetScroll) or deltas (ScrollBy).
	X, Y float64
}
type AccessibilityRequestProvider interface {
	PerformAccessibilityRequest(AccessibilityRequest) bool
}
type AccessibilityTextSource interface {
	AccessibilityText() AccessibilityTextSnapshot
	PerformAccessibilityTextRequest(AccessibilityRequest) bool
}

// DispatchAccessibilityRequest preserves compatibility with action-only hosts.
func DispatchAccessibilityRequest(p AccessibilityProvider, r AccessibilityRequest) bool {
	if p == nil {
		return false
	}
	if extended, ok := p.(AccessibilityRequestProvider); ok {
		return extended.PerformAccessibilityRequest(r)
	}
	switch r.Action {
	case AccessibilityFocus, AccessibilityActivate, AccessibilityIncrement, AccessibilityDecrement:
		return p.PerformAccessibilityAction(r.ID, r.Action)
	}
	return false
}

// AccessibilityProvider is the UI-side boundary for a native adapter or mock.
// Both methods must be called on the UI update goroutine. An OS adapter must
// marshal requests there and may keep a returned value snapshot on other threads.
// No adapter or automatic per-frame publication is installed by this interface.
type AccessibilityProvider interface {
	AccessibilityTree() []AccessibilityNode
	PerformAccessibilityAction(AccessibilityID, AccessibilityAction) bool
}

var _ AccessibilityProvider = (*UI)(nil)

func accessibilityBoolean(value bool) AccessibilityBoolean {
	if value {
		return AccessibilityTrue
	}
	return AccessibilityFalse
}
