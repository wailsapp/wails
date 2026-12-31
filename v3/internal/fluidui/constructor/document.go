package constructor

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const historyLimit = 200

// Document owns editor history. Mutate through its methods so edits remain
// atomic, undoable, and validated. It is used on the UI goroutine.
type Document struct {
	Project    *viewdoc.Project
	Selected   string
	Selection  []string
	WindowID   string
	Revision   uint64
	undo, redo []documentSnapshot
	saved      []byte
	steps      []historyStep
	gesture    string // the gesture the last edit of history belongs to
	encoded    documentEncoding
	// follow brings what follows an edit into the same step of history: the headings
	// of the views it changed (editor_view_headings.go).
	follow func(before, after *viewdoc.Project)
}

// historyStep is a tagged edit that Undo or Redo has just crossed.
type historyStep struct {
	tag    any
	undone bool
}

type documentSnapshot struct {
	data                      []byte
	selected, windowID, label string
	selection                 []string
	tag                       any // what the editor did outside the document with this edit
}

func NewDocument(project *viewdoc.Project) (*Document, error) {
	if err := viewdoc.CheckProject(project); err != nil {
		return nil, err
	}
	data, err := json.Marshal(project)
	if err != nil {
		return nil, err
	}
	var owned viewdoc.Project
	if err := json.Unmarshal(data, &owned); err != nil {
		return nil, err
	}
	rootID := owned.Windows[0].Root.ID
	return &Document{Project: &owned, Selected: rootID, Selection: []string{rootID}, WindowID: owned.Windows[0].ID, saved: data}, nil
}

// SelectedIDs returns the current selection in stable order. Selected remains
// the primary selection for callers that only support one component.
func (d *Document) SelectedIDs() []string {
	if d == nil || d.Project == nil {
		return nil
	}
	ids := slices.Clone(d.Selection)
	if d.Selected == "" {
		return nil
	}
	if len(ids) == 0 {
		ids = []string{d.Selected}
	} else if d.Selected != "" && !slices.Contains(ids, d.Selected) {
		// Keep compatibility with callers that assign Selected directly.
		ids = []string{d.Selected}
	}
	window := d.CurrentWindow()
	if window == nil || window.Root == nil {
		return nil
	}
	valid := ids[:0]
	for _, id := range ids {
		if n, _ := locateNode(window.Root, nil, id); n != nil && !slices.Contains(valid, id) {
			valid = append(valid, id)
		}
	}
	return valid
}

// Select changes editor selection without creating an undo step. Additive
// selection is scoped to the active window and keeps the clicked item primary.
func (d *Document) Select(id string, additive bool) {
	if d == nil || d.Project == nil {
		return
	}
	window := d.CurrentWindow()
	if window == nil || window.Root == nil {
		return
	}
	if id == "" {
		d.Selected, d.Selection = "", nil
		return
	}
	if n, _ := locateNode(window.Root, nil, id); n == nil {
		return
	}
	ids := d.SelectedIDs()
	if !additive {
		d.Selected, d.Selection = id, []string{id}
		return
	}
	if slices.Contains(ids, id) {
		ids = slices.Delete(ids, slices.Index(ids, id), slices.Index(ids, id)+1)
	} else {
		ids = append(ids, id)
	}
	d.Selection = ids
	if len(ids) == 0 {
		d.Selected = ""
	} else if slices.Contains(ids, id) {
		d.Selected = id
	} else {
		d.Selected = ids[len(ids)-1]
	}
}

func (d *Document) CurrentWindow() *viewdoc.Window {
	for _, w := range d.Project.Windows {
		if w.ID == d.WindowID {
			return w
		}
	}
	return d.Project.Windows[0]
}

func (d *Document) Node(id string) *viewdoc.Node {
	n, _ := d.locate(id)
	return n
}

func (d *Document) activeNode(id string) (*viewdoc.Node, *viewdoc.Node) {
	window := d.CurrentWindow()
	if window == nil || window.Root == nil {
		return nil, nil
	}
	return locateNode(window.Root, nil, id)
}

func (d *Document) Parent(id string) *viewdoc.Node {
	_, p := d.locate(id)
	return p
}

func (d *Document) locate(id string) (*viewdoc.Node, *viewdoc.Node) {
	for _, w := range d.Project.Windows {
		if n, p := locateNode(w.Root, nil, id); n != nil {
			return n, p
		}
	}
	return nil, nil
}

