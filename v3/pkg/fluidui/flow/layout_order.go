package flow

import (
	"cmp"
	"slices"
)

// layoutSweeps is how many passes over the layers a heuristic gets, and layoutPatience
// how many of them in a row may fail to improve on its best before it gives up.
const (
	layoutSweeps   = 24
	layoutPatience = 6
)

// reduceCrossings orders the layers. It tries the weighted median and the barycentre from
// two starting orders, and keeps the best it sees.
func (g *layered) reduceCrossings() {
	best := g.startingOrder(false)
	g.setLayers(best)
	count := g.countCrossings()
	for _, heuristic := range []func(positions []int) float64{weightedMedian, barycentre} {
		for _, backwards := range []bool{false, true} {
			if count == 0 {
				break
			}
			g.setLayers(g.startingOrder(backwards))
			stale := 0
			for sweep := 0; sweep < layoutSweeps && stale < layoutPatience && count > 0; sweep++ {
				g.sweep(sweep, heuristic)
				g.transpose()
				if crossings := g.countCrossings(); crossings < count {
					count, stale = crossings, 0
					best = g.copyLayers()
				} else {
					stale++
				}
			}
		}
	}
	g.setLayers(best)
	g.crossings = count
}

// startingOrder is the order a depth-first search reaches the vertices in, from the first
// layer or the last, which puts a tree in a layout with no crossings.
func (g *layered) startingOrder(backwards bool) [][]int {
	vertices := make([]int, len(g.layer))
	for v := range vertices {
		vertices[v] = v
	}
	slices.SortStableFunc(vertices, func(a, b int) int {
		if backwards {
			return cmp.Compare(g.layer[b], g.layer[a])
		}
		return cmp.Compare(g.layer[a], g.layer[b])
	})
	layers := make([][]int, len(g.layers))
	seen := make([]bool, len(g.layer))
	var visit func(int)
	visit = func(v int) {
		if seen[v] {
			return
		}
		seen[v] = true
		layers[g.layer[v]] = append(layers[g.layer[v]], v)
		next := g.down[v]
		if backwards {
			next = g.up[v]
		}
		for _, w := range next {
			visit(w)
		}
	}
	for _, v := range vertices {
		visit(v)
	}
	return layers
}

func (g *layered) setLayers(layers [][]int) {
	for l := range layers {
		g.layers[l] = slices.Clone(layers[l])
		for i, v := range g.layers[l] {
			g.position[v] = i
		}
	}
}

func (g *layered) copyLayers() [][]int {
	layers := make([][]int, len(g.layers))
	for l := range layers {
		layers[l] = slices.Clone(g.layers[l])
	}
	return layers
}

// sweep reorders every layer by its neighbours in the layer before it, or on odd sweeps
// the layer after. Ties go the other way every so often, which lets the order out of
// some local minima.
func (g *layered) sweep(sweep int, heuristic func(positions []int) float64) {
	forward := sweep%2 == 0
	flip := sweep%4 >= 2
	var positions []int
	reorder := func(l int, neighbours [][]int) {
		layer := g.layers[l]
		type keyed struct {
			vertex int
			key    float64
		}
		movable := make([]keyed, 0, len(layer))
		for _, v := range layer {
			if len(neighbours[v]) == 0 {
				continue
			}
			positions = positions[:0]
			for _, w := range neighbours[v] {
				positions = append(positions, g.position[w])
			}
			slices.Sort(positions)
			movable = append(movable, keyed{v, heuristic(positions)})
		}
		if flip {
			slices.Reverse(movable)
		}
		slices.SortStableFunc(movable, func(a, b keyed) int { return cmp.Compare(a.key, b.key) })
		// A vertex with no neighbours on that side has no opinion, and stays put.
		next := 0
		for i, v := range layer {
			if len(neighbours[v]) > 0 {
				layer[i] = movable[next].vertex
				next++
			}
			g.position[layer[i]] = i
		}
	}
	if forward {
		for l := 1; l < len(g.layers); l++ {
			reorder(l, g.up)
		}
		return
	}
	for l := len(g.layers) - 2; l >= 0; l-- {
		reorder(l, g.down)
	}
}

// weightedMedian is the middle of positions, which are sorted. With an even number it
// leans towards the side where the neighbours are closer together, after Gansner et al.
func weightedMedian(positions []int) float64 {
	middle := len(positions) / 2
	if len(positions)%2 == 1 {
		return float64(positions[middle])
	}
	if len(positions) == 2 {
		return float64(positions[0]+positions[1]) / 2
	}
	left := float64(positions[middle-1] - positions[0])
	right := float64(positions[len(positions)-1] - positions[middle])
	if left+right == 0 {
		return float64(positions[middle-1]+positions[middle]) / 2
	}
	return (float64(positions[middle-1])*right + float64(positions[middle])*left) / (left + right)
}

func barycentre(positions []int) float64 {
	sum := 0
	for _, position := range positions {
		sum += position
	}
	return float64(sum) / float64(len(positions))
}

// transpose swaps neighbours in a layer while that removes crossings. It is the step of
// Gansner et al. that cleans up after a sweep.
func (g *layered) transpose() {
	for range layoutSweeps {
		improved := false
		for _, layer := range g.layers {
			for i := 0; i+1 < len(layer); i++ {
				v, w := layer[i], layer[i+1]
				before := g.pairCrossings(g.up[v], g.up[w]) + g.pairCrossings(g.down[v], g.down[w])
				after := g.pairCrossings(g.up[w], g.up[v]) + g.pairCrossings(g.down[w], g.down[v])
				if after < before {
					layer[i], layer[i+1] = w, v
					g.position[v], g.position[w] = i+1, i
					improved = true
				}
			}
		}
		if !improved {
			return
		}
	}
}

// pairCrossings counts crossings between the edges to two sets of neighbours, the first
// belonging to the vertex placed before the second.
func (g *layered) pairCrossings(left, right []int) int {
	count := 0
	for _, a := range left {
		for _, b := range right {
			if g.position[a] > g.position[b] {
				count++
			}
		}
	}
	return count
}

// countCrossings counts the crossings of the whole drawing.
func (g *layered) countCrossings() int {
	count := 0
	var tree, positions []int
	for l := 0; l+1 < len(g.layers); l++ {
		var crossings int
		crossings, tree, positions = g.bilayerCrossings(g.layers[l], len(g.layers[l+1]), tree, positions)
		count += crossings
	}
	return count
}

// bilayerCrossings counts crossings between a layer and the next, in O(e log v), with
// the accumulator tree of Barth, Jünger and Mutzel ("Simple and Efficient Bilayer Cross
// Counting", 2002). Edges go in by their position in the upper layer, then the lower,
// and each counts those already in that end further along the lower layer.
func (g *layered) bilayerCrossings(upper []int, lowerSize int, tree, positions []int) (int, []int, []int) {
	leaves := 1
	for leaves < lowerSize {
		leaves *= 2
	}
	first := leaves - 1
	if cap(tree) < 2*leaves {
		tree = make([]int, 2*leaves)
	}
	tree = tree[:2*leaves]
	clear(tree)
	count := 0
	for _, v := range upper {
		positions = positions[:0]
		for _, w := range g.down[v] {
			positions = append(positions, g.position[w])
		}
		slices.Sort(positions)
		for _, position := range positions {
			index := position + first
			tree[index]++
			for index > 0 {
				if index%2 == 1 {
					count += tree[index+1]
				}
				index = (index - 1) / 2
				tree[index]++
			}
		}
	}
	return count, tree, positions
}
