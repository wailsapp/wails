//go:build darwin || (android && cgo)

package wailsui

import (
	"encoding/json"
	"strconv"
	"sync"
	"sync/atomic"
	"unicode/utf16"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// mobileSemantics puts the toolkit's semantic tree before a mobile screen reader:
// TalkBack through WailsGPUView's virtual views, VoiceOver through accessibility
// elements of the iOS view. Both read a flat list in reading order, so a node
// that acts, such as a button, speaks for the plain text inside it, and nodes
// with nothing to say or do are left out.
//
// The toolkit publishes on its update thread; the screen reader asks on the main
// thread at any time, and its requests are queued for the next update, which
// checks them against the tree it then has. Nodes have small IDs the platforms
// can hold, stable for as long as the toolkit's node lives.
type mobileSemantics struct {
	mu      sync.RWMutex
	nodes   map[int32]*mobileNode
	order   []int32 // the nodes a screen reader reads, in reading order
	ids     map[fluidui.AccessibilityID]int32
	next    int32
	focused int32

	requests sync.Mutex
	pending  []mobileRequest

	wake atomic.Pointer[func()]
	// changed tells the platform the tree changed, after a publication; moved
	// is set when the toolkit's focus moved, to focused.
	changed func(moved bool, focused int32)
	// announce speaks a notice.
	announce func(text string, assertive bool)
}

// mobileNode is a node as the platforms read it, encoded as JSON. Geometry is in
// the content's logical pixels, from its top left; text offsets are in UTF-16
// units, as both platforms count them.
type mobileNode struct {
	ID          int32                       `json:"id"`
	Role        fluidui.AccessibilityRole   `json:"role"`
	Name        string                      `json:"name,omitempty"`
	Description string                      `json:"description,omitempty"`
	Placeholder string                      `json:"placeholder,omitempty"`
	Value       string                      `json:"value,omitempty"`
	X           float64                     `json:"x"`
	Y           float64                     `json:"y"`
	W           float64                     `json:"w"`
	H           float64                     `json:"h"`
	Visible     bool                        `json:"visible"`
	Disabled    bool                        `json:"disabled,omitempty"`
	Focused     bool                        `json:"focused,omitempty"`
	Selected    bool                        `json:"selected,omitempty"`
	Checked     string                      `json:"checked,omitempty"`
	Expanded    string                      `json:"expanded,omitempty"`
	Editable    bool                        `json:"editable,omitempty"`
	Multiline   bool                        `json:"multiline,omitempty"`
	Password    bool                        `json:"password,omitempty"`
	Busy        bool                        `json:"busy,omitempty"`
	Scrollable  bool                        `json:"scrollable,omitempty"`
	Adjustable  bool                        `json:"adjustable,omitempty"`
	Clickable   bool                        `json:"clickable,omitempty"`
	Range       *fluidui.AccessibilityRange `json:"range,omitempty"`
	TextStart   int                         `json:"textStart"`
	TextEnd     int                         `json:"textEnd"`
	Actions     []string                    `json:"actions,omitempty"`

	node fluidui.AccessibilityNode
}

// mobileRequest is a screen reader's request, queued for the toolkit.
type mobileRequest struct {
	id      int32
	request fluidui.AccessibilityRequest
}

func newMobileSemantics(changed func(bool, int32), announce func(string, bool)) *mobileSemantics {
	return &mobileSemantics{nodes: map[int32]*mobileNode{}, ids: map[fluidui.AccessibilityID]int32{}, changed: changed, announce: announce}
}

// SetWake installs what asks for an update when a request arrives.
func (m *mobileSemantics) SetWake(wake func()) { m.wake.Store(&wake) }

// actionNames are the actions a node supports, by the names the platforms use.
var actionNames = []struct {
	action fluidui.AccessibilityAction
	name   string
}{
	{fluidui.AccessibilityFocus, "focus"}, {fluidui.AccessibilityActivate, "activate"},
	{fluidui.AccessibilityIncrement, "increment"}, {fluidui.AccessibilityDecrement, "decrement"},
	{fluidui.AccessibilitySetText, "setText"}, {fluidui.AccessibilitySetSelection, "setSelection"},
	{fluidui.AccessibilitySetValue, "setValue"}, {fluidui.AccessibilityExpand, "expand"},
	{fluidui.AccessibilityCollapse, "collapse"}, {fluidui.AccessibilitySelect, "select"},
	{fluidui.AccessibilityDeselect, "deselect"}, {fluidui.AccessibilityScrollIntoView, "showOnScreen"},
	{fluidui.AccessibilityCopyText, "copy"}, {fluidui.AccessibilityCutText, "cut"},
	{fluidui.AccessibilityPasteText, "paste"}, {fluidui.AccessibilityScrollBy, "scroll"},
}

// acting is what makes a node one a person can do something with.
const acting = fluidui.AccessibilityActivate | fluidui.AccessibilityFocus | fluidui.AccessibilityIncrement | fluidui.AccessibilityDecrement |
	fluidui.AccessibilityExpand | fluidui.AccessibilityCollapse | fluidui.AccessibilitySelect | fluidui.AccessibilitySetText | fluidui.AccessibilitySetValue

// Publish is semanticBridge: it takes the toolkit's tree.
func (m *mobileSemantics) Publish(nodes []fluidui.AccessibilityNode) error {
	children := map[fluidui.AccessibilityID][]int{}
	present := map[fluidui.AccessibilityID]bool{}
	for i, n := range nodes {
		present[n.ID] = true
		children[n.Parent] = append(children[n.Parent], i)
	}

	m.mu.Lock()
	ids := map[fluidui.AccessibilityID]int32{}
	byID := map[int32]*mobileNode{}
	var order []int32
	focused := int32(0)
	// visit reads a node and its subtree: a node that acts speaks for the text
	// of the nodes inside it that do not.
	var visit func(i int, absorbed *mobileNode)
	visit = func(i int, absorbed *mobileNode) {
		n := nodes[i]
		id, ok := m.ids[n.ID]
		if !ok {
			m.next++
			id = m.next
		}
		ids[n.ID] = id
		mn := toMobileNode(id, n)
		if n.Focused {
			focused = id
		}
		reads := mn.Name != "" || mn.Value != "" || mn.Description != "" || mn.Editable || mn.Scrollable || n.Actions&acting != 0
		if n.Role == fluidui.AccessibilityPresentation || n.Role == fluidui.AccessibilityGroup && n.Actions&acting == 0 && mn.Name == "" && !mn.Scrollable {
			reads = false
		}
		next := absorbed
		switch {
		case absorbed != nil && n.Actions&acting == 0 && !mn.Editable && !mn.Scrollable:
			// Plain text inside a node that acts is that node's to say.
			if absorbed.Name == "" {
				absorbed.Name = mn.Name
			}
		case reads:
			byID[id] = mn
			order = append(order, id)
			if n.Actions&acting != 0 && !mn.Scrollable {
				next = mn
			}
		}
		for _, child := range children[n.ID] {
			visit(child, next)
		}
	}
	for _, i := range topLevel(nodes, present) {
		visit(i, nil)
	}
	moved := focused != m.focused
	m.ids, m.nodes, m.order, m.focused = ids, byID, order, focused
	m.mu.Unlock()
	if m.changed != nil {
		m.changed(moved, focused)
	}
	return nil
}

// topLevel are the nodes whose parent is not in the tree, in order.
func topLevel(nodes []fluidui.AccessibilityNode, present map[fluidui.AccessibilityID]bool) []int {
	var roots []int
	for i, n := range nodes {
		if n.Parent == 0 || !present[n.Parent] {
			roots = append(roots, i)
		}
	}
	return roots
}

func toMobileNode(id int32, n fluidui.AccessibilityNode) *mobileNode {
	mn := &mobileNode{
		ID: id, Role: n.Role, Name: n.Name, Description: n.Description, Placeholder: n.Placeholder,
		X: n.Bounds.X, Y: n.Bounds.Y, W: n.Bounds.W, H: n.Bounds.H,
		Visible:  !n.Offscreen && n.VisibleBounds.W > 0 && n.VisibleBounds.H > 0,
		Disabled: n.Disabled, Focused: n.Focused, Busy: n.Busy,
		Selected: n.Selected == fluidui.AccessibilityTrue, Checked: string(n.Checked), Expanded: string(n.Expanded),
		Range: n.Range, node: n,
		Clickable: n.Actions&fluidui.AccessibilityActivate != 0,
	}
	if n.Pressed == fluidui.AccessibilityTrue && mn.Checked == "" {
		mn.Checked = "true"
	}
	if t := n.Text; t != nil {
		mn.Password, mn.Multiline = t.Protected, t.Multiline
		mn.Editable = !t.ReadOnly && (n.Role == fluidui.AccessibilityTextField || n.Role == fluidui.AccessibilityTextArea || n.Role == fluidui.AccessibilityComboBox)
		if !t.Protected {
			value := t.Value
			if t.Content != nil {
				value = t.Content.Value()
			}
			mn.Value = value
			start, end := min(t.Anchor, t.Caret), max(t.Anchor, t.Caret)
			mn.TextStart, mn.TextEnd = utf16Offset(value, start), utf16Offset(value, end)
		}
	}
	if n.Range != nil {
		mn.Adjustable = n.Actions&(fluidui.AccessibilityIncrement|fluidui.AccessibilityDecrement|fluidui.AccessibilitySetValue) != 0
		if n.ValueText != "" {
			mn.Value = n.ValueText
		} else if mn.Value == "" {
			mn.Value = strconv.FormatFloat(n.Range.Value, 'f', -1, 64)
		}
	}
	if s := n.Scroll; s != nil && (s.MaxX > 0 || s.MaxY > 0) && n.Actions&fluidui.AccessibilityScrollBy != 0 {
		mn.Scrollable = true
	}
	for _, a := range actionNames {
		if n.Actions&a.action != 0 {
			mn.Actions = append(mn.Actions, a.name)
		}
	}
	return mn
}

// utf16Offset is a rune offset into value in UTF-16 units.
func utf16Offset(value string, runes int) int {
	n := 0
	for _, r := range value {
		if runes == 0 {
			break
		}
		runes--
		n += len(utf16.Encode([]rune{r}))
	}
	return n
}

// runeOffset is a UTF-16 offset into value in runes.
func runeOffset(value string, units int) int {
	n := 0
	for _, r := range value {
		if units <= 0 {
			break
		}
		units -= len(utf16.Encode([]rune{r}))
		n++
	}
	return n
}

// Readable returns the IDs a screen reader reads, in order.
func (m *mobileSemantics) Readable() []int32 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]int32(nil), m.order...)
}