func locateNode(n, parent *viewdoc.Node, id string) (*viewdoc.Node, *viewdoc.Node) {
	if n.ID == id {
		return n, parent
	}
	for _, child := range n.Children {
		if found, p := locateNode(child, n, id); found != nil {
			return found, p
		}
	}
	return nil, nil
}

// IsLocked includes ancestor locks: a locked container protects its subtree.
func (d *Document) IsLocked(id string) bool {
	for n := d.Node(id); n != nil; n = d.Parent(n.ID) {
		if n.Locked {
			return true
		}
	}
	return false
}

func (d *Document) Add(parentID string, index int, typeName string) (string, error) {
	var added string
	err := d.edit("Add "+typeName, func(next *Document) error {
		parent := next.Node(parentID)
		if err := next.accepts(parent, typeName); err != nil {
			return err
		}
		n, err := viewdoc.NewNode(typeName, next.nextID(typeName))
		if err != nil {
			return err
		}
		next.assignFreshIDsAndNames(n)
		if err := insertNode(parent, n, index); err != nil {
			return err
		}
		added = n.ID
		next.Selected = n.ID
		next.Selection = []string{n.ID}
		next.selectNodeWindow(n.ID)
		return nil
	})
	return added, err
}

// Move uses the insertion slot in the original children slice; -1 appends.
// Moving an item forward in its current parent adjusts the slot after removal.
func (d *Document) Move(id, parentID string, index int) error {
	return d.edit("Move component", func(next *Document) error {
		n, oldParent := next.locate(id)
		if n == nil || oldParent == nil {
			return fmt.Errorf("cannot move missing component or window root %q", id)
		}
		if next.IsLocked(id) || hasLockedNode(n) {
			return fmt.Errorf("component %q is locked", id)
		}
		parent := next.Node(parentID)
		if err := next.accepts(parent, n.Type); err != nil {
			return err
		}
		if found, _ := locateNode(n, nil, parentID); found != nil {
			return fmt.Errorf("cannot move a component into its own subtree")
		}
		if index < -1 || index > len(parent.Children) {
			return fmt.Errorf("insertion index %d is outside container", index)
		}
		oldIndex := slices.Index(oldParent.Children, n)
		oldParent.Children = slices.Delete(oldParent.Children, oldIndex, oldIndex+1)
		if oldParent == parent && index > oldIndex {
			index--
		}
		if err := insertNode(parent, n, index); err != nil {
			return err
		}
		next.selectNodeWindow(id)
		return nil
	})
}

// MoveMany moves selected siblings as one validated, undoable operation.
// Mixed-parent selections are rejected before any document state is changed.
func (d *Document) MoveMany(ids []string, parentID string, index int) error {
	ids = uniqueIDs(ids)
	return d.edit("Move components", func(next *Document) error {
		if len(ids) < 2 {
			return fmt.Errorf("select at least two components to move together")
		}
		var source *viewdoc.Node
		selected := make(map[string]*viewdoc.Node, len(ids))
		for _, id := range ids {
			n, parent := next.activeNode(id)
			if n == nil || parent == nil {
				return fmt.Errorf("cannot move missing component or window root %q", id)
			}
			if source == nil {
				source = parent
			} else if source.ID != parent.ID {
				return fmt.Errorf("components must share a parent to move together")
			}
			if next.IsLocked(id) || hasLockedNode(n) {
				return fmt.Errorf("component %q or its subtree is locked", id)
			}
			selected[id] = n
		}
		parent, _ := next.activeNode(parentID)
		for _, id := range ids {
			n := selected[id]
			if err := next.accepts(parent, n.Type); err != nil {
				return err
			}
			if found, _ := locateNode(n, nil, parentID); found != nil {
				return fmt.Errorf("cannot move a component into its own subtree")
			}
		}
		if index < -1 || index > len(parent.Children) {
			return fmt.Errorf("insertion index %d is outside container", index)
		}
		ordered := make([]*viewdoc.Node, 0, len(ids))
		for _, child := range source.Children {
			if selected[child.ID] != nil {
				ordered = append(ordered, child)
			}
		}
		if len(ordered) != len(ids) {
			return fmt.Errorf("selection contains components outside the source container")
		}
		removedBefore := 0
		for i, child := range parent.Children {
			if selected[child.ID] != nil {
				if index < 0 || i < index {
					removedBefore++
				}
			}
		}
		for i := len(source.Children) - 1; i >= 0; i-- {
			if selected[source.Children[i].ID] != nil {
				source.Children = slices.Delete(source.Children, i, i+1)
			}
		}
		if index < 0 {
			index = len(parent.Children)
		} else {
			index -= removedBefore
		}
		index = max(0, min(index, len(parent.Children)))
		parent.Children = slices.Insert(parent.Children, index, ordered...)
		next.Selection = slices.Clone(ids)
		next.Selected = ids[len(ids)-1]
		next.selectNodeWindow(next.Selected)
		return nil
	})
}

