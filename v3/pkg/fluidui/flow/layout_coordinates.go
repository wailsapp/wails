package flow

import (
	"math"
	"slices"
)

// assignCoordinates places every vertex across the flow, by Brandes and Köpf ("Fast and
// Simple Horizontal Coordinate Assignment", 2001). Four layouts are made, each pushing
// vertices towards their median neighbours from a different corner, so that each lines
// vertices up in blocks. The narrowest one is the reference, and each vertex goes midway
// between its two middle coordinates. Those keep every separation, because each layout
// does, and a run of dummies stays straight, because it is one block in all four.
//
// Blocks are compacted by longest path through a graph of the blocks rather than by the
// paper's classes and shifts, whose steps Brandes, Walter and Zink later corrected
// ("Erratum: Fast and Simple Horizontal Coordinate Assignment", 2020).
func (g *layered) assignCoordinates() {
	conflicts := g.findConflicts()
	var layouts [4][]float64
	for i := range layouts {
		fromLast, fromEnd := i >= 2, i%2 == 1
		layouts[i] = g.compact(g.align(fromLast, fromEnd, conflicts), fromEnd)
	}
	narrowest := 0
	var lows, highs [4]float64
	for i, x := range layouts {
		lows[i], highs[i] = g.extent(x)
		if highs[i]-lows[i] < highs[narrowest]-lows[narrowest] {
			narrowest = i
		}
	}
	for i, x := range layouts {
		shift := lows[narrowest] - lows[i]
		if i%2 == 1 {
			shift = highs[narrowest] - highs[i]
		}
		for v := range x {
			x[v] += shift
		}
	}
	g.centre = make([]float64, len(g.layer))
	lowest := math.Inf(1)
	for v := range g.centre {
		values := [4]float64{layouts[0][v], layouts[1][v], layouts[2][v], layouts[3][v]}
		slices.Sort(values[:])
		g.centre[v] = (values[1] + values[2]) / 2
		lowest = min(lowest, g.centre[v]-g.across[v]/2)
	}
	// Whole numbers, nudged so that noise in the last bits of a float cannot send two
	// coordinates that should be equal to either side of a half.
	for v := range g.centre {
		g.centre[v] = math.Round(g.centre[v] - lowest + 1e-9)
	}
}

func (g *layered) extent(x []float64) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for v := range x {
		low = min(low, x[v]-g.across[v]/2)
		high = max(high, x[v]+g.across[v]/2)
	}
	return low, high
}

// findConflicts marks the sections that cross a section between two dummies. Long edges
// win, so those sections do not line up, and long edges stay straight. This is the
// paper's Type 1 conflict. The result is keyed by the two vertices of the section.
func (g *layered) findConflicts() map[[2]int]bool {
	conflicts := map[[2]int]bool{}
	for l := 1; l+2 < len(g.layers); l++ {
		upper, lower := g.layers[l], g.layers[l+1]
		start, scanned := 0, 0
		for i, v := range lower {
			inner := -1
			if g.dummy(v) {
				for _, u := range g.up[v] {
					if g.dummy(u) {
						inner = g.position[u]
					}
				}
			}
			if inner < 0 && i < len(lower)-1 {
				continue
			}
			end := inner
			if inner < 0 {
				end = len(upper) - 1
			}
			for ; scanned <= i; scanned++ {
				w := lower[scanned]
				for _, u := range g.up[w] {
					if at := g.position[u]; (at < start || at > end) && !(g.dummy(u) && g.dummy(w)) {
						conflicts[[2]int{u, w}] = true
					}
				}
			}
			start = end
		}
	}
	return conflicts
}

// align groups vertices in blocks to be drawn in line, each with its median neighbour
// where that does not cross another block. It goes through the layers from the first or
// the last, and through each layer from its start or its end. The result gives each
// vertex the root of its block.
func (g *layered) align(fromLast, fromEnd bool, conflicts map[[2]int]bool) []int {
	root := make([]int, len(g.layer))
	aligned := make([]int, len(g.layer))
	for v := range root {
		root[v], aligned[v] = v, v
	}
	place := func(v int) int {
		if fromEnd {
			return len(g.layers[g.layer[v]]) - 1 - g.position[v]
		}
		return g.position[v]
	}
	neighbours := g.up
	if fromLast {
		neighbours = g.down
	}
	var sorted []int
	visit := func(layer []int) {
		reached := -1
		for i := range layer {
			v := layer[i]
			if fromEnd {
				v = layer[len(layer)-1-i]
			}
			sorted = append(sorted[:0], neighbours[v]...)
			if len(sorted) == 0 {
				continue
			}
			slices.SortFunc(sorted, func(a, b int) int { return place(a) - place(b) })
			for m := (len(sorted) - 1) / 2; m <= len(sorted)/2; m++ {
				u := sorted[m]
				key := [2]int{u, v}
				if fromLast {
					key = [2]int{v, u}
				}
				if aligned[v] == v && !conflicts[key] && reached < place(u) {
					aligned[u], root[v] = v, root[u]
					aligned[v] = root[v]
					reached = place(u)
				}
			}
		}
	}
	for l := range g.layers {
		if fromLast {
			visit(g.layers[len(g.layers)-1-l])
		} else {
			visit(g.layers[l])
		}
	}
	return root
}

// compact gives each block a coordinate. Blocks are pushed against what comes before them
// by longest path, then those with room are pulled up to what comes after, so that
// nothing is left stranded. With fromEnd the layers are read backwards, and the answer
// mirrored so that it still runs from the start of each layer.
func (g *layered) compact(root []int, fromEnd bool) []float64 {
	type constraint struct {
		block int
		gap   float64
	}
	after := make([][]constraint, len(root))
	before := make([][]constraint, len(root))
	waiting := make([]int, len(root))
	for _, layer := range g.layers {
		for i := 1; i < len(layer); i++ {
			a, b := layer[i-1], layer[i]
			if fromEnd {
				a, b = b, a
			}
			gap := g.separation(a, b)
			after[root[a]] = append(after[root[a]], constraint{root[b], gap})
			before[root[b]] = append(before[root[b]], constraint{root[a], gap})
			waiting[root[b]]++
		}
	}
	queue := make([]int, 0, len(root))
	for v := range root {
		if root[v] == v && waiting[v] == 0 {
			queue = append(queue, v)
		}
	}
	x := make([]float64, len(root))
	for i := 0; i < len(queue); i++ {
		for _, next := range after[queue[i]] {
			x[next.block] = max(x[next.block], x[queue[i]]+next.gap)
			if waiting[next.block]--; waiting[next.block] == 0 {
				queue = append(queue, next.block)
			}
		}
	}
	for i := len(queue) - 1; i >= 0; i-- {
		block := queue[i]
		if len(after[block]) == 0 || len(before[block]) > 0 {
			continue
		}
		limit := math.Inf(1)
		for _, next := range after[block] {
			limit = min(limit, x[next.block]-next.gap)
		}
		x[block] = max(x[block], limit)
	}
	out := make([]float64, len(root))
	for v := range root {
		out[v] = x[root[v]]
		if fromEnd {
			out[v] = -out[v]
		}
	}
	return out
}
