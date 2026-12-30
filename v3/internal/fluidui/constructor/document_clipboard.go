package constructor

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// Clip is the selection as it goes on a clipboard: each component as its JSON, in
// document order. One inside another that is also selected goes with it, not twice.
// A locked component can be copied, since that changes nothing here.
func (d *Document) Clip(ids []string) ([]json.RawMessage, error) {
	nodes, err := d.clipNodes(ids)
	if err != nil {
		return nil, err
	}
	clip := make([]json.RawMessage, 0, len(nodes))
	for _, n := range nodes {
		data, err := json.Marshal(n)
		if err != nil {
			return nil, err
		}
		clip = append(clip, data)
	}
	return clip, nil
}

func (d *Document) clipNodes(ids []string) ([]*viewdoc.Node, error) {
	ids = uniqueIDs(ids)
	if len(ids) == 0 {
		return nil, errors.New("select a component first")
	}
	for _, id := range ids {
		n, parent := d.activeNode(id)
		if n == nil {
			return nil, fmt.Errorf("component %q is not in this window", id)
		}
		if parent == nil {
			return nil, errors.New("the window itself cannot be copied or cut")
		}
	}
	var nodes []*viewdoc.Node
	var walk func(n *viewdoc.Node)
	walk = func(n *viewdoc.Node) {
		if slices.Contains(ids, n.ID) {
			nodes = append(nodes, n)
			return
		}
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(d.CurrentWindow().Root)
	return nodes, nil
}

// Cut is Clip and the removal of what it took, as one step to undo.
func (d *Document) Cut(ids []string) ([]json.RawMessage, error) {
	clip, err := d.Clip(ids)
	if err != nil {
		return nil, err
	}
	label := "Cut component"
	if len(clip) > 1 {
		label = "Cut components"
	}
	err = d.edit(label, func(next *Document) error {
		nodes, err := next.clipNodes(ids)
		if err != nil {
			return err
		}
		var fallback string
		for _, n := range nodes {
			if next.IsLocked(n.ID) || hasLockedNode(n) {
				return fmt.Errorf("component %q or its subtree is locked", n.ID)
			}
			parent := next.Parent(n.ID)
			if fallback == "" {
				fallback = parent.ID
			}
			parent.Children = slices.Delete(parent.Children, slices.Index(parent.Children, n), slices.Index(parent.Children, n)+1)
		}
		next.Selected, next.Selection = fallback, []string{fallback}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return clip, nil
}

// Paste adds copies of a clip as one step to undo, and selects them. They go into
// targetID at its end when inside is set or the target is a window's root, and after
// it among its siblings otherwise. Each copy has IDs and names of its own, as a
// duplicate has; its bindings and events come along as they were written.
func (d *Document) Paste(clip []json.RawMessage, targetID string, inside bool) ([]string, error) {
	var added []string
	label := "Paste component"
	if len(clip) > 1 {
		label = "Paste components"
	}
	err := d.edit(label, func(next *Document) error {
		if len(clip) == 0 {
			return errors.New("nothing to paste")
		}
		target, parent := next.activeNode(targetID)
		if target == nil {
			return fmt.Errorf("component %q is not in this window", targetID)
		}
		index := len(target.Children)
		if parent == nil || inside {
			parent = target
		} else {
			index = slices.Index(parent.Children, target) + 1
		}
		added = added[:0]
		for _, data := range clip {
			var n viewdoc.Node
			if err := json.Unmarshal(data, &n); err != nil {
				return err
			}
			if err := next.accepts(parent, n.Type); err != nil {
				return err
			}
			// Each goes in before the next is named, so that two never share an ID.
			next.assignFreshIDsAndNames(&n)
			if err := insertNode(parent, &n, index); err != nil {
				return err
			}
			index++
			added = append(added, n.ID)
		}
		next.Selection = slices.Clone(added)
		next.Selected = added[len(added)-1]
		return nil
	})
	if err != nil {
		return nil, err
	}
	return added, nil
}