// PlaceBeside wraps a component in a new Row and puts others next to it, as one
// undoable edit: a new component of typeName, or else the siblings in ids.
func (d *Document) PlaceBeside(targetID string, before bool, typeName string, ids []string) error {
	ids = uniqueIDs(ids)
	return d.edit("Place side by side", func(next *Document) error {
		target, parent := next.activeNode(targetID)
		if target == nil || parent == nil {
			return fmt.Errorf("cannot place beside missing component or window root %q", targetID)
		}
		if next.IsLocked(targetID) {
			return fmt.Errorf("component %q is locked", targetID)
		}
		if err := next.accepts(parent, "row"); err != nil {
			return err
		}
		moved, err := next.takeSiblings(ids, targetID)
		if err != nil {
			return err
		}
		row, err := viewdoc.NewNode("row", next.nextID("row"))
		if err != nil {
			return err
		}
		next.assignFreshIDsAndNames(row)
		// The row goes in first, so a new component's ID cannot collide with it.
		parent.Children[slices.Index(parent.Children, target)] = row
		row.Children = []*viewdoc.Node{target}
		if typeName != "" {
			n, err := viewdoc.NewNode(typeName, next.nextID(typeName))
			if err != nil {
				return err
			}
			next.assignFreshIDsAndNames(n)
			moved, ids = []*viewdoc.Node{n}, []string{n.ID}
		}
		if len(moved) == 0 {
			return fmt.Errorf("nothing to place beside %q", targetID)
		}
		for _, n := range append(moved, target) {
			if !viewdoc.CanContain("row", n.Type) {
				return fmt.Errorf("row cannot contain %s", n.Type)
			}
		}
		index := len(row.Children)
		if before {
			index = 0
		}
		row.Children = slices.Insert(row.Children, index, moved...)
		next.Selection = slices.Clone(ids)
		next.Selected = ids[len(ids)-1]
		next.selectNodeWindow(next.Selected)
		return nil
	})
}

// takeSiblings removes components from their parent, in document order.
func (d *Document) takeSiblings(ids []string, targetID string) ([]*viewdoc.Node, error) {
	var moved []*viewdoc.Node
	var source *viewdoc.Node
	for _, id := range ids {
		n, parent := d.activeNode(id)
		if n == nil || parent == nil {
			return nil, fmt.Errorf("cannot move missing component or window root %q", id)
		}
		if source != nil && source != parent {
			return nil, fmt.Errorf("components must share a parent to move together")
		}
		if d.IsLocked(id) || hasLockedNode(n) {
			return nil, fmt.Errorf("component %q or its subtree is locked", id)
		}
		if found, _ := locateNode(n, nil, targetID); found != nil {
			return nil, fmt.Errorf("cannot place a component beside itself")
		}
		source = parent
	}
	if source != nil {
		source.Children = slices.DeleteFunc(source.Children, func(child *viewdoc.Node) bool {
			if slices.Contains(ids, child.ID) {
				moved = append(moved, child)
				return true
			}
			return false
		})
	}
	return moved, nil
}

// UpdateSettings edits the project identity and theme settings as one undoable
// transaction. Unknown config and theme fields are preserved.
func (d *Document) UpdateSettings(label string, mutate func(*viewdoc.ProjectSettings)) error {
	if mutate == nil {
		return fmt.Errorf("project settings update is nil")
	}
	return d.edit(label, func(next *Document) error {
		settings, err := next.Project.Settings()
		if err != nil {
			return err
		}
		mutate(&settings)
		return next.Project.SetSettings(settings)
	})
}

