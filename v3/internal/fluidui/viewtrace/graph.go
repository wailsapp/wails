package viewtrace

// Link says how one record of a Graph led to the next, and so how far to trust it.
type Link string

const (
	// LinkDirect is a cause the toolkit recorded because it did the causing.
	LinkDirect Link = "direct"
	// LinkCertain is a property written by a control through a two-way binding.
	LinkCertain Link = Link(Certain)
	// LinkDuring is a property that changed while its cause was running.
	LinkDuring Link = Link(During)
	// LinkAlso is something else that was running at that moment, from Record.Also.
	LinkAlso Link = "also"
)

// GraphNode is one record in a Graph. An action's start and end are one node, at the
// start's Seq.
type GraphNode struct {
	Seq uint64
	// Item is the record, or nil if it has left the Log and only its number is known.
	Item *Item
	// Depth counts steps from the record asked about: negative for what led to it.
	Depth int
}

// GraphEdge joins two nodes by Seq.
type GraphEdge struct {
	From, To uint64
	Link     Link
}

// Graph is what led to a record and what it led to, within its run.
type Graph struct {
	Selected uint64 // the Seq of the node asked about
	Nodes    []GraphNode
	Edges    []GraphEdge
	// Omitted counts the records the limit left out.
	Omitted int
}

// Graph follows Cause and Also both ways from pos, keeping at most limit nodes. An
// action's end stands for its action, since nothing is caused by an end.
func (l *Log) Graph(pos uint64, limit int) Graph {
	selected := l.Item(pos)
	if selected == nil {
		return Graph{}
	}
	if start := l.Item(selected.Start); start != nil {
		selected = start
	}
	walk := graphWalk{log: l, limit: limit, depths: map[uint64]int{selected.Seq: 0}}
	walk.graph = Graph{Selected: selected.Seq, Nodes: []GraphNode{{Seq: selected.Seq, Item: selected}}}
	walk.causes(selected)
	walk.effects(selected)
	return walk.graph
}

type graphWalk struct {
	log    *Log
	limit  int
	graph  Graph
	depths map[uint64]int
}

// add keeps a node, and reports whether it is in the graph.
func (w *graphWalk) add(seq uint64, item *Item, depth int) bool {
	if _, known := w.depths[seq]; known {
		return true
	}
	if len(w.graph.Nodes) >= w.limit {
		w.graph.Omitted++
		return false
	}
	w.depths[seq] = depth
	w.graph.Nodes = append(w.graph.Nodes, GraphNode{seq, item, depth})
	return true
}

func link(item *Item) Link {
	if item.Attribution != "" {
		return Link(item.Attribution)
	}
	return LinkDirect
}

// causes walks back. A cause comes before what it caused, so a file that says
// otherwise cannot make this go round for ever.
func (w *graphWalk) causes(child *Item) {
	for depth := -1; child != nil && child.Cause != 0 && child.Cause < child.Seq; depth-- {
		for _, also := range child.Also {
			if also < child.Seq && w.add(also, w.log.Item(w.log.Find(child.Run, also)), depth) {
				w.graph.Edges = append(w.graph.Edges, GraphEdge{also, child.Seq, LinkAlso})
			}
		}
		parent := w.log.Item(w.log.Find(child.Run, child.Cause))
		if !w.add(child.Cause, parent, depth) {
			return
		}
		w.graph.Edges = append(w.graph.Edges, GraphEdge{child.Cause, child.Seq, link(child)})
		child = parent
	}
}

// effects goes forward once through the rest of the run. A cause always comes first,
// so each record can tell whether what led to it is already in the graph.
func (w *graphWalk) effects(selected *Item) {
	reached := map[uint64]bool{selected.Seq: true}
	for pos := selected.Pos + 1; pos <= w.log.Newest(); pos++ {
		item := w.log.Item(pos)
		if item.Run != selected.Run {
			return
		}
		if item.Kind == KindAction && item.Phase == PhaseEnd {
			continue
		}
		var from []GraphEdge
		if reached[item.Cause] {
			from = append(from, GraphEdge{item.Cause, item.Seq, link(item)})
		}
		for _, also := range item.Also {
			if reached[also] {
				from = append(from, GraphEdge{also, item.Seq, LinkAlso})
			}
		}
		if len(from) == 0 {
			continue
		}
		deepest := 0
		for _, edge := range from {
			deepest = max(deepest, w.depths[edge.From])
		}
		if w.add(item.Seq, item, deepest+1) {
			reached[item.Seq] = true
			w.graph.Edges = append(w.graph.Edges, from...)
		}
	}
}