// Node returns a node, encoded, or "" for one that is gone.
func (m *mobileSemantics) Node(id int32) string {
	m.mu.RLock()
	n := m.nodes[id]
	m.mu.RUnlock()
	if n == nil {
		return ""
	}
	encoded, _ := json.Marshal(n)
	return string(encoded)
}

// Tree returns every node a screen reader reads, encoded, in order.
func (m *mobileSemantics) Tree() string {
	m.mu.RLock()
	nodes := make([]*mobileNode, 0, len(m.order))
	for _, id := range m.order {
		nodes = append(nodes, m.nodes[id])
	}
	m.mu.RUnlock()
	encoded, _ := json.Marshal(nodes)
	return string(encoded)
}

// At returns the node a finger exploring the screen at x, y is on, or 0: the
// last in reading order whose bounds hold the point, which is the innermost.
func (m *mobileSemantics) At(x, y float64) int32 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := len(m.order) - 1; i >= 0; i-- {
		n := m.nodes[m.order[i]]
		if n.Visible && x >= n.X && x < n.X+n.W && y >= n.Y && y < n.Y+n.H {
			return n.ID
		}
	}
	return 0
}

// Request queues what the screen reader asks of a node, by its name for the
// action, and reports whether the node can do it. text, start and end are for
// editing, in UTF-16 units; value for setting a value.
func (m *mobileSemantics) Request(id int32, action, text string, start, end int, value float64) bool {
	m.mu.RLock()
	n := m.nodes[id]
	m.mu.RUnlock()
	if n == nil || n.Disabled {
		return false
	}
	request, ok := n.request(action, text, start, end, value)
	if !ok {
		return false
	}
	m.requests.Lock()
	m.pending = append(m.pending, mobileRequest{id: id, request: request})
	m.requests.Unlock()
	if wake := m.wake.Load(); wake != nil {
		(*wake)()
	}
	return true
}