// SetWindowSize changes the logical viewport for one project window as a
// single validated, undoable document edit.
func (d *Document) SetWindowSize(windowID, label string, width, height int) error {
	if width <= 0 || height <= 0 {
		return fmt.Errorf("window size must be positive")
	}
	return d.edit(label, func(next *Document) error {
		for _, window := range next.Project.Windows {
			if window.ID == windowID {
				window.Width, window.Height = width, height
				return nil
			}
		}
		return fmt.Errorf("window %q does not exist", windowID)
	})
}

// SetWindowTitle names one project window as an undoable document edit.
func (d *Document) SetWindowTitle(windowID, title string) error {
	return d.edit("Set window title", func(next *Document) error {
		for _, window := range next.Project.Windows {
			if window.ID == windowID {
				window.Title = title
				return nil
			}
		}
		return fmt.Errorf("window %q does not exist", windowID)
	})
}

// Update edits one component's properties. Structural changes use Add, Move,
// Remove, and Duplicate; IDs and component types remain stable.
func (d *Document) Update(id, label string, mutate func(*viewdoc.Node)) error {
	return d.edit(label, func(next *Document) error {
		n, _ := next.activeNode(id)
		if n == nil {
			return fmt.Errorf("component %q does not exist", id)
		}
		if mutate == nil {
			return fmt.Errorf("component update is nil")
		}
		before, err := json.Marshal(n)
		if err != nil {
			return err
		}
		mutate(n)
		var original viewdoc.Node
		if err := json.Unmarshal(before, &original); err != nil {
			return err
		}
		if n.ID != original.ID || n.Type != original.Type || !reflect.DeepEqual(n.Children, original.Children) {
			return fmt.Errorf("Update cannot change component identity or children")
		}
		if d.IsLocked(id) {
			// Unlocking a node is allowed, but cannot smuggle another edit through.
			original.Locked = false
			if !d.Node(id).Locked || n.Locked || !reflect.DeepEqual(n, &original) {
				return fmt.Errorf("component %q is locked", id)
			}
			if p := d.Parent(id); p != nil && d.IsLocked(p.ID) {
				return fmt.Errorf("parent of %q is locked", id)
			}
		}
		return nil
	})
}

// ReplaceWithComponent puts a use of a component where a control is, with the control's
// ID and name, so that what refers to the control still finds it. The change is one step
// of history, which Undo takes back whole.
func (d *Document) ReplaceWithComponent(id, typeName string, extra map[string]json.RawMessage) error {
	if d.IsLocked(id) {
		return fmt.Errorf("component %q is locked", id)
	}
	return d.edit("Make component", func(next *Document) error {
		n, _ := next.activeNode(id)
		if n == nil {
			return fmt.Errorf("component %q does not exist", id)
		}
		n.Type, n.Props, n.Style, n.Children, n.Extra = typeName, nil, nil, nil, extra
		return nil
	})
}

// UpdateMany applies a property mutation to every selected component as one
// transaction. It rejects locked nodes and identity or child changes.
func (d *Document) UpdateMany(ids []string, label string, mutate func(*viewdoc.Node)) error {
	ids = uniqueIDs(ids)
	return d.edit(label, func(next *Document) error {
		if len(ids) < 2 || mutate == nil {
			return fmt.Errorf("select at least two components and provide an update")
		}
		for _, id := range ids {
			n, _ := next.activeNode(id)
			if n == nil {
				return fmt.Errorf("component %q does not exist", id)
			}
			if next.IsLocked(id) {
				return fmt.Errorf("component %q is locked", id)
			}
		}
		for _, id := range ids {
			n := next.Node(id)
			before, err := json.Marshal(n)
			if err != nil {
				return err
			}
			mutate(n)
			var original viewdoc.Node
			if err := json.Unmarshal(before, &original); err != nil {
				return err
			}
			if n.ID != original.ID || n.Type != original.Type || !reflect.DeepEqual(n.Children, original.Children) {
				return fmt.Errorf("component update cannot change identity or children")
			}
		}
		return nil
	})
}

func (d *Document) Remove(id string) error {
	return d.edit("Delete component", func(next *Document) error {
		n, parent := next.locate(id)
		if n == nil || parent == nil {
			return fmt.Errorf("cannot remove missing component or window root %q", id)
		}
		if next.IsLocked(id) || hasLockedNode(n) {
			return fmt.Errorf("component %q is locked", id)
		}
		parent.Children = slices.Delete(parent.Children, slices.Index(parent.Children, n), slices.Index(parent.Children, n)+1)
		remaining := make([]string, 0, len(next.SelectedIDs()))
		for _, id := range next.SelectedIDs() {
			if found, _ := locateNode(n, nil, id); found == nil {
				remaining = append(remaining, id)
			}
		}
		if len(remaining) == 0 {
			next.Selected = parent.ID
			next.Selection = []string{parent.ID}
		} else {
			next.Selection = remaining
			if !slices.Contains(remaining, next.Selected) {
				next.Selected = remaining[len(remaining)-1]
			}
		}
		return nil
	})
}

