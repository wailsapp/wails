package flow

import "slices"

// NodeChangeType is one kind of React Flow node change.
type NodeChangeType string

const (
	NodePositionChange  NodeChangeType = "position"
	NodeDimensionChange NodeChangeType = "dimensions"
	NodeSelectionChange NodeChangeType = "select"
	NodeRemoveChange    NodeChangeType = "remove"
	NodeAddChange       NodeChangeType = "add"
	NodeResetChange     NodeChangeType = "reset"
)

// NodeChange updates one node. Which fields are read depends on Type.
type NodeChange struct {
	Type       NodeChangeType
	ID         string
	Position   *XYPosition
	Dimensions *Dimensions
	Selected   *bool
	// Node optionally carries the value for an add or reset change.
	Node *Node
}

// ApplyNodeChanges returns a new node slice with the changes applied. Unknown
// IDs and change types are ignored, matching React Flow's applyNodeChanges.
func ApplyNodeChanges(changes []NodeChange, nodes []Node) []Node {
	out := slices.Clone(nodes)
	index := make(map[string]int, len(out))
	for i := range out {
		index[out[i].ID] = i
	}
	for _, change := range changes {
		i, ok := index[change.ID]
		switch change.Type {
		case NodeAddChange:
			if change.Node == nil || change.Node.ID == "" || ok {
				continue
			}
			out = append(out, *change.Node)
			index[change.ID] = len(out) - 1
			continue
		case NodeResetChange:
			if change.Node == nil || !ok {
				continue
			}
			previous := out[i]
			out[i] = *change.Node
			out[i].Selected = previous.Selected
			continue
		}
		if !ok {
			continue
		}
		switch change.Type {
		case NodePositionChange:
			if change.Position != nil {
				out[i].Position = *change.Position
			}
		case NodeDimensionChange:
			if change.Dimensions != nil {
				d := *change.Dimensions
				out[i].Measured = &d
			}
		case NodeSelectionChange:
			if change.Selected != nil {
				out[i].Selected = *change.Selected
			}
		case NodeRemoveChange:
			out = append(out[:i], out[i+1:]...)
			index = make(map[string]int, len(out))
			for n := range out {
				index[out[n].ID] = n
			}
		}
	}
	return out
}

// EdgeChangeType is one kind of React Flow edge change.
type EdgeChangeType string

const (
	EdgeSelectionChange EdgeChangeType = "select"
	EdgeRemoveChange    EdgeChangeType = "remove"
	EdgeAddChange       EdgeChangeType = "add"
	EdgeResetChange     EdgeChangeType = "reset"
)

// EdgeChange updates one edge.
type EdgeChange struct {
	Type     EdgeChangeType
	ID       string
	Selected *bool
	Edge     *Edge
}

// ApplyEdgeChanges returns a new edge slice with the changes applied.
func ApplyEdgeChanges(changes []EdgeChange, edges []Edge) []Edge {
	out := slices.Clone(edges)
	index := make(map[string]int, len(out))
	for i := range out {
		index[out[i].ID] = i
	}
	rebuild := func() {
		index = make(map[string]int, len(out))
		for i := range out {
			index[out[i].ID] = i
		}
	}
	for _, change := range changes {
		i, ok := index[change.ID]
		switch change.Type {
		case EdgeAddChange:
			if change.Edge == nil || change.Edge.ID == "" || ok {
				continue
			}
			out = append(out, *change.Edge)
			index[change.ID] = len(out) - 1
			continue
		case EdgeResetChange:
			if change.Edge == nil || !ok {
				continue
			}
			previous := out[i]
			out[i] = *change.Edge
			out[i].Selected = previous.Selected
			continue
		}
		if !ok {
			continue
		}
		switch change.Type {
		case EdgeSelectionChange:
			if change.Selected != nil {
				out[i].Selected = *change.Selected
			}
		case EdgeRemoveChange:
			out = append(out[:i], out[i+1:]...)
			rebuild()
		}
	}
	return out
}