// request is action as a request of the toolkit, if n supports it.
func (n *mobileNode) request(action, text string, start, end int, value float64) (fluidui.AccessibilityRequest, bool) {
	supports := func(a fluidui.AccessibilityAction) bool { return n.node.Actions&a != 0 }
	r := fluidui.AccessibilityRequest{ID: n.node.ID}
	// page is how far a scroll moves: most of what shows.
	page := func(size float64) float64 { return max(size*0.8, 1) }
	switch action {
	case "activate":
		switch {
		case supports(fluidui.AccessibilityActivate):
			r.Action = fluidui.AccessibilityActivate
		case supports(fluidui.AccessibilityFocus):
			r.Action = fluidui.AccessibilityFocus
		default:
			return r, false
		}
	case "scrollForward", "scrollBackward":
		sign := 1.0
		if action == "scrollBackward" {
			sign = -1
		}
		switch {
		case n.Adjustable && sign > 0 && supports(fluidui.AccessibilityIncrement):
			r.Action = fluidui.AccessibilityIncrement
		case n.Adjustable && sign < 0 && supports(fluidui.AccessibilityDecrement):
			r.Action = fluidui.AccessibilityDecrement
		case n.Scrollable && n.node.Scroll.MaxY > 0:
			r.Action, r.Y = fluidui.AccessibilityScrollBy, sign*page(n.node.Scroll.ViewHeight)
		case n.Scrollable:
			r.Action, r.X = fluidui.AccessibilityScrollBy, sign*page(n.node.Scroll.ViewWidth)
		default:
			return r, false
		}
	case "setText":
		r.Action, r.Text = fluidui.AccessibilitySetText, text
	case "setSelection":
		r.Action, r.Start, r.End = fluidui.AccessibilitySetSelection, runeOffset(n.Value, start), runeOffset(n.Value, end)
	case "setValue":
		r.Action, r.Value = fluidui.AccessibilitySetValue, value
	default:
		for _, a := range actionNames {
			if a.name == action {
				r.Action = a.action
			}
		}
	}
	return r, r.Action != 0 && supports(r.Action)
}

// DrainActions is semanticBridge: the toolkit takes the queued requests, on its
// update thread. A request for a node that has since gone, or can no longer do
// it, is dropped.
func (m *mobileSemantics) DrainActions(provider fluidui.AccessibilityProvider) int {
	m.requests.Lock()
	pending := m.pending
	m.pending = nil
	m.requests.Unlock()
	accepted := 0
	for _, r := range pending {
		m.mu.RLock()
		n := m.nodes[r.id]
		valid := n != nil && !n.Disabled && n.node.Actions&r.request.Action != 0
		m.mu.RUnlock()
		if valid && fluidui.DispatchAccessibilityRequest(provider, r.request) {
			accepted++
		}
	}
	return accepted
}

// PublishAnnouncements speaks the toolkit's notices.
func (m *mobileSemantics) PublishAnnouncements(notices []fluidui.AccessibilityAnnouncement) error {
	if m.announce == nil {
		return nil
	}
	for _, notice := range notices {
		if notice.Text != "" {
			m.announce(notice.Text, notice.Assertive)
		}
	}
	return nil
}