// RemoveMany deletes a selection in one undoable transaction. A selection may
// span parents, but overlapping ancestor/descendant entries and locked nodes
// are rejected atomically.
func (d *Document) RemoveMany(ids []string) error {
	ids = uniqueIDs(ids)
	return d.edit("Delete components", func(next *Document) error {
		if len(ids) < 2 {
			return fmt.Errorf("select at least two components to delete together")
		}
		selected := make(map[string]bool, len(ids))
		parents := make(map[string]*viewdoc.Node, len(ids))
		for _, id := range ids {
			n, parent := next.activeNode(id)
			if n == nil || parent == nil {
				return fmt.Errorf("cannot remove missing component or window root %q", id)
			}
			if next.IsLocked(id) || hasLockedNode(n) {
				return fmt.Errorf("component %q or its subtree is locked", id)
			}
			selected[id], parents[id] = true, parent
		}
		for _, id := range ids {
			for parent := next.Parent(id); parent != nil; parent = next.Parent(parent.ID) {
				if selected[parent.ID] {
					return fmt.Errorf("cannot delete a component and its descendant together")
				}
			}
		}
		for _, id := range ids {
			parent := parents[id]
			for i, child := range parent.Children {
				if child.ID == id {
					parent.Children = slices.Delete(parent.Children, i, i+1)
					break
				}
			}
		}
		fallback := parents[ids[0]].ID
		next.Selected, next.Selection = fallback, []string{fallback}
		next.selectNodeWindow(fallback)
		return nil
	})
}

func (d *Document) Duplicate(id string) (string, error) {
	var added string
	err := d.edit("Duplicate component", func(next *Document) error {
		n, parent := next.locate(id)
		if n == nil || parent == nil {
			return fmt.Errorf("cannot duplicate missing component or window root %q", id)
		}
		if err := next.accepts(parent, n.Type); err != nil {
			return err
		}
		if next.IsLocked(id) {
			return fmt.Errorf("component %q is locked", id)
		}
		data, err := json.Marshal(n)
		if err != nil {
			return err
		}
		var copy viewdoc.Node
		if err := json.Unmarshal(data, &copy); err != nil {
			return err
		}
		next.renameCopies(false, &copy) // document_copy.go
		if err := insertNode(parent, &copy, slices.Index(parent.Children, n)+1); err != nil {
			return err
		}
		added = copy.ID
		next.Selected = added
		next.Selection = []string{added}
		next.selectNodeWindow(added)
		return nil
	})
	return added, err
}

// DuplicateMany duplicates a selection as a single undoable edit and selects the new
// copies. A component inside another that is selected goes with it, not twice. The
// copies of the components of one container go together after the last of them, in
// page order, whatever their kinds and wherever their containers are; what they name
// among themselves (a Label's control, a Table's search box) names the copies.
func (d *Document) DuplicateMany(ids []string) ([]string, error) {
	ids = uniqueIDs(ids)
	var added []string
	err := d.edit("Duplicate components", func(next *Document) error {
		if len(ids) < 2 {
			return fmt.Errorf("select at least two components to duplicate together")
		}
		for _, id := range ids {
			n, p := next.activeNode(id)
			if n == nil || p == nil {
				return fmt.Errorf("cannot duplicate missing component or window root %q", id)
			}
			if next.IsLocked(id) || hasLockedNode(n) {
				return fmt.Errorf("component %q or its subtree is locked", id)
			}
			if err := next.accepts(p, n.Type); err != nil {
				return err
			}
		}
		// The outermost of what is selected, in page order, by container.
		var parents []*viewdoc.Node
		chosen := map[*viewdoc.Node][]*viewdoc.Node{}
		var walk func(n *viewdoc.Node)
		walk = func(n *viewdoc.Node) {
			for _, child := range n.Children {
				if slices.Contains(ids, child.ID) {
					if chosen[n] == nil {
						parents = append(parents, n)
					}
					chosen[n] = append(chosen[n], child)
					continue
				}
				walk(child)
			}
		}
		walk(next.CurrentWindow().Root)
		var copies []*viewdoc.Node
		for _, parent := range parents {
			for _, child := range chosen[parent] {
				data, err := json.Marshal(child)
				if err != nil {
					return err
				}
				var copy viewdoc.Node
				if err := json.Unmarshal(data, &copy); err != nil {
					return err
				}
				copies = append(copies, &copy)
			}
		}
		// All are named at once, so that two of a kind do not get one name and what
		// one copy names in another is followed (document_copy.go).
		next.renameCopies(false, copies...)
		added = make([]string, 0, len(copies))
		i := 0
		for _, parent := range parents {
			last := -1
			for _, child := range chosen[parent] {
				last = max(last, slices.Index(parent.Children, child))
			}
			for range chosen[parent] {
				last++
				parent.Children = slices.Insert(parent.Children, last, copies[i])
				added = append(added, copies[i].ID)
				i++
			}
		}
		next.Selection = slices.Clone(added)
		next.Selected = added[len(added)-1]
		next.selectNodeWindow(next.Selected)
		return nil
	})
	return added, err
}

func uniqueIDs(ids []string) []string {
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !slices.Contains(result, id) {
			result = append(result, id)
		}
	}
	return result
}

func (d *Document) accepts(parent *viewdoc.Node, childType string) error {
	if parent == nil {
		return fmt.Errorf("target container does not exist")
	}
	if d.IsLocked(parent.ID) {
		return fmt.Errorf("container %q is locked", parent.ID)
	}
	if !canHold(parent, childType) {
		return fmt.Errorf("%s cannot contain %s", parent.Type, childType)
	}
	if parent.ID == componentStageID && len(parent.Children) > 0 {
		return errors.New("a component is one control: put this inside it")
	}
	return nil
}

func insertNode(parent, child *viewdoc.Node, index int) error {
	if index == -1 {
		index = len(parent.Children)
	}
	if index < 0 || index > len(parent.Children) {
		return fmt.Errorf("insertion index %d is outside container", index)
	}
	parent.Children = slices.Insert(parent.Children, index, child)
	return nil
}

func hasLockedNode(n *viewdoc.Node) bool {
	if n.Locked {
		return true
	}
	for _, c := range n.Children {
		if hasLockedNode(c) {
			return true
		}
	}
	return false
}

func (d *Document) nextID(prefix string) string {
	for i := 1; ; i++ {
		id := prefix + "_" + strconv.Itoa(i)
		if d.Node(id) == nil {
			return id
		}
	}
}

func (d *Document) assignFreshIDsAndNames(root *viewdoc.Node) {
	usedIDs, usedNames := map[string]bool{}, map[string]bool{}
	for _, w := range d.Project.Windows {
		w.Root.Walk(func(n *viewdoc.Node) bool { usedIDs[n.ID] = true; usedNames[n.Name] = true; return true })
	}
	root.Walk(func(n *viewdoc.Node) bool {
		base := n.Type
		for i := 1; ; i++ {
			id := base + "_" + strconv.Itoa(i)
			if !usedIDs[id] {
				n.ID = id
				usedIDs[id] = true
				break
			}
		}
		name := n.Name
		if name == "" {
			name = n.Type
		}
		candidate := name
		for i := 2; usedNames[candidate]; i++ {
			candidate = name + " " + strconv.Itoa(i)
		}
		n.Name = candidate
		usedNames[candidate] = true
		return true
	})
}

func (d *Document) selectNodeWindow(id string) {
	for _, w := range d.Project.Windows {
		if n, _ := locateNode(w.Root, nil, id); n != nil {
			d.WindowID = w.ID
			return
		}
	}
}

func (d *Document) snapshot(label string) (documentSnapshot, error) {
	data, err := d.encoding()
	return documentSnapshot{data: data, selected: d.Selected, selection: d.SelectedIDs(), windowID: d.WindowID, label: label}, err
}

func (d *Document) edit(label string, change func(*Document) error) error {
	before, err := d.snapshot(label)
	if err != nil {
		return err
	}
	// The copy equals decoding the encoding (viewdoc.CopyProject); only a project it
	// cannot copy exactly takes the round trip.
	project, ok := viewdoc.CopyProject(d.Project)
	if !ok {
		project = &viewdoc.Project{}
		if err := json.Unmarshal(before.data, project); err != nil {
			return err
		}
	}
	next := &Document{Project: project, Selected: d.Selected, Selection: d.SelectedIDs(), WindowID: d.WindowID}
	if err := change(next); err != nil {
		return err
	}
	if d.follow != nil {
		d.follow(d.Project, next.Project)
	}
	if err := viewdoc.CheckProject(next.Project); err != nil {
		return err
	}
	after, err := json.Marshal(next.Project)
	if err != nil {
		return err
	}
	if bytes.Equal(before.data, after) {
		return nil
	}
	d.undo = append(d.undo, before)
	if len(d.undo) > historyLimit {
		d.undo = slices.Clone(d.undo[len(d.undo)-historyLimit:])
	}
	d.redo = nil
	d.Project = next.Project
	d.Selected = next.Selected
	d.Selection = slices.Clone(next.Selection)
	d.WindowID = next.WindowID
	d.Revision++
	d.encoded.keep(d.Project, after)
	return nil
}

func (d *Document) Undo() bool    { return d.restoreHistory(&d.undo, &d.redo) }
func (d *Document) Redo() bool    { return d.restoreHistory(&d.redo, &d.undo) }
func (d *Document) CanUndo() bool { return len(d.undo) > 0 }

// UndoLabel names what Undo would take back, and RedoLabel what Redo would bring.
func (d *Document) UndoLabel() string {
	if len(d.undo) == 0 {
		return ""
	}
	return d.undo[len(d.undo)-1].label
}

func (d *Document) RedoLabel() string {
	if len(d.redo) == 0 {
		return ""
	}
	return d.redo[len(d.redo)-1].label
}

func (d *Document) CanRedo() bool { return len(d.redo) > 0 }

func (d *Document) restoreHistory(from, to *[]documentSnapshot) bool {
	d.gesture = ""
	if len(*from) == 0 {
		return false
	}
	target := (*from)[len(*from)-1]
	current, err := d.snapshot(target.label)
	if err != nil {
		return false
	}
	var project viewdoc.Project
	if err := json.Unmarshal(target.data, &project); err != nil {
		return false
	}
	*from = (*from)[:len(*from)-1]
	current.tag = target.tag
	*to = append(*to, current)
	if target.tag != nil {
		d.steps = append(d.steps, historyStep{target.tag, from == &d.undo})
	}
	d.Project = &project
	d.Selected = target.selected
	d.Selection = slices.Clone(target.selection)
	d.WindowID = target.windowID
	d.Revision++
	return true
}

// Record adds a step of history that changes nothing in the document, for an edit the
// editor made outside it, such as to a configuration file. Undo and Redo cross it as
// they cross any step, and give tag back through takeSteps.
func (d *Document) Record(label string, tag any) {
	step, err := d.snapshot(label)
	if err != nil {
		return
	}
	step.tag = tag
	d.gesture = ""
	d.undo = append(d.undo, step)
	if len(d.undo) > historyLimit {
		d.undo = slices.Clone(d.undo[len(d.undo)-historyLimit:])
	}
	d.redo = nil
	d.Revision++
}

// tagLastEdit hangs a value on the newest edit, for takeSteps to give back when that
// edit is undone or redone, however that came about.
func (d *Document) tagLastEdit(tag any) { d.undo[len(d.undo)-1].tag = tag }

// pushStep records something done outside the document as a step of its own, which
// changes nothing in it. tagLastEdit says what it was.
func (d *Document) pushStep(label string) error {
	step, err := d.snapshot(label)
	if err != nil {
		return err
	}
	d.undo = append(d.undo, step)
	d.redo = nil
	d.Revision++
	return nil
}

// dropRedo forgets what could be redone, for a step that failed and was taken back.
func (d *Document) dropRedo() { d.redo = nil }

func (d *Document) takeSteps() []historyStep {
	steps := d.steps
	d.steps = nil
	return steps
}

// markSaved says that what is in the document now has reached its file.
func (d *Document) markSaved() {
	if data, err := d.encoding(); err == nil {
		d.saved = data
	}
}

// Dirty reports whether the project differs from what was last saved. It is asked
// twice in every frame, so it compares the encoding the last edit made
// (document_encoding.go) rather than encoding the project again.
func (d *Document) Dirty() bool {
	data, err := d.encoding()
	return err != nil || !bytes.Equal(data, d.saved)
}
